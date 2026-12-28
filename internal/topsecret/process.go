package topsecret

import (
	"bufio"
	"context"
	"fmt"
	"io"
	"net"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"runtime"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"github.com/mhsanaei/3x-ui/v3/internal/config"
	"github.com/mhsanaei/3x-ui/v3/internal/database"
	"github.com/mhsanaei/3x-ui/v3/internal/database/model"
	"github.com/mhsanaei/3x-ui/v3/internal/logger"
	"github.com/mhsanaei/3x-ui/v3/internal/xray"

	"gorm.io/gorm"
)

var (
	clientStatsRegex = regexp.MustCompile(`STATS\s+client:([^\s]+)\s+(?:rx|down):(\d+),\s*(?:tx|up):(\d+)`)
	globalStatsRegex = regexp.MustCompile(`STATS\s+(?:rx|down):(\d+),\s*(?:tx|up):(\d+)`)
)

type clientDelta struct {
	up   int64
	down int64
}

// ProcessManager manages the TopSecret core child process (ts_server),
// handling CLI construction, pipe reading, traffic accounting, and clean shutdown.
type ProcessManager struct {
	opMu         sync.Mutex
	mu           sync.RWMutex
	cmd          *exec.Cmd
	running      bool
	stopping     *atomic.Bool
	cancelFn     context.CancelFunc
	doneCh       chan struct{}
	lastError    string
	activeID     int
	totalUp      atomic.Int64
	totalDown    atomic.Int64
	clientMu     sync.Mutex
	clientDeltas map[string]*clientDelta
}

var defaultManager = &ProcessManager{
	clientDeltas: make(map[string]*clientDelta),
}

// GetManager returns the global ProcessManager singleton.
func GetManager() *ProcessManager {
	return defaultManager
}

// ResolveServerBinaryPath locates the ts_server executable and returns its
// binary path and absolute bin directory (used as cmd.Dir so ru_ips.json and
// co-located OpenSSL DLLs resolve reliably).
func ResolveServerBinaryPath() (binPath string, absBinDir string, err error) {
	binDir := config.GetBinFolderPath()
	absBinDir, absErr := filepath.Abs(binDir)
	if absErr != nil {
		absBinDir = binDir
	}

	candidates := []string{"ts_server", "tsp"}
	if runtime.GOOS == "windows" {
		candidates = []string{"ts_server.exe", "tsp.exe", "ts_server", "tsp"}
	}

	for _, name := range candidates {
		candidate := filepath.Join(absBinDir, name)
		info, statErr := os.Stat(candidate)
		if statErr == nil && !info.IsDir() {
			return candidate, absBinDir, nil
		}
	}

	return "", absBinDir, fmt.Errorf("TopSecret Proxy binary (ts_server or tsp) not found in %s", absBinDir)
}

// BuildServerArgs builds the explicit ts_server CLI flags matching topsecret_protocol/src/config.cpp.
func BuildServerArgs(inbound *model.Inbound) ([]string, *TopSecretInboundSettings, error) {
	if inbound == nil {
		return nil, nil, fmt.Errorf("inbound is nil")
	}

	settings, err := ParseSettings(inbound.Settings)
	if err != nil {
		return nil, nil, err
	}

	port := EffectiveServerPort(inbound, settings)
	if port <= 0 || port > 65535 {
		return nil, nil, fmt.Errorf("invalid server port %d", port)
	}

	listenHost := strings.Trim(strings.TrimSpace(inbound.Listen), "[]")
	if listenHost == "" {
		listenHost = "0.0.0.0"
	}
	listenAddr := net.JoinHostPort(listenHost, strconv.Itoa(port))

	args := []string{
		"-m", "server",
		"-l", listenAddr,
		"-k", settings.SecretKey,
		"-p", string(settings.ObfuscationProfile),
		"--short-id", settings.ShortId,
		"--reality-dest", settings.RealityDest,
	}

	if settings.BypassRU {
		args = append(args, "--bypass-ru")
	}
	if settings.SocksPort > 0 {
		args = append(args, "--upstream-socks", net.JoinHostPort("127.0.0.1", strconv.Itoa(settings.SocksPort)))
	}

	return args, settings, nil
}

// IsRunning reports whether the TopSecret core process is currently active.
func (m *ProcessManager) IsRunning() bool {
	m.mu.RLock()
	defer m.mu.RUnlock()
	return m.running
}

// LastError returns the last unexpected process termination error, if any.
func (m *ProcessManager) LastError() string {
	m.mu.RLock()
	defer m.mu.RUnlock()
	return m.lastError
}

// ActiveInboundID returns the ID of the currently running inbound, or 0 if stopped.
func (m *ProcessManager) ActiveInboundID() int {
	m.mu.RLock()
	defer m.mu.RUnlock()
	return m.activeID
}

// StartInbound spawns a managed ts_server child process for the given inbound.
func (m *ProcessManager) StartInbound(inbound *model.Inbound) error {
	m.opMu.Lock()
	defer m.opMu.Unlock()
	return m.startLocked(inbound)
}

func (m *ProcessManager) startLocked(inbound *model.Inbound) error {
	args, settings, err := BuildServerArgs(inbound)
	if err != nil {
		return err
	}

	binPath, absBinDir, err := ResolveServerBinaryPath()
	if err != nil {
		return err
	}
	if err := m.stopLocked(); err != nil {
		return err
	}

	m.resetTrafficCounters()

	ctx, cancel := context.WithCancel(context.Background())
	cmd := exec.CommandContext(ctx, binPath, args...)
	cmd.Dir = absBinDir

	stdout, err := cmd.StdoutPipe()
	if err != nil {
		cancel()
		return err
	}
	stderr, err := cmd.StderrPipe()
	if err != nil {
		cancel()
		return err
	}

	if err := cmd.Start(); err != nil {
		cancel()
		return err
	}

	stoppingFlag := &atomic.Bool{}
	doneCh := make(chan struct{})

	m.mu.Lock()
	m.cmd = cmd
	m.cancelFn = cancel
	m.doneCh = doneCh
	m.stopping = stoppingFlag
	m.running = true
	m.activeID = inbound.Id
	m.lastError = ""
	m.mu.Unlock()

	serverPort := EffectiveServerPort(inbound, settings)
	logger.Infof("[TopSecret] Core server process started (PID: %d, Port: %d, Profile: %s, InboundID: %d)",
		cmd.Process.Pid, serverPort, settings.ObfuscationProfile, inbound.Id)

	var pipeWg sync.WaitGroup
	var loopWg sync.WaitGroup
	pipeWg.Add(2)
	loopWg.Add(1)

	go m.monitorPipe(stdout, "stdout", &pipeWg)
	go m.monitorPipe(stderr, "stderr", &pipeWg)
	go m.startTrafficSyncLoop(ctx, inbound.Id, &loopWg)
	go m.waitProcess(cmd, cancel, inbound.Id, stoppingFlag, doneCh, &pipeWg, &loopWg)

	return nil
}

// Stop terminates the active TopSecret process and waits for pipe readers and traffic flushes to complete.
func (m *ProcessManager) Stop() error {
	m.opMu.Lock()
	defer m.opMu.Unlock()
	return m.stopLocked()
}

func (m *ProcessManager) stopLocked() error {
	m.mu.Lock()
	cmd := m.cmd
	cancel := m.cancelFn
	doneCh := m.doneCh
	stopping := m.stopping
	if cmd == nil && doneCh == nil {
		m.running = false
		m.activeID = 0
		m.mu.Unlock()
		return nil
	}
	if stopping != nil {
		stopping.Store(true)
	}
	m.cancelFn = nil
	m.mu.Unlock()

	if cancel != nil {
		cancel()
	}
	if cmd != nil && cmd.Process != nil {
		_ = cmd.Process.Kill()
	}
	if doneCh != nil {
		<-doneCh
	}

	m.mu.Lock()
	if m.cmd == cmd {
		m.running = false
		m.cmd = nil
		m.activeID = 0
		m.doneCh = nil
		m.stopping = nil
	}
	m.mu.Unlock()

	logger.Info("[TopSecret] Core server process stopped")
	return nil
}

func (m *ProcessManager) waitProcess(
	cmd *exec.Cmd,
	cancel context.CancelFunc,
	inboundID int,
	stopping *atomic.Bool,
	doneCh chan struct{},
	pipeWg *sync.WaitGroup,
	loopWg *sync.WaitGroup,
) {
	pipeWg.Wait()
	waitErr := cmd.Wait()
	cancel()
	loopWg.Wait()

	if inboundID > 0 {
		m.flushTrafficToDB(inboundID)
	}

	m.mu.Lock()
	if m.cmd == cmd {
		m.running = false
		if waitErr != nil && !stopping.Load() {
			m.lastError = waitErr.Error()
		}
	}
	m.mu.Unlock()

	close(doneCh)
}

func (m *ProcessManager) resetTrafficCounters() {
	m.totalUp.Store(0)
	m.totalDown.Store(0)
	m.clientMu.Lock()
	m.clientDeltas = make(map[string]*clientDelta)
	m.clientMu.Unlock()
}

// parseAndAccumulateStatsLine parses one line of ts_server output.
// Per-client STATS lines accumulate only into clientDeltas (never totalUp/totalDown),
// while global STATS lines accumulate into totalUp/totalDown to avoid double-counting.
func (m *ProcessManager) parseAndAccumulateStatsLine(line string) bool {
	if matches := clientStatsRegex.FindStringSubmatch(line); len(matches) == 4 {
		email := matches[1]
		rx, _ := strconv.ParseInt(matches[2], 10, 64)
		tx, _ := strconv.ParseInt(matches[3], 10, 64)

		m.clientMu.Lock()
		d, ok := m.clientDeltas[email]
		if !ok {
			d = &clientDelta{}
			m.clientDeltas[email] = d
		}
		d.down += rx
		d.up += tx
		m.clientMu.Unlock()
		return true
	}

	if matches := globalStatsRegex.FindStringSubmatch(line); len(matches) == 3 {
		rx, _ := strconv.ParseInt(matches[1], 10, 64)
		tx, _ := strconv.ParseInt(matches[2], 10, 64)
		m.totalDown.Add(rx)
		m.totalUp.Add(tx)
		return true
	}

	return false
}

func (m *ProcessManager) monitorPipe(r io.Reader, pipeName string, wg *sync.WaitGroup) {
	defer wg.Done()

	scanner := bufio.NewScanner(r)
	const maxScanBuf = 10 * 1024 * 1024
	initBuf := make([]byte, 64*1024)
	scanner.Buffer(initBuf, maxScanBuf)

	for scanner.Scan() {
		line := scanner.Text()
		m.parseAndAccumulateStatsLine(line)

		if strings.Contains(line, "[ERROR]") || strings.Contains(line, "[FATAL]") {
			logger.Warningf("[TopSecret-%s] %s", pipeName, line)
		}
	}

	if err := scanner.Err(); err != nil && err != io.EOF {
		logger.Warningf("[TopSecret-%s] Pipe scanner error: %v", pipeName, err)
	}
}

func (m *ProcessManager) startTrafficSyncLoop(ctx context.Context, inboundID int, wg *sync.WaitGroup) {
	defer wg.Done()

	ticker := time.NewTicker(3 * time.Second)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			m.flushTrafficToDB(inboundID)
		}
	}
}

func (m *ProcessManager) flushTrafficToDB(inboundID int) {
	if inboundID <= 0 {
		return
	}

	up := m.totalUp.Swap(0)
	down := m.totalDown.Swap(0)

	m.clientMu.Lock()
	deltas := m.clientDeltas
	if len(deltas) > 0 {
		m.clientDeltas = make(map[string]*clientDelta)
	}
	m.clientMu.Unlock()

	if up == 0 && down == 0 && len(deltas) == 0 {
		return
	}

	db := database.GetDB()
	if db == nil {
		return
	}

	if up > 0 || down > 0 {
		err := db.Model(&model.Inbound{}).
			Where("id = ?", inboundID).
			Updates(map[string]any{
				"up":   gorm.Expr("up + ?", up),
				"down": gorm.Expr("down + ?", down),
			}).Error
		if err != nil {
			logger.Warningf("[TopSecret] Failed to sync inbound traffic for #%d: %v", inboundID, err)
		}
	}

	nowMs := time.Now().UnixMilli()
	for email, d := range deltas {
		if d.up == 0 && d.down == 0 {
			continue
		}
		err := db.Model(&xray.ClientTraffic{}).
			Where("inbound_id = ? AND email = ?", inboundID, email).
			Updates(map[string]any{
				"up":          gorm.Expr("up + ?", d.up),
				"down":        gorm.Expr("down + ?", d.down),
				"last_online": nowMs,
			}).Error
		if err != nil {
			logger.Warningf("[TopSecret] Failed to sync client traffic (%s): %v", email, err)
		}
	}
}

// Restart stops any running TopSecret process and launches the given inbound.
func (m *ProcessManager) Restart(inbound *model.Inbound) error {
	m.opMu.Lock()
	defer m.opMu.Unlock()

	if err := m.stopLocked(); err != nil {
		return err
	}
	time.Sleep(100 * time.Millisecond)
	return m.startLocked(inbound)
}
