package vo

import (
	"bytes"
	"encoding/json"
	"fmt"
	enums "lunabox/backend/common/enums"
	"lunabox/backend/models"
	"lunabox/backend/utils/metadata"
	"strings"
)

type MCPGameID string

func (id *MCPGameID) UnmarshalJSON(data []byte) error {
	trimmed := bytes.TrimSpace(data)
	if len(trimmed) == 0 || bytes.Equal(trimmed, []byte("null")) {
		*id = ""
		return nil
	}

	if trimmed[0] == '"' {
		var value string
		if err := json.Unmarshal(trimmed, &value); err != nil {
			return err
		}
		*id = MCPGameID(strings.TrimSpace(value))
		return nil
	}

	var number json.Number
	dec := json.NewDecoder(bytes.NewReader(trimmed))
	dec.UseNumber()
	if err := dec.Decode(&number); err != nil {
		return fmt.Errorf("game_id must be a string or number: %w", err)
	}

	*id = MCPGameID(number.String())
	return nil
}

type AISummaryRequest struct {
	Dimension    string `json:"dimension"`               // week, month, year
	SpoilerLevel string `json:"spoiler_level,omitempty"` // 覆盖全局防剧透等级：none | mild | full
}

type MetadataRequest struct {
	Source enums.SourceType `json:"source"` // "bangumi" | "vndb" | "ymgal" | "steam"
	ID     string           `json:"id"`
}

type GameListRequest struct {
	Limit                 int                  `json:"limit"`
	Offset                int                  `json:"offset"`
	SearchQuery           string               `json:"search_query"`
	SearchSummary         bool                 `json:"search_summary,omitempty"`
	Status                *enums.GameStatus    `json:"status,omitempty"`
	Statuses              []enums.GameStatus   `json:"statuses,omitempty"`
	ExcludeStatus         bool                 `json:"exclude_status,omitempty"`
	MetadataSource        *enums.SourceType    `json:"metadata_source,omitempty"`
	MetadataSources       []enums.SourceType   `json:"metadata_sources,omitempty"`
	ExcludeMetadataSource bool                 `json:"exclude_metadata_source,omitempty"`
	SourceID              string               `json:"source_id,omitempty"`
	Company               string               `json:"company,omitempty"`
	CategoryID            string               `json:"category_id,omitempty"`
	CategoryIDs           []string             `json:"category_ids,omitempty"`
	MinRating             *float64             `json:"min_rating,omitempty"`
	MaxRating             *float64             `json:"max_rating,omitempty"`
	ReleaseDateFrom       string               `json:"release_date_from,omitempty"`
	ReleaseDateTo         string               `json:"release_date_to,omitempty"`
	ReleaseYear           *int                 `json:"release_year,omitempty"`
	IsNSFW                *bool                `json:"is_nsfw,omitempty"`
	HasPath               *bool                `json:"has_path,omitempty"`
	HasSavePath           *bool                `json:"has_save_path,omitempty"`
	HasCover              *bool                `json:"has_cover,omitempty"`
	Played                *bool                `json:"played,omitempty"`
	LaunchMode            string               `json:"launch_mode,omitempty"`
	Tags                  []string             `json:"tags"`
	ExcludeTags           bool                 `json:"exclude_tags,omitempty"`
	TagMatch              string               `json:"tag_match,omitempty"`
	SortBy                enums.GameListSortBy `json:"sort_by"`
	SortOrder             enums.SortOrder      `json:"sort_order"`
	SecondarySortBy       enums.GameListSortBy `json:"secondary_sort_by"`
	SecondarySortOrder    enums.SortOrder      `json:"secondary_sort_order"`
	// IDs 非空时只返回这些游戏（与其他条件同时生效），用于“检查失效路径”后只显示扫描结果。
	IDs []string `json:"ids,omitempty"`
}

type SaveGameFilterPresetRequest struct {
	Name               string               `json:"name"`
	Tags               []string             `json:"tags"`
	ExcludeTags        bool                 `json:"exclude_tags"`
	Status             enums.GameStatus     `json:"status"`
	ExcludeStatus      bool                 `json:"exclude_status"`
	MetadataSource     enums.SourceType     `json:"metadata_source"`
	SortBy             enums.GameListSortBy `json:"sort_by"`
	SortOrder          enums.SortOrder      `json:"sort_order"`
	SecondarySortBy    enums.GameListSortBy `json:"secondary_sort_by"`
	SecondarySortOrder enums.SortOrder      `json:"secondary_sort_order"`
}

type CategoryGameListRequest struct {
	CategoryID string `json:"category_id"`
	GameListRequest
}

type CategoryGameCandidateRequest struct {
	CategoryID  string `json:"category_id"`
	Limit       int    `json:"limit"`
	Offset      int    `json:"offset"`
	SearchQuery string `json:"search_query"`
}

type DownloadImportStateRequest struct {
	TaskID     string `json:"task_id"`
	FilePath   string `json:"file_path"`
	MetaSource string `json:"meta_source"`
	MetaID     string `json:"meta_id"`
}

// BatchImportCandidate 批量导入候选项
type BatchImportCandidate struct {
	FolderPath    string             `json:"folder_path"`             // 文件夹路径
	GameDirectory string             `json:"game_directory"`          // 游戏根目录（可执行文件可能位于更深层级）
	FolderName    string             `json:"folder_name"`             // 文件夹名
	Executables   []string           `json:"executables"`             // 检测到的可执行文件列表
	SelectedExe   string             `json:"selected_exe"`            // 选中的可执行文件
	SearchName    string             `json:"search_name"`             // 用于搜索的名称（用户可编辑）
	SourceType    enums.SourceType   `json:"source_type,omitempty"`   // 本地扫描已知来源
	SourceID      string             `json:"source_id,omitempty"`     // 本地扫描已知来源 ID
	SizeOnDisk    int64              `json:"size_on_disk,omitempty"`  // 本地安装大小（bytes）
	IsSelected    bool               `json:"is_selected"`             // 是否选中导入
	MatchedGame   *models.Game       `json:"matched_game,omitempty"`  // 匹配到的游戏信息
	MatchedTags   []metadata.TagItem `json:"matched_tags,omitempty"`  // 匹配到的标签
	MatchSource   enums.SourceType   `json:"match_source,omitempty"`  // 匹配来源
	MatchStatus   string             `json:"match_status"`            // 匹配状态: pending, matched, not_found, error
	ImportStatus  string             `json:"import_status"`           // 导入状态: new, exists_path, exists_source, exists_name_path, possible_duplicate
	SkipReason    string             `json:"skip_reason,omitempty"`   // 跳过或疑似重复原因
	ExistingID    string             `json:"existing_id,omitempty"`   // 命中的已有游戏 ID
	ExistingName  string             `json:"existing_name,omitempty"` // 命中的已有游戏名称
}

// BatchImportScanOptions 批量导入扫盘选项。
type BatchImportScanOptions struct {
	ScanMode       string `json:"scan_mode"`       // scan, hierarchy
	ScanNameMode   string `json:"scan_name_mode"`  // parent, depth
	NameDepth      int    `json:"name_depth"`      // scan 模式下用于取游戏名的目录层级，0 表示游戏库子一级
	HierarchyDepth int    `json:"hierarchy_depth"` // hierarchy 模式下作为游戏目录的目录层级，0 表示游戏库子一级
}

// BatchImportScanResult 批量导入扫描结果。
// Candidates 是默认进入扫描预览和元数据匹配队列的新增候选项；
// SkippedCandidates 是路径阶段已裁剪的候选项，可用于折叠明细。
type BatchImportScanResult struct {
	Candidates        []BatchImportCandidate `json:"candidates"`
	SkippedCandidates []BatchImportCandidate `json:"skipped_candidates"`
	TotalDetected     int                    `json:"total_detected"`
	Skipped           int                    `json:"skipped"`
}

// BatchImportRequest 批量导入请求
type BatchImportRequest struct {
	Candidates []BatchImportCandidate `json:"candidates"`
}

// ImportSelection 外部导入预览中用户选择的条目。
type ImportSelection struct {
	Name       string           `json:"name"`
	Path       string           `json:"path,omitempty"`
	SourceType enums.SourceType `json:"source_type,omitempty"`
	SourceID   string           `json:"source_id,omitempty"`
}

// ImportMetadataDuplicateRequest 元数据重复检查请求。
type ImportMetadataDuplicateRequest struct {
	Source   enums.SourceType `json:"source"`
	SourceID string           `json:"source_id"`
}

// ImportMetadataDuplicateResult 元数据重复检查结果。
type ImportMetadataDuplicateResult struct {
	Source       enums.SourceType `json:"source"`
	SourceID     string           `json:"source_id"`
	Exists       bool             `json:"exists"`
	ExistingID   string           `json:"existing_id,omitempty"`
	ExistingName string           `json:"existing_name,omitempty"`
}

// ChatCompletionRequest OpenAI兼容的API请求/响应结构
type ChatCompletionRequest struct {
	Model    string    `json:"model"`
	Messages []Message `json:"messages"`
	Tools    []Tool    `json:"tools,omitempty"`
}

type Message struct {
	Role       string     `json:"role"`
	Content    string     `json:"content,omitempty"`
	ToolCalls  []ToolCall `json:"tool_calls,omitempty"`
	ToolCallID string     `json:"tool_call_id,omitempty"`
}

// Tool / Function Calling 结构
type Tool struct {
	Type     string       `json:"type"`
	Function ToolFunction `json:"function"`
}

type ToolFunction struct {
	Name        string          `json:"name"`
	Description string          `json:"description"`
	Parameters  json.RawMessage `json:"parameters"`
}

type ToolCall struct {
	ID       string           `json:"id"`
	Type     string           `json:"type"`
	Function ToolCallFunction `json:"function"`
}

type ToolCallFunction struct {
	Name      string `json:"name"`
	Arguments string `json:"arguments"`
}

// PeriodStatsRequest 统计请求参数
type PeriodStatsRequest struct {
	Dimension enums.Period `json:"dimension"`  // day, week, month
	StartDate string       `json:"start_date"` // YYYY-MM-DD (可选，不传则使用默认范围)
	EndDate   string       `json:"end_date"`   // YYYY-MM-DD (可选，不传则使用默认范围)
}

// GameStatsRequest 游戏统计请求参数
type GameStatsRequest struct {
	GameID    string       `json:"game_id"`
	Dimension enums.Period `json:"dimension"`  // week, month, all
	StartDate string       `json:"start_date"` // YYYY-MM-DD (可选，不传则使用默认范围)
	EndDate   string       `json:"end_date"`   // YYYY-MM-DD (可选，不传则使用默认范围)
}

// RenderTemplateRequest 渲染模板请求
type RenderTemplateRequest struct {
	TemplateID string          `json:"template_id"` // 模板ID
	Data       StatsExportData `json:"data"`        // 导出数据
}

// InstallRequest 通过 lunabox://install?... 触发的安装请求
type InstallRequest struct {
	URL            string `json:"url"`             // 下载直链（必填）
	FileName       string `json:"file_name"`       // 下载文件名（必填，不再从 URL 猜测）
	ArchiveFormat  string `json:"archive_format"`  // 压缩格式：none/zip/rar/7z/tar/tar.gz/tar.bz2/tar.xz/tar.zst/tgz/tbz2/txz/tzst（必填）
	StartupPath    string `json:"startup_path"`    // 启动相对路径（可选；有值时拼接下载目录作为可执行路径）
	InstallSubdir  string `json:"install_subdir"`  // 安装子目录（可选；相对于游戏库根目录）
	StripTopLevel  bool   `json:"strip_top_level"` // 解压后是否折叠单一顶层目录（可选，默认 false）
	Title          string `json:"title"`           // 游戏标题（fallback 展示用）
	DownloadSource string `json:"download_source"` // 下载来源：Shionlib / Umbra 等（可选，用于用户识别）
	MetaSource     string `json:"meta_source"`     // 元数据来源：bangumi / vndb / ymgal / steam（可选）
	MetaID         string `json:"meta_id"`         // 元数据 ID，对应刮削源的 ID（可选）
	Size           int64  `json:"size"`            // 文件大小（bytes，必填；会做强校验并限制下载上限）
	ChecksumAlgo    string            `json:"checksum_algo"`               // 校验算法：sha256/blake3（可选，须与校验值同时提供）
	Checksum        string            `json:"checksum"`                    // 校验值（64 位 hex，小写，可选，须与校验算法同时提供）
	ExpiresAt       int64             `json:"expires_at"`                  // 请求过期时间（Unix 秒，必填）
	Headers         map[string]string `json:"headers,omitempty"`           // 可选：下载请求附带的 HTTP Header（如防盗链 Referer / Cookie）
	ArchivePassword string            `json:"archive_password,omitempty"`  // 可选：压缩包解压密码
	CoverURL        string            `json:"cover_url,omitempty"`         // 可选：封面图片 URL
}

// ProtocolLaunchRequest 通过 lunabox://launch?game_id=... 触发的启动请求
type ProtocolLaunchRequest struct {
	GameID string `json:"game_id"`           // 游戏库中的稳定 ID（必填）
	RawURL string `json:"raw_url,omitempty"` // 原始协议 URL（调试用途）
}

type MCPListGamesRequest struct {
	Limit  int             `json:"limit"`
	Offset int             `json:"offset"`
	Meta   json.RawMessage `json:"_meta,omitempty"`
}

type MCPGetGameRequest struct {
	GameID MCPGameID       `json:"game_id"`
	Meta   json.RawMessage `json:"_meta,omitempty"`
}

type MCPStartGameRequest struct {
	GameID MCPGameID       `json:"game_id"`
	Meta   json.RawMessage `json:"_meta,omitempty"`
}

type MCPGetPlaySessionsRequest struct {
	GameID MCPGameID       `json:"game_id"`
	Limit  int             `json:"limit"`
	Offset int             `json:"offset"`
	Meta   json.RawMessage `json:"_meta,omitempty"`
}

type MCPMetadataSearchRequest struct {
	Name  string          `json:"name"`
	Limit int             `json:"limit"`
	Meta  json.RawMessage `json:"_meta,omitempty"`
}

type MCPGameStatisticRequest struct {
	Period string          `json:"period"`
	Meta   json.RawMessage `json:"_meta,omitempty"`
}
