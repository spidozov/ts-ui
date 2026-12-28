package topsecret

import (
	"encoding/json"
	"fmt"
	"net"
	"net/url"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/mhsanaei/3x-ui/v3/internal/database/model"
)

func TestAllProfiles(t *testing.T) {
	profiles := AllProfiles()
	if len(profiles) != 11 {
		t.Fatalf("expected 11 profiles, got %d", len(profiles))
	}

	expectedRU := map[ObfuscationProfile]bool{
		ProfileYandexTelemost: true,
		ProfileSaluteJazz:     true,
		ProfileKonturTalk:     true,
		ProfileMTSLink:        true,
		ProfileExpress:        true,
	}
	expectedGlobal := map[ObfuscationProfile]bool{
		ProfileDiscord:    true,
		ProfileZoom:       true,
		ProfileGoogleMeet: true,
		ProfileMSTeams:    true,
		ProfileJitsiMeet:  true,
		ProfileGlobal:     true,
	}

	var ruCount, globalCount int
	for _, p := range profiles {
		if !IsValidProfile(p.ID) {
			t.Errorf("IsValidProfile(%q) = false", p.ID)
		}
		switch p.Category {
		case CategoryRUWhitelist:
			ruCount++
			if !expectedRU[p.ID] {
				t.Errorf("unexpected RU whitelist profile %q", p.ID)
			}
		case CategoryGlobal:
			globalCount++
			if !expectedGlobal[p.ID] {
				t.Errorf("unexpected Global profile %q", p.ID)
			}
		default:
			t.Errorf("unexpected category %q for profile %q", p.Category, p.ID)
		}
	}

	if ruCount != 5 {
		t.Errorf("expected 5 RU Whitelist profiles, got %d", ruCount)
	}
	if globalCount != 6 {
		t.Errorf("expected 6 Global profiles, got %d", globalCount)
	}

	aliasTests := map[string]ObfuscationProfile{
		"yandex":     ProfileYandexTelemost,
		"SBER":       ProfileSaluteJazz,
		"kontur":     ProfileKonturTalk,
		"mts":        ProfileMTSLink,
		"teams":      ProfileMSTeams,
		"meet":       ProfileGoogleMeet,
		"jitsi":      ProfileJitsiMeet,
		"jitsi_meet": ProfileJitsiMeet,
	}
	for input, want := range aliasTests {
		if got := NormalizeProfile(input); got != want {
			t.Errorf("NormalizeProfile(%q) = %q, want %q", input, got, want)
		}
	}

	if IsValidProfile("nonexistent_profile") {
		t.Errorf("expected IsValidProfile(\"nonexistent_profile\") = false")
	}
}

func TestParseSettingsAndDefaults(t *testing.T) {
	def, err := ParseSettings("")
	if err != nil {
		t.Fatalf("ParseSettings(\"\") unexpected error: %v", err)
	}
	if def.SocksPort != 0 {
		t.Errorf("default SocksPort = %d, want 0 (direct outbound)", def.SocksPort)
	}
	if def.ShortId != DefaultShortID {
		t.Errorf("default ShortId = %q, want %q", def.ShortId, DefaultShortID)
	}
	if def.RealityDest != DefaultRealityDest {
		t.Errorf("default RealityDest = %q, want %q", def.RealityDest, DefaultRealityDest)
	}
	if def.ObfuscationProfile != ProfileYandexTelemost {
		t.Errorf("default ObfuscationProfile = %q, want %q", def.ObfuscationProfile, ProfileYandexTelemost)
	}
	if def.BypassRU {
		t.Errorf("default BypassRU = true, want false")
	}

	partial, err := ParseSettings(`{"secretKey":"my-secret","obfuscationProfile":"jitsi","bypassRU":true}`)
	if err != nil {
		t.Fatalf("ParseSettings partial unexpected error: %v", err)
	}
	if partial.ObfuscationProfile != ProfileJitsiMeet {
		t.Errorf("ObfuscationProfile = %q, want %q", partial.ObfuscationProfile, ProfileJitsiMeet)
	}
	if partial.ShortId != DefaultShortID {
		t.Errorf("ShortId fallback = %q, want %q", partial.ShortId, DefaultShortID)
	}
	if partial.RealityDest != DefaultRealityDest {
		t.Errorf("RealityDest fallback = %q, want %q", partial.RealityDest, DefaultRealityDest)
	}
	if !partial.BypassRU {
		t.Errorf("BypassRU = false, want true")
	}

	inbound := &model.Inbound{Id: 7, Port: 44888, Settings: `{"serverPort":0}`}
	s0, err := ParseSettings(inbound.Settings)
	if err != nil {
		t.Fatalf("ParseSettings serverPort=0 error: %v", err)
	}
	if gotPort := EffectiveServerPort(inbound, s0); gotPort != 44888 {
		t.Errorf("EffectiveServerPort = %d, want inbound.Port 44888", gotPort)
	}

	if _, err := ParseSettings(`{"obfuscationProfile":"invalid_mode"}`); err == nil {
		t.Errorf("expected error for invalid obfuscationProfile")
	}
	if _, err := ParseSettings(`{invalid json`); err == nil {
		t.Errorf("expected error for malformed json")
	}
}

func TestGenerateClientConfig(t *testing.T) {
	inbound := &model.Inbound{
		Id:       3,
		Port:     44333,
		Remark:   "Moscow RU Node",
		Protocol: model.ProtocolTopSecret,
		Settings: `{"socksPort":10808,"serverPort":0,"secretKey":"alpha-key","obfuscationProfile":"kontur_talk","bypassRU":true,"shortId":"aabbccddeeff0011","realityDest":"stun.example.com:3478","publicKey":"pub123"}`,
	}

	raw, err := GenerateClientConfig(inbound)
	if err != nil {
		t.Fatalf("GenerateClientConfig error: %v", err)
	}

	var parsed map[string]any
	if err := json.Unmarshal([]byte(raw), &parsed); err != nil {
		t.Fatalf("unmarshal client config: %v", err)
	}

	if parsed["protocol"] != "topsecret" {
		t.Errorf("protocol = %v, want topsecret", parsed["protocol"])
	}
	if int(parsed["serverPort"].(float64)) != 44333 {
		t.Errorf("serverPort = %v, want 44333 fallback from inbound.Port", parsed["serverPort"])
	}
	if int(parsed["socksPort"].(float64)) != 10808 {
		t.Errorf("socksPort = %v, want 10808", parsed["socksPort"])
	}
	if parsed["obfuscationProfile"] != "kontur_talk" {
		t.Errorf("obfuscationProfile = %v, want kontur_talk", parsed["obfuscationProfile"])
	}
	if parsed["shortId"] != "aabbccddeeff0011" {
		t.Errorf("shortId = %v, want aabbccddeeff0011", parsed["shortId"])
	}
	if parsed["realityDest"] != "stun.example.com:3478" {
		t.Errorf("realityDest = %v, want stun.example.com:3478", parsed["realityDest"])
	}
	if parsed["publicKey"] != "pub123" {
		t.Errorf("publicKey = %v, want pub123", parsed["publicKey"])
	}
}

func TestGenerateShareURI(t *testing.T) {
	inbound := &model.Inbound{
		Port:     54321,
		Remark:   "Node #1 RU",
		Protocol: model.ProtocolTopSecret,
		Settings: `{"serverPort":0,"secretKey":"sec@123","obfuscationProfile":"jitsi_meet","bypassRU":true,"shortId":"0102030405060708","realityDest":"stun.l.google.com:19302"}`,
	}

	uri, err := GenerateShareURI(inbound, "vpn.example.com")
	if err != nil {
		t.Fatalf("GenerateShareURI error: %v", err)
	}

	want := "ts://sec%40123@vpn.example.com:54321?profile=jitsi_meet&sid=0102030405060708&dest=stun.l.google.com%3A19302&bypass_ru=1#Node%20%231%20RU"
	if uri != want {
		t.Fatalf("GenerateShareURI =\n  %s\nwant\n  %s", uri, want)
	}

	parsed, err := url.Parse(uri)
	if err != nil {
		t.Fatalf("url.Parse(%q): %v", uri, err)
	}
	if parsed.Scheme != "ts" || parsed.User.Username() != "sec@123" || parsed.Hostname() != "vpn.example.com" || parsed.Port() != "54321" {
		t.Errorf("unexpected parsed URL parts: %+v", parsed)
	}
	if parsed.Query().Get("profile") != "jitsi_meet" ||
		parsed.Query().Get("sid") != "0102030405060708" ||
		parsed.Query().Get("dest") != "stun.l.google.com:19302" ||
		parsed.Query().Get("bypass_ru") != "1" ||
		parsed.Fragment != "Node #1 RU" {
		t.Errorf("unexpected parsed query/fragment: query=%v fragment=%q", parsed.Query(), parsed.Fragment)
	}

	// Verify IPv6 brackets and bypass_ru=0
	inbound.Settings = `{"serverPort":4444,"secretKey":"k1","obfuscationProfile":"global","bypassRU":false}`
	inbound.Remark = ""
	ipv6URI, err := GenerateShareURI(inbound, "2001:db8::1")
	if err != nil {
		t.Fatalf("GenerateShareURI ipv6 error: %v", err)
	}
	if !strings.HasPrefix(ipv6URI, "ts://k1@[2001:db8::1]:4444?") || !strings.Contains(ipv6URI, "bypass_ru=0") {
		t.Errorf("unexpected IPv6 share URI: %s", ipv6URI)
	}
}

func TestBuildServerArgs(t *testing.T) {
	directInbound := &model.Inbound{
		Port:     44333,
		Settings: `{"socksPort":0,"serverPort":0,"secretKey":"keyA","obfuscationProfile":"yandex_telemost","bypassRU":false}`,
	}
	args, _, err := BuildServerArgs(directInbound)
	if err != nil {
		t.Fatalf("BuildServerArgs direct error: %v", err)
	}
	wantDirect := []string{
		"-m", "server",
		"-l", "0.0.0.0:44333",
		"-k", "keyA",
		"-p", "yandex_telemost",
		"--short-id", DefaultShortID,
		"--reality-dest", DefaultRealityDest,
	}
	if !slices.Equal(args, wantDirect) {
		t.Errorf("direct args = %v, want %v", args, wantDirect)
	}

	socksInbound := &model.Inbound{
		Listen:   "127.0.0.1",
		Port:     44333,
		Settings: `{"socksPort":10800,"serverPort":55000,"secretKey":"keyB","obfuscationProfile":"discord","bypassRU":true,"shortId":"ffeeddccbbaa9988","realityDest":"stun.cloudflare.com:3478"}`,
	}
	args2, _, err := BuildServerArgs(socksInbound)
	if err != nil {
		t.Fatalf("BuildServerArgs socks error: %v", err)
	}
	wantSocks := []string{
		"-m", "server",
		"-l", "127.0.0.1:55000",
		"-k", "keyB",
		"-p", "discord",
		"--short-id", "ffeeddccbbaa9988",
		"--reality-dest", "stun.cloudflare.com:3478",
		"--bypass-ru",
		"--upstream-socks", "127.0.0.1:10800",
	}
	if !slices.Equal(args2, wantSocks) {
		t.Errorf("socks args = %v, want %v", args2, wantSocks)
	}
}

func TestStatsNonDoubleCounting(t *testing.T) {
	pm := &ProcessManager{
		clientDeltas: make(map[string]*clientDelta),
	}

	lines := []string{
		"[INFO] heartbeat ok",
		"STATS rx:1000, tx:2000",
		"STATS client:alice rx:600, tx:1200",
		"STATS client:bob rx:400, tx:800",
		"STATS down:250, up:500",
		"STATS client:alice rx:100, tx:150",
	}
	for _, line := range lines {
		pm.parseAndAccumulateStatsLine(line)
	}

	// Global totals must sum ONLY global STATS lines (1000+250 down, 2000+500 up).
	if got := pm.totalDown.Load(); got != 1250 {
		t.Errorf("totalDown = %d, want 1250 (must not double-count client lines)", got)
	}
	if got := pm.totalUp.Load(); got != 2500 {
		t.Errorf("totalUp = %d, want 2500 (must not double-count client lines)", got)
	}

	pm.clientMu.Lock()
	alice := pm.clientDeltas["alice"]
	bob := pm.clientDeltas["bob"]
	pm.clientMu.Unlock()

	if alice == nil || alice.down != 700 || alice.up != 1350 {
		t.Errorf("alice delta = %+v, want {up:1350 down:700}", alice)
	}
	if bob == nil || bob.down != 400 || bob.up != 800 {
		t.Errorf("bob delta = %+v, want {up:800 down:400}", bob)
	}
}

func TestServerBinarySpawnReadiness(t *testing.T) {
	binDir := filepath.Join("..", "..", "bin")
	t.Setenv("XUI_BIN_FOLDER", binDir)
	if _, _, err := ResolveServerBinaryPath(); err != nil {
		t.Skip(err)
	}

	pc, err := net.ListenPacket("udp", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("allocate ephemeral UDP port: %v", err)
	}
	port := pc.LocalAddr().(*net.UDPAddr).Port
	_ = pc.Close()

	pm := &ProcessManager{
		clientDeltas: make(map[string]*clientDelta),
	}
	inbound := &model.Inbound{
		Id:       99,
		Listen:   "127.0.0.1",
		Port:     port,
		Protocol: model.ProtocolTopSecret,
		Settings: fmt.Sprintf(`{"socksPort":0,"serverPort":%s,"secretKey":"test-spawn-key","obfuscationProfile":"jitsi_meet","bypassRU":true}`, strconv.Itoa(port)),
	}

	if err := pm.StartInbound(inbound); err != nil {
		t.Fatalf("StartInbound failed: %v", err)
	}
	defer func() {
		_ = pm.Stop()
	}()

	time.Sleep(350 * time.Millisecond)

	if !pm.IsRunning() {
		t.Fatalf("ts_server exited prematurely; lastError=%q", pm.LastError())
	}
	if err := pm.StartInbound(nil); err == nil || !pm.IsRunning() {
		t.Fatalf("invalid replacement should fail without stopping the current process; err=%v", err)
	}
	if err := pm.Stop(); err != nil {
		t.Fatalf("Stop failed: %v", err)
	}
	if pm.IsRunning() {
		t.Fatalf("expected IsRunning() == false after Stop()")
	}
	if lastErr := pm.LastError(); lastErr != "" {
		t.Errorf("expected empty LastError after clean Stop(), got %q", lastErr)
	}
}
