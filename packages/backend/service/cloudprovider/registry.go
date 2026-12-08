package cloudprovider

import (
	"slices"
	"strings"
	"sync"
	"unicode"

	"lunabox/backend/appconf"
)

// ExternalProviderMeta 描述由插件注册的云存储提供商元信息（供设置页下拉框与配置面板展示）。
type ExternalProviderMeta struct {
	ID                     string            `json:"id"`
	PluginID               string            `json:"plugin_id"`
	LocalID                string            `json:"local_id"`
	Name                   string            `json:"name"`
	Names                  map[string]string `json:"names,omitempty"`
	Description            string            `json:"description,omitempty"`
	Descriptions           map[string]string `json:"descriptions,omitempty"`
	RequiresBackupPassword bool              `json:"requires_backup_password"`
	Concurrency            int               `json:"concurrency,omitempty"`
}

// ExternalProvider 是插件云存储提供商需要实现的扩展接口。
// IsConfigured 必须是非阻塞的 O(1) 内存读取，以便界面线程在每帧渲染时安全调用。
type ExternalProvider interface {
	CloudStorageProvider
	Meta() ExternalProviderMeta
	IsConfigured(config *appconf.AppConfig) bool
	// StorageProvider 返回实际交给同步流程使用的 CloudStorageProvider；
	// 当插件未声明 uploadFiles 时，返回值不应实现 BatchUploadProvider，以便回退到并发单文件上传。
	StorageProvider() CloudStorageProvider
}

type externalEntry struct {
	id  string
	ext ExternalProvider
}

var (
	externalMu        sync.RWMutex
	externalProviders []externalEntry
)

// IsValidPluginProvider 校验插件云存储 ID 是否符合 "plugin:<pluginId>/<localId>" 格式。
func IsValidPluginProvider(id string) bool {
	rest, ok := strings.CutPrefix(id, "plugin:")
	if !ok {
		return false
	}
	pluginID, localID, ok := strings.Cut(rest, "/")
	if !ok || pluginID == "" || localID == "" || strings.Contains(localID, "/") {
		return false
	}
	hasSpace := func(s string) bool {
		return strings.IndexFunc(s, unicode.IsSpace) >= 0
	}
	return !hasSpace(pluginID) && !hasSpace(localID)
}

// RegisterExternal 注册一个插件云存储提供商，返回幂等的撤销函数。
func RegisterExternal(id string, ext ExternalProvider) func() {
	if ext == nil || !IsValidPluginProvider(id) {
		return func() {}
	}
	externalMu.Lock()
	if i := slices.IndexFunc(externalProviders, func(e externalEntry) bool { return e.id == id }); i >= 0 {
		externalProviders[i].ext = ext
	} else {
		externalProviders = append(externalProviders, externalEntry{id: id, ext: ext})
	}
	externalMu.Unlock()

	var once sync.Once
	return func() {
		once.Do(func() {
			externalMu.Lock()
			if i := slices.IndexFunc(externalProviders, func(e externalEntry) bool { return e.id == id && e.ext == ext }); i >= 0 {
				externalProviders = slices.Delete(externalProviders, i, i+1)
			}
			externalMu.Unlock()
		})
	}
}

// GetExternal 按完整提供商 ID 查询已注册的插件云存储提供商。
func GetExternal(id string) (ExternalProvider, bool) {
	externalMu.RLock()
	defer externalMu.RUnlock()
	for _, e := range externalProviders {
		if e.id == id {
			return e.ext, true
		}
	}
	return nil, false
}

// ListExternal 返回所有已注册的插件云存储提供商元信息快照。
func ListExternal() []ExternalProviderMeta {
	externalMu.RLock()
	defer externalMu.RUnlock()
	out := make([]ExternalProviderMeta, 0, len(externalProviders))
	for _, e := range externalProviders {
		out = append(out, e.ext.Meta())
	}
	return out
}
