package plugin

import (
	"context"
	"errors"
	"fmt"
	"net/url"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"time"

	umbra "github.com/Umbrae-Labs/umbra-sdk/umbra-go"
	"golang.org/x/mod/semver"

	"lunabox/backend/utils/httputils"
	"lunabox/backend/utils/identityutils"
	"lunabox/backend/version"
)

const (
	marketCDN              = "https://cdn.umbrae.cc"
	marketMaxFetchPageSize = 100
)

// CompareMarketUpdated 按更新时间降序比较市场条目时间戳（较新的排在前面）。
func CompareMarketUpdated(a, b string) int {
	ta, erra := time.Parse(time.RFC3339Nano, a)
	tb, errb := time.Parse(time.RFC3339Nano, b)
	if erra == nil && errb == nil {
		return tb.Compare(ta)
	}
	return strings.Compare(b, a)
}

type MarketQuery = umbra.MarketQuery
type MarketCategory = umbra.MarketCategory
type MarketPlatform = umbra.MarketPlatform

// CurrentMarketPlatform 返回当前宿主对应的市场平台标识（如 darwin-arm64、windows-amd64）。
func CurrentMarketPlatform() MarketPlatform {
	return umbra.CurrentMarketPlatform
}

// SupportsMarketPlatform 检查市场返回的平台列表是否包含目标平台。
// platforms 为 nil 时表示未限制平台（全平台通用）；非 nil 且不含目标平台（含空数组）视为不适配。
func SupportsMarketPlatform(platforms []MarketPlatform, target MarketPlatform) bool {
	return platforms == nil || (target.Valid() && slices.Contains(platforms, target))
}

// SupportsCurrentPlatform 检查市场返回的平台列表是否适配当前运行平台。
func SupportsCurrentPlatform(platforms []MarketPlatform) bool {
	return SupportsMarketPlatform(platforms, umbra.CurrentMarketPlatform)
}

func anyVersionSupportsPlatform(versions []umbra.MarketVersion, target MarketPlatform) bool {
	for _, v := range versions {
		if v.SupportsPlatform(target) {
			return true
		}
	}
	return false
}

type MarketPage struct {
	umbra.PluginPage
	Collections     []umbra.PublicCollection `json:"collections"`
	CollectionTotal int64
}

type MarketCollection = umbra.PublicCollectionDetail

type MarketDetail struct {
	umbra.PublicPluginDetail
	Compatible          string
	Warning             string
	CheckError          error
	PlatformUnsupported bool
	selected            *umbra.ResolvedVersion
}

// HasUpdate 使用当前详情的兼容版本，避免依赖列表页后台检查的完成时间。
func (d *MarketDetail) HasUpdate(info PluginInfo) bool {
	return d.ID == info.ID && info.FromMarket && !info.IsDev && d.Compatible != "" &&
		semver.Compare(ensureV(d.Compatible), ensureV(info.Version)) > 0
}

var ErrNoMarketVersion = errors.New("no compatible market release")
var ErrMarketPlatformUnsupported = fmt.Errorf("%w: unsupported platform", ErrNoMarketVersion)
var ErrMarketCurrent = errors.New("no newer market release")

// MarketRelease 保留用户确认的版本和摘要，下载时继续使用同一份记录。
type MarketRelease struct {
	selected  umbra.ResolvedVersion
	archive   []byte // 合集内经市场发布记录校验的成员 ZIP，仅由后端持有。
	Warning   string
	Changelog string
}

type marketState struct {
	mu             sync.Mutex
	client         *umbra.PublicMarketClient
	mode, proxy    string
	installationID func() (string, error)
	cancel         context.CancelFunc
}

func marketConfig(clientID string) umbra.MarketConfig {
	clientID = strings.TrimSpace(clientID)
	if clientID == "" {
		// 未配置 Umbra OAuth 的构建仍可匿名访问市场。
		clientID = "lunabox-desktop"
	}
	return umbra.MarketConfig{
		BaseURL: "https://api.umbrae.cc", CDNURL: marketCDN, Market: "lunabox",
		ClientID: clientID, ClientVersion: version.GetVersion(), UserAgent: version.UserAgent(),
	}
}

// 复用 SDK 的索引与吊销清单缓存，代理设置变化时重新创建客户端。
func (m *Manager) marketClient() (*umbra.PublicMarketClient, error) {
	s := &m.market
	s.mu.Lock()
	defer s.mu.Unlock()
	cfg := m.deps.Config
	if m.deps.ConfigService != nil {
		snapshot, err := m.deps.ConfigService.GetAppConfig()
		if err != nil {
			return nil, err
		}
		cfg = &snapshot
	}
	mode, proxy := cfg.NetworkProxyConfig()
	if s.client != nil && s.mode == mode && s.proxy == proxy {
		return s.client, nil
	}
	httpClient, _, err := httputils.NewClient(httputils.ClientOptions{
		Timeout: 2 * time.Minute, ProxyMode: mode, ProxyURL: proxy,
	})
	if err != nil {
		return nil, err
	}
	market := marketConfig(version.UmbraOAuthClientID)
	market.HTTPClient = httpClient
	client, err := umbra.NewMarketClient(market)
	if err != nil {
		return nil, err
	}
	s.client, s.mode, s.proxy = client, mode, proxy
	return client, nil
}

func (m *Manager) marketHost() umbra.MarketHost {
	return umbra.MarketHost{APIVersion: SupportedAPIVersion, Version: m.hostVersion,
		MatchEngine: func(v, expr string) bool { ok, _ := CheckSemverRange(v, expr); return ok },
	}
}

func (m *Manager) OpenMarketAuthor() error {
	return m.deps.Runtime.OpenURL("https://app.umbrae.cc/market/dev")
}

func (m *Manager) OpenMarketLink(raw string) error {
	u, err := url.Parse(raw)
	if err != nil || (u.Scheme != "https" && u.Scheme != "http") || u.Hostname() == "" || u.User != nil {
		return fmt.Errorf("invalid marketplace link")
	}
	return m.deps.Runtime.OpenURL(u.String())
}

// 市场图片仅允许来自 Umbra CDN，避免将远程字段解释为本地文件名。
func marketImage(raw string) string {
	if strings.HasPrefix(raw, marketCDN+"/") {
		return raw
	}
	return ""
}

func sanitizeMarketImages(items []umbra.PublicPlugin, collections []umbra.PublicCollection) {
	for i := range items {
		items[i].IconURL = marketImage(items[i].IconURL)
		items[i].AuthorAvatarURL = marketImage(items[i].AuthorAvatarURL)
	}
	for i := range collections {
		collections[i].IconURL = marketImage(collections[i].IconURL)
		collections[i].AuthorAvatarURL = marketImage(collections[i].AuthorAvatarURL)
	}
}

func fetchMarketPrefix[T any](limit int, fetch func(page, pageSize int) ([]T, int64, int, error)) ([]T, int64, error) {
	batchSize := min(limit, marketMaxFetchPageSize)
	var items []T
	var total int64
	for page := 1; len(items) < limit; page++ {
		batch, batchTotal, pageSize, err := fetch(page, batchSize)
		if err != nil {
			return nil, 0, err
		}
		total = batchTotal
		if len(batch) == 0 {
			break
		}
		items = append(items, batch...)
		if int64(len(items)) >= total {
			break
		}
		if pageSize > 0 && pageSize < batchSize {
			batchSize = pageSize
		}
	}
	if len(items) > limit {
		items = items[:limit]
	}
	return items, total, nil
}

func mergeMarketPage(plugins []umbra.PublicPlugin, collections []umbra.PublicCollection, start, end int) ([]umbra.PublicPlugin, []umbra.PublicCollection) {
	type entry struct {
		collection bool
		index      int
		updatedAt  string
	}
	merged := make([]entry, 0, len(plugins)+len(collections))
	for i, item := range plugins {
		merged = append(merged, entry{index: i, updatedAt: item.UpdatedAt})
	}
	for i, item := range collections {
		merged = append(merged, entry{collection: true, index: i, updatedAt: item.UpdatedAt})
	}
	slices.SortStableFunc(merged, func(a, b entry) int {
		return CompareMarketUpdated(a.updatedAt, b.updatedAt)
	})
	if start >= len(merged) {
		return nil, nil
	}
	window := merged[start:min(end, len(merged))]
	var pagePlugins []umbra.PublicPlugin
	var pageCollections []umbra.PublicCollection
	for _, e := range window {
		if e.collection {
			pageCollections = append(pageCollections, collections[e.index])
		} else {
			pagePlugins = append(pagePlugins, plugins[e.index])
		}
	}
	return pagePlugins, pageCollections
}

func (m *Manager) ListMarket(ctx context.Context, query MarketQuery) (*MarketPage, error) {
	client, err := m.marketClient()
	if err != nil {
		return nil, err
	}

	// 合集接口没有分类筛选；未指定分页大小时直接透传单页请求。
	if query.Category != "" || query.PageSize <= 0 {
		var packs chan *umbra.CollectionPage
		if query.Category == "" {
			packs = make(chan *umbra.CollectionPage, 1)
			packCtx, cancel := context.WithTimeout(ctx, 5*time.Second)
			defer cancel()
			go func() {
				page, _ := client.ListCollections(packCtx, query)
				packs <- page
			}()
		}
		page, err := client.ListPlugins(ctx, query)
		if err != nil {
			return nil, err
		}
		out := &MarketPage{PluginPage: *page}
		if packs != nil {
			if result := <-packs; result != nil {
				out.Collections, out.CollectionTotal = result.Items, result.Total
			}
		}
		sanitizeMarketImages(out.Items, out.Collections)
		return out, nil
	}

	// 插件与合集在列表页混合按更新时间排序展示，统一按合并后的窗口切分每页条目。
	pageNum := max(1, query.Page)
	pageSize := query.PageSize
	start := (pageNum - 1) * pageSize
	end := start + pageSize

	type collectionResult struct {
		items []umbra.PublicCollection
		total int64
	}
	packs := make(chan collectionResult, 1)
	packCtx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()
	go func() {
		items, total, err := fetchMarketPrefix(end, func(p, ps int) ([]umbra.PublicCollection, int64, int, error) {
			q := query
			q.Page, q.PageSize = p, ps
			res, err := client.ListCollections(packCtx, q)
			if err != nil {
				return nil, 0, 0, err
			}
			return res.Items, res.Total, res.PageSize, nil
		})
		if err != nil {
			packs <- collectionResult{}
			return
		}
		packs <- collectionResult{items: items, total: total}
	}()

	plugins, pluginTotal, err := fetchMarketPrefix(end, func(p, ps int) ([]umbra.PublicPlugin, int64, int, error) {
		q := query
		q.Page, q.PageSize = p, ps
		res, err := client.ListPlugins(ctx, q)
		if err != nil {
			return nil, 0, 0, err
		}
		return res.Items, res.Total, res.PageSize, nil
	})
	if err != nil {
		return nil, err
	}
	colRes := <-packs
	pagePlugins, pageCollections := mergeMarketPage(plugins, colRes.items, start, end)
	sanitizeMarketImages(pagePlugins, pageCollections)
	return &MarketPage{
		PluginPage: umbra.PluginPage{
			Items:    pagePlugins,
			Total:    pluginTotal,
			Page:     pageNum,
			PageSize: pageSize,
		},
		Collections:     pageCollections,
		CollectionTotal: colRes.total,
	}, nil
}

func (m *Manager) GetMarketCollection(ctx context.Context, id string) (*MarketCollection, error) {
	client, err := m.marketClient()
	if err != nil {
		return nil, err
	}
	pack, err := client.GetCollection(ctx, id)
	if err != nil {
		return nil, err
	}
	pack.IconURL = marketImage(pack.IconURL)
	pack.AuthorAvatarURL = marketImage(pack.AuthorAvatarURL)
	for i := range pack.Plugins {
		pack.Plugins[i].IconURL = marketImage(pack.Plugins[i].IconURL)
	}
	return pack, nil
}

func (m *Manager) MarketCategories(ctx context.Context) ([]MarketCategory, error) {
	client, err := m.marketClient()
	if err != nil {
		return nil, err
	}
	return client.Categories(ctx)
}

// GetMarketPlugin 保留完整发布历史，包括与当前宿主不兼容的版本。
func (m *Manager) GetMarketPlugin(ctx context.Context, id string) (*MarketDetail, error) {
	client, err := m.marketClient()
	if err != nil {
		return nil, err
	}
	detail, err := client.GetPlugin(ctx, id)
	if err != nil {
		return nil, err
	}
	detail.IconURL = marketImage(detail.IconURL)
	detail.AuthorAvatarURL = marketImage(detail.AuthorAvatarURL)
	out := &MarketDetail{PublicPluginDetail: *detail}
	rev, err := client.FetchRevocations(ctx)
	if err != nil {
		out.CheckError = err
		return out, nil
	}
	out.selected = rev.SelectVersion(id, detail.Versions, m.marketHost())
	if selected := out.selected; selected != nil {
		out.Compatible = selected.Version.Version
		out.Warning = marketWarningText(selected)
	} else if len(detail.Versions) > 0 {
		out.PlatformUnsupported = !anyVersionSupportsPlatform(detail.Versions, umbra.CurrentMarketPlatform)
	} else {
		out.PlatformUnsupported = !SupportsCurrentPlatform(detail.Platforms)
	}
	return out, nil
}

func marketWarningText(selected *umbra.ResolvedVersion) string {
	if selected.Warning == nil {
		return ""
	}
	if selected.Warning.Reason == "" {
		return selected.Warning.Action
	}
	return selected.Warning.Reason
}

func (m *Manager) PreviewMarket(ctx context.Context, id string) (ZipInstallPreview, error) {
	detail, err := m.GetMarketPlugin(ctx, id)
	if err != nil {
		return ZipInstallPreview{}, err
	}
	if detail.CheckError != nil {
		return ZipInstallPreview{}, detail.CheckError
	}
	if detail.selected == nil {
		if detail.PlatformUnsupported {
			return ZipInstallPreview{}, ErrMarketPlatformUnsupported
		}
		return ZipInstallPreview{}, ErrNoMarketVersion
	}
	preview := m.previewMarketRelease(&detail.PublicPluginDetail, detail.selected)
	if preview.Market == nil {
		return ZipInstallPreview{}, ErrMarketCurrent
	}
	return preview, nil
}

func (m *Manager) previewMarketRelease(detail *umbra.PublicPluginDetail, selected *umbra.ResolvedVersion) ZipInstallPreview {
	id, v := selected.ID, selected.Version
	release := &MarketRelease{selected: *selected, Changelog: v.Changelog, Warning: marketWarningText(selected)}
	manifest := Manifest{ID: id, Version: v.Version, Name: detail.Name, Description: detail.Description,
		Author: detail.Author, License: detail.License, APIVersion: v.APIVersion}
	lang := m.currentLanguage()
	preview := ZipInstallPreview{Manifest: manifest, DisplayName: manifest.DisplayName(lang),
		Description: manifest.DisplayDescription(lang), Market: release}
	m.mu.RLock()
	defer m.mu.RUnlock()
	if mp := m.plugins[id]; mp != nil {
		if !mp.fromMarket || mp.isDev || semver.Compare(ensureV(v.Version), ensureV(mp.manifest.Version)) <= 0 {
			preview.Market = nil
		} else {
			preview.IsUpgrade = true
		}
		preview.ExistingVersion = mp.manifest.Version
	}
	return preview
}

func (m *Manager) InstallMarket(release MarketRelease) (PluginInfo, error) {
	client, err := m.marketClient()
	if err != nil {
		return PluginInfo{}, err
	}
	data := release.archive
	if data == nil {
		data, err = client.DownloadVerified(m.ctx, release.selected)
		if err != nil {
			return PluginInfo{}, err
		}
	} else {
		// 合集下载发生在确认前，安装时与 SDK 的单插件下载一样重新核对吊销记录。
		rev, err := client.FetchRevocations(m.ctx)
		if err != nil {
			return PluginInfo{}, err
		}
		v := release.selected
		if rule := rev.Match(v.ID, v.Version.Version); rule != nil && (rule.Action == "disable" || v.Warning == nil || rule.Reason != v.Warning.Reason) {
			return PluginInfo{}, fmt.Errorf("revocation changed for %s", v.ID)
		}
	}
	dir, err := os.MkdirTemp("", "lunabox-market-*")
	if err != nil {
		return PluginInfo{}, fmt.Errorf("create market staging directory: %w", err)
	}
	defer os.RemoveAll(dir)
	path := filepath.Join(dir, "plugin.zip")
	if err := os.WriteFile(path, data, 0600); err != nil {
		return PluginInfo{}, fmt.Errorf("save verified package: %w", err)
	}
	info, err := m.installZip(path, &release)
	if err != nil {
		return info, err
	}

	// 统计失败时保留安装结果。
	loadID := m.market.installationID
	if loadID == nil {
		loadID = identityutils.LoadOrCreateInstallationID
	}
	if id, err := loadID(); err == nil {
		ctx, cancel := context.WithTimeout(m.ctx, 3*time.Second)
		defer cancel()
		_, _ = client.RecordInstall(ctx, info.ID, info.Version, id)
	}
	return info, nil
}

// 在启动加载完成后与每 24 小时核对一次吊销清单，避免网络延迟阻塞启动。
func (m *Manager) watchRevocations(ctx context.Context) {
	ticker := time.NewTicker(24 * time.Hour)
	defer ticker.Stop()
	for {
		check, cancel := context.WithTimeout(ctx, 20*time.Second)
		_ = m.checkMarket(check, false)
		cancel()
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
		}
	}
}

// CheckMarketUpdates 只为市场插件查询更新。本地安装仅核对吊销清单，跳过开发目录。
func (m *Manager) CheckMarketUpdates(ctx context.Context) error {
	return m.checkMarket(ctx, true)
}

func (m *Manager) checkMarket(ctx context.Context, checkUpdates bool) error {
	installed := make(map[string]string)
	local := make(map[string]string)
	m.mu.RLock()
	for id, mp := range m.plugins {
		if mp.isDev {
			continue
		}
		if checkUpdates && mp.fromMarket {
			installed[id] = mp.manifest.Version
		} else {
			local[id] = mp.manifest.Version
		}
	}
	m.mu.RUnlock()
	if len(installed)+len(local) == 0 {
		return nil
	}
	client, err := m.marketClient()
	if err != nil {
		return err
	}
	updates := make(map[string]umbra.MarketUpdate)
	var updateErr error
	if len(installed) > 0 {
		found, err := client.CheckUpdates(ctx, installed, m.marketHost())
		if err != nil {
			updateErr = err
			for id, v := range installed {
				local[id] = v
			}
		} else {
			updates = found
		}
	}
	// 本地安装仅匹配吊销清单。市场索引暂时不可用时也独立核对这份清单。
	if len(local) > 0 {
		rev, err := client.FetchRevocations(ctx)
		if err != nil {
			return err
		}
		for id, v := range local {
			updates[id] = umbra.MarketUpdate{Installed: v, Revocation: rev.Match(id, v)}
		}
	}
	if err := ctx.Err(); err != nil {
		return err
	}

	var disabled []string
	m.mu.Lock()
	for id, update := range updates {
		mp := m.plugins[id]
		if mp == nil || mp.isDev || mp.manifest.Version != update.Installed {
			continue
		}
		prev := mp.marketStatus()
		mp.market = marketStatus{version: update.Installed}
		if mp.fromMarket && (!checkUpdates || updateErr != nil) {
			mp.market.update = prev.update
		} else if mp.fromMarket && update.Update != nil {
			mp.market.update = update.Update.Version.Version
		}
		if rule := update.Revocation; rule != nil {
			mp.market.reason = rule.Reason
			if mp.market.reason == "" {
				mp.market.reason = rule.Action
			}
			mp.market.blocked = rule.Action == "disable"
			if mp.market.blocked && mp.enabled {
				mp.enabled = false
				disabled = append(disabled, id)
			}
		}
	}
	m.mu.Unlock()
	for _, id := range disabled {
		m.unloadPlugin(id)
	}
	if len(disabled) > 0 {
		m.persistPluginConfig()
	}
	m.notifyState()
	return updateErr
}

type marketStatus struct {
	version, update, reason string
	blocked                 bool
}

func (mp *managedPlugin) marketStatus() marketStatus {
	if mp.isDev || mp.market.version != mp.manifest.Version {
		return marketStatus{}
	}
	return mp.market
}
