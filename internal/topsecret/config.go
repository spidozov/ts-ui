// Package topsecret manages configuration generation, process lifecycle,
// and traffic monitoring for the TopSecret Protocol (TSP) core process.
package topsecret

import (
	"encoding/json"
	"fmt"
	"net"
	"net/url"
	"strconv"
	"strings"

	"github.com/mhsanaei/3x-ui/v3/internal/database/model"
)

const (
	// DefaultServerPort is used when neither inbound.Port nor settings.ServerPort is set.
	DefaultServerPort = 44333
	// DefaultShortID is the default 16-hex-char Reality Short ID expected by ts_server.
	DefaultShortID = "0102030405060708"
	// DefaultRealityDest is the default fallback STUN destination expected by ts_server.
	DefaultRealityDest = "stun.l.google.com:19302"
	// DefaultSecretKey is the default pre-shared secret key for new TopSecret inbounds.
	DefaultSecretKey = "TopSecretSharedKey"
)

// ObfuscationProfile represents a WebRTC/RTP obfuscation profile for TopSecret.
type ObfuscationProfile string

const (
	// RU Whitelist profiles (mimic Russian conference/communication services)
	ProfileYandexTelemost ObfuscationProfile = "yandex_telemost"
	ProfileSaluteJazz     ObfuscationProfile = "salute_jazz"
	ProfileKonturTalk     ObfuscationProfile = "kontur_talk"
	ProfileMTSLink        ObfuscationProfile = "mts_link"
	ProfileExpress        ObfuscationProfile = "express"

	// Global profiles (mimic international WebRTC/conference traffic or generic RTP)
	ProfileDiscord    ObfuscationProfile = "discord"
	ProfileZoom       ObfuscationProfile = "zoom"
	ProfileGoogleMeet ObfuscationProfile = "google_meet"
	ProfileMSTeams    ObfuscationProfile = "ms_teams"
	ProfileJitsiMeet  ObfuscationProfile = "jitsi_meet"
	ProfileGlobal     ObfuscationProfile = "global"

	// Legacy constant aliases kept for source compatibility with earlier TS-UI forks.
	YandexTelemost = ProfileYandexTelemost
	SaluteJazz     = ProfileSaluteJazz
	KonturTalk     = ProfileKonturTalk
	MTSLink        = ProfileMTSLink
	Express        = ProfileExpress
	Discord        = ProfileDiscord
	Zoom           = ProfileZoom
	GoogleMeet     = ProfileGoogleMeet
	MSTeams        = ProfileMSTeams
	JitsiMeet      = ProfileJitsiMeet
	GlobalRTP      = ProfileGlobal
)

// ProfileCategory classifies an obfuscation profile by target network domain.
type ProfileCategory string

const (
	CategoryRUWhitelist ProfileCategory = "ru_whitelist"
	CategoryGlobal      ProfileCategory = "global"
)

// ProfileInfo describes one supported TopSecret obfuscation profile.
type ProfileInfo struct {
	ID          ObfuscationProfile `json:"id"`
	Name        string             `json:"name"`
	Category    ProfileCategory    `json:"category"`
	Description string             `json:"description"`
}

var allProfiles = []ProfileInfo{
	{
		ID:          ProfileYandexTelemost,
		Name:        "Yandex Telemost",
		Category:    CategoryRUWhitelist,
		Description: "Russian conference/WebRTC traffic profile compatible with RU whitelists",
	},
	{
		ID:          ProfileSaluteJazz,
		Name:        "SaluteJazz (SberJazz)",
		Category:    CategoryRUWhitelist,
		Description: "Sber SaluteJazz DTLS/SRTP conference obfuscation profile",
	},
	{
		ID:          ProfileKonturTalk,
		Name:        "Kontur.Talk",
		Category:    CategoryRUWhitelist,
		Description: "Kontur.Talk WebRTC media transport mimicry",
	},
	{
		ID:          ProfileMTSLink,
		Name:        "MTS Link",
		Category:    CategoryRUWhitelist,
		Description: "MTS Link corporate conference RTP/UDP profile",
	},
	{
		ID:          ProfileExpress,
		Name:        "eXpress",
		Category:    CategoryRUWhitelist,
		Description: "eXpress corporate communicator WebRTC profile",
	},
	{
		ID:          ProfileDiscord,
		Name:        "Discord Voice",
		Category:    CategoryGlobal,
		Description: "Discord UDP voice/video Opus + RTP mimicry",
	},
	{
		ID:          ProfileZoom,
		Name:        "Zoom",
		Category:    CategoryGlobal,
		Description: "Zoom real-time media framing profile",
	},
	{
		ID:          ProfileGoogleMeet,
		Name:        "Google Meet",
		Category:    CategoryGlobal,
		Description: "Google Meet VP8/Opus DTLS-SRTP traffic shaping",
	},
	{
		ID:          ProfileMSTeams,
		Name:        "Microsoft Teams",
		Category:    CategoryGlobal,
		Description: "Microsoft Teams UDP media transport mimicry",
	},
	{
		ID:          ProfileJitsiMeet,
		Name:        "Jitsi Meet",
		Category:    CategoryGlobal,
		Description: "Jitsi Meet open WebRTC media bridge mimicry",
	},
	{
		ID:          ProfileGlobal,
		Name:        "Global Generic RTP",
		Category:    CategoryGlobal,
		Description: "General-purpose randomized RTP/WebRTC obfuscation profile",
	},
}

var profileAliases = map[string]ObfuscationProfile{
	"yandex":          ProfileYandexTelemost,
	"yandex_telemost": ProfileYandexTelemost,
	"sber":            ProfileSaluteJazz,
	"salute_jazz":     ProfileSaluteJazz,
	"kontur":          ProfileKonturTalk,
	"kontur_talk":     ProfileKonturTalk,
	"mts":             ProfileMTSLink,
	"mts_link":        ProfileMTSLink,
	"express":         ProfileExpress,
	"discord":         ProfileDiscord,
	"zoom":            ProfileZoom,
	"meet":            ProfileGoogleMeet,
	"google_meet":     ProfileGoogleMeet,
	"teams":           ProfileMSTeams,
	"ms_teams":        ProfileMSTeams,
	"jitsi":           ProfileJitsiMeet,
	"jitsi_meet":      ProfileJitsiMeet,
	"global":          ProfileGlobal,
}

var validProfiles map[ObfuscationProfile]ProfileInfo

func init() {
	validProfiles = make(map[ObfuscationProfile]ProfileInfo, len(allProfiles))
	for _, p := range allProfiles {
		validProfiles[p.ID] = p
	}
}

// AllProfiles returns a copy of all 11 supported obfuscation profiles.
func AllProfiles() []ProfileInfo {
	out := make([]ProfileInfo, len(allProfiles))
	copy(out, allProfiles)
	return out
}

// NormalizeProfile converts known short aliases (e.g. "yandex", "sber", "jitsi")
// into canonical profile identifiers matching topsecret_protocol.
func NormalizeProfile(raw string) ObfuscationProfile {
	trimmed := strings.ToLower(strings.TrimSpace(raw))
	if trimmed == "" {
		return ""
	}
	if canonical, ok := profileAliases[trimmed]; ok {
		return canonical
	}
	return ObfuscationProfile(trimmed)
}

// IsValidProfile reports whether p is one of the 11 supported canonical profiles.
func IsValidProfile(p ObfuscationProfile) bool {
	_, ok := validProfiles[p]
	return ok
}

// LookupProfile returns metadata for a canonical or aliased profile name.
func LookupProfile(raw string) (ProfileInfo, bool) {
	info, ok := validProfiles[NormalizeProfile(raw)]
	return info, ok
}

// TopSecretInboundSettings holds the JSON configuration for a TopSecret inbound.
type TopSecretInboundSettings struct {
	SocksPort          int                `json:"socksPort"`
	ServerPort         int                `json:"serverPort"`
	SecretKey          string             `json:"secretKey"`
	ObfuscationProfile ObfuscationProfile `json:"obfuscationProfile"`
	BypassRU           bool               `json:"bypassRU"`
	ShortId            string             `json:"shortId"`
	RealityDest        string             `json:"realityDest"`
	PublicKey          string             `json:"publicKey,omitempty"`
	PrivateKey         string             `json:"privateKey,omitempty"`
}

// DefaultTopSecretSettings returns a default configuration for a new TopSecret inbound.
// SocksPort defaults to 0 (direct outbound on ts_server).
func DefaultTopSecretSettings(port int) *TopSecretInboundSettings {
	return &TopSecretInboundSettings{
		SocksPort:          0,
		ServerPort:         port,
		SecretKey:          DefaultSecretKey,
		ObfuscationProfile: ProfileYandexTelemost,
		BypassRU:           false,
		ShortId:            DefaultShortID,
		RealityDest:        DefaultRealityDest,
	}
}

// EffectiveServerPort returns settings.ServerPort if positive, falling back to
// inbound.Port, and finally DefaultServerPort when inbound is nil or unset.
func EffectiveServerPort(inbound *model.Inbound, settings *TopSecretInboundSettings) int {
	if settings != nil && settings.ServerPort > 0 {
		return settings.ServerPort
	}
	if inbound != nil && inbound.Port > 0 {
		return inbound.Port
	}
	return DefaultServerPort
}

// ParseSettings parses a raw JSON settings string into TopSecretInboundSettings
// with canonical profile normalization and safe defaults.
func ParseSettings(raw string) (*TopSecretInboundSettings, error) {
	trimmed := strings.TrimSpace(raw)
	if trimmed == "" || trimmed == "{}" {
		return DefaultTopSecretSettings(0), nil
	}

	var settings TopSecretInboundSettings
	if err := json.Unmarshal([]byte(trimmed), &settings); err != nil {
		return nil, fmt.Errorf("unmarshal topsecret settings: %w", err)
	}

	if settings.ObfuscationProfile == "" {
		settings.ObfuscationProfile = ProfileYandexTelemost
	} else {
		settings.ObfuscationProfile = NormalizeProfile(string(settings.ObfuscationProfile))
		if !IsValidProfile(settings.ObfuscationProfile) {
			return nil, fmt.Errorf("unsupported topsecret obfuscation profile %q", settings.ObfuscationProfile)
		}
	}

	if strings.TrimSpace(settings.ShortId) == "" {
		settings.ShortId = DefaultShortID
	} else {
		settings.ShortId = strings.TrimSpace(settings.ShortId)
	}

	if strings.TrimSpace(settings.RealityDest) == "" {
		settings.RealityDest = DefaultRealityDest
	} else {
		settings.RealityDest = strings.TrimSpace(settings.RealityDest)
	}

	settings.SecretKey = strings.TrimSpace(settings.SecretKey)
	if settings.SecretKey == "" {
		settings.SecretKey = DefaultSecretKey
	}

	return &settings, nil
}

// GenerateClientConfig creates a formatted client JSON configuration for a TopSecret inbound.
func GenerateClientConfig(inbound *model.Inbound) (string, error) {
	if inbound == nil {
		return "", fmt.Errorf("inbound is nil")
	}

	settings, err := ParseSettings(inbound.Settings)
	if err != nil {
		return "", err
	}

	serverPort := EffectiveServerPort(inbound, settings)
	configMap := map[string]any{
		"protocol":           "topsecret",
		"remark":             inbound.Remark,
		"serverPort":         serverPort,
		"socksPort":          settings.SocksPort,
		"secretKey":          settings.SecretKey,
		"obfuscationProfile": settings.ObfuscationProfile,
		"bypassRU":           settings.BypassRU,
		"shortId":            settings.ShortId,
		"realityDest":        settings.RealityDest,
	}
	if settings.PublicKey != "" {
		configMap["publicKey"] = settings.PublicKey
	}

	data, err := json.MarshalIndent(configMap, "", "  ")
	if err != nil {
		return "", fmt.Errorf("marshal client config: %w", err)
	}
	return string(data), nil
}

// GenerateShareURI builds a shareable ts:// URI for a TopSecret inbound.
// Format: ts://<secretKey>@<host>:<port>?profile=<profile>&sid=<shortId>&dest=<urlEncodedRealityDest>&bypass_ru=<0|1>#<urlEncodedRemark>
func GenerateShareURI(inbound *model.Inbound, host string) (string, error) {
	return GenerateShareURIAt(inbound, host, 0)
}

// GenerateShareURIAt uses an advertised endpoint port when one is configured.
func GenerateShareURIAt(inbound *model.Inbound, host string, port int) (string, error) {
	if inbound == nil {
		return "", fmt.Errorf("inbound is nil")
	}

	cleanHost := strings.TrimSpace(host)
	cleanHost = strings.TrimSuffix(strings.TrimPrefix(cleanHost, "["), "]")
	if cleanHost == "" {
		return "", fmt.Errorf("host is empty")
	}

	settings, err := ParseSettings(inbound.Settings)
	if err != nil {
		return "", err
	}

	if port == 0 {
		port = EffectiveServerPort(inbound, settings)
	}
	if port <= 0 || port > 65535 {
		return "", fmt.Errorf("invalid server port %d", port)
	}

	bypassFlag := "0"
	if settings.BypassRU {
		bypassFlag = "1"
	}

	userInfo := url.User(settings.SecretKey).String()
	hostPort := net.JoinHostPort(cleanHost, strconv.Itoa(port))

	query := fmt.Sprintf(
		"profile=%s&sid=%s&dest=%s&bypass_ru=%s",
		url.QueryEscape(string(settings.ObfuscationProfile)),
		url.QueryEscape(settings.ShortId),
		url.QueryEscape(settings.RealityDest),
		bypassFlag,
	)

	uri := fmt.Sprintf("ts://%s@%s?%s", userInfo, hostPort, query)
	if inbound.Remark != "" {
		frag := (&url.URL{Fragment: inbound.Remark}).EscapedFragment()
		uri += "#" + frag
	}

	return uri, nil
}
