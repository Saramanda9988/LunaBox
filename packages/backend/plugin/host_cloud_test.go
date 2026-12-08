package plugin

import (
	"bytes"
	"context"
	"crypto/md5"
	"crypto/sha1"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"

	"lunabox/backend/appconf"
	"lunabox/backend/service/cloudprovider"
	"lunabox/backend/service/cloudprovider/batchupload"
	"lunabox/backend/version"
)

func TestCloudProviderRegistrationAndLifecycle(t *testing.T) {
	m := startTestManager(t, map[string]string{
		"alpha": `export function apply(ctx) {
			ctx.config.define({
				fields: [{ key: 'token', type: 'secret', label: 'Token', default: '' }],
			});
			const noop = () => {};
			ctx.cloud.registerProvider({
				id: 'drive',
				name: { 'zh-CN': '阿尔法云盘', 'en-US': 'Alpha Drive' },
				description: { 'zh-CN': '自定义云盘', 'en-US': 'Custom Drive' },
				pathPrefix: 'lunabox-data',
				concurrency: 6,
				isConfigured: () => Boolean(ctx.config.get().token),
				uploadFile: noop,
				downloadFile: noop,
				listObjects: () => [],
				deleteObject: noop,
				testConnection: noop,
			});
		}`,
		"beta": `export function apply(ctx) {
			const noop = () => {};
			ctx.cloud.registerProvider({
				id: 'acct',
				name: 'Beta Cloud',
				requiresBackupPassword: false,
				configured: false,
				uploadFile: noop,
				downloadFile: noop,
				listObjects: () => [],
				deleteObject: noop,
				testConnection: noop,
				uploadFiles: noop,
			});
			ctx.cloud.setConfigured('acct', true);
		}`,
	}, []string{"alpha", "beta"})

	enableTestPlugin(t, m, "beta")
	enableTestPlugin(t, m, "alpha")

	list := m.CloudProviders()
	if len(list) != 2 || list[0].ID != "plugin:alpha/drive" || list[1].ID != "plugin:beta/acct" {
		t.Fatalf("ordered cloud providers = %+v", list)
	}
	if list[0].Name != "阿尔法云盘" || list[0].Description != "自定义云盘" || !list[0].RequiresBackupPassword || list[0].Concurrency != 6 {
		t.Fatalf("alpha meta = %+v", list[0])
	}
	if list[1].Name != "Beta Cloud" || list[1].RequiresBackupPassword {
		t.Fatalf("beta meta = %+v", list[1])
	}

	// 验证默认与非密码路径规则
	alphaExt, ok := cloudprovider.GetExternal("plugin:alpha/drive")
	if !ok {
		t.Fatalf("alpha provider not registered in cloudprovider")
	}
	if got := alphaExt.GetCloudPath("uid123", "sync/v2/manifest.json"); got != "lunabox-data/v1/uid123/sync/v2/manifest.json" {
		t.Fatalf("alpha GetCloudPath = %q", got)
	}
	if _, isBatch := alphaExt.StorageProvider().(cloudprovider.BatchUploadProvider); isBatch {
		t.Fatalf("alpha without uploadFiles should not implement BatchUploadProvider")
	}

	betaExt, ok := cloudprovider.GetExternal("plugin:beta/acct")
	if !ok {
		t.Fatalf("beta provider not registered in cloudprovider")
	}
	if got := betaExt.GetCloudPath("", "sync/v2/manifest.json"); got != "sync/v2/manifest.json" {
		t.Fatalf("beta GetCloudPath = %q", got)
	}
	if _, isBatch := betaExt.StorageProvider().(cloudprovider.BatchUploadProvider); !isBatch {
		t.Fatalf("beta with uploadFiles should implement BatchUploadProvider")
	}

	// 验证 BackupUserID 与 IsConfigured 联动
	cfgAlpha := &appconf.AppConfig{
		CloudBackupEnabled:  true,
		CloudBackupProvider: "plugin:alpha/drive",
		BackupUserID:        "uid123",
	}
	if cloudprovider.IsConfigured(cfgAlpha) {
		t.Fatalf("expected alpha unconfigured before token set")
	}
	if err := m.SetConfigValues("alpha", map[string]any{"token": "secret-tok"}); err != nil {
		t.Fatal(err)
	}
	deadline := time.Now().Add(2 * time.Second)
	for !cloudprovider.IsConfigured(cfgAlpha) && time.Now().Before(deadline) {
		time.Sleep(15 * time.Millisecond)
	}
	if !cloudprovider.IsConfigured(cfgAlpha) {
		t.Fatalf("expected alpha to become configured after SetConfigValues")
	}
	cfgAlphaNoPwd := *cfgAlpha
	cfgAlphaNoPwd.BackupUserID = ""
	if cloudprovider.IsConfigured(&cfgAlphaNoPwd) || cloudprovider.HasRequiredBackupUserID(&cfgAlphaNoPwd) {
		t.Fatalf("alpha requires BackupUserID")
	}

	cfgBeta := &appconf.AppConfig{
		CloudBackupEnabled:  true,
		CloudBackupProvider: "plugin:beta/acct",
	}
	if !cloudprovider.HasRequiredBackupUserID(cfgBeta) || !cloudprovider.IsConfigured(cfgBeta) {
		t.Fatalf("beta without backup password should be configured via setConfigured(true)")
	}

	// 停用后自动撤销注册
	if err := m.Disable("alpha"); err != nil {
		t.Fatal(err)
	}
	if _, ok := cloudprovider.GetExternal("plugin:alpha/drive"); ok {
		t.Fatalf("expected alpha unregistered on disable")
	}
	if len(m.CloudProviders()) != 1 {
		t.Fatalf("expected 1 remaining provider, got %d", len(m.CloudProviders()))
	}
}

func TestCloudProviderStreamingHTTPAndFS(t *testing.T) {
	var (
		mu          sync.Mutex
		objects     = map[string][]byte{}
		lastUA      string
		lastHeaders http.Header
	)
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		mu.Lock()
		lastUA = r.Header.Get("User-Agent")
		lastHeaders = r.Header.Clone()
		mu.Unlock()

		switch {
		case r.URL.Path == "/ping":
			w.WriteHeader(http.StatusOK)
			_, _ = w.Write([]byte("pong"))
		case r.URL.Path == "/list":
			prefix := r.URL.Query().Get("prefix")
			mu.Lock()
			var keys []string
			for k := range objects {
				if strings.HasPrefix(k, prefix) {
					keys = append(keys, k)
				}
			}
			mu.Unlock()
			slices.Sort(keys)
			w.Header().Set("Content-Type", "application/json")
			_ = json.NewEncoder(w).Encode(keys)
		case strings.HasPrefix(r.URL.Path, "/obj/"):
			key := strings.TrimPrefix(r.URL.Path, "/obj/")
			switch r.Method {
			case http.MethodPut:
				data, err := io.ReadAll(r.Body)
				if err != nil {
					http.Error(w, err.Error(), http.StatusInternalServerError)
					return
				}
				mu.Lock()
				objects[key] = data
				mu.Unlock()
				w.Header().Set("X-Stored-Len", r.Header.Get("Content-Length"))
				w.WriteHeader(http.StatusOK)
				_, _ = w.Write([]byte("ok"))
			case http.MethodGet:
				mu.Lock()
				data, ok := objects[key]
				mu.Unlock()
				if !ok {
					http.Error(w, "not found", http.StatusNotFound)
					return
				}
				w.Header().Set("Content-Type", "application/octet-stream")
				_, _ = w.Write(data)
			case http.MethodDelete:
				mu.Lock()
				delete(objects, key)
				mu.Unlock()
				w.WriteHeader(http.StatusNoContent)
			default:
				w.WriteHeader(http.StatusMethodNotAllowed)
			}
		default:
			http.NotFound(w, r)
		}
	}))
	defer srv.Close()

	script := `const BASE = ` + jsonString(srv.URL) + `;
export function apply(ctx) {
  ctx.cloud.registerProvider({
    id: 'mock',
    name: 'Mock Drive',
    requiresBackupPassword: false,
    async testConnection() {
      const res = await fetch(BASE + '/ping');
      if (!res.ok) throw new Error('HTTP ' + res.status);
    },
    async uploadFile(cloudPath, localPath) {
      const st = await ctx.fs.stat(localPath);
      const sha256 = await ctx.fs.hashFile(localPath, 'sha256');
      const sha1 = await ctx.fs.hashFile(localPath, 'sha1');
      const md5 = await ctx.fs.hashFile(localPath, 'md5');
      if (st.size < 0 || !sha256 || !sha1 || !md5) {
        throw new Error('invalid stat/hash');
      }
      const res = await ctx.http.uploadFile(BASE + '/obj/' + cloudPath, {
        filePath: localPath,
        method: 'PUT',
        contentType: 'application/octet-stream',
        headers: { 'X-SHA256': sha256, 'X-SHA1': sha1, 'X-MD5': md5 },
      });
      if (!res.ok) throw new Error('upload HTTP ' + res.status + ' ' + res.body);
      if (cloudPath === 'saves/chunk.bin') {
        const part = await ctx.http.uploadFile(BASE + '/obj/saves/chunk-slice.bin', {
          filePath: localPath,
          method: 'PUT',
          offset: 4,
          length: 6,
        });
        if (!part.ok) throw new Error('chunk upload HTTP ' + part.status);
      }
    },
    async uploadFiles(items) {
      for (const it of items) {
        const res = await ctx.http.uploadFile(BASE + '/obj/' + it.cloudPath, {
          filePath: it.localPath,
          method: 'PUT',
          contentType: 'application/octet-stream',
        });
        if (!res.ok) throw new Error('batch upload HTTP ' + res.status);
      }
    },
    async downloadFile(cloudPath, localPath) {
      const res = await ctx.http.downloadFile(BASE + '/obj/' + cloudPath, {
        filePath: localPath,
      });
      if (res.status === 404) throw new Error('object not found (404)');
      if (!res.ok) throw new Error('download HTTP ' + res.status + ' ' + res.body);
    },
    async listObjects(prefix) {
      const res = await fetch(BASE + '/list?prefix=' + encodeURIComponent(prefix));
      if (!res.ok) throw new Error('list HTTP ' + res.status);
      return await res.json();
    },
    async deleteObject(key) {
      const res = await fetch(BASE + '/obj/' + key, { method: 'DELETE' });
      if (!res.ok && res.status !== 404) throw new Error('delete HTTP ' + res.status);
    },
  });
}`

	m := startTestManager(t, map[string]string{"cloudmock": script}, []string{"cloudmock"})
	enableTestPlugin(t, m, "cloudmock")

	cfg := &appconf.AppConfig{
		CloudBackupEnabled:  true,
		CloudBackupProvider: "plugin:cloudmock/mock",
	}
	if err := cloudprovider.TestConnection(context.Background(), cloudprovider.ProviderType(cfg.CloudBackupProvider), cfg); err != nil {
		t.Fatalf("TestConnection failed: %v", err)
	}
	prov, err := cloudprovider.NewCloudProvider(context.Background(), cfg)
	if err != nil {
		t.Fatalf("NewCloudProvider failed: %v", err)
	}

	// 构造含非法 UTF-8 字节的二进制载荷，验证流式上传与下载无损
	binPayload := []byte{0x00, 0xff, 0xfe, 0x80, 0x01, 'L', 'U', 'N', 'A', 0x7f, 0x99, 0xaa}
	srcFile := filepath.Join(t.TempDir(), "save.7z")
	if err := os.WriteFile(srcFile, binPayload, 0o644); err != nil {
		t.Fatal(err)
	}

	if err := prov.UploadFile(context.Background(), "saves/g1.7z", srcFile); err != nil {
		t.Fatalf("UploadFile failed: %v", err)
	}
	mu.Lock()
	gotUA := lastUA
	mu.Unlock()
	if gotUA != version.UserAgent() {
		t.Fatalf("User-Agent = %q, want %q", gotUA, version.UserAgent())
	}

	dstFile := filepath.Join(t.TempDir(), "nested", "restored.7z")
	if err := prov.DownloadFile(context.Background(), "saves/g1.7z", dstFile); err != nil {
		t.Fatalf("DownloadFile failed: %v", err)
	}
	gotBytes, err := os.ReadFile(dstFile)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(gotBytes, binPayload) {
		t.Fatalf("downloaded bytes mismatch: got %x, want %x", gotBytes, binPayload)
	}

	// 校验 404 下载报错不会覆盖目标文件且包含 not found/404
	missingDst := filepath.Join(t.TempDir(), "missing.7z")
	if err := prov.DownloadFile(context.Background(), "saves/none.7z", missingDst); err == nil || !strings.Contains(strings.ToLower(err.Error()), "404") {
		t.Fatalf("expected 404 error for missing object, got: %v", err)
	}
	if _, err := os.Stat(missingDst); !os.IsNotExist(err) {
		t.Fatalf("missing download should not create destination file")
	}

	// 校验批量上传
	batchProv, ok := prov.(cloudprovider.BatchUploadProvider)
	if !ok {
		t.Fatalf("expected BatchUploadProvider")
	}
	secondFile := filepath.Join(t.TempDir(), "b.bin")
	if err := os.WriteFile(secondFile, []byte("batch-item"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := batchProv.UploadFiles(context.Background(), []batchupload.Item{
		{CloudPath: "saves/b.bin", LocalPath: secondFile},
	}); err != nil {
		t.Fatalf("UploadFiles failed: %v", err)
	}

	keys, err := prov.ListObjects(context.Background(), "saves/")
	if err != nil {
		t.Fatalf("ListObjects failed: %v", err)
	}
	if !slices.Equal(keys, []string{"saves/b.bin", "saves/g1.7z"}) {
		t.Fatalf("ListObjects = %v", keys)
	}

	if err := prov.DeleteObject(context.Background(), "saves/b.bin"); err != nil {
		t.Fatalf("DeleteObject failed: %v", err)
	}
	keys, err = prov.ListObjects(context.Background(), "saves/")
	if err != nil {
		t.Fatalf("ListObjects after delete failed: %v", err)
	}
	if !slices.Equal(keys, []string{"saves/g1.7z"}) {
		t.Fatalf("ListObjects after delete = %v", keys)
	}

	// 验证分片上传（offset + length）与 fs.hashFile 正确性
	partPath := filepath.Join(t.TempDir(), "part.bin")
	partData := []byte("0123456789abcdef")
	if err := os.WriteFile(partPath, partData, 0o644); err != nil {
		t.Fatal(err)
	}
	if err := prov.UploadFile(context.Background(), "saves/chunk.bin", partPath); err != nil {
		t.Fatalf("chunk UploadFile failed: %v", err)
	}
	mu.Lock()
	sliceData := slices.Clone(objects["saves/chunk-slice.bin"])
	fullData := slices.Clone(objects["saves/chunk.bin"])
	hdr := lastHeaders.Clone()
	mu.Unlock()
	if string(fullData) != "0123456789abcdef" || string(sliceData) != "456789" {
		t.Fatalf("chunk upload mismatch: full=%q slice=%q", string(fullData), string(sliceData))
	}
	// 再次上传单文件检查 X-SHA256 / X-SHA1 / X-MD5 摘要值
	if err := prov.UploadFile(context.Background(), "saves/hash-check.bin", partPath); err != nil {
		t.Fatalf("hash-check UploadFile failed: %v", err)
	}
	mu.Lock()
	hdr = lastHeaders.Clone()
	mu.Unlock()
	h256 := sha256.Sum256(partData)
	h1 := sha1.Sum(partData)
	hm := md5.Sum(partData)
	if hdr.Get("X-SHA256") != hex.EncodeToString(h256[:]) ||
		hdr.Get("X-SHA1") != hex.EncodeToString(h1[:]) ||
		hdr.Get("X-MD5") != hex.EncodeToString(hm[:]) {
		t.Fatalf("hash headers mismatch: sha256=%q sha1=%q md5=%q", hdr.Get("X-SHA256"), hdr.Get("X-SHA1"), hdr.Get("X-MD5"))
	}
}

func jsonString(s string) string {
	b, _ := json.Marshal(s)
	return string(b)
}
