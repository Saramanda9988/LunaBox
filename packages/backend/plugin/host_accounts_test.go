package plugin

import (
	"context"
	"encoding/json"
	"path/filepath"
	"testing"
	"time"

	"lunabox/backend/appconf"
	"lunabox/backend/service"
)

func TestAccountsHostAPI(t *testing.T) {
	future := time.Now().Add(2 * time.Hour).UTC().Format(time.RFC3339)
	cfg := &appconf.AppConfig{
		BangumiAccessToken:            "bgm-token-123",
		BangumiRefreshToken:           "bgm-refresh-secret",
		BangumiTokenExpiresAt:         future,
		BangumiAuthorizedUserID:       "42",
		BangumiAuthorizedUsername:     "bgm_user",
		BangumiAuthorizedAvatarURL:    "https://example.com/bgm.png",
		HikarinagiAccessToken:         "hkn-token-456",
		HikarinagiRefreshToken:        "hkn-refresh-secret",
		HikarinagiTokenExpiresAt:      future,
		HikarinagiAuthorizedUserID:    "100",
		HikarinagiAuthorizedUsername:  "hkn_user",
		HikarinagiAuthorizedAvatarURL: "https://example.com/hkn.png",
		KungalAuthError:               "session expired",
		VNDBAccessToken:               "vndb-personal-789",
	}

	bgmSvc := service.NewBangumiService()
	bgmSvc.Init(context.Background(), nil, cfg)
	hknSvc := service.NewHikarinagiService()
	hknSvc.Init(context.Background(), nil, cfg)
	kunSvc := service.NewKungalService()
	kunSvc.Init(context.Background(), nil, cfg)

	dataDir := t.TempDir()
	writeTestPlugin(t, filepath.Join(dataDir, "plugins"), "acct-test", "1.0.0", `export async function apply(ctx) {
  const list = await ctx.accounts.list();
  const bgm = await ctx.accounts.get('bangumi');
  const bgmTok = await ctx.accounts.getToken('bangumi');
  const hknTok = await ctx.accounts.getToken('hikarinagi');
  const kunTok = await ctx.accounts.getToken('kungal');
  const vndbTok = await ctx.accounts.getToken('vndb');
  const metaBgm = await ctx.metadata.getAuthToken('bangumi');
  const metaVndb = await ctx.metadata.getAuthToken('vndb');
  const metaKun = await ctx.metadata.getAuthToken('kungal');
  const badProviderErr = await ctx.accounts.get('steam').then(() => '', e => e.message);
  ctx.storage.set('out', {
    list,
    bgm,
    bgmTok,
    hknTok,
    kunTok,
    vndbTok,
    metaBgm,
    metaVndb,
    metaKun,
    badProviderErr,
  });
}`)

	mgr := NewManager()
	mgr.Init(context.Background(), Dependencies{
		Config:      cfg,
		Bangumi:     bgmSvc,
		Hikarinagi:  hknSvc,
		Kungal:      kunSvc,
		DataDir:     dataDir,
		HostVersion: "2.3.0",
	})
	t.Cleanup(mgr.Shutdown)

	mgr.Discover()
	enableTestPlugin(t, mgr, "acct-test")

	raw := waitStorage(t, mgr, "acct-test", "out")
	var got struct {
		List           []pluginAccountInfo      `json:"list"`
		BGM            pluginAccountInfo        `json:"bgm"`
		BGMTok         pluginAccountTokenResult `json:"bgmTok"`
		HKNTok         pluginAccountTokenResult `json:"hknTok"`
		KUNTok         pluginAccountTokenResult `json:"kunTok"`
		VNDBTok        pluginAccountTokenResult `json:"vndbTok"`
		MetaBGM        string                   `json:"metaBgm"`
		MetaVNDB       string                   `json:"metaVndb"`
		MetaKun        string                   `json:"metaKun"`
		BadProviderErr string                   `json:"badProviderErr"`
	}
	if err := json.Unmarshal(raw, &got); err != nil {
		t.Fatalf("unmarshal out: %v (%s)", err, string(raw))
	}

	if len(got.List) != 4 {
		t.Fatalf("accounts.list len = %d, want 4", len(got.List))
	}
	// Ensure refresh tokens are never serialized anywhere in output.
	if string(raw) == "" || containsAny(string(raw), "bgm-refresh-secret", "hkn-refresh-secret") {
		t.Fatalf("refresh token leaked in plugin accounts output: %s", string(raw))
	}

	if !got.BGM.Authorized || got.BGM.UserID != "42" || got.BGM.Username != "bgm_user" || got.BGM.AccessTokenExpiresAt != future {
		t.Fatalf("unexpected bangumi info: %+v", got.BGM)
	}
	if !got.BGMTok.Authorized || got.BGMTok.AccessToken != "bgm-token-123" || got.BGMTok.TokenType != "Bearer" || got.BGMTok.Authorization != "Bearer bgm-token-123" {
		t.Fatalf("unexpected bangumi token: %+v", got.BGMTok)
	}
	if !got.HKNTok.Authorized || got.HKNTok.AccessToken != "hkn-token-456" || got.HKNTok.Authorization != "Bearer hkn-token-456" {
		t.Fatalf("unexpected hikarinagi token: %+v", got.HKNTok)
	}
	if got.KUNTok.Authorized || got.KUNTok.AccessToken != "" || got.KUNTok.Authorization != "" {
		t.Fatalf("expected empty kungal token when unauthorized: %+v", got.KUNTok)
	}
	if !got.VNDBTok.Authorized || got.VNDBTok.AccessToken != "vndb-personal-789" || got.VNDBTok.TokenType != "Token" || got.VNDBTok.Authorization != "Token vndb-personal-789" {
		t.Fatalf("unexpected vndb token: %+v", got.VNDBTok)
	}
	if got.MetaBGM != "bgm-token-123" || got.MetaVNDB != "vndb-personal-789" || got.MetaKun != "" {
		t.Fatalf("unexpected metadata.getAuthToken results: bgm=%q vndb=%q kun=%q", got.MetaBGM, got.MetaVNDB, got.MetaKun)
	}
	if got.BadProviderErr == "" {
		t.Fatal("expected error for unsupported provider")
	}

	// Verify kungal status reflects needs_reauthorization from auth error.
	if got.List[2].Provider != "kungal" || got.List[2].Authorized || !got.List[2].NeedsReauthorization || got.List[2].LastError != "session expired" {
		t.Fatalf("unexpected kungal account status: %+v", got.List[2])
	}
}

func containsAny(s string, subs ...string) bool {
	for _, sub := range subs {
		if len(sub) > 0 && json.Valid([]byte(s)) {
			for i := 0; i+len(sub) <= len(s); i++ {
				if s[i:i+len(sub)] == sub {
					return true
				}
			}
		}
	}
	return false
}
