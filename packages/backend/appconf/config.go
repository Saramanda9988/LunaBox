package appconf

import (
	"bytes"
	"encoding/json"
	"fmt"
	"log"
	enums2 "lunabox/backend/common/enums"
	"lunabox/backend/utils"
	"lunabox/backend/utils/apputils"
	"lunabox/backend/utils/metadata"
	"lunabox/backend/utils/proxyutils"
	"os"
	"path/filepath"
	"strings"
	"sync"

	"github.com/natefinch/atomic"
)

const configBackupSuffix = ".bak"

// configFileMu serializes configuration snapshots within this process. The
// atomic package also protects the replace operation across processes.
var configFileMu sync.Mutex

var defaultMetadataSources = []string{
	string(enums2.Bangumi),
	string(enums2.VNDB),
	string(enums2.Hikarinagi),
	string(enums2.Steam),
}

var allowedMetadataSourceSet = map[string]struct{}{
	string(enums2.Bangumi):      {},
	string(enums2.VNDB):         {},
	string(enums2.Ymgal):        {},
	string(enums2.Steam):        {},
	string(enums2.DLsite):       {},
	string(enums2.TouchGal):     {},
	string(enums2.Hikarinagi):   {},
	string(enums2.Kungal):       {},
	string(enums2.ErogameScape): {},
}

const legacyOneDriveDefaultClientID = "26fcab6e-41ea-49ff-8ec9-063983cae3ef"

const DefaultMCPPort = 39200
const DefaultScrapedTagLimit = 10
const DefaultHomeGameCarouselIntervalSec = 6
const MinHomeGameCarouselIntervalSec = 4
const DefaultProcessDetectionTimeoutSec = 60
const MinProcessDetectionTimeoutSec = 60
const MaxProcessDetectionTimeoutSec = 600
const DefaultBatchImportScanPreset = "scan_parent"
const MaxBatchImportHierarchyDepth = 5
const DefaultGameCardLayout = "portrait"
const DefaultUmbraBaseURL = "https://umbrae.cc"
const DefaultErogameScapeBaseURL = metadata.DefaultErogameScapeBaseURL
const ScheduledDBBackupModeInterval = "interval"
const ScheduledDBBackupModeDaily = "daily"
const DefaultScheduledDBBackupIntervalMinutes = 60
const MinScheduledDBBackupIntervalMinutes = 15
const MaxScheduledDBBackupIntervalMinutes = 10080
const DefaultScheduledDBBackupTime = "03:00"
const DefaultLocalDBBackupRetention = 5

// AppConfig 应用配置结构体
type AppConfig struct {
	BangumiAccessToken            string                       `json:"access_token,omitempty"`
	BangumiRefreshToken           string                       `json:"bangumi_refresh_token,omitempty"`
	BangumiTokenExpiresAt         string                       `json:"bangumi_token_expires_at,omitempty"`
	BangumiAuthorizedUserID       string                       `json:"bangumi_authorized_user_id,omitempty"`
	BangumiAuthorizedUsername     string                       `json:"bangumi_authorized_username,omitempty"`
	BangumiAuthorizedAvatarURL    string                       `json:"bangumi_authorized_avatar_url,omitempty"`
	BangumiAuthError              string                       `json:"bangumi_auth_error,omitempty"`
	BangumiStatusPushEnabled      *bool                        `json:"bangumi_status_push_enabled,omitempty"`
	HikarinagiAccessToken         string                       `json:"hikarinagi_access_token,omitempty"`
	HikarinagiRefreshToken        string                       `json:"hikarinagi_refresh_token,omitempty"`
	HikarinagiTokenExpiresAt      string                       `json:"hikarinagi_token_expires_at,omitempty"`
	HikarinagiAuthorizedUserID    string                       `json:"hikarinagi_authorized_user_id,omitempty"`
	HikarinagiAuthorizedUsername  string                       `json:"hikarinagi_authorized_username,omitempty"`
	HikarinagiAuthorizedAvatarURL string                       `json:"hikarinagi_authorized_avatar_url,omitempty"`
	HikarinagiAuthError           string                       `json:"hikarinagi_auth_error,omitempty"`
	HikarinagiStatusPushEnabled   *bool                        `json:"hikarinagi_status_push_enabled,omitempty"`
	KungalAccessToken             string                       `json:"kungal_access_token,omitempty"`
	KungalRefreshToken            string                       `json:"kungal_refresh_token,omitempty"`
	KungalTokenExpiresAt          string                       `json:"kungal_token_expires_at,omitempty"`
	KungalAuthorizedUserID        string                       `json:"kungal_authorized_user_id,omitempty"`
	KungalAuthorizedUsername      string                       `json:"kungal_authorized_username,omitempty"`
	KungalAuthorizedAvatarURL     string                       `json:"kungal_authorized_avatar_url,omitempty"`
	KungalAuthError               string                       `json:"kungal_auth_error,omitempty"`
	KungalStatusPushEnabled       *bool                        `json:"kungal_status_push_enabled,omitempty"`
	VNDBAccessToken               string                       `json:"vndb_access_token,omitempty"`
	ErogameScapeBaseURL           string                       `json:"erogamescape_base_url,omitempty"`         // ErogameScape 站点地址
	MetadataSources               []string                     `json:"metadata_sources,omitempty"`              // 元数据拉取来源列表（bangumi/vndb/ymgal/steam/dlsite/touchgal/hikarinagi/erogamescape）
	AllowDuplicateMetadataImport  bool                         `json:"allow_duplicate_metadata_import"`         // 批量/外部导入时允许相同 source_type + source_id
	BangumiCoverSource            enums2.MetadataCoverSource   `json:"bangumi_cover_source,omitempty"`          // Bangumi 封面来源
	VNDBCoverSource               enums2.MetadataCoverSource   `json:"vndb_cover_source,omitempty"`             // VNDB 封面来源
	MetadataStrategy              *MetadataStrategy            `json:"metadata_strategy,omitempty"`             // 高级组合策略（基底来源与各字段来源）
	MetadataRefreshUseStrategy    bool                         `json:"metadata_refresh_use_strategy,omitempty"` // 更新元数据时套用高级组合策略（与导入时的开关分开）
	SteamCoverOrientation         enums2.SteamCoverOrientation `json:"steam_cover_orientation,omitempty"`       // Steam 封面方向
	Theme                         string                       `json:"theme"`                                   // light or dark
	Language                      string                       `json:"language"`                                // zh, en, etc.
	SidebarOpen                   bool                         `json:"sidebar_open"`                            // 侧边栏是否展开
	SidebarWidth                  int                          `json:"sidebar_width,omitempty"`                 // 侧边栏展开时的宽度（DIP），0 为默认宽度
	HideTopBar                    bool                         `json:"hide_top_bar"`                            // 隐藏顶部标题栏，窗口控制按钮浮于右上角
	CloseToTray                   bool                         `json:"close_to_tray"`                           // 关闭时最小化到托盘
	// AI 配置
	AIProvider     string `json:"ai_provider,omitempty"`      // openai, deepseek, etc.
	AIBaseURL      string `json:"ai_base_url,omitempty"`      // API base URL
	AIAPIKey       string `json:"ai_api_key,omitempty"`       // API key
	AIModel        string `json:"ai_model,omitempty"`         // model name
	AISystemPrompt string `json:"ai_system_prompt,omitempty"` // AI 系统提示语
	// AI 高级配置（防剧透 / WebSearch / 上下文）
	AISpoilerLevel      string `json:"ai_spoiler_level,omitempty"`  // none | mild | full，全局防剧透默认等级
	AIWebSearchEnabled  bool   `json:"ai_web_search"`               // 是否启用 WebSearch 工具调用
	AIContextWindowSize int    `json:"ai_context_window,omitempty"` // 送入的历史 session 数量上限（0=默认10）
	TavilyAPIKey        string `json:"tavily_api_key,omitempty"`    // Tavily Search API Key（WebSearch）
	MCPEnabled          bool   `json:"mcp_enabled"`                 // 是否启用 GUI 内嵌 MCP HTTP 服务
	MCPPort             int    `json:"mcp_port,omitempty"`          // MCP HTTP 服务监听端口（仅绑定 127.0.0.1）
	// 云备份配置
	CloudBackupEnabled   bool   `json:"cloud_backup_enabled"`             // 是否启用云备份
	CloudBackupProvider  string `json:"cloud_backup_provider,omitempty"`  // 云备份提供商: s3, onedrive, umbra, webdav
	BackupPassword       string `json:"backup_password,omitempty"`        // 备份密码（用于生成 user-id 和加密）
	BackupUserID         string `json:"backup_user_id,omitempty"`         // 云端用户标识（由备份密码 hash 生成）
	CloudSyncEnabled     bool   `json:"cloud_sync_enabled"`               // 是否启用云同步
	AutoCloudSyncEnabled bool   `json:"auto_cloud_sync_enabled"`          // 是否启用自动云同步（启动时 + 定时）
	CloudSyncIntervalSec int    `json:"cloud_sync_interval_sec"`          // 定时全量同步间隔（秒）
	LastCloudSyncTime    string `json:"last_cloud_sync_time,omitempty"`   // 上次云同步时间
	LastCloudSyncStatus  string `json:"last_cloud_sync_status,omitempty"` // 上次云同步状态: idle/syncing/success/failed
	LastCloudSyncError   string `json:"last_cloud_sync_error,omitempty"`  // 上次云同步错误
	S3Endpoint           string `json:"s3_endpoint,omitempty"`            // S3 兼容端点
	S3Region             string `json:"s3_region,omitempty"`              // S3 区域
	S3Bucket             string `json:"s3_bucket,omitempty"`              // S3 存储桶
	S3AccessKey          string `json:"s3_access_key,omitempty"`          // S3 Access Key
	S3SecretKey          string `json:"s3_secret_key,omitempty"`          // S3 Secret Key
	CloudBackupRetention int    `json:"cloud_backup_retention,omitempty"` // 云端每个游戏保留的存档备份数量

	CloudDBBackupRetention int `json:"cloud_db_backup_retention,omitempty"` // 云端保留的数据库备份数量
	// OneDrive OAuth 配置
	OneDriveClientID     string `json:"onedrive_client_id,omitempty"`     // OneDrive Client ID
	OneDriveRefreshToken string `json:"onedrive_refresh_token,omitempty"` // OneDrive Refresh Token（OAuth 授权后获得）
	// WebDAV 配置
	WebDAVURL      string `json:"webdav_url,omitempty"`      // WebDAV 服务地址（可含子路径）
	WebDAVUsername string `json:"webdav_username,omitempty"` // WebDAV 用户名
	WebDAVPassword string `json:"webdav_password,omitempty"` // WebDAV 密码
	// Umbra OAuth 配置（token 与设备密钥由 DPAPI 加密存储，不写入配置文件）
	UmbraBaseURL       string `json:"umbra_base_url,omitempty"`      // Umbra 服务地址
	UmbraAuthenticated bool   `json:"umbra_authenticated,omitempty"` // 是否已完成 OAuth 与设备注册
	// 数据库备份
	LastDBBackupTime   string `json:"last_db_backup_time,omitempty"`   // 上次数据库备份时间
	PendingDBRestore   string `json:"pending_db_restore,omitempty"`    // 待恢复的数据库备份路径（重启后执行）
	LastFullBackupTime string `json:"last_full_backup_time,omitempty"` // 上次全量数据备份时间
	PendingFullRestore string `json:"pending_full_restore,omitempty"`  // 待恢复的全量数据备份路径（重启后执行）
	// 自动备份配置
	AutoBackupDB          bool `json:"auto_backup_db"`                 // 退出时自动备份数据库
	AutoBackupGameSave    bool `json:"auto_backup_game_save"`          // 游戏退出时自动备份存档
	AutoUploadToCloud     bool `json:"auto_upload_to_cloud,omitempty"` // 已弃用，保留用于配置迁移
	AutoUploadDBToCloud   bool `json:"auto_upload_db_to_cloud"`        // 自动上传数据库备份到云端
	AutoUploadSaveToCloud bool `json:"auto_upload_game_save_to_cloud"` // 自动上传游戏存档备份到云端

	AutoRestoreCloudSave             bool   `json:"auto_restore_cloud_save_before_launch"` // 启动游戏前自动恢复较新的云端存档
	ScheduledDBBackupEnabled         bool   `json:"scheduled_db_backup_enabled"`           // 是否启用定时数据库备份
	ScheduledDBBackupMode            string `json:"scheduled_db_backup_mode,omitempty"`    // interval / daily
	ScheduledDBBackupIntervalMinutes int    `json:"scheduled_db_backup_interval_minutes"`  // 固定间隔分钟数
	ScheduledDBBackupTime            string `json:"scheduled_db_backup_time,omitempty"`    // 每日备份时间 HH:mm
	// 备份保留策略
	LocalBackupRetention   int `json:"local_backup_retention"`    // 本地游戏备份保留数量
	LocalDBBackupRetention int `json:"local_db_backup_retention"` // 本地数据库备份保留数量
	// 窗口尺寸记忆
	WindowWidth      int     `json:"window_width"`       // 窗口宽度
	WindowHeight     int     `json:"window_height"`      // 窗口高度
	WindowMaximised  bool    `json:"window_maximised"`   // 窗口是否最大化
	WindowZoomFactor float64 `json:"window_zoom_factor"` // 应用界面缩放倍率
	// WindowMaterial 是上次运行时主题插件请求的侧边栏材质（"acrylic" | "mica"，空为不使用）。
	// Windows 的窗口只有创建时带上材质，之后才能开关它，所以启动时按这里创建主窗口。
	WindowMaterial    string `json:"window_material,omitempty"`
	IsolateFilePicker bool   `json:"isolate_file_picker"` // Windows 文件选择兼容模式
	LaunchAtLogin     bool   `json:"launch_at_login"`     // Windows 登录后自动启动应用
	// 活跃时间追踪配置
	RecordActiveTimeOnly       bool `json:"record_active_time_only"`       // 仅记录活跃游玩时长（窗口在前台时）
	PauseActiveTimeWhenIdle    bool `json:"pause_active_time_when_idle"`   // 仅记录活跃时长时，长时间无输入也暂停计时
	MuteGameInBackground       bool `json:"mute_game_in_background"`       // 游戏窗口进入后台时静音
	ProcessDetectionTimeoutSec int  `json:"process_detection_timeout_sec"` // 启动后检测实际游戏进程的最长等待时间
	// DetectExternalLaunches 开启时，LunaBox 运行期间（包括最小化到托盘）定期检查库中游戏是否被其他方式启动
	// （Steam、其他启动器、快捷方式），发现后自动记录游玩时长。
	DetectExternalLaunches bool `json:"detect_external_launches"`
	// 自动更新配置
	CheckUpdateOnStartup bool   `json:"check_update_on_startup"`     // 启动时自动检查更新
	UpdateCheckURL       string `json:"update_check_url,omitempty"`  // 自定义更新检查 URL
	LastUpdateCheck      string `json:"last_update_check,omitempty"` // 上次更新检查时间
	SkipVersion          string `json:"skip_version,omitempty"`      // 跳过的版本号（用户选择忽略的更新）
	// 背景图配置
	BackgroundImage             string  `json:"background_image,omitempty"`      // 自定义背景图路径
	BackgroundBlur              int     `json:"background_blur"`                 // 背景模糊度 (0-20)
	BackgroundOpacity           float64 `json:"background_opacity"`              // 背景不透明度 (0-1)
	BackgroundEnabled           bool    `json:"background_enabled"`              // 是否启用自定义背景
	BackgroundHideGameCover     bool    `json:"background_hide_game_cover"`      // 启用自定义背景时隐藏首页游戏封面
	BackgroundHideGameHeroCover bool    `json:"background_hide_game_hero_cover"` // 启用自定义背景时隐藏首页游戏封面大图
	BackgroundIsLight           bool    `json:"background_is_light"`             // 记录自定义背景是不是浅色调
	HomeGameCarouselEnabled     bool    `json:"home_game_carousel_enabled"`      // 首页游戏封面是否自动轮播
	HomeGameCarouselIntervalSec int     `json:"home_game_carousel_interval_sec"` // 首页游戏封面轮播间隔（秒）
	// Locale Emulator 和 Magpie 配置
	LocaleEmulatorPath       string `json:"locale_emulator_path,omitempty"`  // Locale Emulator 可执行文件路径
	MagpiePath               string `json:"magpie_path,omitempty"`           // Magpie 可执行文件路径
	DefaultUseLocaleEmulator bool   `json:"default_use_locale_emulator"`     // 新添加的游戏默认启用 Locale Emulator
	DefaultUseMagpie         bool   `json:"default_use_magpie"`              // 新添加的游戏默认启用 Magpie
	WineRunnerPath           string `json:"wine_runner_path,omitempty"`      // macOS/Linux Wine 可执行文件路径
	WinePrefix               string `json:"wine_prefix,omitempty"`           // macOS/Linux 默认 WINEPREFIX 或 Proton prefix
	WinetricksPath           string `json:"winetricks_path,omitempty"`       // Linux winetricks 可执行文件路径
	ProtontricksPath         string `json:"protontricks_path,omitempty"`     // Linux protontricks 可执行文件路径
	CrossOverRunnerPath      string `json:"crossover_runner_path,omitempty"` // macOS CrossOver bundle 内的 wine 可执行文件路径
	CrossOverBottle          string `json:"crossover_bottle,omitempty"`      // macOS 默认 CrossOver bottle 名
	// 时区配置
	TimeZone string `json:"time_zone,omitempty"` // 数据库使用的 IANA 时区名称（如 "Asia/Shanghai"）
	// 游戏库路径配置
	GameLibraryPath string `json:"game_library_path,omitempty"` // 游戏库主目录（下载的游戏将解压到此）
	// 批量导入偏好
	BatchImportScanPreset      string `json:"batch_import_scan_preset,omitempty"`      // 批量导入扫描预设
	BatchImportHierarchyDepth  int    `json:"batch_import_hierarchy_depth"`            // 批量导入按目录导入层级
	BatchImportPreferredSource string `json:"batch_import_preferred_source,omitempty"` // 已不再使用：旧版的必选数据源，迁移为 MetadataStrategy.Base
	BatchImportLastDirectory   string `json:"batch_import_last_directory,omitempty"`   // 批量导入目录选择器上次打开的目录
	// 网络代理配置
	NetworkProxyMode string `json:"network_proxy_mode,omitempty"` // 全局网络代理模式：system / manual / direct
	NetworkProxyURL  string `json:"network_proxy_url,omitempty"`  // 全局手动代理 URL
	// Tag 配置
	ShowNSFWTags         bool `json:"show_nsfw_tags"`         // 是否在详情页展示 NSFW tag，默认 false
	EnableTagTranslation bool `json:"enable_tag_translation"` // 是否显示 VNDB tag 中文翻译，默认 true
	ShowTagOriginalName  bool `json:"show_tag_original_name"` // 翻译后的 tag 是否在译名后用括号显示原名，默认 true
	ScrapedTagLimit      int  `json:"scraped_tag_limit"`      // 刮削 tag 数量上限，-1 表示不限制，0 表示不刮削 tag
	// 更新元数据时是否用本次来源的 tag 替换全部自动获取的 tag（删除其他来源的），默认 false 只替换同一来源的
	ReplaceTagsOnMetadataUpdate bool `json:"replace_tags_on_metadata_update"`
	// 游戏卡片显示
	GameCardLayout        string `json:"game_card_layout,omitempty"` // 游戏库卡片布局：portrait / landscape
	ShowSortFieldOnCover  bool   `json:"show_sort_field_on_cover"`   // 是否在游戏卡片封面底部展示当前排序字段对应的值
	BlurNSFWGameCovers    bool   `json:"blur_nsfw_game_covers"`      // 是否模糊 NSFW 游戏封面
	ShowGameInstallStatus bool   `json:"show_game_install_status"`   // 是否在游戏卡片上显示本地安装状态，默认 true
	// 插件配置
	Plugins             []PluginEntry `json:"plugins,omitempty"`          // 顺序 = 钩子执行顺序
	PluginDevPaths      []string      `json:"plugin_dev_paths,omitempty"` // 开发中的插件目录，直接从源目录加载
	PluginDeveloperMode bool          `json:"plugin_developer_mode"`      // 是否开启插件开发者模式，默认 false
}

const PluginSourceMarket = "market"

// PluginEntry 记录插件的启用状态、安装来源与执行顺序。旧配置缺少来源时视为本地安装。
type PluginEntry struct {
	Source  string `json:"source,omitempty"`
	ID      string `json:"id"`
	Enabled bool   `json:"enabled"`
}

// getConfigPath 获取配置文件路径
func getConfigPath() (string, error) {
	configDir, err := apputils.GetConfigDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(configDir, "appconf.json"), nil
}

func LoadConfig() (*AppConfig, error) {
	config := &AppConfig{
		BangumiAccessToken:            "",
		BangumiRefreshToken:           "",
		BangumiTokenExpiresAt:         "",
		BangumiAuthorizedUserID:       "",
		BangumiAuthorizedUsername:     "",
		BangumiAuthorizedAvatarURL:    "",
		BangumiAuthError:              "",
		BangumiStatusPushEnabled:      boolPtr(true),
		HikarinagiAccessToken:         "",
		HikarinagiRefreshToken:        "",
		HikarinagiTokenExpiresAt:      "",
		HikarinagiAuthorizedUserID:    "",
		HikarinagiAuthorizedUsername:  "",
		HikarinagiAuthorizedAvatarURL: "",
		HikarinagiAuthError:           "",
		HikarinagiStatusPushEnabled:   boolPtr(true),
		KungalStatusPushEnabled:       boolPtr(true),
		VNDBAccessToken:               "",
		ErogameScapeBaseURL:           DefaultErogameScapeBaseURL,
		MetadataSources:               cloneStringSlice(defaultMetadataSources),
		AllowDuplicateMetadataImport:  false,
		BangumiCoverSource:            enums2.MetadataCoverSourceHikarinagi,
		VNDBCoverSource:               enums2.MetadataCoverSourceHikarinagi,
		SteamCoverOrientation:         enums2.SteamCoverOrientationPortrait,
		Theme:                         "light",
		Language:                      "zh-CN",
		SidebarOpen:                   true,
		HideTopBar:                    false,
		CloseToTray:                   false,
		AIProvider:                    "",
		AIBaseURL:                     "",
		AIAPIKey:                      "",
		AIModel:                       "",
		AISystemPrompt:                string(enums2.DefaultSystemPrompt),
		MCPEnabled:                    false,
		MCPPort:                       DefaultMCPPort,
		CloudBackupEnabled:            false,
		CloudBackupProvider:           "umbra",
		BackupPassword:                "",
		BackupUserID:                  "",
		CloudSyncEnabled:              false,
		AutoCloudSyncEnabled:          false,
		CloudSyncIntervalSec:          60,
		LastCloudSyncTime:             "",
		LastCloudSyncStatus:           "idle",
		LastCloudSyncError:            "",
		S3Endpoint:                    "",
		TimeZone:                      "",
		S3Region:                      "",
		S3Bucket:                      "",
		S3AccessKey:                   "",
		S3SecretKey:                   "",
		CloudBackupRetention:          5,
		OneDriveClientID:              "",
		OneDriveRefreshToken:          "",
		WebDAVURL:                     "",
		WebDAVUsername:                "",
		WebDAVPassword:                "",
		UmbraBaseURL:                  DefaultUmbraBaseURL,
		UmbraAuthenticated:            false,
		LastDBBackupTime:              "",
		PendingDBRestore:              "",
		LastFullBackupTime:            "",
		PendingFullRestore:            "",
		AutoBackupDB:                  false,
		AutoBackupGameSave:            false,
		AutoUploadToCloud:             false,

		CloudDBBackupRetention:           5,
		AutoRestoreCloudSave:             false,
		ScheduledDBBackupEnabled:         false,
		ScheduledDBBackupMode:            ScheduledDBBackupModeInterval,
		ScheduledDBBackupIntervalMinutes: DefaultScheduledDBBackupIntervalMinutes,
		ScheduledDBBackupTime:            DefaultScheduledDBBackupTime,

		LocalBackupRetention:       10,
		LocalDBBackupRetention:     DefaultLocalDBBackupRetention,
		WindowWidth:                1230,
		WindowHeight:               800,
		WindowMaximised:            false,
		WindowZoomFactor:           1.0,
		LaunchAtLogin:              false,
		RecordActiveTimeOnly:       false, // 默认关闭，向后兼容
		PauseActiveTimeWhenIdle:    false,
		MuteGameInBackground:       false,
		ProcessDetectionTimeoutSec: DefaultProcessDetectionTimeoutSec,
		DetectExternalLaunches:     false,
		CheckUpdateOnStartup:       true, // 默认开启启动时检查更新
		UpdateCheckURL:             "",
		LastUpdateCheck:            "",
		SkipVersion:                "",
		// 背景图配置默认值
		BackgroundImage:             "",
		BackgroundBlur:              10,   // 默认模糊度
		BackgroundOpacity:           0.85, // 默认不透明度
		BackgroundEnabled:           false,
		BackgroundHideGameCover:     false, // 默认显示游戏封面
		BackgroundHideGameHeroCover: false, // 默认显示首页游戏封面大图
		BackgroundIsLight:           true,  // 默认是浅色调
		HomeGameCarouselEnabled:     true,
		HomeGameCarouselIntervalSec: DefaultHomeGameCarouselIntervalSec,
		LocaleEmulatorPath:          "",
		MagpiePath:                  "",
		DefaultUseLocaleEmulator:    false,
		DefaultUseMagpie:            false,
		WineRunnerPath:              "",
		WinePrefix:                  "",
		WinetricksPath:              "",
		ProtontricksPath:            "",
		CrossOverRunnerPath:         "",
		CrossOverBottle:             "",
		GameLibraryPath:             "",
		BatchImportScanPreset:       DefaultBatchImportScanPreset,
		BatchImportHierarchyDepth:   0,
		BatchImportPreferredSource:  "",
		BatchImportLastDirectory:    "",
		NetworkProxyMode:            "system",
		NetworkProxyURL:             "",
		EnableTagTranslation:        true,
		ShowTagOriginalName:         true,
		ScrapedTagLimit:             DefaultScrapedTagLimit,
		GameCardLayout:              DefaultGameCardLayout,
		ShowSortFieldOnCover:        false,
		BlurNSFWGameCovers:          true,
		ShowGameInstallStatus:       true,
	}
	defaultConfig := *config
	defaultConfig.MetadataSources = cloneStringSlice(config.MetadataSources)

	// 获取配置文件路径
	configPath, err := getConfigPath()
	if err != nil {
		return config, err
	}

	// 检查配置文件是否存在
	if _, err := os.Stat(configPath); os.IsNotExist(err) {
		err := SaveConfig(config)
		return config, err
	}

	// 读取配置文件
	data, err := os.ReadFile(configPath)
	if err != nil {
		return config, err
	}

	// 解析配置。旧版本直接覆盖目标文件，异常中断时可能留下空文件或
	// 半截 JSON；此时尝试读取上一份完整快照，随后用新实现修复主文件。
	recoveredFromBackup := false
	primaryConfig := *config
	primaryConfig.MetadataSources = cloneStringSlice(config.MetadataSources)
	if err := json.Unmarshal(data, &primaryConfig); err != nil {
		primaryErr := err
		backupPath := configPath + configBackupSuffix
		backupData, backupReadErr := os.ReadFile(backupPath)
		if backupReadErr == nil {
			backupConfig := *config
			backupConfig.MetadataSources = cloneStringSlice(config.MetadataSources)
			if backupErr := json.Unmarshal(backupData, &backupConfig); backupErr == nil {
				*config = backupConfig
				log.Printf("appconf is invalid (%v), recovered from %s", primaryErr, backupPath)
				recoveredFromBackup = true
			} else {
				*config = defaultConfig
				log.Printf("failed to parse appconf and its backup: primary=%v backup=%v; using defaults", primaryErr, backupErr)
				recoveredFromBackup = true
			}
		} else {
			*config = defaultConfig
			log.Printf("failed to parse appconf file: %v; using defaults", primaryErr)
			recoveredFromBackup = true
		}
	} else {
		*config = primaryConfig
		// Refresh the recovery snapshot once per application startup. SaveConfig
		// keeps this snapshot stable during high-frequency state updates.
		writeConfigBackup(configPath, data)
	}
	config.MetadataSources = normalizeMetadataSources(config.MetadataSources)
	NormalizeMetadataCoverSources(config)

	if config.WindowZoomFactor <= 0 {
		config.WindowZoomFactor = 1.0
	}

	if config.CloudSyncIntervalSec <= 0 {
		config.CloudSyncIntervalSec = 60
	}

	config.MCPPort = NormalizeMCPPort(config.MCPPort)
	config.ScrapedTagLimit = NormalizeScrapedTagLimit(config.ScrapedTagLimit)
	config.HomeGameCarouselIntervalSec = NormalizeHomeGameCarouselIntervalSec(config.HomeGameCarouselIntervalSec)
	config.ProcessDetectionTimeoutSec = NormalizeProcessDetectionTimeoutSec(config.ProcessDetectionTimeoutSec)
	config.GameCardLayout = NormalizeGameCardLayout(config.GameCardLayout)
	NormalizeBatchImportPreferences(config)
	NormalizeMetadataStrategy(config)
	NormalizePlugins(config)

	shouldSaveSanitizedConfig := recoveredFromBackup
	if SanitizeErogameScapeConfig(config) {
		shouldSaveSanitizedConfig = true
	}
	if normalizedRetention := NormalizeLocalDBBackupRetention(config.LocalDBBackupRetention); config.LocalDBBackupRetention != normalizedRetention {
		config.LocalDBBackupRetention = normalizedRetention
		shouldSaveSanitizedConfig = true
	}
	if NormalizeScheduledDBBackup(config) {
		shouldSaveSanitizedConfig = true
	}
	if SanitizeBangumiOAuthConfig(config) {
		shouldSaveSanitizedConfig = true
	}
	if SanitizeHikarinagiOAuthConfig(config) {
		shouldSaveSanitizedConfig = true
	}
	if SanitizeKungalOAuthConfig(config) {
		shouldSaveSanitizedConfig = true
	}
	if MigrateLegacyCompatibilityConfig(config) {
		shouldSaveSanitizedConfig = true
	}
	if detectDefaultCrossOverRunnerPath(config) {
		shouldSaveSanitizedConfig = true
	}
	if detectDefaultWineRunnerPath(config) {
		shouldSaveSanitizedConfig = true
	}
	if NormalizeProxySettings(config) {
		shouldSaveSanitizedConfig = true
	}
	if SanitizeOneDriveOAuthConfig(config) {
		shouldSaveSanitizedConfig = true
	}
	if SanitizeUmbraConfig(config) {
		shouldSaveSanitizedConfig = true
	}

	// 备份口令只在初始化时使用，不应长期明文落盘。
	if config.BackupPassword != "" {
		if config.BackupUserID == "" {
			config.BackupUserID = utils.GenerateUserID(config.BackupPassword)
		}
		config.BackupPassword = ""
		shouldSaveSanitizedConfig = true
	}

	if shouldSaveSanitizedConfig {
		if err := SaveConfig(config); err != nil {
			log.Printf("Failed to save sanitized backup config: %v", err)
		}
	}

	return config, err
}

// MigrateLegacyCompatibilityConfig splits the previous shared Wine/CrossOver
// fields when the configured runner clearly belongs to CrossOver.
func MigrateLegacyCompatibilityConfig(config *AppConfig) bool {
	if config == nil {
		return false
	}

	winePath := strings.TrimSpace(config.WineRunnerPath)
	if winePath == "" || strings.TrimSpace(config.CrossOverRunnerPath) != "" {
		return false
	}
	normalizedPath := strings.ToLower(filepath.ToSlash(winePath))
	if !strings.Contains(normalizedPath, "/crossover.app/") {
		return false
	}

	config.CrossOverRunnerPath = winePath
	config.WineRunnerPath = ""
	if strings.TrimSpace(config.CrossOverBottle) == "" {
		config.CrossOverBottle = strings.TrimSpace(config.WinePrefix)
		config.WinePrefix = ""
	}
	return true
}

func SaveConfig(config *AppConfig) error {
	if config == nil {
		return fmt.Errorf("cannot save nil app config")
	}

	configFileMu.Lock()
	defer configFileMu.Unlock()

	configPath, err := getConfigPath()
	if err != nil {
		return err
	}
	config.MetadataSources = normalizeMetadataSources(config.MetadataSources)
	NormalizeMetadataCoverSources(config)
	SanitizeErogameScapeConfig(config)
	NormalizeProxySettings(config)
	SanitizeBangumiOAuthConfig(config)
	SanitizeHikarinagiOAuthConfig(config)
	SanitizeKungalOAuthConfig(config)
	SanitizeOneDriveOAuthConfig(config)
	SanitizeUmbraConfig(config)
	config.MCPPort = NormalizeMCPPort(config.MCPPort)
	config.ScrapedTagLimit = NormalizeScrapedTagLimit(config.ScrapedTagLimit)
	config.HomeGameCarouselIntervalSec = NormalizeHomeGameCarouselIntervalSec(config.HomeGameCarouselIntervalSec)
	config.ProcessDetectionTimeoutSec = NormalizeProcessDetectionTimeoutSec(config.ProcessDetectionTimeoutSec)
	config.GameCardLayout = NormalizeGameCardLayout(config.GameCardLayout)
	NormalizeBatchImportPreferences(config)
	NormalizeMetadataStrategy(config)
	NormalizePlugins(config)
	config.LocalDBBackupRetention = NormalizeLocalDBBackupRetention(config.LocalDBBackupRetention)
	NormalizeScheduledDBBackup(config)
	configCopy := *config
	configCopy.BackupPassword = ""
	data, err := json.MarshalIndent(&configCopy, "", "  ")
	if err != nil {
		return err
	}

	// Keep one valid snapshot for recovery. Once the backup is valid, later
	// saves skip this write and only replace the primary file.
	ensureConfigBackup(configPath)

	// atomic.WriteFile writes and fsyncs a sibling temporary file, then replaces
	// the destination atomically. Windows uses MoveFileEx with replace and
	// write-through flags, so a failed write cannot truncate appconf.json.
	if err := atomic.WriteFile(configPath, bytes.NewReader(data)); err != nil {
		return fmt.Errorf("write app config atomically: %w", err)
	}
	// A new installation or a recovered file has no previous snapshot. Create
	// it after the primary write so the next save still has a recovery point.
	ensureConfigBackup(configPath)
	return nil
}

func ensureConfigBackup(configPath string) {
	backupPath := configPath + configBackupSuffix
	if backup, err := os.ReadFile(backupPath); err == nil && json.Valid(backup) {
		return
	}

	previous, err := os.ReadFile(configPath)
	if err != nil || !json.Valid(previous) {
		return
	}
	writeConfigBackup(configPath, previous)
}

func writeConfigBackup(configPath string, data []byte) {
	if !json.Valid(data) {
		return
	}
	if err := atomic.WriteFile(configPath+configBackupSuffix, bytes.NewReader(data)); err != nil {
		log.Printf("failed to create appconf backup: %v", err)
	}
}

func IsBangumiStatusPushEnabled(config *AppConfig) bool {
	if config == nil || config.BangumiStatusPushEnabled == nil {
		return true
	}

	return *config.BangumiStatusPushEnabled
}

func IsHikarinagiStatusPushEnabled(config *AppConfig) bool {
	if config == nil || config.HikarinagiStatusPushEnabled == nil {
		return true
	}

	return *config.HikarinagiStatusPushEnabled
}

func IsKungalStatusPushEnabled(config *AppConfig) bool {
	if config == nil || config.KungalStatusPushEnabled == nil {
		return true
	}

	return *config.KungalStatusPushEnabled
}

func (config *AppConfig) NetworkProxyConfig() (string, string) {
	if config == nil {
		return proxyutils.ProxyModeSystem, ""
	}
	return config.NetworkProxyMode, config.NetworkProxyURL
}
