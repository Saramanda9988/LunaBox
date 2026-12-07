package plugin

import (
	"cmp"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"sync/atomic"
	"time"
	"unicode"

	"github.com/MoeForge/moejs"
	"github.com/MoeForge/moejs/engine"

	"lunabox/backend/appconf"
	"lunabox/backend/service/cloudprovider"
	"lunabox/backend/service/cloudprovider/batchupload"
)

const (
	defaultCloudDataTimeout = 2 * time.Minute
	defaultCloudCtrlTimeout = 30 * time.Second
	maxCloudCallTimeout     = 10 * time.Minute
	maxHTTPFileRespBody     = 1 << 20 // 1 MiB
)

// CloudStore 维护所有插件注册的云存储提供商，并在注册/注销/配置就绪态变化时通知界面刷新。
type CloudStore struct {
	manager   *Manager
	mu        sync.RWMutex
	providers []*pluginCloudProvider
}

func (s *CloudStore) register(cp *pluginCloudProvider) func() {
	unregGlobal := cloudprovider.RegisterExternal(cp.id, cp)

	s.mu.Lock()
	i := slices.IndexFunc(s.providers, func(old *pluginCloudProvider) bool { return old.id == cp.id })
	if i < 0 {
		s.providers = append(s.providers, cp)
	} else {
		s.providers[i] = cp
	}
	s.mu.Unlock()
	s.manager.ui.notifyChange()

	var once sync.Once
	return func() {
		once.Do(func() {
			unregGlobal()
			s.mu.Lock()
			idx := slices.Index(s.providers, cp)
			if idx >= 0 {
				s.providers = slices.Delete(s.providers, idx, idx+1)
			}
			s.mu.Unlock()
			if idx >= 0 {
				s.manager.ui.notifyChange()
			}
		})
	}
}

// List 返回按插件执行顺序排序的云存储提供商元信息列表。
func (s *CloudStore) List() []cloudprovider.ExternalProviderMeta {
	s.mu.RLock()
	list := make([]cloudprovider.ExternalProviderMeta, 0, len(s.providers))
	for _, cp := range s.providers {
		list = append(list, cp.Meta())
	}
	s.mu.RUnlock()

	order := s.manager.pluginOrderMap()
	slices.SortStableFunc(list, func(a, b cloudprovider.ExternalProviderMeta) int {
		return cmp.Compare(order[a.PluginID], order[b.PluginID])
	})
	return list
}

func (s *CloudStore) setConfigured(pluginID, id string, configured bool) bool {
	fullID := id
	if !strings.HasPrefix(fullID, "plugin:") {
		fullID = "plugin:" + pluginID + "/" + id
	}
	s.mu.RLock()
	var target *pluginCloudProvider
	for _, cp := range s.providers {
		if cp.p.ID == pluginID && (cp.id == fullID || cp.localID == id) {
			target = cp
			break
		}
	}
	s.mu.RUnlock()
	if target == nil {
		return false
	}
	if prev := target.configured.Swap(configured); prev != configured {
		s.manager.ui.notifyChange()
	}
	return true
}

func (s *CloudStore) refreshForPlugin(p *Plugin) {
	s.mu.RLock()
	var targets []*pluginCloudProvider
	for _, cp := range s.providers {
		if cp.p == p && engine.IsCallable(cp.isConfiguredFn) {
			targets = append(targets, cp)
		}
	}
	s.mu.RUnlock()
	if len(targets) == 0 {
		return
	}
	p.Post(func(rt *moejs.Runtime) {
		changed := false
		for _, cp := range targets {
			res, err := rt.CallFunction(cp.isConfiguredFn, moejs.Undefined())
			if err != nil {
				p.recordError(err)
				continue
			}
			next := res.IsBool() && res.AsBool()
			if prev := cp.configured.Swap(next); prev != next {
				changed = true
			}
		}
		if changed {
			s.manager.ui.notifyChange()
		}
	})
}

type pluginCloudProvider struct {
	p                      *Plugin
	id                     string
	localID                string
	name                   localizedString
	description            localizedString
	requiresBackupPassword bool
	pathPrefix             string
	concurrency            int
	dataTimeout            time.Duration
	ctrlTimeout            time.Duration
	configured             atomic.Bool

	uploadFileFn   moejs.Value
	downloadFileFn moejs.Value
	listObjectsFn  moejs.Value
	deleteObjectFn moejs.Value
	testConnFn     moejs.Value
	ensureDirFn    moejs.Value
	getCloudPathFn moejs.Value
	uploadFilesFn  moejs.Value
	isConfiguredFn moejs.Value
}

// pluginCloudBatchProvider 仅在插件声明了 uploadFiles 时返回，以向 cloudsync 暴露 BatchUploadProvider 能力。
type pluginCloudBatchProvider struct {
	*pluginCloudProvider
}

var (
	_ cloudprovider.ExternalProvider    = (*pluginCloudProvider)(nil)
	_ cloudprovider.ExternalProvider    = (*pluginCloudBatchProvider)(nil)
	_ cloudprovider.BatchUploadProvider = (*pluginCloudBatchProvider)(nil)
)

func (cp *pluginCloudProvider) Meta() cloudprovider.ExternalProviderMeta {
	lang := cp.p.manager.currentLanguage()
	names := make(map[string]string, len(cp.name))
	for k, v := range cp.name {
		names[k] = v
	}
	descs := make(map[string]string, len(cp.description))
	for k, v := range cp.description {
		descs[k] = v
	}
	return cloudprovider.ExternalProviderMeta{
		ID:                     cp.id,
		PluginID:               cp.p.ID,
		LocalID:                cp.localID,
		Name:                   pickLocalized(cp.name, lang),
		Names:                  names,
		Description:            pickLocalized(cp.description, lang),
		Descriptions:           descs,
		RequiresBackupPassword: cp.requiresBackupPassword,
		Concurrency:            cp.concurrency,
	}
}

func (cp *pluginCloudProvider) IsConfigured(_ *appconf.AppConfig) bool {
	return cp.configured.Load()
}

func (cp *pluginCloudProvider) StorageProvider() cloudprovider.CloudStorageProvider {
	if engine.IsCallable(cp.uploadFilesFn) {
		return &pluginCloudBatchProvider{pluginCloudProvider: cp}
	}
	return cp
}

func (cp *pluginCloudProvider) callContext(ctx context.Context, timeout time.Duration) (context.Context, func()) {
	if ctx == nil {
		ctx = context.Background()
	}
	callCtx, cancel := context.WithTimeout(ctx, timeout)
	stop := context.AfterFunc(cp.p.scope.Context(), cancel)
	return callCtx, func() {
		stop()
		cancel()
	}
}

func (cp *pluginCloudProvider) UploadFile(ctx context.Context, cloudPath, localPath string) error {
	callCtx, cleanup := cp.callContext(ctx, cp.dataTimeout)
	defer cleanup()
	_, err := cp.p.Call(callCtx, cp.uploadFileFn, cloudPath, localPath)
	return err
}

func (cp *pluginCloudProvider) DownloadFile(ctx context.Context, cloudPath, localPath string) error {
	callCtx, cleanup := cp.callContext(ctx, cp.dataTimeout)
	defer cleanup()
	_, err := cp.p.Call(callCtx, cp.downloadFileFn, cloudPath, localPath)
	return err
}

func (cp *pluginCloudProvider) ListObjects(ctx context.Context, prefix string) ([]string, error) {
	callCtx, cleanup := cp.callContext(ctx, cp.ctrlTimeout)
	defer cleanup()
	raw, err := cp.p.Call(callCtx, cp.listObjectsFn, prefix)
	if err != nil {
		return nil, err
	}
	if len(raw) == 0 || string(raw) == "null" {
		return []string{}, nil
	}
	var out []string
	if err := json.Unmarshal(raw, &out); err != nil {
		return nil, fmt.Errorf("插件云存储 %s 的 listObjects 返回格式错误: %w", cp.id, err)
	}
	return out, nil
}

func (cp *pluginCloudProvider) DeleteObject(ctx context.Context, key string) error {
	callCtx, cleanup := cp.callContext(ctx, cp.ctrlTimeout)
	defer cleanup()
	_, err := cp.p.Call(callCtx, cp.deleteObjectFn, key)
	return err
}

func (cp *pluginCloudProvider) TestConnection(ctx context.Context) error {
	callCtx, cleanup := cp.callContext(ctx, cp.ctrlTimeout)
	defer cleanup()
	_, err := cp.p.Call(callCtx, cp.testConnFn)
	return err
}

func (cp *pluginCloudProvider) EnsureDir(ctx context.Context, path string) error {
	if !engine.IsCallable(cp.ensureDirFn) {
		return nil
	}
	callCtx, cleanup := cp.callContext(ctx, cp.ctrlTimeout)
	defer cleanup()
	_, err := cp.p.Call(callCtx, cp.ensureDirFn, path)
	return err
}

func (cp *pluginCloudProvider) defaultCloudPath(userID, subPath string) string {
	sub := strings.TrimLeft(strings.ReplaceAll(subPath, "\\", "/"), "/")
	var rel string
	if cp.requiresBackupPassword && strings.TrimSpace(userID) != "" {
		if sub == "" {
			rel = "v1/" + strings.TrimSpace(userID)
		} else {
			rel = "v1/" + strings.TrimSpace(userID) + "/" + sub
		}
	} else {
		rel = sub
	}
	if prefix := strings.Trim(strings.ReplaceAll(cp.pathPrefix, "\\", "/"), "/"); prefix != "" {
		if rel == "" {
			return prefix
		}
		return prefix + "/" + rel
	}
	return rel
}

func (cp *pluginCloudProvider) GetCloudPath(userID, subPath string) string {
	if !engine.IsCallable(cp.getCloudPathFn) {
		return cp.defaultCloudPath(userID, subPath)
	}
	callCtx, cleanup := cp.callContext(context.Background(), 2*time.Second)
	defer cleanup()
	raw, err := cp.p.Call(callCtx, cp.getCloudPathFn, userID, subPath)
	if err != nil || len(raw) == 0 || string(raw) == "null" {
		return cp.defaultCloudPath(userID, subPath)
	}
	var out string
	if err := json.Unmarshal(raw, &out); err != nil || strings.TrimSpace(out) == "" {
		return cp.defaultCloudPath(userID, subPath)
	}
	return strings.TrimSpace(out)
}

func (cp *pluginCloudBatchProvider) UploadFiles(ctx context.Context, items []batchupload.Item) error {
	if len(items) == 0 {
		return nil
	}
	callCtx, cleanup := cp.callContext(ctx, cp.dataTimeout)
	defer cleanup()
	payload := make([]map[string]any, 0, len(items))
	for _, it := range items {
		payload = append(payload, map[string]any{
			"cloudPath": it.CloudPath,
			"localPath": it.LocalPath,
		})
	}
	_, err := cp.p.Call(callCtx, cp.uploadFilesFn, payload)
	return err
}

func (p *Plugin) parseCloudProvider(def moejs.Value) (*pluginCloudProvider, error) {
	if !def.IsObject() {
		return nil, errors.New("cloud.registerProvider 需要提供定义对象")
	}

	reqFn := func(name string) (moejs.Value, error) {
		v, err := p.rt.Get(def, name)
		if err != nil {
			return moejs.Undefined(), err
		}
		if !engine.IsCallable(v) {
			return moejs.Undefined(), fmt.Errorf("%s 必须是函数", name)
		}
		return v, nil
	}
	optFn := func(name string) (moejs.Value, error) {
		v, err := p.rt.Get(def, name)
		if err != nil {
			return moejs.Undefined(), err
		}
		if v.IsUndefined() || v.IsNull() {
			return moejs.Undefined(), nil
		}
		if !engine.IsCallable(v) {
			return moejs.Undefined(), fmt.Errorf("%s 必须是函数", name)
		}
		return v, nil
	}

	uploadFn, err := reqFn("uploadFile")
	if err != nil {
		return nil, err
	}
	downloadFn, err := reqFn("downloadFile")
	if err != nil {
		return nil, err
	}
	listFn, err := reqFn("listObjects")
	if err != nil {
		return nil, err
	}
	deleteFn, err := reqFn("deleteObject")
	if err != nil {
		return nil, err
	}
	testFn, err := reqFn("testConnection")
	if err != nil {
		return nil, err
	}
	ensureDirFn, err := optFn("ensureDir")
	if err != nil {
		return nil, err
	}
	getCloudPathFn, err := optFn("getCloudPath")
	if err != nil {
		return nil, err
	}
	uploadFilesFn, err := optFn("uploadFiles")
	if err != nil {
		return nil, err
	}
	isConfiguredFn, err := optFn("isConfigured")
	if err != nil {
		return nil, err
	}

	cp := &pluginCloudProvider{
		p:                      p,
		requiresBackupPassword: true,
		dataTimeout:            defaultCloudDataTimeout,
		ctrlTimeout:            defaultCloudCtrlTimeout,
		uploadFileFn:           uploadFn,
		downloadFileFn:         downloadFn,
		listObjectsFn:          listFn,
		deleteObjectFn:         deleteFn,
		testConnFn:             testFn,
		ensureDirFn:            ensureDirFn,
		getCloudPathFn:         getCloudPathFn,
		uploadFilesFn:          uploadFilesFn,
		isConfiguredFn:         isConfiguredFn,
	}

	var configuredVal *bool
	for _, field := range []struct {
		name string
		dest any
	}{
		{"id", &cp.localID},
		{"name", &cp.name},
		{"description", &cp.description},
		{"requiresBackupPassword", &cp.requiresBackupPassword},
		{"pathPrefix", &cp.pathPrefix},
		{"concurrency", &cp.concurrency},
		{"configured", &configuredVal},
	} {
		v, err := p.rt.Get(def, field.name)
		if err != nil {
			return nil, err
		}
		if v.IsUndefined() {
			continue
		}
		if v.IsNull() || engine.IsCallable(v) {
			return nil, fmt.Errorf("无效字段 %s", field.name)
		}
		if err := p.rt.Unmarshal(v, field.dest); err != nil {
			return nil, fmt.Errorf("无效字段 %s: %w", field.name, err)
		}
	}

	cp.localID = strings.ToLower(strings.TrimSpace(cp.localID))
	if cp.localID == "" || strings.Contains(cp.localID, "/") || strings.IndexFunc(cp.localID, unicode.IsSpace) >= 0 {
		return nil, errors.New("id 必须为非空字符串且不含空格与 '/'")
	}
	cp.id = "plugin:" + p.ID + "/" + cp.localID
	if !cloudprovider.IsValidPluginProvider(cp.id) {
		return nil, fmt.Errorf("无效的云存储提供商 id: %q", cp.localID)
	}
	if pickLocalized(cp.name, "") == "" {
		return nil, errors.New("name 必须为非空本地化字符串")
	}
	if cp.concurrency < 0 {
		cp.concurrency = 0
	} else if cp.concurrency > 16 {
		cp.concurrency = 16
	}

	if timeoutVal, err := p.rt.Get(def, "timeout"); err != nil {
		return nil, err
	} else if !timeoutVal.IsUndefined() {
		if !timeoutVal.IsNumber() || !(timeoutVal.AsNumber() > 0) {
			return nil, errors.New("timeout 必须是正毫秒数")
		}
		ms := min(timeoutVal.AsNumber(), float64(maxCloudCallTimeout.Milliseconds()))
		d := time.Duration(ms * float64(time.Millisecond))
		cp.dataTimeout = d
		cp.ctrlTimeout = d
	}

	if engine.IsCallable(isConfiguredFn) {
		res, err := p.rt.CallFunction(isConfiguredFn, moejs.Undefined())
		if err != nil {
			return nil, fmt.Errorf("执行 isConfigured 失败: %w", err)
		}
		cp.configured.Store(res.IsBool() && res.AsBool())
	} else if configuredVal != nil {
		cp.configured.Store(*configuredVal)
	} else {
		cp.configured.Store(true)
	}

	return cp, nil
}

func (p *Plugin) buildCloudAPI() map[string]any {
	return map[string]any{
		"registerProvider": p.safeNative("cloud.registerProvider", func(r *moejs.Realm, _ moejs.Value, args []moejs.Value) (moejs.Value, error) {
			cp, err := p.parseCloudProvider(moejs.Arg(args, 0))
			if err != nil {
				return moejs.Undefined(), throwJSError(r, err.Error())
			}
			dispose := p.scope.Effect(p.manager.clouds.register(cp))
			return p.rt.Function("dispose", 0, func(_ *moejs.Realm, _ moejs.Value, _ []moejs.Value) (moejs.Value, error) {
				dispose()
				return moejs.Undefined(), nil
			}), nil
		}),
		"setConfigured": p.safeNative("cloud.setConfigured", func(r *moejs.Realm, _ moejs.Value, args []moejs.Value) (moejs.Value, error) {
			id := strings.TrimSpace(argString(args, 0))
			if id == "" {
				return moejs.Undefined(), throwJSError(r, "cloud.setConfigured 需要提供商 id")
			}
			p.manager.clouds.setConfigured(p.ID, id, argBool(args, 1))
			return moejs.Undefined(), nil
		}),
	}
}

// ─────────────────────────── ctx.http.uploadFile / downloadFile ───────────────────────────

func flattenHeaders(h http.Header) map[string]string {
	out := make(map[string]string, len(h))
	for k, vals := range h {
		out[strings.ToLower(k)] = strings.Join(vals, ", ")
	}
	return out
}

func (p *Plugin) httpUploadFileNative() moejs.NativeFunc {
	return p.asyncNative("http.uploadFile", func(ctx context.Context, args []json.RawMessage) (any, error) {
		var targetURL string
		if len(args) > 0 {
			_ = json.Unmarshal(args[0], &targetURL)
		}
		targetURL = strings.TrimSpace(targetURL)
		if targetURL == "" {
			return nil, errors.New("http.uploadFile 需要 URL")
		}
		var opts struct {
			FilePath    string            `json:"filePath"`
			Method      string            `json:"method"`
			Headers     map[string]string `json:"headers"`
			ContentType string            `json:"contentType"`
			Offset      int64             `json:"offset"`
			Length      int64             `json:"length"`
			TimeoutMs   int64             `json:"timeoutMs"`
		}
		if len(args) > 1 && len(args[1]) > 0 {
			if err := json.Unmarshal(args[1], &opts); err != nil {
				return nil, fmt.Errorf("解析 uploadFile 参数失败: %w", err)
			}
		}
		if strings.TrimSpace(opts.FilePath) == "" {
			return nil, errors.New("http.uploadFile 需要 filePath")
		}
		method := strings.ToUpper(strings.TrimSpace(opts.Method))
		if method == "" {
			method = http.MethodPut
		}
		timeout := defaultCloudDataTimeout
		if opts.TimeoutMs > 0 {
			timeout = min(time.Duration(opts.TimeoutMs)*time.Millisecond, maxCloudCallTimeout)
		}
		reqCtx, cancel := context.WithTimeout(ctx, timeout)
		defer cancel()

		f, err := os.Open(opts.FilePath)
		if err != nil {
			return nil, err
		}
		defer f.Close()

		fi, err := f.Stat()
		if err != nil {
			return nil, err
		}
		fileSize := fi.Size()
		if opts.Offset < 0 || opts.Offset > fileSize {
			return nil, fmt.Errorf("offset %d 超出文件大小 %d", opts.Offset, fileSize)
		}

		var body io.Reader
		var contentLen int64
		if opts.Offset > 0 || opts.Length > 0 {
			readLen := fileSize - opts.Offset
			if opts.Length > 0 && opts.Length < readLen {
				readLen = opts.Length
			}
			contentLen = readLen
			if readLen == 0 {
				body = http.NoBody
			} else {
				body = io.NopCloser(io.NewSectionReader(f, opts.Offset, readLen))
			}
		} else {
			contentLen = fileSize
			if fileSize == 0 {
				body = http.NoBody
			} else {
				body = f
			}
		}

		req, err := http.NewRequestWithContext(reqCtx, method, targetURL, body)
		if err != nil {
			return nil, err
		}
		req.ContentLength = contentLen
		if opts.ContentType != "" {
			req.Header.Set("Content-Type", opts.ContentType)
		}
		for k, v := range opts.Headers {
			req.Header.Set(k, v)
		}

		client := p.manager.newPluginHTTPClient(0)
		resp, err := client.Do(req)
		if err != nil {
			return nil, err
		}
		defer resp.Body.Close()

		respBody, err := io.ReadAll(io.LimitReader(resp.Body, maxHTTPFileRespBody))
		if err != nil {
			return nil, err
		}
		return map[string]any{
			"status":  resp.StatusCode,
			"ok":      resp.StatusCode >= 200 && resp.StatusCode < 300,
			"headers": flattenHeaders(resp.Header),
			"body":    string(respBody),
		}, nil
	})
}

func (p *Plugin) httpDownloadFileNative() moejs.NativeFunc {
	return p.asyncNative("http.downloadFile", func(ctx context.Context, args []json.RawMessage) (any, error) {
		var targetURL string
		if len(args) > 0 {
			_ = json.Unmarshal(args[0], &targetURL)
		}
		targetURL = strings.TrimSpace(targetURL)
		if targetURL == "" {
			return nil, errors.New("http.downloadFile 需要 URL")
		}
		var opts struct {
			FilePath  string            `json:"filePath"`
			Method    string            `json:"method"`
			Headers   map[string]string `json:"headers"`
			Body      string            `json:"body"`
			TimeoutMs int64             `json:"timeoutMs"`
		}
		if len(args) > 1 && len(args[1]) > 0 {
			if err := json.Unmarshal(args[1], &opts); err != nil {
				return nil, fmt.Errorf("解析 downloadFile 参数失败: %w", err)
			}
		}
		if strings.TrimSpace(opts.FilePath) == "" {
			return nil, errors.New("http.downloadFile 需要 filePath")
		}
		method := strings.ToUpper(strings.TrimSpace(opts.Method))
		if method == "" {
			method = http.MethodGet
		}
		timeout := defaultCloudDataTimeout
		if opts.TimeoutMs > 0 {
			timeout = min(time.Duration(opts.TimeoutMs)*time.Millisecond, maxCloudCallTimeout)
		}
		reqCtx, cancel := context.WithTimeout(ctx, timeout)
		defer cancel()

		var reqBody io.Reader
		if opts.Body != "" {
			reqBody = strings.NewReader(opts.Body)
		}
		req, err := http.NewRequestWithContext(reqCtx, method, targetURL, reqBody)
		if err != nil {
			return nil, err
		}
		for k, v := range opts.Headers {
			req.Header.Set(k, v)
		}

		client := p.manager.newPluginHTTPClient(0)
		resp, err := client.Do(req)
		if err != nil {
			return nil, err
		}
		defer resp.Body.Close()

		hdrs := flattenHeaders(resp.Header)
		if resp.StatusCode < 200 || resp.StatusCode >= 300 {
			errBody, _ := io.ReadAll(io.LimitReader(resp.Body, 8192))
			return map[string]any{
				"status":       resp.StatusCode,
				"ok":           false,
				"headers":      hdrs,
				"bytesWritten": 0,
				"body":         string(errBody),
			}, nil
		}

		dir := filepath.Dir(opts.FilePath)
		if err := os.MkdirAll(dir, 0o755); err != nil {
			return nil, err
		}
		tmp, err := os.CreateTemp(dir, ".lunabox-dl-*")
		if err != nil {
			return nil, err
		}
		tmpPath := tmp.Name()
		n, copyErr := io.Copy(tmp, resp.Body)
		closeErr := tmp.Close()
		if copyErr != nil {
			_ = os.Remove(tmpPath)
			return nil, copyErr
		}
		if closeErr != nil {
			_ = os.Remove(tmpPath)
			return nil, closeErr
		}
		if err := os.Rename(tmpPath, opts.FilePath); err != nil {
			_ = os.Remove(tmpPath)
			return nil, err
		}

		return map[string]any{
			"status":       resp.StatusCode,
			"ok":           true,
			"headers":      hdrs,
			"bytesWritten": n,
			"body":         "",
		}, nil
	})
}
