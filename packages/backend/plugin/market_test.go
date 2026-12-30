package plugin

import (
	"archive/zip"
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"sync/atomic"
	"testing"

	umbra "github.com/Umbrae-Labs/umbra-sdk/umbra-go"

	"lunabox/backend/appconf"
	"lunabox/backend/service"
	"lunabox/backend/version"
)

func marketArchive(t *testing.T, id, ver string) []byte {
	t.Helper()
	var buf bytes.Buffer
	zw := zip.NewWriter(&buf)
	entry, err := zw.Create("plugin.json")
	if err != nil {
		t.Fatal(err)
	}
	if err := json.NewEncoder(entry).Encode(Manifest{ID: id, Version: ver, APIVersion: 1, Name: map[string]string{"en-US": "Demo"}}); err != nil {
		t.Fatal(err)
	}
	entry, err = zw.Create("main.js")
	if err != nil {
		t.Fatal(err)
	}
	if _, err = entry.Write([]byte("export function apply(ctx) {}")); err != nil {
		t.Fatal(err)
	}
	if err = zw.Close(); err != nil {
		t.Fatal(err)
	}
	return buf.Bytes()
}

func TestMarketConfiguredClientID(t *testing.T) {
	if got := marketConfig(" custom-desktop ").ClientID; got != "custom-desktop" {
		t.Fatalf("market client ID = %q", got)
	}
}

func TestMarketVerifiedInstall(t *testing.T) {
	for _, tc := range []struct{ name, id, ver, fail string }{
		{"new", "demo", "1.2.0", ""},
		{"upgrade", "demo", "1.2.0", ""},
		{"identity", "other", "1.2.0", "identity mismatch"},
		{"version", "demo", "1.1.0", "identity mismatch"},
		{"checksum", "demo", "1.2.0", "SHA-256"},
		{"revoked during confirmation", "demo", "1.2.0", "revocation changed"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			archive := marketArchive(t, tc.id, tc.ver)
			digest := fmt.Sprintf("%x", sha256.Sum256(archive))
			if tc.name == "checksum" {
				digest = strings.Repeat("0", 64)
			}
			var downloads, records, revocations atomic.Int32
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				if r.Header.Get("Authorization") != "" || r.UserAgent() != version.UserAgent() {
					t.Errorf("unexpected headers: %v", r.Header)
				}
				if strings.HasPrefix(r.URL.Path, "/api/") {
					if r.Header.Get("X-Umbra-Client-Id") != "lunabox-desktop" ||
						r.Header.Get("X-Umbra-Client-Version") != version.GetVersion() ||
						r.Header.Get("X-Umbra-SDK") != "umbra-go" || r.Header.Get("X-Umbra-SDK-Version") == "" {
						t.Errorf("unexpected market API headers: %v", r.Header)
					}
				} else {
					for key := range r.Header {
						if strings.HasPrefix(key, "X-Umbra-") {
							t.Errorf("unexpected CDN header: %s", key)
						}
					}
				}
				switch r.URL.Path {
				case "/api/v1/market/lunabox/plugins/demo":
					fmt.Fprintf(w, `{"code":0,"data":{"market":"lunabox","id":"demo","name":{"zh-CN":"演示"},"versions":[
					{"version":"2.2.0","api_version":2},
					{"version":"2.1.0","api_version":1,"engines":{"lunabox":">=9.0.0"}},
					{"version":"2.0.0","api_version":1,"platforms":[]},
					{"version":"1.2.0","api_version":1,"url":"http://%s/demo.zip","sha256":"%s","size":%d,"changelog":"Release"}
				]}}`, r.Host, digest, len(archive))
				case "/market/lunabox/v1/revocations.json":
					action := "warn"
					if revocations.Add(1) > 1 && tc.name == "revoked during confirmation" {
						action = "disable"
					}
					fmt.Fprintf(w, `{"schema":1,"tenant":"lunabox","revision":1,"items":[{"id":"demo","versions":["1.2.0"],"action":"%s","reason":"Read me"}]}`, action)
				case "/demo.zip":
					downloads.Add(1)
					_, _ = w.Write(archive)
				case "/api/v1/market/lunabox/plugins/demo/installs":
					var body map[string]string
					if err := json.NewDecoder(r.Body).Decode(&body); err != nil || body["installation_id"] != "test-installation" || body["version"] != "1.2.0" {
						t.Errorf("install report %v, %v", body, err)
					}
					records.Add(1)
					http.Error(w, "offline", http.StatusServiceUnavailable)
				default:
					t.Errorf("unexpected request: %s", r.URL.Path)
					http.NotFound(w, r)
				}
			}))
			defer server.Close()
			m := marketTestManager(t, server.URL)
			if tc.name != "new" {
				dir := filepath.Join(m.PluginsDir(), "demo")
				if err := os.MkdirAll(dir, 0755); err != nil {
					t.Fatal(err)
				}
				if err := os.WriteFile(filepath.Join(dir, "plugin.json"), []byte(`{"id":"demo","name":{"en-US":"Demo"},"version":"1.0.0","apiVersion":1}`), 0600); err != nil {
					t.Fatal(err)
				}
				m.deps.Config.Plugins = []appconf.PluginEntry{{ID: "demo", Source: appconf.PluginSourceMarket}}
				m.Discover()
			}
			preview, err := m.PreviewMarket(t.Context(), "demo")
			if err != nil || preview.IsUpgrade != (tc.name != "new") || preview.DisplayName != "演示" || preview.Manifest.Version != "1.2.0" || preview.Market.Warning != "Read me" || preview.Market.Changelog != "Release" || downloads.Load() != 0 {
				t.Fatalf("preview: %+v, err=%v downloads=%d", preview, err, downloads.Load())
			}
			info, err := m.InstallMarket(*preview.Market)
			if tc.fail != "" {
				if err == nil || !strings.Contains(err.Error(), tc.fail) || len(m.List()) != 1 || m.List()[0].Version != "1.0.0" || records.Load() != 0 {
					t.Fatalf("failed install: %v, list=%+v, records=%d", err, m.List(), records.Load())
				}
				return
			}
			if err != nil || !info.FromMarket || info.Status != StatusActive || info.Version != "1.2.0" || downloads.Load() != 1 || records.Load() != 1 {
				t.Fatalf("install: %+v %v, downloads=%d records=%d", info, err, downloads.Load(), records.Load())
			}
			if entries := m.deps.Config.Plugins; len(entries) != 1 || entries[0].Source != appconf.PluginSourceMarket || !entries[0].Enabled {
				t.Fatal("market installation lost source")
			}
			if _, err := m.PreviewMarket(t.Context(), "demo"); !errors.Is(err, ErrMarketCurrent) {
				t.Fatalf("same version: %v", err)
			}
			zipPath := filepath.Join(m.dataDir, "local.zip")
			if err := os.WriteFile(zipPath, marketArchive(t, "demo", "1.3.0"), 0600); err != nil {
				t.Fatal(err)
			}
			if info, err := m.InstallFromZip(zipPath); err != nil || info.FromMarket || len(m.deps.Config.Plugins) != 1 || m.deps.Config.Plugins[0].Source != "" {
				t.Fatalf("local replacement should clear market source: %+v %v", info, err)
			}
		})
	}
}

func marketTestManager(t *testing.T, base string) *Manager {
	t.Helper()
	market := marketConfig("")
	market.BaseURL, market.CDNURL = base, base
	client, err := umbra.NewMarketClient(market)
	if err != nil {
		t.Fatal(err)
	}
	m := NewManager()
	cfg := &appconf.AppConfig{Language: "zh-CN", Theme: "light"}
	configService := service.NewConfigService()
	configService.Init(context.Background(), nil, cfg)
	configService.SetConfigSaverForTest(func(next *appconf.AppConfig) error {
		raw, err := json.Marshal(next)
		if err != nil {
			return err
		}
		var saved appconf.AppConfig
		if err := json.Unmarshal(raw, &saved); err != nil {
			return err
		}
		*next = saved
		return nil
	})
	m.Init(context.Background(), Dependencies{Config: cfg, ConfigService: configService, DataDir: t.TempDir(), HostVersion: "2.1.2"})
	m.market.client = client
	m.market.installationID = func() (string, error) { return "test-installation", nil }
	t.Cleanup(m.Shutdown)
	return m
}

func TestMarketUpdatesAndRevocations(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/market/lunabox/v1/index.json":
			fmt.Fprint(w, `{"schema":1,"tenant":"lunabox","revision":7,"collections":[],"plugins":[{"id":"demo","versions":[{"version":"1.2.0","api_version":1}]},{"id":"local","versions":[{"version":"2.0.0","api_version":1}]}]}`)
		case "/market/lunabox/v1/revocations.json":
			fmt.Fprint(w, `{"schema":1,"tenant":"lunabox","revision":7,"items":[{"id":"demo","versions":["1.0.0"],"action":"disable","reason":"blocked"},{"id":"dev","versions":["*"],"action":"disable"},{"id":"local","versions":["*"],"action":"warn","reason":"warning"}]}`)
		default:
			http.NotFound(w, r)
		}
	}))
	defer server.Close()
	m := marketTestManager(t, server.URL)
	m.order = []string{"demo", "local", "dev"}
	for _, id := range m.order {
		m.plugins[id] = &managedPlugin{id: id, manifest: Manifest{ID: id, Version: "1.0.0"}, isDev: id == "dev", fromMarket: id == "demo", enabled: true}
	}
	if err := m.CheckMarketUpdates(t.Context()); err != nil {
		t.Fatal(err)
	}
	list := m.List()
	if list[0].Enabled || !list[0].MarketBlocked || list[0].MarketWarning != "blocked" || list[0].MarketUpdate != "1.2.0" {
		t.Fatalf("revoked: %+v", list[0])
	}
	if _, err := m.Enable("demo"); err == nil || m.List()[0].Enabled {
		t.Fatal("enabled revoked plugin")
	}
	if !list[1].Enabled || list[1].MarketUpdate != "" || list[1].MarketWarning != "warning" || !list[2].Enabled || list[2].MarketBlocked {
		t.Fatalf("local and dev: %+v", list)
	}
}

func TestMarketBrowseCollectionsAndDetails(t *testing.T) {
	var packs atomic.Int32
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/api/v1/market/lunabox/plugins":
			fmt.Fprint(w, `{"code":0,"data":{"page":1,"page_size":12,"total":1,"items":[{"id":"demo","market":"lunabox","icon_url":"file:///local.svg","author_avatar_url":"https://cdn.umbrae.cc/avatar.png"}]}}`)
		case "/api/v1/market/lunabox/collections":
			packs.Add(1)
			if r.URL.Query().Get("q") != "demo" {
				t.Errorf("missing collection search: %s", r.URL)
			}
			fmt.Fprint(w, `{"code":0,"data":{"total":1,"items":[{"market":"lunabox","id":"bundle","name":"Demo Pack","plugin_count":2,"author_avatar_url":"https://cdn.umbrae.cc.invalid/picture.png"}]}}`)
		case "/api/v1/market/lunabox/collections/bundle":
			fmt.Fprint(w, `{"code":0,"data":{"market":"lunabox","id":"bundle","plugins":[{"plugin_key":"demo","available":true,"icon_url":"file:///local.png"},{"plugin_key":"removed","available":false}]}}`)
		case "/api/v1/market/lunabox/plugins/demo":
			fmt.Fprint(w, `{"code":0,"data":{"market":"lunabox","id":"demo","versions":[{"version":"3.0.0","api_version":2},{"version":"2.0.0","api_version":1,"changelog":"Demo update"}]}}`)
		case "/market/lunabox/v1/revocations.json":
			fmt.Fprint(w, `{"schema":1,"tenant":"lunabox","revision":3,"items":[]}`)
		default:
			t.Errorf("unexpected request while browsing: %v", r.URL)
			http.NotFound(w, r)
		}
	}))
	defer server.Close()
	m := marketTestManager(t, server.URL)
	page, err := m.ListMarket(t.Context(), MarketQuery{Query: "demo", PageSize: 12, Page: 1})
	if err != nil || len(page.Items) != 1 || len(page.Collections) != 1 || page.Collections[0].PluginCount != 2 {
		t.Fatalf("list: %+v %v", page, err)
	}
	if page.Items[0].IconURL != "" || page.Items[0].AuthorAvatarURL == "" || page.Collections[0].AuthorAvatarURL != "" {
		t.Fatal("unsafe market image URL")
	}
	if _, err = m.ListMarket(t.Context(), MarketQuery{Category: "theme"}); err != nil || packs.Load() != 1 {
		t.Fatalf("unexpected collection query: %d %v", packs.Load(), err)
	}
	pack, err := m.GetMarketCollection(t.Context(), "bundle")
	if err != nil || len(pack.Plugins) != 2 || pack.Plugins[0].IconURL != "" || pack.Plugins[1].Available {
		t.Fatalf("pack: %+v %v", pack, err)
	}
	d, err := m.GetMarketPlugin(t.Context(), "demo")
	if err != nil || len(d.Versions) != 2 || d.Compatible != "2.0.0" || d.Versions[1].Changelog != "Demo update" {
		t.Fatalf("detail: %+v %v", d, err)
	}
	info := PluginInfo{ID: "demo", Version: "1.0.0"}
	if d.HasUpdate(info) {
		t.Fatal("local installation should not offer updates")
	}
	info.FromMarket = true
	if !d.HasUpdate(info) {
		t.Fatal("expected compatible update")
	}
	info.IsDev = true
	if d.HasUpdate(info) {
		t.Fatal("development directory should not offer updates")
	}
}

func TestMarketCollectionDownloadAndInstall(t *testing.T) {
	archives := map[string][]byte{
		"detail": marketArchive(t, "detail", "1.0.1"),
		"theme":  marketArchive(t, "theme", "1.0.1"),
	}
	var buf bytes.Buffer
	zw := zip.NewWriter(&buf)
	var members []map[string]any
	for _, id := range []string{"theme", "detail"} {
		data := archives[id]
		filename := "plugins/" + id + "-1.0.1.zip"
		entry, err := zw.Create(filename)
		if err != nil {
			t.Fatal(err)
		}
		if _, err = entry.Write(data); err != nil {
			t.Fatal(err)
		}
		members = append(members, map[string]any{"id": id, "version": "1.0.1", "file": filename, "size": len(data), "sha256": fmt.Sprintf("%x", sha256.Sum256(data))})
	}
	entry, err := zw.Create("collection.json")
	if err != nil {
		t.Fatal(err)
	}
	if err = json.NewEncoder(entry).Encode(map[string]any{"schema": 1, "market": "lunabox", "id": "bundle", "plugins": members}); err != nil {
		t.Fatal(err)
	}
	if err = zw.Close(); err != nil {
		t.Fatal(err)
	}

	var downloads, reports atomic.Int32
	var mismatched, revoked atomic.Bool
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/api/v1/market/lunabox/collections/bundle":
			fmt.Fprint(w, `{"code":0,"data":{"id":"bundle","market":"lunabox","plugins":[{"plugin_key":"detail","available":true},{"plugin_key":"theme","available":true},{"plugin_key":"hidden","available":false}]}}`)
		case "/api/v1/market/lunabox/collections/bundle/download":
			downloads.Add(1)
			_, _ = w.Write(buf.Bytes())
		case "/api/v1/market/lunabox/plugins/detail", "/api/v1/market/lunabox/plugins/theme":
			id := filepath.Base(r.URL.Path)
			data := archives[id]
			digest := fmt.Sprintf("%x", sha256.Sum256(data))
			if mismatched.Load() && id == "theme" {
				digest = strings.Repeat("0", 64)
			}
			fmt.Fprintf(w, `{"code":0,"data":{"market":"lunabox","id":%q,"versions":[{"version":"1.0.1","api_version":1,"size":%d,"sha256":%q,"url":"http://%s/%s.zip"}]}}`, id, len(data), digest, r.Host, id)
		case "/market/lunabox/v1/revocations.json":
			action := "warn"
			if revoked.Load() {
				action = "disable"
			}
			fmt.Fprintf(w, `{"schema":1,"tenant":"lunabox","revision":1,"items":[{"id":"theme","versions":["1.0.1"],"action":%q,"reason":"Review first"}]}`, action)
		case "/api/v1/market/lunabox/plugins/detail/installs", "/api/v1/market/lunabox/plugins/theme/installs":
			reports.Add(1)
			fmt.Fprint(w, `{"code":0,"data":{"recorded":true}}`)
		default:
			t.Errorf("unexpected request: %s", r.URL)
			http.NotFound(w, r)
		}
	}))
	defer server.Close()
	m := marketTestManager(t, server.URL)
	pack, err := m.GetMarketCollection(t.Context(), "bundle")
	if err != nil {
		t.Fatal(err)
	}
	mismatched.Store(true)
	if _, err := m.PreviewMarketCollection(t.Context(), *pack); err == nil || !strings.Contains(err.Error(), "SHA-256") {
		t.Fatalf("market checksum mismatch: %v", err)
	}
	mismatched.Store(false)
	previews, err := m.PreviewMarketCollection(t.Context(), *pack)
	if err != nil || len(previews) != 3 || previews[0].Manifest.ID != "detail" || previews[1].Market == nil || previews[1].Market.Warning != "Review first" || previews[2].Market != nil {
		t.Fatalf("preview: %+v %v", previews, err)
	}
	if len(m.List()) != 0 || reports.Load() != 0 || downloads.Load() != 2 {
		t.Fatal("preview must download only the collection and leave plugins untouched")
	}
	revoked.Store(true)
	if _, err := m.InstallMarket(*previews[1].Market); err == nil || !strings.Contains(err.Error(), "revocation changed") {
		t.Fatalf("revoked after preview: %v", err)
	}
	revoked.Store(false)
	for _, member := range previews[:2] {
		info, err := m.InstallMarket(*member.Market)
		if err != nil || !info.FromMarket || info.ID != member.Manifest.ID || info.Status != StatusActive {
			t.Fatalf("install: %+v %v", info, err)
		}
	}
	if len(m.List()) != 2 || reports.Load() != 2 || downloads.Load() != 2 {
		t.Fatal("unexpected collection installation or duplicate download")
	}
	again, err := m.PreviewMarketCollection(t.Context(), *pack)
	if err != nil || again[0].Market != nil || again[1].Market != nil || again[0].ExistingVersion != "1.0.1" {
		t.Fatalf("duplicate members: %+v %v", again, err)
	}
}

func TestMarketPlatformSupport(t *testing.T) {
	if !SupportsMarketPlatform(nil, "darwin-arm64") {
		t.Fatal("nil platforms should match all platforms")
	}
	if SupportsMarketPlatform([]MarketPlatform{}, "darwin-arm64") {
		t.Fatal("empty platforms slice should not match")
	}
	if !SupportsMarketPlatform([]MarketPlatform{"windows-amd64"}, "windows-amd64") {
		t.Fatal("matching platform should be supported")
	}
	if SupportsMarketPlatform([]MarketPlatform{"windows-amd64"}, "darwin-arm64") {
		t.Fatal("mismatched platform should not be supported")
	}

	otherPlatform := MarketPlatform("windows-amd64")
	if CurrentMarketPlatform() == otherPlatform {
		otherPlatform = "darwin-arm64"
	}

	archive := marketArchive(t, "good", "1.0.0")
	var colBuf bytes.Buffer
	zw := zip.NewWriter(&colBuf)
	entry, err := zw.Create("plugins/good-1.0.0.zip")
	if err != nil {
		t.Fatal(err)
	}
	if _, err = entry.Write(archive); err != nil {
		t.Fatal(err)
	}
	entry, err = zw.Create("collection.json")
	if err != nil {
		t.Fatal(err)
	}
	if err = json.NewEncoder(entry).Encode(map[string]any{
		"schema": 1, "market": "lunabox", "id": "mixed",
		"plugins": []map[string]any{{
			"id": "good", "version": "1.0.0", "file": "plugins/good-1.0.0.zip",
			"size": len(archive), "sha256": fmt.Sprintf("%x", sha256.Sum256(archive)),
		}},
	}); err != nil {
		t.Fatal(err)
	}
	if err = zw.Close(); err != nil {
		t.Fatal(err)
	}

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/api/v1/market/lunabox/plugins/other-os":
			fmt.Fprintf(w, `{"code":0,"data":{"market":"lunabox","id":"other-os","platforms":[%q],"latest_version":"1.0.0","versions":[{"version":"1.0.0","api_version":1,"platforms":[%q]}]}}`, otherPlatform, otherPlatform)
		case "/api/v1/market/lunabox/plugins/bad-api":
			fmt.Fprint(w, `{"code":0,"data":{"market":"lunabox","id":"bad-api","latest_version":"2.0.0","versions":[{"version":"2.0.0","api_version":2}]}}`)
		case "/api/v1/market/lunabox/plugins/good":
			fmt.Fprintf(w, `{"code":0,"data":{"market":"lunabox","id":"good","latest_version":"1.0.0","versions":[{"version":"1.0.0","api_version":1,"size":%d,"sha256":%q,"url":"http://%s/good.zip"}]}}`, len(archive), fmt.Sprintf("%x", sha256.Sum256(archive)), r.Host)
		case "/api/v1/market/lunabox/collections/mixed":
			fmt.Fprintf(w, `{"code":0,"data":{"market":"lunabox","id":"mixed","plugins":[{"plugin_key":"good","available":true},{"plugin_key":"other-os","available":true,"platforms":[%q]}]}}`, otherPlatform)
		case "/api/v1/market/lunabox/collections/mixed/download":
			_, _ = w.Write(colBuf.Bytes())
		case "/market/lunabox/v1/revocations.json":
			fmt.Fprint(w, `{"schema":1,"tenant":"lunabox","revision":1,"items":[]}`)
		default:
			http.NotFound(w, r)
		}
	}))
	defer server.Close()

	m := marketTestManager(t, server.URL)
	d, err := m.GetMarketPlugin(t.Context(), "other-os")
	if err != nil || d.Compatible != "" || !d.PlatformUnsupported {
		t.Fatalf("other-os detail: %+v %v", d, err)
	}
	if _, err := m.PreviewMarket(t.Context(), "other-os"); !errors.Is(err, ErrMarketPlatformUnsupported) || !errors.Is(err, ErrNoMarketVersion) {
		t.Fatalf("other-os preview err = %v", err)
	}

	d2, err := m.GetMarketPlugin(t.Context(), "bad-api")
	if err != nil || d2.Compatible != "" || d2.PlatformUnsupported {
		t.Fatalf("bad-api detail: %+v %v", d2, err)
	}
	if _, err := m.PreviewMarket(t.Context(), "bad-api"); !errors.Is(err, ErrNoMarketVersion) || errors.Is(err, ErrMarketPlatformUnsupported) {
		t.Fatalf("bad-api preview err = %v", err)
	}

	pack, err := m.GetMarketCollection(t.Context(), "mixed")
	if err != nil {
		t.Fatal(err)
	}
	previews, err := m.PreviewMarketCollection(t.Context(), *pack)
	if err != nil || len(previews) != 2 {
		t.Fatalf("collection preview: %+v %v", previews, err)
	}
	if previews[0].Market == nil || previews[0].PlatformUnsupported {
		t.Fatalf("expected compatible member: %+v", previews[0])
	}
	if previews[1].Market != nil || !previews[1].PlatformUnsupported {
		t.Fatalf("expected platform-unsupported member: %+v", previews[1])
	}
}

func TestMarketMergedPagination(t *testing.T) {
	allPlugins := make([]umbra.PublicPlugin, 13)
	for i := range allPlugins {
		allPlugins[i] = umbra.PublicPlugin{
			ID:        fmt.Sprintf("p%02d", i+1),
			Market:    "lunabox",
			UpdatedAt: fmt.Sprintf("2026-12-%02dT10:00:00Z", 25-i),
		}
	}
	allCollections := []umbra.PublicCollection{
		{ID: "c-mid", Market: "lunabox", UpdatedAt: "2026-12-20T12:00:00Z"},
		{ID: "c-old-1", Market: "lunabox", UpdatedAt: "2026-12-10T10:00:00Z"},
		{ID: "c-old-2", Market: "lunabox", UpdatedAt: "2026-12-09T10:00:00Z"},
	}
	var failCollections atomic.Bool
	var maxServerPageSize atomic.Int32
	maxServerPageSize.Store(100)

	serveSlice := func(w http.ResponseWriter, r *http.Request, total int, write func(start, end, page, pageSize int)) {
		page := 1
		pageSize := 12
		_, _ = fmt.Sscanf(r.URL.Query().Get("page"), "%d", &page)
		_, _ = fmt.Sscanf(r.URL.Query().Get("page_size"), "%d", &pageSize)
		if capSize := int(maxServerPageSize.Load()); pageSize > capSize {
			pageSize = capSize
		}
		start := min((page-1)*pageSize, total)
		end := min(start+pageSize, total)
		write(start, end, page, pageSize)
	}

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/api/v1/market/lunabox/plugins":
			serveSlice(w, r, len(allPlugins), func(start, end, page, pageSize int) {
				_ = json.NewEncoder(w).Encode(map[string]any{
					"code": 0,
					"data": umbra.PluginPage{Items: allPlugins[start:end], Total: int64(len(allPlugins)), Page: page, PageSize: pageSize},
				})
			})
		case "/api/v1/market/lunabox/collections":
			if failCollections.Load() {
				http.Error(w, "unavailable", http.StatusServiceUnavailable)
				return
			}
			serveSlice(w, r, len(allCollections), func(start, end, page, pageSize int) {
				_ = json.NewEncoder(w).Encode(map[string]any{
					"code": 0,
					"data": umbra.CollectionPage{Items: allCollections[start:end], Total: int64(len(allCollections)), Page: page, PageSize: pageSize},
				})
			})
		default:
			http.NotFound(w, r)
		}
	}))
	defer server.Close()
	m := marketTestManager(t, server.URL)

	// 13 个插件 + 3 个合集（含插在中间的合集），按每页 12 条合并分页：第 1 页满 12 条，第 2 页剩余 4 条，无重复无遗漏。
	p1, err := m.ListMarket(t.Context(), MarketQuery{Sort: "updated", Page: 1, PageSize: 12})
	if err != nil {
		t.Fatal(err)
	}
	if p1.Page != 1 || p1.PageSize != 12 || p1.Total != 13 || p1.CollectionTotal != 3 {
		t.Fatalf("page 1 meta: %+v", p1)
	}
	if len(p1.Items) != 11 || len(p1.Collections) != 1 || p1.Collections[0].ID != "c-mid" {
		t.Fatalf("page 1 split: items=%d collections=%+v", len(p1.Items), p1.Collections)
	}

	// 服务端限制单次最大 page_size=10 时，第 2 页仍能完整拉齐前 24 条并精确切出第 13..16 条。
	maxServerPageSize.Store(10)
	p2, err := m.ListMarket(t.Context(), MarketQuery{Sort: "updated", Page: 2, PageSize: 12})
	if err != nil {
		t.Fatal(err)
	}
	if p2.Page != 2 || p2.PageSize != 12 || p2.Total != 13 || p2.CollectionTotal != 3 {
		t.Fatalf("page 2 meta: %+v", p2)
	}
	if len(p2.Items) != 2 || p2.Items[0].ID != "p12" || p2.Items[1].ID != "p13" {
		t.Fatalf("page 2 plugins: %+v", p2.Items)
	}
	if len(p2.Collections) != 2 || p2.Collections[0].ID != "c-old-1" || p2.Collections[1].ID != "c-old-2" {
		t.Fatalf("page 2 collections: %+v", p2.Collections)
	}

	// 合集接口失败时平滑降级为仅分页插件。
	failCollections.Store(true)
	p2Only, err := m.ListMarket(t.Context(), MarketQuery{Sort: "updated", Page: 2, PageSize: 12})
	if err != nil {
		t.Fatal(err)
	}
	if p2Only.Total != 13 || p2Only.CollectionTotal != 0 || len(p2Only.Items) != 1 || p2Only.Items[0].ID != "p13" || len(p2Only.Collections) != 0 {
		t.Fatalf("degraded page 2: %+v", p2Only)
	}
}
