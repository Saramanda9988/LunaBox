package vo

import (
	enums "lunabox/backend/common/enums"
	"lunabox/backend/models"
	"lunabox/backend/utils/metadata"
	"time"
)

type CategoryVO struct {
	ID           string                  `json:"id"`
	Name         string                  `json:"name"`
	Emoji        string                  `json:"emoji"`
	IsSystem     bool                    `json:"is_system"`
	CreatedAt    time.Time               `json:"created_at"`
	UpdatedAt    time.Time               `json:"updated_at"`
	GameCount    int                     `json:"game_count"`
	PreviewGames []CategoryPreviewGameVO `json:"preview_games"`
}

type CategoryPreviewGameVO struct {
	ID             string `json:"id"`
	Name           string `json:"name"`
	CoverURL       string `json:"cover_url"`
	CoverSourceURL string `json:"cover_source_url"`
	IsNSFW         bool   `json:"is_nsfw"`
}

type GameMetadataFromWebVO struct {
	Alternative bool `json:"-"` // separate searches must not be saved as links to a single work
	Source      enums.SourceType
	Game        models.Game
	Tags        []metadata.TagItem
}

// MetadataSearchListItem 是单数据源列表搜索返回的一条轻量候选，供“浏览全部结果”界面展示。
// Full 非空时表示搜索接口已直接返回完整元数据，选中时可复用而无需再次请求详情接口。
type MetadataSearchListItem struct {
	Source      enums.SourceType       `json:"source"`
	SourceID    string                 `json:"source_id"`
	Name        string                 `json:"name"`
	SubName     string                 `json:"sub_name,omitempty"`
	Company     string                 `json:"company,omitempty"`
	ReleaseDate string                 `json:"release_date,omitempty"`
	CoverURL    string                 `json:"cover_url,omitempty"`
	Full        *GameMetadataFromWebVO `json:"full,omitempty"`
}

// MetadataNameSearchResult 是按名称并发搜索全部启用来源的完整结果：
// Candidates 为各来源选出的候选卡片详情；SourceLists 保留各源在本次搜索中返回的完整轻量列表，
// 供“浏览全部结果”直接继承而无需重复请求。
type MetadataNameSearchResult struct {
	Candidates  []GameMetadataFromWebVO                       `json:"candidates"`
	SourceLists map[enums.SourceType][]MetadataSearchListItem `json:"source_lists,omitempty"`
}

type BatchImportMetadataSourceError struct {
	Source      enums.SourceType `json:"source"`
	Error       string           `json:"error"`
	RateLimited bool             `json:"rate_limited"`
}

type BatchImportMetadataMatchResult struct {
	Candidates           []GameMetadataFromWebVO          `json:"-"` // raw alternatives for the desktop session
	SearchName           string                           `json:"search_name"`
	PreferredSource      enums.SourceType                 `json:"preferred_source"`
	PreferredMatched     bool                             `json:"preferred_matched"`
	PreferredNoResult    bool                             `json:"preferred_no_result"`
	PreferredRateLimited bool                             `json:"preferred_rate_limited"`
	PreferredError       string                           `json:"preferred_error,omitempty"`
	Matches              []GameMetadataFromWebVO          `json:"matches"`
	SourceErrors         []BatchImportMetadataSourceError `json:"source_errors,omitempty"`
	// Composed 是按高级组合策略拼好的结果（基底匹配成功且策略生效时才有），FieldSources 是它每个字段的实际来源。
	Composed     *GameMetadataFromWebVO                         `json:"composed,omitempty"`
	FieldSources map[enums.MetadataUpdateField]enums.SourceType `json:"field_sources,omitempty"`
}

type GameListResponse struct {
	Games   []models.Game `json:"games"`
	Limit   int           `json:"limit"`
	Offset  int           `json:"offset"`
	Total   int           `json:"total"`
	HasMore bool          `json:"has_more"`
}

// MissingPathGame 是启动路径检查结果里的一个游戏。
type MissingPathGame struct {
	GameID string `json:"game_id"`
	Name   string `json:"name"`
	Path   string `json:"path"`
}

// MissingPathScanResult 是 FindGamesWithMissingPath 的结果。
type MissingPathScanResult struct {
	Checked     int               `json:"checked"`     // 检查过的游戏数（有启动路径的）
	Missing     []MissingPathGame `json:"missing"`     // 所在磁盘可用但路径不存在
	Unavailable []MissingPathGame `json:"unavailable"` // 所在磁盘或挂载点不可用，无法判断，不计入 Missing
}

// GameGuideDocument 是游戏安装目录中可供打开的说明文档。
type GameGuideDocument struct {
	Name         string `json:"name"`
	RelativePath string `json:"relative_path"`
	Extension    string `json:"extension"`
}

type DownloadImportState struct {
	TaskID   string `json:"task_id"`
	Imported bool   `json:"imported"`
}

type MetadataRefreshResult struct {
	TotalGames      int      `json:"total_games"`
	UpdatedGames    int      `json:"updated_games"`
	SkippedGames    int      `json:"skipped_games"`
	FailedGames     int      `json:"failed_games"`
	LockedGames     int      `json:"locked_games"`
	FailedGameIDs   []string `json:"failed_game_ids"`
	FailedGameNames []string `json:"failed_game_names"`
}

type BangumiAuthStatus struct {
	Authorized           bool   `json:"authorized"`
	NeedsReauthorization bool   `json:"needs_reauthorization"`
	LegacyToken          bool   `json:"legacy_token"`
	UserID               string `json:"user_id"`
	Username             string `json:"username"`
	AvatarURL            string `json:"avatar_url"`
	AccessTokenExpiresAt string `json:"access_token_expires_at"`
	LastError            string `json:"last_error"`
}

type BangumiProfile struct {
	UserID       string `json:"user_id"`
	Username     string `json:"username"`
	Nickname     string `json:"nickname"`
	AvatarURL    string `json:"avatar_url"`
	AvatarLarge  string `json:"avatar_large"`
	AvatarMedium string `json:"avatar_medium"`
	AvatarSmall  string `json:"avatar_small"`
}

type BangumiStatusPushFailureEvent struct {
	GameID      string `json:"game_id"`
	GameName    string `json:"game_name"`
	SubjectID   string `json:"subject_id"`
	LocalStatus string `json:"local_status"`
	Error       string `json:"error"`
}

type HikarinagiAuthStatus struct {
	Authorized           bool   `json:"authorized"`
	NeedsReauthorization bool   `json:"needs_reauthorization"`
	UserID               string `json:"user_id"`
	Username             string `json:"username"`
	AvatarURL            string `json:"avatar_url"`
	AccessTokenExpiresAt string `json:"access_token_expires_at"`
	LastError            string `json:"last_error"`
}

type HikarinagiProfile struct {
	UserID    string `json:"user_id"`
	Username  string `json:"username"`
	Nickname  string `json:"nickname"`
	AvatarURL string `json:"avatar_url"`
}

type HikarinagiStatusPushFailureEvent struct {
	GameID      string `json:"game_id"`
	GameName    string `json:"game_name"`
	WorkID      string `json:"work_id"`
	LocalStatus string `json:"local_status"`
	Error       string `json:"error"`
}

type ProtocolLaunchErrorEvent struct {
	Message   string `json:"message"`
	Detail    string `json:"detail,omitempty"`
	GameID    string `json:"game_id,omitempty"`
	Kind      string `json:"kind,omitempty"`
	ConfigKey string `json:"config_key,omitempty"`
}

// LastPlayedGame 上次游玩的游戏信息
type LastPlayedGame struct {
	Game           models.Game `json:"game"`
	LastPlayedAt   time.Time   `json:"last_played_at"`   // 上次游玩时间
	LastPlayedDur  int         `json:"last_played_dur"`  // 上次游玩时长（秒）
	TotalPlayedDur int         `json:"total_played_dur"` // 总游玩时长（秒）
	IsPlaying      bool        `json:"is_playing"`       // 是否正在游玩
}

type HomePageData struct {
	LastPlayed        *LastPlayedGame  `json:"last_played"`   // 上次游玩的游戏
	RecentPlayed      []LastPlayedGame `json:"recent_played"` // 最近游玩游戏列表
	TodayPlayTimeSec  int              `json:"today_play_time_sec"`
	WeeklyPlayTimeSec int              `json:"weekly_play_time_sec"`
}

type DailyPlayTime struct {
	Date     string `json:"date"`     // YYYY-MM-DD
	Duration int    `json:"duration"` // seconds
}

type GameDetailStats struct {
	Dimension         string          `json:"dimension"`  // week, month, all
	StartDate         string          `json:"start_date"` // YYYY-MM-DD
	EndDate           string          `json:"end_date"`   // YYYY-MM-DD
	TotalPlayCount    int             `json:"total_play_count"`
	TotalPlayTime     int             `json:"total_play_time"`
	TodayPlayTime     int             `json:"today_play_time"`
	RecentPlayHistory []DailyPlayTime `json:"recent_play_history"`
}

type GamePlayStats struct {
	GameID        string `json:"game_id"`
	GameName      string `json:"game_name"`
	CoverUrl      string `json:"cover_url"`
	IsNSFW        bool   `json:"is_nsfw"`
	TotalDuration int    `json:"total_duration"`
}

// PosterGame is the complete, untruncated game list for a statistics poster.
type PosterGame struct {
	GameID        string `json:"game_id"`
	GameName      string `json:"game_name"`
	Company       string `json:"company"`
	CoverURL      string `json:"cover_url"`
	TotalDuration int    `json:"total_duration"`
}

type GamePlayCount struct {
	GameID    string `json:"game_id"`
	GameName  string `json:"game_name"`
	PlayCount int    `json:"play_count"`
}

type TimePoint struct {
	Label    string `json:"label"`    // YYYY-MM-DD or YYYY-MM
	Duration int    `json:"duration"` // seconds
}

type GameTrendSeries struct {
	GameID   string      `json:"game_id"`
	GameName string      `json:"game_name"`
	Points   []TimePoint `json:"points"`
}

// TagPlayStats 标签游玩统计：本期间内某 tag 关联游戏的累计时长
type TagPlayStats struct {
	Name          string `json:"name"`
	TotalDuration int    `json:"total_duration"` // seconds
	GameCount     int    `json:"game_count"`     // 关联的游戏数（去重）
}

// HeatmapCell 日级热力图单元
type HeatmapCell struct {
	Date     string `json:"date"`     // YYYY-MM-DD
	Duration int    `json:"duration"` // seconds
}

// HourPlayPoint 24 小时游玩时段分布
type HourPlayPoint struct {
	Hour     int `json:"hour"`     // 0~23
	Duration int `json:"duration"` // seconds
}

// WeekdayPlayPoint 7 天每天分布（0=周日 ... 6=周六，与 JS Date.getDay 对齐）
type WeekdayPlayPoint struct {
	Weekday  int `json:"weekday"`  // 0~6
	Duration int `json:"duration"` // seconds
}

type PeriodStats struct {
	Dimension              enums.Period       `json:"dimension"`  // day, week, month
	StartDate              string             `json:"start_date"` // YYYY-MM-DD
	EndDate                string             `json:"end_date"`   // YYYY-MM-DD
	TotalPlayCount         int                `json:"total_play_count"`
	TotalPlayDuration      int                `json:"total_play_duration"`
	TotalGamesCount        int                `json:"total_games_count"`         // 本期间内游玩过的游戏数量
	CompletedGamesCount    int                `json:"completed_games_count"`     // 本期间内已通关游戏数量
	LibraryGamesCount      int                `json:"library_games_count"`       // 库中所有游戏数量
	AllSessionsCount       int                `json:"all_sessions_count"`        // 所有session数量
	AllSessionsDuration    int                `json:"all_sessions_duration"`     // 所有session总时长
	AllCompletedGamesCount int                `json:"all_completed_games_count"` // 所有已通关游戏数量
	ActiveDays             int                `json:"active_days"`               // 本期间内有游玩记录的天数
	AvgDailyDuration       int                `json:"avg_daily_duration"`        // 活跃日均时长（秒）= 总时长 / active_days
	AvgSessionDuration     int                `json:"avg_session_duration"`      // 平均每次游玩时长（秒）
	MaxStreak              int                `json:"max_streak"`                // 本期间内最长连续游玩天数
	CurrentStreak          int                `json:"current_streak"`            // 至 end_date 为止的当前连续天数
	NewGamesCount          int                `json:"new_games_count"`           // 本期间内新增到库中的游戏数
	PlayTimeLeaderboard    []GamePlayStats    `json:"play_time_leaderboard"`
	Timeline               []TimePoint        `json:"timeline"`
	LeaderboardSeries      []GameTrendSeries  `json:"leaderboard_series"`
	TagDistribution        []TagPlayStats     `json:"tag_distribution"`     // Top 标签（按时长排序，已过滤剧透标签）
	Heatmap                []HeatmapCell      `json:"heatmap"`              // 年维度时填充：本期间内按日聚合
	HourlyDistribution     []HourPlayPoint    `json:"hourly_distribution"`  // 24 小时游玩时段分布
	WeekdayDistribution    []WeekdayPlayPoint `json:"weekday_distribution"` // 7 天每天分布
}

// AISummaryResponse AI总结响应
type AISummaryResponse struct {
	Summary       string `json:"summary"`
	Dimension     string `json:"dimension"`
	WebSearchUsed bool   `json:"web_search_used"` // 是否使用了 WebSearch 增强
}

type ChatCompletionResponse struct {
	Choices []Choice  `json:"choices"`
	Error   *APIError `json:"error,omitempty"`
}

type Choice struct {
	Message      Message `json:"message"`
	FinishReason string  `json:"finish_reason"`
}

type APIError struct {
	Message string `json:"message"`
}

// CloudBackupStatus 云备份状态
type CloudBackupStatus struct {
	Enabled    bool   `json:"enabled"`    // 是否启用
	Configured bool   `json:"configured"` // 是否已配置
	UserID     string `json:"user_id"`    // 用户标识
	Provider   string `json:"provider"`   // 云备份提供商: s3, onedrive
}

// UmbraUserProfile Umbra 当前授权账户信息。
type UmbraUserProfile struct {
	ID             string `json:"id"`
	Username       string `json:"username"`
	QuotaBytes     uint64 `json:"quota_bytes"`
	UsedBytes      uint64 `json:"used_bytes"`
	AvailableBytes uint64 `json:"available_bytes"`
}

// CloudSyncStatus 云同步状态
type CloudSyncStatus struct {
	Enabled        bool   `json:"enabled"`
	Configured     bool   `json:"configured"`
	Syncing        bool   `json:"syncing"`
	SyncStage      string `json:"sync_stage"`
	SyncDetail     string `json:"sync_detail"`
	SyncCurrent    int    `json:"sync_current"`
	SyncTotal      int    `json:"sync_total"`
	LastSyncTime   string `json:"last_sync_time"`
	LastSyncStatus string `json:"last_sync_status"`
	LastSyncError  string `json:"last_sync_error"`
}

// CloudBackupItem 云端备份项
type CloudBackupItem struct {
	Key       string    `json:"key"`        // S3 对象 key
	Name      string    `json:"name"`       // 显示名称
	Size      int64     `json:"size"`       // 文件大小
	CreatedAt time.Time `json:"created_at"` // 创建时间
}

// DBBackupInfo 数据库备份信息
type DBBackupInfo struct {
	Path      string    `json:"path"`       // 备份文件路径
	Name      string    `json:"name"`       // 显示名称
	Size      int64     `json:"size"`       // 文件大小
	CreatedAt time.Time `json:"created_at"` // 创建时间
}

// DBBackupStatus 数据库备份状态
type DBBackupStatus struct {
	LastBackupTime string         `json:"last_backup_time"` // 上次备份时间
	Backups        []DBBackupInfo `json:"backups"`          // 备份列表
}

// RenderTemplateResponse 渲染模板响应
type RenderTemplateResponse struct {
	HTML string `json:"html"` // 渲染后的HTML
}

type SpoilerContext struct {
	GlobalLevel string `json:"global_level"`
}

type MCPGameCatalogEntry struct {
	GameID       string     `json:"game_id"`
	Name         string     `json:"name"`
	Company      string     `json:"company,omitempty"`
	Status       string     `json:"status"`
	SourceType   string     `json:"source_type"`
	Rating       float64    `json:"rating"`
	ReleaseDate  string     `json:"release_date,omitempty"`
	LastPlayedAt *time.Time `json:"last_played_at,omitempty"`
}

type MCPListGamesResponse struct {
	Games   []MCPGameCatalogEntry `json:"games"`
	Limit   int                   `json:"limit"`
	Offset  int                   `json:"offset"`
	Total   int                   `json:"total"`
	HasMore bool                  `json:"has_more"`
}

type MCPGameTag struct {
	Name      string  `json:"name"`
	Source    string  `json:"source"`
	Weight    float64 `json:"weight"`
	IsSpoiler bool    `json:"is_spoiler"`
}

type MCPGameProgressSnapshot struct {
	Chapter         string    `json:"chapter,omitempty"`
	Route           string    `json:"route,omitempty"`
	ProgressNote    string    `json:"progress_note,omitempty"`
	SpoilerBoundary string    `json:"spoiler_boundary"`
	UpdatedAt       time.Time `json:"updated_at"`
}

type MCPGameDetail struct {
	GameID         string                   `json:"game_id"`
	Name           string                   `json:"name"`
	CoverURL       string                   `json:"cover_url,omitempty"`
	Company        string                   `json:"company,omitempty"`
	Summary        string                   `json:"summary,omitempty"`
	Rating         float64                  `json:"rating"`
	ReleaseDate    string                   `json:"release_date,omitempty"`
	Status         string                   `json:"status"`
	SourceType     string                   `json:"source_type"`
	SourceID       string                   `json:"source_id,omitempty"`
	LastPlayedAt   *time.Time               `json:"last_played_at,omitempty"`
	Categories     []string                 `json:"categories,omitempty"`
	Tags           []MCPGameTag             `json:"tags,omitempty"`
	LatestProgress *MCPGameProgressSnapshot `json:"latest_progress,omitempty"`
}

type MCPGetGameResponse struct {
	Game           MCPGameDetail  `json:"game"`
	SpoilerContext SpoilerContext `json:"spoiler_context"`
}

type MCPStartGameResponse struct {
	GameID  string `json:"game_id"`
	Name    string `json:"name,omitempty"`
	Started bool   `json:"started"`
	Message string `json:"message,omitempty"`
}

type MCPPlaySession struct {
	ID        string    `json:"id"`
	GameID    string    `json:"game_id"`
	StartTime time.Time `json:"start_time"`
	EndTime   time.Time `json:"end_time"`
	Duration  int       `json:"duration"`
	UpdatedAt time.Time `json:"updated_at"`
}

type MCPPlaySessionsResponse struct {
	GameID   string           `json:"game_id"`
	Sessions []MCPPlaySession `json:"sessions"`
	Limit    int              `json:"limit"`
	Offset   int              `json:"offset"`
	Total    int              `json:"total"`
	HasMore  bool             `json:"has_more"`
}

type MCPMetadataCandidate struct {
	Source      string       `json:"source"`
	SourceID    string       `json:"source_id"`
	Name        string       `json:"name"`
	CoverURL    string       `json:"cover_url,omitempty"`
	Company     string       `json:"company,omitempty"`
	Summary     string       `json:"summary,omitempty"`
	Rating      float64      `json:"rating"`
	ReleaseDate string       `json:"release_date,omitempty"`
	Tags        []MCPGameTag `json:"tags,omitempty"`
}

type MCPMetadataSearchResponse struct {
	Query          string                 `json:"query"`
	Results        []MCPMetadataCandidate `json:"results"`
	TotalResults   int                    `json:"total_results"`
	Limit          int                    `json:"limit"`
	SpoilerContext SpoilerContext         `json:"spoiler_context"`
}

type MCPGameStatisticTopGame struct {
	GameID          string   `json:"game_id"`
	Name            string   `json:"name"`
	Company         string   `json:"company,omitempty"`
	Duration        int      `json:"duration"`
	Summary         string   `json:"summary,omitempty"`
	Categories      []string `json:"categories,omitempty"`
	Status          string   `json:"status"`
	SpoilerBoundary string   `json:"spoiler_boundary"`
	ProgressNote    string   `json:"progress_note,omitempty"`
	Route           string   `json:"route,omitempty"`
}

type MCPGameStatisticSession struct {
	GameID    string    `json:"game_id"`
	GameName  string    `json:"game_name"`
	StartTime time.Time `json:"start_time"`
	Duration  int       `json:"duration"`
	DayOfWeek int       `json:"day_of_week"`
	Hour      int       `json:"hour"`
}

type MCPGameStatisticResponse struct {
	Period            string                    `json:"period"`
	StartDate         string                    `json:"start_date"`
	EndDate           string                    `json:"end_date"`
	DateRange         string                    `json:"date_range"`
	TotalPlayCount    int                       `json:"total_play_count"`
	TotalPlayDuration int                       `json:"total_play_duration"`
	TopGames          []MCPGameStatisticTopGame `json:"top_games"`
	RecentSessions    []MCPGameStatisticSession `json:"recent_sessions"`
	SpoilerContext    SpoilerContext            `json:"spoiler_context"`
}

type KungalAuthStatus struct {
	Authorized           bool   `json:"authorized"`
	NeedsReauthorization bool   `json:"needs_reauthorization"`
	UserID               string `json:"user_id"`
	Username             string `json:"username"`
	AvatarURL            string `json:"avatar_url"`
	AccessTokenExpiresAt string `json:"access_token_expires_at"`
	LastError            string `json:"last_error"`
}

type KungalProfile struct {
	UserID    string `json:"user_id"`
	Username  string `json:"username"`
	AvatarURL string `json:"avatar_url"`
}

type KungalStatusPushFailureEvent struct {
	GameID      string `json:"game_id"`
	GameName    string `json:"game_name"`
	WorkID      string `json:"work_id"`
	LocalStatus string `json:"local_status"`
	Error       string `json:"error"`
}
