package appconf

import (
	"encoding/json"
	enums2 "lunabox/backend/common/enums"
	"os"
	"path/filepath"
	"reflect"
	"testing"
)

func TestNormalizeMetadataSourcesAcceptsOptInSources(t *testing.T) {
	got := normalizeMetadataSources([]string{"bangumi", "dlsite", "touchgal", "hikarinagi", "erogamescape", "DLSITE", "unknown"})
	want := []string{"bangumi", "dlsite", "touchgal", "hikarinagi", "erogamescape"}

	if !reflect.DeepEqual(got, want) {
		t.Fatalf("expected %#v, got %#v", want, got)
	}
}

func TestNormalizeMetadataSourcesUsesExpectedDefaults(t *testing.T) {
	got := normalizeMetadataSources(nil)
	want := []string{"bangumi", "vndb", "hikarinagi", "steam"}

	if !reflect.DeepEqual(got, want) {
		t.Fatalf("expected %#v, got %#v", want, got)
	}
}

func TestNormalizeMetadataCoverSourcesDefaultsToHikarinagi(t *testing.T) {
	config := &AppConfig{
		BangumiCoverSource: "unknown",
	}

	NormalizeMetadataCoverSources(config)

	if config.BangumiCoverSource != enums2.MetadataCoverSourceHikarinagi {
		t.Fatalf("expected Bangumi cover source to default to Hikarinagi, got %q", config.BangumiCoverSource)
	}
	if config.VNDBCoverSource != enums2.MetadataCoverSourceHikarinagi {
		t.Fatalf("expected VNDB cover source to default to Hikarinagi, got %q", config.VNDBCoverSource)
	}
}

func TestNormalizeMetadataCoverSourcesKeepsOriginal(t *testing.T) {
	config := &AppConfig{
		BangumiCoverSource: enums2.MetadataCoverSourceOriginal,
		VNDBCoverSource:    enums2.MetadataCoverSourceOriginal,
	}

	NormalizeMetadataCoverSources(config)

	if config.BangumiCoverSource != enums2.MetadataCoverSourceOriginal || config.VNDBCoverSource != enums2.MetadataCoverSourceOriginal {
		t.Fatalf("expected original cover sources to remain unchanged: %+v", config)
	}
}

func TestNormalizeProxySettingsKeepsNetworkProxyURLAsGlobalURL(t *testing.T) {
	config := &AppConfig{
		NetworkProxyMode: "manual",
		NetworkProxyURL:  " 127.0.0.1:7890 ",
	}

	if !NormalizeProxySettings(config) {
		t.Fatal("expected proxy normalization to report changes")
	}
	if config.NetworkProxyURL != "127.0.0.1:7890" {
		t.Fatalf("expected global proxy URL to be trimmed, got %q", config.NetworkProxyURL)
	}
	if config.NetworkProxyMode != "manual" {
		t.Fatalf("unexpected proxy mode: %q", config.NetworkProxyMode)
	}
}

func TestNetworkProxyConfigReturnsGlobalProxy(t *testing.T) {
	config := &AppConfig{
		NetworkProxyMode: "manual",
		NetworkProxyURL:  "http://127.0.0.1:7890",
	}

	mode, proxyURL := config.NetworkProxyConfig()
	if mode != "manual" || proxyURL != config.NetworkProxyURL {
		t.Fatalf("unexpected network proxy config: mode=%q url=%q", mode, proxyURL)
	}
}

func TestSanitizeUmbraConfigPreservesConfiguredBaseURL(t *testing.T) {
	tests := []struct {
		name    string
		baseURL string
		want    string
	}{
		{
			name:    "stage service",
			baseURL: "https://stage.umbrae.cc",
			want:    "https://stage.umbrae.cc",
		},
		{
			name:    "custom service with surrounding whitespace",
			baseURL: " https://umbra.example.com/// ",
			want:    "https://umbra.example.com",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			config := &AppConfig{
				UmbraBaseURL:       tt.baseURL,
				UmbraAuthenticated: true,
			}

			SanitizeUmbraConfig(config)
			if config.UmbraBaseURL != tt.want {
				t.Fatalf("expected Umbra base URL %q, got %q", tt.want, config.UmbraBaseURL)
			}
			if !config.UmbraAuthenticated {
				t.Fatal("sanitizing a configured Umbra base URL cleared authentication")
			}
		})
	}
}

func TestSanitizeErogameScapeConfig(t *testing.T) {
	tests := []struct {
		name    string
		baseURL string
		want    string
	}{
		{
			name:    "empty value uses default",
			baseURL: "",
			want:    DefaultErogameScapeBaseURL,
		},
		{
			name:    "custom value is normalized",
			baseURL: " https://example.com/erogamescape/// ",
			want:    "https://example.com/erogamescape",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			config := &AppConfig{ErogameScapeBaseURL: tt.baseURL}
			SanitizeErogameScapeConfig(config)
			if config.ErogameScapeBaseURL != tt.want {
				t.Fatalf("expected ErogameScape base URL %q, got %q", tt.want, config.ErogameScapeBaseURL)
			}
		})
	}
}

func TestNormalizeScrapedTagLimitAllowsZeroAndUnlimited(t *testing.T) {
	tests := []struct {
		name  string
		limit int
		want  int
	}{
		{name: "too negative becomes unlimited", limit: -2, want: -1},
		{name: "unlimited stays negative one", limit: -1, want: -1},
		{name: "zero disables scraped tags", limit: 0, want: 0},
		{name: "positive limit is kept", limit: 10, want: 10},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := NormalizeScrapedTagLimit(tt.limit); got != tt.want {
				t.Fatalf("expected %d, got %d", tt.want, got)
			}
		})
	}
}

func TestNormalizeLocalDBBackupRetention(t *testing.T) {
	tests := []struct {
		name      string
		retention int
		want      int
	}{
		{name: "zero uses default", retention: 0, want: DefaultLocalDBBackupRetention},
		{name: "negative uses default", retention: -1, want: DefaultLocalDBBackupRetention},
		{name: "configured value remains", retention: 8, want: 8},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := NormalizeLocalDBBackupRetention(tt.retention); got != tt.want {
				t.Fatalf("expected %d, got %d", tt.want, got)
			}
		})
	}
}

func TestNormalizeProcessDetectionTimeoutSec(t *testing.T) {
	tests := []struct {
		name       string
		timeoutSec int
		want       int
	}{
		{name: "missing value uses default", timeoutSec: 0, want: DefaultProcessDetectionTimeoutSec},
		{name: "value below minimum is clamped", timeoutSec: 30, want: MinProcessDetectionTimeoutSec},
		{name: "valid value is kept", timeoutSec: 180, want: 180},
		{name: "value above maximum is clamped", timeoutSec: 900, want: MaxProcessDetectionTimeoutSec},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := NormalizeProcessDetectionTimeoutSec(tt.timeoutSec); got != tt.want {
				t.Fatalf("expected %d, got %d", tt.want, got)
			}
		})
	}
}

func TestNormalizeScheduledDBBackup(t *testing.T) {
	config := &AppConfig{
		ScheduledDBBackupMode:            "unexpected",
		ScheduledDBBackupIntervalMinutes: 3,
		ScheduledDBBackupTime:            "25:99",
	}

	if !NormalizeScheduledDBBackup(config) {
		t.Fatal("expected scheduled database backup settings to be normalized")
	}
	if config.ScheduledDBBackupMode != ScheduledDBBackupModeInterval {
		t.Fatalf("unexpected mode: %q", config.ScheduledDBBackupMode)
	}
	if config.ScheduledDBBackupIntervalMinutes != DefaultScheduledDBBackupIntervalMinutes {
		t.Fatalf("unexpected interval: %d", config.ScheduledDBBackupIntervalMinutes)
	}
	if config.ScheduledDBBackupTime != DefaultScheduledDBBackupTime {
		t.Fatalf("unexpected daily time: %q", config.ScheduledDBBackupTime)
	}
}

func TestMigrateLegacyCompatibilityConfigMovesCrossOverFields(t *testing.T) {
	config := &AppConfig{
		WineRunnerPath: "/Applications/CrossOver.app/Contents/SharedSupport/CrossOver/bin/wine",
		WinePrefix:     "Legacy Bottle",
	}

	if !MigrateLegacyCompatibilityConfig(config) {
		t.Fatal("expected legacy CrossOver config to be migrated")
	}
	if config.WineRunnerPath != "" || config.WinePrefix != "" {
		t.Fatalf("legacy shared fields were not cleared: path=%q prefix=%q", config.WineRunnerPath, config.WinePrefix)
	}
	if config.CrossOverRunnerPath != "/Applications/CrossOver.app/Contents/SharedSupport/CrossOver/bin/wine" || config.CrossOverBottle != "Legacy Bottle" {
		t.Fatalf("unexpected migrated CrossOver config: path=%q bottle=%q", config.CrossOverRunnerPath, config.CrossOverBottle)
	}
}

func TestMigrateLegacyCompatibilityConfigKeepsWineFields(t *testing.T) {
	config := &AppConfig{
		WineRunnerPath: "/opt/homebrew/bin/wine",
		WinePrefix:     "/Users/test/.wine",
	}

	if MigrateLegacyCompatibilityConfig(config) {
		t.Fatal("plain Wine config should not be migrated")
	}
	if config.WineRunnerPath != "/opt/homebrew/bin/wine" || config.WinePrefix != "/Users/test/.wine" {
		t.Fatalf("Wine config changed unexpectedly: %+v", config)
	}
}

func TestLoadConfigRecoversFromAtomicBackup(t *testing.T) {
	configDir := t.TempDir()
	t.Setenv("LUNABOX_PORTABLE_ROOT", configDir)

	config, err := LoadConfig()
	if err != nil {
		t.Fatalf("create initial config: %v", err)
	}
	configPath := filepath.Join(configDir, "appconf.json")
	config.Theme = "dark"
	if err := SaveConfig(config); err != nil {
		t.Fatalf("save dark config: %v", err)
	}
	if err := os.Remove(configPath + configBackupSuffix); err != nil {
		t.Fatalf("remove initial backup: %v", err)
	}
	config.Language = "en"
	if err := SaveConfig(config); err != nil {
		t.Fatalf("save second config: %v", err)
	}

	if err := os.WriteFile(configPath, []byte{0}, 0o600); err != nil {
		t.Fatalf("corrupt primary config: %v", err)
	}

	recovered, err := LoadConfig()
	if err != nil {
		t.Fatalf("recover config: %v", err)
	}
	if recovered.Theme != "dark" {
		t.Fatalf("expected backup theme to be recovered, got %q", recovered.Theme)
	}
	if recovered.Language != "zh-CN" {
		t.Fatalf("expected previous valid snapshot, got language %q", recovered.Language)
	}

	data, err := os.ReadFile(configPath)
	if err != nil {
		t.Fatalf("read repaired config: %v", err)
	}
	var repaired AppConfig
	if err := json.Unmarshal(data, &repaired); err != nil {
		t.Fatalf("repaired config is invalid JSON: %v", err)
	}

	if err := os.Remove(configPath + configBackupSuffix); err != nil {
		t.Fatalf("remove backup for fallback test: %v", err)
	}
	if err := os.WriteFile(configPath, []byte{0}, 0o600); err != nil {
		t.Fatalf("corrupt config without backup: %v", err)
	}
	fresh, err := LoadConfig()
	if err != nil {
		t.Fatalf("load defaults after unrecoverable config: %v", err)
	}
	if fresh.Theme != "light" || fresh.Language != "zh-CN" {
		t.Fatalf("expected default config after unrecoverable corruption, got theme=%q language=%q", fresh.Theme, fresh.Language)
	}
}

func TestEnsureConfigBackupKeepsExistingValidSnapshot(t *testing.T) {
	configDir := t.TempDir()
	configPath := filepath.Join(configDir, "appconf.json")
	backupPath := configPath + configBackupSuffix
	if err := os.WriteFile(configPath, []byte(`{"theme":"dark"}`), 0o600); err != nil {
		t.Fatalf("write primary config: %v", err)
	}
	previousSnapshot := []byte(`{"theme":"light"}`)
	if err := os.WriteFile(backupPath, previousSnapshot, 0o600); err != nil {
		t.Fatalf("write backup config: %v", err)
	}

	ensureConfigBackup(configPath)
	backup, err := os.ReadFile(backupPath)
	if err != nil {
		t.Fatalf("read backup config: %v", err)
	}
	if string(backup) != string(previousSnapshot) {
		t.Fatalf("valid recovery snapshot was rewritten: got %s", backup)
	}
}

func TestNormalizePluginSource(t *testing.T) {
	var cfg AppConfig
	if err := json.Unmarshal([]byte(`{"plugins":[{"id":"legacy","enabled":true},{"id":"demo","source":"market"},{"id":"other","source":"unknown"}]}`), &cfg); err != nil {
		t.Fatal(err)
	}
	if !NormalizePlugins(&cfg) || NormalizePlugins(&cfg) {
		t.Fatal("expected source normalization to be idempotent")
	}
	want := []PluginEntry{{ID: "legacy", Enabled: true}, {ID: "demo", Source: PluginSourceMarket}, {ID: "other"}}
	if !reflect.DeepEqual(cfg.Plugins, want) {
		t.Fatalf("plugins = %+v", cfg.Plugins)
	}
}
