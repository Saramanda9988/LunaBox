package metadata

import (
	"context"
	"io"
	enums2 "lunabox/backend/common/enums"
	"lunabox/backend/models"
	"lunabox/backend/utils/httputils"
	"lunabox/backend/utils/proxyutils"
	"math"
	"net/http"
	"strings"
	"time"

	"github.com/labstack/gommon/log"
)

// TagItem 表示从数据源拉取的单个 tag
type TagItem struct {
	Name      string
	Source    string  // 'bangumi' | 'vndb' | 'ymgal' | 'steam' | 'hikarinagi'
	Weight    float64 // 归一化权重
	IsSpoiler bool
}

// MetadataResult 包含游戏元数据和 tag 列表
type MetadataResult struct {
	Game models.Game
	Tags []TagItem
}

// SearchListItem 是单源列表搜索返回的一条轻量候选（不逐条拉详情，不截断成单条）。
// 对于搜索接口本身就返回完整元数据的源，Full 会携带完整结果以便选中时直接复用。
type SearchListItem struct {
	Source      enums2.SourceType
	SourceID    string
	Name        string
	SubName     string
	Company     string
	ReleaseDate string
	CoverURL    string
	Full        *MetadataResult
}

// Getter 获取元数据。
type Getter interface {
	FetchMetadata(id string, token string) (MetadataResult, error)
	FetchMetadataByName(name string, token string) (MetadataResult, error)
}

// CandidateGetter 可选实现：数据源支持返回名称搜索中的多个同名候选时使用。
type CandidateGetter interface {
	FetchMetadataCandidatesByName(name string, token string) ([]MetadataResult, error)
}

// ListSearcher 可选实现：数据源支持按名称返回单源搜索的全部候选列表。
type ListSearcher interface {
	SearchMetadataList(name string, token string, limit int) ([]SearchListItem, error)
}

// CandidateListGetter 可选实现：在一次名称搜索请求中同时返回候选卡片详情与完整轻量列表，
// 供“浏览全部结果”直接继承首次搜索结果而无需重复请求。
// 若搜索成功但无命中，返回 (nil, []SearchListItem{}, nil)；仅在搜索本身失败时返回 error。
type CandidateListGetter interface {
	FetchMetadataCandidatesWithList(name string, token string, listLimit int) ([]MetadataResult, []SearchListItem, error)
}

// BatchGetter 可选实现：数据源支持按 ID 批量拉取详情时使用。
type BatchGetter interface {
	FetchMetadataBatch(ids []string, token string) (map[string]MetadataResult, error)
}

const metadataHTTPTimeout = 10 * time.Second
const defaultMetadataTagLimit = 10
const metadataSearchCandidateLimit = 5
const defaultMetadataSearchListLimit = 25
const maxMetadataSearchListLimit = 50

func clampSearchListLimit(limit int) int {
	if limit <= 0 {
		return defaultMetadataSearchListLimit
	}
	if limit > maxMetadataSearchListLimit {
		return maxMetadataSearchListLimit
	}
	return limit
}

func distinctSubName(displayName string, candidate string) string {
	candidate = strings.TrimSpace(candidate)
	if candidate == "" || strings.EqualFold(strings.TrimSpace(displayName), candidate) {
		return ""
	}
	return candidate
}

// FetchMetadataCandidatesByName 返回数据源的同名候选；旧数据源仍以单个结果兼容。
func FetchMetadataCandidatesByName(getter Getter, name string, token string) ([]MetadataResult, error) {
	if candidateGetter, ok := getter.(CandidateGetter); ok {
		return candidateGetter.FetchMetadataCandidatesByName(name, token)
	}

	result, err := getter.FetchMetadataByName(name, token)
	if err != nil {
		return nil, err
	}
	return []MetadataResult{result}, nil
}

// exactMetadataCandidateIndexes 比较搜索结果前五项的名称及别名。
func exactMetadataCandidateIndexes(query string, candidateNames [][]string) []int {
	queryKey := normalizeMetadataSearchName(query)
	if queryKey == "" {
		return nil
	}

	limit := len(candidateNames)
	if limit > metadataSearchCandidateLimit {
		limit = metadataSearchCandidateLimit
	}
	indexes := make([]int, 0, limit)
	for index := 0; index < limit; index++ {
		for _, name := range candidateNames[index] {
			if normalizeMetadataSearchName(name) == queryKey {
				indexes = append(indexes, index)
				break
			}
		}
	}
	return indexes
}

func normalizeMetadataSearchName(name string) string {
	return strings.Join(strings.Fields(strings.ToLower(strings.TrimSpace(name))), " ")
}

const (
	hikarinagiBangumiImageProxyBaseURL = "https://imagesp.yurari.moe/bangumi/"
	hikarinagiVNDBImageProxyBaseURL    = "https://imagesp.yurari.moe/vndb/"
)

type getterConfig struct {
	ctx                   context.Context
	client                *http.Client
	tagLimit              int
	hasTagLimit           bool
	erogameScapeBaseURL   string
	bangumiCoverSource    enums2.MetadataCoverSource
	vndbCoverSource       enums2.MetadataCoverSource
	steamCoverOrientation enums2.SteamCoverOrientation
}

type GetterOption func(*getterConfig)

func WithHTTPClient(client *http.Client) GetterOption {
	return func(config *getterConfig) {
		if client != nil {
			config.client = client
		}
	}
}

func WithProxy(mode string, manualURL string) GetterOption {
	return func(config *getterConfig) {
		client, _, err := httputils.NewClient(httputils.ClientOptions{
			Timeout:   metadataHTTPTimeout,
			ProxyMode: mode,
			ProxyURL:  manualURL,
		})
		if err != nil {
			log.Warnf("failed to create metadata HTTP client with proxy: %v", err)
			return
		}
		config.client = client
	}
}

func WithProxyConfig(proxyConfig proxyutils.ProxyConfigProvider) GetterOption {
	return func(config *getterConfig) {
		client, _, err := httputils.NewClient(httputils.ClientOptions{
			Timeout:     metadataHTTPTimeout,
			ProxyConfig: proxyConfig,
		})
		if err != nil {
			log.Warnf("failed to create metadata HTTP client with proxy config: %v", err)
			return
		}
		config.client = client
	}
}

// WithContext 让数据源的请求（包括限流等待）随 ctx 取消；不设置时不会被取消。
func WithContext(ctx context.Context) GetterOption {
	return func(config *getterConfig) {
		config.ctx = ctx
	}
}

// metadataContext 是请求使用的 ctx；直接构造的 getter 没有 ctx 时不取消。
func metadataContext(ctx context.Context) context.Context {
	if ctx == nil {
		return context.Background()
	}
	return ctx
}

func WithTagLimit(limit int) GetterOption {
	return func(config *getterConfig) {
		if limit < -1 {
			limit = -1
		}
		config.tagLimit = limit
		config.hasTagLimit = true
	}
}

func WithErogameScapeBaseURL(baseURL string) GetterOption {
	return func(config *getterConfig) {
		config.erogameScapeBaseURL = strings.TrimRight(strings.TrimSpace(baseURL), "/")
	}
}

func WithSteamCoverOrientation(orientation enums2.SteamCoverOrientation) GetterOption {
	return func(config *getterConfig) {
		config.steamCoverOrientation = orientation
	}
}

func WithBangumiCoverSource(source enums2.MetadataCoverSource) GetterOption {
	return func(config *getterConfig) {
		config.bangumiCoverSource = source
	}
}

func WithVNDBCoverSource(source enums2.MetadataCoverSource) GetterOption {
	return func(config *getterConfig) {
		config.vndbCoverSource = source
	}
}

func newMetadataClient() *http.Client {
	client, _, err := httputils.NewClient(httputils.ClientOptions{Timeout: metadataHTTPTimeout})
	if err != nil {
		log.Warnf("failed to create metadata HTTP client with system proxy: %v", err)
		return &http.Client{Timeout: metadataHTTPTimeout}
	}
	return client
}

func newGetterConfig(options []GetterOption) getterConfig {
	config := getterConfig{
		bangumiCoverSource:    enums2.MetadataCoverSourceOriginal,
		vndbCoverSource:       enums2.MetadataCoverSourceOriginal,
		steamCoverOrientation: enums2.SteamCoverOrientationPortrait,
	}
	for _, option := range options {
		if option != nil {
			option(&config)
		}
	}
	if config.client == nil {
		config.client = newMetadataClient()
	}
	if !config.hasTagLimit {
		config.tagLimit = defaultMetadataTagLimit
	}
	return config
}

func resolveMetadataCoverURL(source enums2.SourceType, coverSource enums2.MetadataCoverSource, originalURL string) string {
	originalURL = strings.TrimSpace(originalURL)
	if originalURL == "" || coverSource != enums2.MetadataCoverSourceHikarinagi {
		return originalURL
	}

	baseURL := ""
	switch source {
	case enums2.Bangumi:
		baseURL = hikarinagiBangumiImageProxyBaseURL
	case enums2.VNDB:
		baseURL = hikarinagiVNDBImageProxyBaseURL
	default:
		return originalURL
	}
	if strings.HasPrefix(originalURL, baseURL) {
		return originalURL
	}
	return baseURL + originalURL
}

func tagItemsCapacity(total int, limit int) int {
	if limit == 0 {
		return 0
	}
	if limit > 0 && limit < total {
		return limit
	}
	return total
}

func hasReachedTagLimit(count int, limit int) bool {
	return limit > 0 && count >= limit
}

func closeResponseBody(body io.ReadCloser) {
	if err := body.Close(); err != nil {
		log.Warnf("Error closing response body: %v", err)
	}
}

func normalizeTenPointRating(raw float64) float64 {
	if raw <= 0 || math.IsNaN(raw) || math.IsInf(raw, 0) {
		return 0
	}

	score := raw
	// 某些来源可能返回 100 分制
	if score > 10 && score <= 100 {
		score = score / 10
	}

	if score < 0 {
		score = 0
	}
	if score > 10 {
		score = 10
	}

	// 保留 2 位小数
	return math.Round(score*100) / 100
}

func normalizeMetadataAliases(displayName string, groups ...[]string) []string {
	aliases := make([]string, 0)
	seen := make(map[string]struct{})
	displayKey := strings.ToLower(strings.TrimSpace(displayName))
	if displayKey != "" {
		seen[displayKey] = struct{}{}
	}

	for _, group := range groups {
		for _, value := range group {
			alias := strings.TrimSpace(value)
			if alias == "" {
				continue
			}
			key := strings.ToLower(alias)
			if _, exists := seen[key]; exists {
				continue
			}
			seen[key] = struct{}{}
			aliases = append(aliases, alias)
		}
	}
	return aliases
}
