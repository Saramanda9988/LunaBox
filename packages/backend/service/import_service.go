package service

import (
	"context"
	"database/sql"
	"fmt"
	"lunabox/backend/appconf"
	"lunabox/backend/applog"
	"lunabox/backend/common/enums"
	"lunabox/backend/common/hooks"
	"lunabox/backend/common/importpath"
	"lunabox/backend/common/vo"
	"lunabox/backend/models"
	"lunabox/backend/service/gamehelper"
	"lunabox/backend/service/importer"
	"lunabox/backend/utils/apputils"
	"lunabox/backend/utils/metadata"
	"os"
	"path/filepath"
	goruntime "runtime"
	"slices"
	"strings"
	"sync"
	"time"
	"unicode"

	"github.com/google/uuid"
	"lunabox/backend/appruntime"
)

// ImportResult 导入结果
type ImportResult struct {
	Success          int      `json:"success"`           // 成功导入数量
	Skipped          int      `json:"skipped"`           // 跳过数量（已存在）
	Failed           int      `json:"failed"`            // 失败数量
	FailedNames      []string `json:"failed_names"`      // 失败的游戏名称
	SkippedNames     []string `json:"skipped_names"`     // 跳过的游戏名称
	SessionsImported int      `json:"sessions_imported"` // 导入的游玩记录数量
}

// PreviewGame 预览导入的游戏信息
type PreviewGame struct {
	Name         string    `json:"name"`
	Developer    string    `json:"developer"`
	SourceType   string    `json:"source_type"`
	SourceID     string    `json:"source_id"`
	Path         string    `json:"path"`
	Exists       bool      `json:"exists"`
	ConflictType string    `json:"conflict_type"`
	ExistingID   string    `json:"existing_id"`
	ExistingName string    `json:"existing_name"`
	AddTime      time.Time `json:"add_time"`
	HasPath      bool      `json:"has_path"`
}

type LibraryDirectorySelection struct {
	Directory               string `json:"directory"`
	InitialDirectoryInvalid bool   `json:"initial_directory_invalid"`
}

type ImportService struct {
	ctx               context.Context
	db                *sql.DB
	config            *appconf.AppConfig
	gameService       *GameService
	bangumiService    *BangumiService
	hikarinagiService *HikarinagiService
	kungalService     *KungalService
	sessionService    *SessionService
	hookBus           hooks.Bus
	runtime           appruntime.Runtime
}

func NewImportService() *ImportService {
	return &ImportService{runtime: appruntime.Unavailable()}
}

//wails:ignore
func (s *ImportService) Init(ctx context.Context, db *sql.DB, config *appconf.AppConfig) {
	s.ctx = ctx
	s.db = db
	s.config = config
}

//wails:ignore
func (s *ImportService) SetRuntime(runtime appruntime.Runtime) {
	if runtime != nil {
		s.runtime = runtime
	}
}

// SetGameService 设置 GameService（用于写入导入的游戏）。
//
//wails:ignore
func (s *ImportService) SetGameService(gameService *GameService) {
	s.gameService = gameService
}

// SetSessionService 设置 SessionService（用于导入游玩记录）。
//
//wails:ignore
func (s *ImportService) SetSessionService(sessionService *SessionService) {
	s.sessionService = sessionService
}

//wails:ignore
func (s *ImportService) SetHookBus(bus hooks.Bus) {
	s.hookBus = hooks.SafeBus(bus)
}

//wails:ignore
func (s *ImportService) SetBangumiService(bangumiService *BangumiService) {
	s.bangumiService = bangumiService
}

//wails:ignore
func (s *ImportService) SetHikarinagiService(hikarinagiService *HikarinagiService) {
	s.hikarinagiService = hikarinagiService
}

//wails:ignore
func (s *ImportService) SetKungalService(kungalService *KungalService) {
	s.kungalService = kungalService
}

func (s *ImportService) importerDependencies() importer.Dependencies {
	var addSessions func([]models.PlaySession) error
	if s.sessionService != nil {
		addSessions = s.sessionService.BatchAddPlaySessions
	}

	committer := s.importCommitter()
	return importer.Dependencies{
		Ctx:                          s.ctx,
		ListGames:                    committer.ListGames,
		AddGame:                      s.gameService.AddGameFromWebMetadata,
		AddItems:                     committer.AddItems,
		AddSessions:                  addSessions,
		AllowDuplicateMetadataImport: s.config != nil && s.config.AllowDuplicateMetadataImport,
	}
}

func (s *ImportService) importCommitter() *importer.Committer {
	deps := importer.CommitDependencies{
		Ctx:                    s.ctx,
		DB:                     s.db,
		AllowDuplicateMetadata: s.config != nil && s.config.AllowDuplicateMetadataImport,
	}
	if s.gameService != nil {
		deps.UpdateCoverURL = s.gameService.updateCoverURL
		if s.gameService.imageTaskStarter != nil {
			deps.StartCoverDownloads = func(items []importer.CoverDownloadItem) string {
				serviceItems := make([]CoverImageDownloadItem, 0, len(items))
				for _, item := range items {
					serviceItems = append(serviceItems, CoverImageDownloadItem{
						GameID:   item.GameID,
						GameName: item.GameName,
						CoverURL: item.CoverURL,
					})
				}
				return s.gameService.imageTaskStarter(serviceItems)
			}
		}
	}
	return importer.NewCommitter(deps)
}

func previewGamesFromImporter(previews []importer.PreviewGame) []PreviewGame {
	if previews == nil {
		return nil
	}

	result := make([]PreviewGame, 0, len(previews))
	for _, preview := range previews {
		result = append(result, PreviewGame(preview))
	}
	return result
}

// =================== PotatoVN 导入功能 ====================

// SelectZipFile 选择要导入的 ZIP 文件
func (s *ImportService) SelectZipFile() (string, error) {
	selection, err := s.runtime.OpenFile(appruntime.OpenDialogOptions{
		Title: "选择 PotatoVN 导出的 ZIP 文件",
		Filters: []appruntime.FileFilter{
			{
				DisplayName: "ZIP 文件",
				Pattern:     "*.zip",
			},
		},
	})
	return selection, err
}

// ImportFromPotatoVN 从 PotatoVN 导出的 ZIP 文件导入数据
func (s *ImportService) ImportFromPotatoVN(zipPath string, skipNoPath bool) (ImportResult, error) {
	return s.ImportFromPotatoVNWithOptions(zipPath, skipNoPath, importer.SamePathActionSkip)
}

func (s *ImportService) ImportFromPotatoVNWithOptions(zipPath string, skipNoPath bool, samePathAction string) (ImportResult, error) {
	result, err := importer.NewPotatoVNImporter(s.importerDependencies()).Import(zipPath, skipNoPath, samePathAction)
	return ImportResult(result), err
}

func (s *ImportService) ImportFromPotatoVNWithSelection(zipPath string, skipNoPath bool, samePathAction string, selections []vo.ImportSelection) (ImportResult, error) {
	if len(selections) == 0 {
		return emptyServiceImportResult(), nil
	}
	result, err := importer.NewPotatoVNImporter(s.importerDependencies()).ImportSelected(zipPath, skipNoPath, samePathAction, selections)
	return ImportResult(result), err
}

// PreviewImport 预览 PotatoVN 导入内容（不实际导入）
func (s *ImportService) PreviewImport(zipPath string) ([]PreviewGame, error) {
	previews, err := importer.NewPotatoVNImporter(s.importerDependencies()).Preview(zipPath)
	return previewGamesFromImporter(previews), err
}

// =================== YukiHub 导入功能 ====================

// SelectYukiHubBackup 选择 YukiHub 导出的备份文件。
func (s *ImportService) SelectYukiHubBackup() (string, error) {
	selection, err := s.runtime.OpenFile(appruntime.OpenDialogOptions{
		Title: "选择 YukiHub 备份文件",
		Filters: []appruntime.FileFilter{
			{
				DisplayName: "YukiHub 备份",
				Pattern:     "*.ykbak;*.json",
			},
		},
	})
	return selection, err
}

// PreviewYukiHubImport 预览 YukiHub 备份中的游戏。
func (s *ImportService) PreviewYukiHubImport(backupPath string) ([]PreviewGame, error) {
	previews, err := importer.NewYukiHubImporter(s.importerDependencies()).Preview(backupPath)
	return previewGamesFromImporter(previews), err
}

// ImportFromYukiHub 从 YukiHub 备份导入游戏与游玩记录。
func (s *ImportService) ImportFromYukiHub(backupPath string, skipNoPath bool) (ImportResult, error) {
	return s.ImportFromYukiHubWithOptions(backupPath, skipNoPath, importer.SamePathActionSkip)
}

func (s *ImportService) ImportFromYukiHubWithOptions(backupPath string, skipNoPath bool, samePathAction string) (ImportResult, error) {
	result, err := importer.NewYukiHubImporter(s.importerDependencies()).Import(backupPath, skipNoPath, samePathAction)
	return ImportResult(result), err
}

func (s *ImportService) ImportFromYukiHubWithSelection(backupPath string, skipNoPath bool, samePathAction string, selections []vo.ImportSelection) (ImportResult, error) {
	if len(selections) == 0 {
		return emptyServiceImportResult(), nil
	}
	result, err := importer.NewYukiHubImporter(s.importerDependencies()).ImportSelected(backupPath, skipNoPath, samePathAction, selections)
	return ImportResult(result), err
}

// =================== Playnite 导入功能 ====================

// SelectJSONFile 选择要导入的 Playnite ZIP 或旧版 JSON 文件
func (s *ImportService) SelectJSONFile() (string, error) {
	selection, err := s.runtime.OpenFile(appruntime.OpenDialogOptions{
		Title: "选择 Playnite 导出的 ZIP 或 JSON 文件",
		Filters: []appruntime.FileFilter{
			{
				DisplayName: "Playnite 导出文件",
				Pattern:     "*.zip;*.json",
			},
		},
	})
	return selection, err
}

// PreviewPlayniteImport 预览 Playnite 导入内容（不实际导入）
func (s *ImportService) PreviewPlayniteImport(jsonPath string) ([]PreviewGame, error) {
	previews, err := importer.NewPlayniteImporter(s.importerDependencies()).Preview(jsonPath)
	return previewGamesFromImporter(previews), err
}

// ImportFromPlaynite 从 Playnite 导出的 JSON 文件导入数据
func (s *ImportService) ImportFromPlaynite(jsonPath string, skipNoPath bool) (ImportResult, error) {
	return s.ImportFromPlayniteWithOptions(jsonPath, skipNoPath, importer.SamePathActionSkip)
}

func (s *ImportService) ImportFromPlayniteWithOptions(jsonPath string, skipNoPath bool, samePathAction string) (ImportResult, error) {
	result, err := importer.NewPlayniteImporter(s.importerDependencies()).Import(jsonPath, skipNoPath, samePathAction)
	return ImportResult(result), err
}

func (s *ImportService) ImportFromPlayniteWithSelection(jsonPath string, skipNoPath bool, samePathAction string, selections []vo.ImportSelection) (ImportResult, error) {
	if len(selections) == 0 {
		return emptyServiceImportResult(), nil
	}
	result, err := importer.NewPlayniteImporter(s.importerDependencies()).ImportSelected(jsonPath, skipNoPath, samePathAction, selections)
	return ImportResult(result), err
}

// =================== Vnite 导入功能 ====================

// SelectVniteDirectory 选择 Vnite 导出的数据库目录
func (s *ImportService) SelectVniteDirectory() (string, error) {
	selection, err := s.runtime.OpenDirectory(appruntime.OpenDialogOptions{
		Title: "选择 Vnite 导出的数据库目录",
	})
	return selection, err
}

// PreviewVniteImport 预览 Vnite 导入内容（不实际导入）
func (s *ImportService) PreviewVniteImport(vniteDir string) ([]PreviewGame, error) {
	previews, err := importer.NewVniteImporter(s.importerDependencies()).Preview(vniteDir)
	return previewGamesFromImporter(previews), err
}

// ImportFromVnite 从 Vnite 导出的数据库目录导入数据
func (s *ImportService) ImportFromVnite(vniteDir string, skipNoPath bool) (ImportResult, error) {
	return s.ImportFromVniteWithOptions(vniteDir, skipNoPath, importer.SamePathActionSkip)
}

func (s *ImportService) ImportFromVniteWithOptions(vniteDir string, skipNoPath bool, samePathAction string) (ImportResult, error) {
	result, err := importer.NewVniteImporter(s.importerDependencies()).Import(vniteDir, skipNoPath, samePathAction)
	return ImportResult(result), err
}

func (s *ImportService) ImportFromVniteWithSelection(vniteDir string, skipNoPath bool, samePathAction string, selections []vo.ImportSelection) (ImportResult, error) {
	if len(selections) == 0 {
		return emptyServiceImportResult(), nil
	}
	result, err := importer.NewVniteImporter(s.importerDependencies()).ImportSelected(vniteDir, skipNoPath, samePathAction, selections)
	return ImportResult(result), err
}

// =================== ReinaManager 导入功能 ====================

// SelectReinaManagerDatabase 选择 ReinaManager 导出的 SQLite 数据库备份。
func (s *ImportService) SelectReinaManagerDatabase() (string, error) {
	selection, err := s.runtime.OpenFile(appruntime.OpenDialogOptions{
		Title: "选择 ReinaManager 数据库备份",
		Filters: []appruntime.FileFilter{
			{
				DisplayName: "SQLite 数据库",
				Pattern:     "*.db;*.sqlite;*.sqlite3",
			},
		},
	})
	return selection, err
}

// PreviewReinaManagerImport 预览 ReinaManager 数据库备份中的游戏。
func (s *ImportService) PreviewReinaManagerImport(dbPath string) ([]PreviewGame, error) {
	previews, err := importer.NewReinaManagerImporter(s.importerDependencies()).Preview(dbPath)
	return previewGamesFromImporter(previews), err
}

// ImportFromReinaManager 从 ReinaManager SQLite 数据库备份导入数据。
func (s *ImportService) ImportFromReinaManager(dbPath string, skipNoPath bool) (ImportResult, error) {
	return s.ImportFromReinaManagerWithOptions(dbPath, skipNoPath, importer.SamePathActionSkip)
}

func (s *ImportService) ImportFromReinaManagerWithOptions(dbPath string, skipNoPath bool, samePathAction string) (ImportResult, error) {
	result, err := importer.NewReinaManagerImporter(s.importerDependencies()).Import(dbPath, skipNoPath, samePathAction)
	return ImportResult(result), err
}

func (s *ImportService) ImportFromReinaManagerWithSelection(dbPath string, skipNoPath bool, samePathAction string, selections []vo.ImportSelection) (ImportResult, error) {
	if len(selections) == 0 {
		return emptyServiceImportResult(), nil
	}
	result, err := importer.NewReinaManagerImporter(s.importerDependencies()).ImportSelected(dbPath, skipNoPath, samePathAction, selections)
	return ImportResult(result), err
}

// =================== Steam 本地库导入功能 ====================

// PreviewSteamLocalImport 扫描本机已安装 Steam 游戏并预览导入内容。
func (s *ImportService) PreviewSteamLocalImport() ([]PreviewGame, error) {
	previews, err := importer.NewSteamImporter(s.importerDependencies()).Preview()
	return previewGamesFromImporter(previews), err
}

// ImportFromSteamLocal 从本机 Steam 库导入已安装游戏。
func (s *ImportService) ImportFromSteamLocal(skipNoPath bool) (ImportResult, error) {
	return s.ImportFromSteamLocalWithOptions(skipNoPath, importer.SamePathActionSkip)
}

func (s *ImportService) ImportFromSteamLocalWithOptions(skipNoPath bool, samePathAction string) (ImportResult, error) {
	language := ""
	if s.config != nil {
		language = s.config.Language
	}
	result, err := importer.NewSteamImporter(s.importerDependencies()).Import(
		skipNoPath,
		samePathAction,
		language,
		gamehelper.MetadataGetterOptions(s.config)...,
	)
	return ImportResult(result), err
}

func (s *ImportService) ImportFromSteamLocalWithSelection(skipNoPath bool, samePathAction string, selections []vo.ImportSelection) (ImportResult, error) {
	if len(selections) == 0 {
		return emptyServiceImportResult(), nil
	}
	language := ""
	if s.config != nil {
		language = s.config.Language
	}
	result, err := importer.NewSteamImporter(s.importerDependencies()).ImportSelected(
		skipNoPath,
		samePathAction,
		selections,
		language,
		gamehelper.MetadataGetterOptions(s.config)...,
	)
	return ImportResult(result), err
}

func emptyServiceImportResult() ImportResult {
	return ImportResult{
		FailedNames:  []string{},
		SkippedNames: []string{},
	}
}

// ==================== 批量导入功能 ====================

// SelectLibraryDirectory 选择游戏库目录，并仅将当前系统可访问的目录用于初始化对话框。
func (s *ImportService) SelectLibraryDirectory(initialDirectory string) (LibraryDirectorySelection, error) {
	initialDirectory = strings.TrimSpace(initialDirectory)
	validInitialDirectory := batchImportInitialDirectory(initialDirectory, goruntime.GOOS)
	selection, err := s.runtime.OpenDirectory(appruntime.OpenDialogOptions{
		Title:     "选择游戏库目录",
		Directory: validInitialDirectory,
	})
	return LibraryDirectorySelection{
		Directory:               selection,
		InitialDirectoryInvalid: initialDirectory != "" && validInitialDirectory == "",
	}, err
}

func batchImportInitialDirectory(directory string, goos string) string {
	directory = strings.TrimSpace(directory)
	if directory == "" {
		return ""
	}

	if goos == "windows" {
		if strings.HasPrefix(directory, "/") && !strings.HasPrefix(directory, "//") {
			return ""
		}
		directory = strings.ReplaceAll(directory, "/", `\`)
	} else if strings.Contains(directory, `\`) {
		return ""
	}

	directory = filepath.Clean(directory)
	if !filepath.IsAbs(directory) {
		return ""
	}

	info, err := os.Stat(directory)
	if err != nil || !info.IsDir() {
		return ""
	}
	return directory
}

// ScanLibraryDirectory 扫描游戏库目录，返回默认待导入候选项和路径阶段跳过项。
func (s *ImportService) ScanLibraryDirectory(libraryPath string) (vo.BatchImportScanResult, error) {
	return s.scanLibraryDirectory(libraryPath, vo.BatchImportScanOptions{})
}

// ScanLibraryDirectoryWithOptions 按指定模式扫描游戏库目录。
func (s *ImportService) ScanLibraryDirectoryWithOptions(libraryPath string, options vo.BatchImportScanOptions) (vo.BatchImportScanResult, error) {
	return s.scanLibraryDirectory(libraryPath, options)
}

func (s *ImportService) scanLibraryDirectory(libraryPath string, options vo.BatchImportScanOptions) (vo.BatchImportScanResult, error) {
	var candidates []vo.BatchImportCandidate
	var result vo.BatchImportScanResult

	excludeKeywords := defaultImportExcludeKeywords()
	const maxDepth = 7
	candidatesMap := make(map[string]vo.BatchImportCandidate)

	scanOptions := normalizeBatchImportScanOptions(options)
	var err error
	if scanOptions.ScanMode == "hierarchy" {
		err = s.scanDirectoryByHierarchy(libraryPath, scanOptions.HierarchyDepth, candidatesMap)
	} else {
		err = s.scanDirectoryRecursive(libraryPath, libraryPath, 0, maxDepth, excludeKeywords, scanOptions.ScanNameMode, scanOptions.NameDepth, candidatesMap)
	}
	if err != nil {
		applog.LogErrorf(s.ctx, "ScanLibraryDirectory: failed to scan directory: %v", err)
		return result, fmt.Errorf("扫描目录失败: %w", err)
	}

	for _, candidate := range candidatesMap {
		candidates = append(candidates, candidate)
	}

	idx, err := s.importCommitter().LoadIndex()
	if err != nil {
		applog.LogErrorf(s.ctx, "ScanLibraryDirectory: failed to load import index: %v", err)
		return result, fmt.Errorf("加载导入索引失败: %w", err)
	}

	result = importer.SplitScanCandidates(candidates, idx, s.config != nil && s.config.AllowDuplicateMetadataImport)
	applog.LogInfof(s.ctx, "ScanLibraryDirectory: found %d game candidates, %d importable, %d skipped", len(candidates), len(result.Candidates), result.Skipped)
	return result, nil
}

func normalizeBatchImportScanOptions(options vo.BatchImportScanOptions) vo.BatchImportScanOptions {
	if options.ScanMode != "hierarchy" {
		options.ScanMode = "scan"
	}
	if options.ScanNameMode != "parent" {
		options.ScanNameMode = "depth"
	}
	if options.NameDepth < 0 {
		options.NameDepth = 0
	}
	if options.HierarchyDepth < 0 {
		options.HierarchyDepth = 0
	}
	return options
}

// scanDirectoryRecursive 递归扫描目录，找到所有包含可执行文件的目录
func (s *ImportService) scanDirectoryRecursive(
	rootPath string,
	currentPath string,
	currentDepth int,
	maxDepth int,
	excludeKeywords []string,
	scanNameMode string,
	nameDepth int,
	candidatesMap map[string]vo.BatchImportCandidate,
) error {
	if currentDepth > maxDepth {
		return nil
	}

	entries, err := os.ReadDir(currentPath)
	if err != nil {
		applog.LogWarningf(s.ctx, "scanDirectoryRecursive: failed to read dir %s: %v", currentPath, err)
		return nil
	}

	executables := apputils.FindExecutables(currentPath, excludeKeywords)
	if len(executables) > 0 {
		relativePath, _ := filepath.Rel(rootPath, currentPath)
		folderName := filepath.Base(currentPath)
		if relativePath != "." && relativePath != "" {
			folderName = relativePath
		}

		selectedExe := apputils.SelectBestExecutable(executables, folderName)
		searchName := scanSearchName(rootPath, currentPath, scanNameMode, nameDepth)
		candidatesMap[currentPath] = vo.BatchImportCandidate{
			FolderPath:    currentPath,
			GameDirectory: scanGameDirectory(rootPath, currentPath, scanNameMode, nameDepth),
			FolderName:    folderName,
			Executables:   executables,
			SelectedExe:   selectedExe,
			SearchName:    searchName,
			IsSelected:    true,
			MatchStatus:   "pending",
		}
		return nil
	}

	for _, entry := range entries {
		if !entry.IsDir() {
			continue
		}

		if shouldSkipImportDirectory(entry.Name()) {
			continue
		}

		subPath := filepath.Join(currentPath, entry.Name())
		if err := s.scanDirectoryRecursive(rootPath, subPath, currentDepth+1, maxDepth, excludeKeywords, scanNameMode, nameDepth, candidatesMap); err != nil {
			continue
		}
	}

	return nil
}

func (s *ImportService) scanDirectoryByHierarchy(
	rootPath string,
	hierarchyDepth int,
	candidatesMap map[string]vo.BatchImportCandidate,
) error {
	currentDirs := []string{rootPath}
	for depth := 0; depth <= hierarchyDepth; depth++ {
		nextDirs := make([]string, 0)
		for _, dir := range currentDirs {
			entries, err := os.ReadDir(dir)
			if err != nil {
				applog.LogWarningf(s.ctx, "scanDirectoryByHierarchy: failed to read dir %s: %v", dir, err)
				continue
			}
			for _, entry := range entries {
				if !entry.IsDir() || shouldSkipImportDirectory(entry.Name()) {
					continue
				}
				nextDirs = append(nextDirs, filepath.Join(dir, entry.Name()))
			}
		}
		currentDirs = nextDirs
		if len(currentDirs) == 0 {
			break
		}
	}

	for _, dir := range currentDirs {
		relativePath, _ := filepath.Rel(rootPath, dir)
		folderName := filepath.Base(dir)
		if relativePath != "." && relativePath != "" {
			folderName = relativePath
		}
		candidatesMap[dir] = vo.BatchImportCandidate{
			FolderPath:    dir,
			GameDirectory: dir,
			FolderName:    folderName,
			Executables:   []string{},
			SelectedExe:   dir,
			SearchName:    importpath.CleanSearchName(filepath.Base(dir)),
			IsSelected:    true,
			MatchStatus:   "pending",
		}
	}
	return nil
}

// scanSearchName 取扫描到的游戏目录的搜索名，并清洗掉日期、品牌、版本等无关内容。
func scanSearchName(rootPath string, currentPath string, scanNameMode string, nameDepth int) string {
	return importpath.CleanSearchName(rawScanSearchName(rootPath, currentPath, scanNameMode, nameDepth))
}

func rawScanSearchName(rootPath string, currentPath string, scanNameMode string, nameDepth int) string {
	if scanNameMode == "parent" {
		return filepath.Base(currentPath)
	}

	relativePath, err := filepath.Rel(rootPath, currentPath)
	if err != nil || relativePath == "." || relativePath == "" {
		return filepath.Base(currentPath)
	}

	parts := strings.FieldsFunc(relativePath, func(r rune) bool {
		return r == filepath.Separator || r == '/' || r == '\\'
	})
	if nameDepth >= 0 && nameDepth < len(parts) && strings.TrimSpace(parts[nameDepth]) != "" {
		return parts[nameDepth]
	}
	return filepath.Base(currentPath)
}

func scanGameDirectory(rootPath string, currentPath string, scanNameMode string, nameDepth int) string {
	if scanNameMode != "depth" {
		return currentPath
	}

	relativePath, err := filepath.Rel(rootPath, currentPath)
	if err != nil || relativePath == "." || relativePath == "" {
		return currentPath
	}

	parts := strings.FieldsFunc(relativePath, func(r rune) bool {
		return r == filepath.Separator || r == '/' || r == '\\'
	})
	if nameDepth < 0 || nameDepth >= len(parts) {
		return currentPath
	}
	return filepath.Join(append([]string{rootPath}, parts[:nameDepth+1]...)...)
}

func shouldSkipImportDirectory(name string) bool {
	lowerName := strings.ToLower(name)
	return lowerName == "system" || lowerName == "windows" ||
		lowerName == "program files" || lowerName == "program files (x86)" ||
		strings.HasPrefix(lowerName, ".") ||
		lowerName == "node_modules" || lowerName == "__pycache__"
}

// ==================== 元数据获取与批量导入 ====================

// FetchMetadataForCandidate 为单个候选项获取元数据（带限流）
func (s *ImportService) FetchMetadataForCandidate(searchName string) (vo.BatchImportCandidate, error) {
	result := vo.BatchImportCandidate{
		SearchName:  searchName,
		MatchStatus: "not_found",
	}
	sources := s.getConfiguredMetadataSearchSources(s.ctx)

	for _, src := range sources {
		metaResults, err := src.fetchCandidates(searchName)
		if err == nil && len(metaResults) > 0 && metaResults[0].Game.Name != "" {
			game := metaResults[0].Game
			result.MatchedGame = &game
			result.MatchedTags = metaResults[0].Tags
			result.MatchSource = src.source
			result.MatchStatus = "matched"
			return result, nil
		}
		if err != nil {
			applog.LogWarningf(s.ctx, "FetchMetadataForCandidate: failed to fetch metadata from %v for %s: %v", src.source, searchName, err)
		}
	}

	applog.LogWarningf(s.ctx, "FetchMetadataForCandidate: no metadata found for %s", searchName)
	return result, nil
}

const importMetadataNameSimilarityThreshold = 0.75

// FetchMetadataForCandidateWithPreference fetches and filters metadata for bulk import.
// A configured preferred source is authoritative. Without one, the search name is
// used as the reference for every enabled source.
func (s *ImportService) FetchMetadataForCandidateWithPreference(searchName string, preferredSource enums.SourceType) (vo.BatchImportMetadataMatchResult, error) {
	return s.FetchMetadataForCandidateWithPreferenceContext(s.ctx, searchName, preferredSource)
}

// FetchMetadataForCandidateWithPreferenceContext 同 FetchMetadataForCandidateWithPreference，ctx 取消时中断各来源的请求，
// 返回 ctx 的错误（这时的结果不完整，不应当作匹配结果）。
// 传入本地 executable 路径时，按源执行「快路径 → 零网络消歧 → 慢路径补搜」。
func (s *ImportService) FetchMetadataForCandidateWithPreferenceContext(ctx context.Context, searchName string, preferredSource enums.SourceType, executable ...string) (vo.BatchImportMetadataMatchResult, error) {
	var lazy *lazyClues
	if len(executable) > 0 && strings.TrimSpace(executable[0]) != "" {
		lazy = newLazyClues(executable[0])
	}
	result, err := s.fetchMetadataForCandidateWithPreference(ctx, searchName, preferredSource, lazy)
	if ctxErr := ctx.Err(); ctxErr != nil {
		return result, ctxErr
	}
	return result, err
}

func (s *ImportService) fetchMetadataForCandidateWithPreference(ctx context.Context, searchName string, preferredSource enums.SourceType, lazy *lazyClues) (vo.BatchImportMetadataMatchResult, error) {
	searchName = strings.TrimSpace(searchName)
	result := vo.BatchImportMetadataMatchResult{
		SearchName:      searchName,
		PreferredSource: gamehelper.NormalizeMetadataSourceType(preferredSource),
		Matches:         []vo.GameMetadataFromWebVO{},
		Candidates:      []vo.GameMetadataFromWebVO{},
		SourceErrors:    []vo.BatchImportMetadataSourceError{},
	}
	if searchName == "" {
		result.PreferredError = "搜索名称为空"
		return result, nil
	}

	sources := s.getConfiguredMetadataSearchSources(ctx)
	if len(sources) == 0 {
		result.PreferredError = "没有可用的数据源"
		return result, nil
	}

	var steamByID func(appID string) (vo.GameMetadataFromWebVO, bool)
	if s.gameService != nil {
		steamByID = s.gameService.steamLookupByID(ctx)
	}

	// 无偏好数据源：按源并行执行第 1/2 阶段（快路径 + 零网络开发商消歧）。
	// 任一来源已获得高置信唯一命中时立即结束；全未命中时才按用户配置的来源顺序逐源补搜，命中即停。
	if result.PreferredSource == "" || result.PreferredSource == enums.Local {
		sessions := make([]*sourceLookupSession, len(sources))
		outcomes := make([]sourceLookupOutcome, len(sources))
		var wg sync.WaitGroup
		wg.Add(len(sources))
		for i, src := range sources {
			src := src
			opts := sourceLookupOptions{
				allowFallback:  lazy != nil,
				fetchSteamByID: steamByID,
			}
			sessions[i] = newSourceLookupSession(src.source, searchName, lazy, opts, func(q string) sourceFetchResult {
				matches, sourceErr := fetchImportMetadataSource(src, q)
				return sourceFetchResult{matches: matches, sourceErr: sourceErr}
			})
			go func(i int) {
				defer wg.Done()
				outcomes[i] = sessions[i].runFastAndDisambiguate(ctx)
			}(i)
		}
		wg.Wait()
		if ctxErr := ctx.Err(); ctxErr != nil {
			return result, ctxErr
		}

		hasMatch := false
		for _, o := range outcomes {
			if o.best != nil {
				hasMatch = true
				break
			}
		}
		if !hasMatch && lazy != nil {
			for i, session := range sessions {
				if ctxErr := ctx.Err(); ctxErr != nil {
					return result, ctxErr
				}
				if outcomes[i].ambiguous || !session.canFallback() {
					continue
				}
				outcomes[i] = session.runFallback(ctx)
				if ctxErr := ctx.Err(); ctxErr != nil {
					return result, ctxErr
				}
				if outcomes[i].best != nil {
					break
				}
			}
		}

		selected := make([]vo.GameMetadataFromWebVO, 0, len(outcomes))
		for _, o := range outcomes {
			result.Candidates = append(result.Candidates, o.candidates...)
			if o.sourceErr != nil {
				result.SourceErrors = append(result.SourceErrors, *o.sourceErr)
				applog.LogWarningf(s.ctx, "FetchMetadataForCandidateWithPreference: source %s failed for %s: %s", o.source, searchName, o.sourceErr.Error)
			}
			if o.best != nil {
				selected = append(selected, *o.best)
			}
		}
		result.Matches = attachImportMetadataSources(selected)
		return result, nil
	}

	preferredGetter, ok := findMetadataSearchSource(sources, result.PreferredSource)
	if !ok {
		result.PreferredError = fmt.Sprintf("偏好数据源 %s 未启用或不可用", result.PreferredSource)
		return result, nil
	}

	// 有偏好数据源：先仅对偏好源执行「快路径 → 零网络消歧 → 慢路径补搜」。
	preferredOutcome := resolveSource(ctx, result.PreferredSource, searchName, lazy, sourceLookupOptions{
		authoritative:  true,
		allowFallback:  lazy != nil,
		fetchSteamByID: steamByID,
	}, func(q string) sourceFetchResult {
		matches, sourceErr := fetchImportMetadataSource(preferredGetter, q)
		return sourceFetchResult{matches: matches, sourceErr: sourceErr}
	})
	if ctxErr := ctx.Err(); ctxErr != nil {
		return result, ctxErr
	}
	result.Candidates = append(result.Candidates, preferredOutcome.candidates...)
	if preferredOutcome.sourceErr != nil && preferredOutcome.best == nil {
		result.PreferredError = preferredOutcome.sourceErr.Error
		result.PreferredRateLimited = preferredOutcome.sourceErr.RateLimited
		result.SourceErrors = append(result.SourceErrors, *preferredOutcome.sourceErr)
		applog.LogWarningf(s.ctx, "FetchMetadataForCandidateWithPreference: preferred source %s failed for %s: %s", result.PreferredSource, searchName, preferredOutcome.sourceErr.Error)
		return result, nil
	}
	if preferredOutcome.best == nil {
		result.PreferredNoResult = true
		if preferredOutcome.ambiguous {
			result.PreferredError = "偏好数据源存在多个同名候选，请手动选择"
		} else {
			result.PreferredError = "偏好数据源未找到匹配结果"
		}
		return result, nil
	}

	preferredMatch := *preferredOutcome.best
	result.PreferredMatched = true
	selected := []vo.GameMetadataFromWebVO{preferredMatch}
	referenceNames := importMetadataMatchNames(preferredMatch)
	remainingQuery := searchName
	if preferredOutcome.winningQuery != "" && preferredOutcome.winningQuery != preferredMatch.Game.SourceID {
		remainingQuery = preferredOutcome.winningQuery
	}
	remainingSources := make([]metadataSearchSource, 0, len(sources)-1)
	for _, src := range sources {
		if gamehelper.NormalizeMetadataSourceType(src.source) != result.PreferredSource {
			remainingSources = append(remainingSources, src)
		}
	}

	// 内置 ID 对照表能由基底的 ID 查出其他来源的 ID 时，以它为准挑选同一个游戏，比按名称相似度可靠。
	var mappedIDs map[enums.SourceType]string
	if s.gameService != nil {
		mappedIDs = s.gameService.mappedMetadataSourceIDs(map[enums.SourceType]string{result.PreferredSource: preferredMatch.Game.SourceID})
	}
	// 高级组合策略要用到的来源：按名称没匹配上但查得到 ID 时按 ID 获取。
	var strategySources []enums.SourceType
	if s.config != nil {
		if strategy := s.config.Strategy(); strategy.Active() && strategy.Base == result.PreferredSource {
			strategySources = gamehelper.StrategySources(strategy, result.PreferredSource)
		}
	}

	for _, sourceResult := range fetchImportMetadataSources(remainingSources, remainingQuery) {
		result.Candidates = append(result.Candidates, sourceResult.matches...)
		source := gamehelper.NormalizeMetadataSourceType(sourceResult.source)
		mappedID := mappedIDs[source]
		if sourceResult.sourceErr != nil {
			result.SourceErrors = append(result.SourceErrors, *sourceResult.sourceErr)
			applog.LogWarningf(s.ctx, "FetchMetadataForCandidateWithPreference: source %s failed for %s: %s", sourceResult.source, remainingQuery, sourceResult.sourceErr.Error)
		}
		match, matched := selectImportMetadataMatchByID(sourceResult.matches, mappedID)
		if !matched && (mappedID == "" || !slices.Contains(strategySources, source)) {
			match, matched = selectBestImportMetadataMatch(sourceResult.matches, referenceNames, importMetadataNameSimilarityThreshold)
		}
		if !matched && mappedID != "" && slices.Contains(strategySources, source) {
			match, matched = s.fetchImportMetadataByID(ctx, source, mappedID)
		}
		if matched {
			selected = append(selected, match)
		}
	}

	result.Matches = attachImportMetadataSources(selected)
	result.Composed, result.FieldSources = s.composeImportMatches(result.PreferredSource, result.Matches)
	return result, nil
}

// selectImportMetadataMatchByID 在候选里找 ID 为 sourceID 的结果。
func selectImportMetadataMatchByID(matches []vo.GameMetadataFromWebVO, sourceID string) (vo.GameMetadataFromWebVO, bool) {
	sourceID = strings.ToLower(strings.TrimSpace(sourceID))
	if sourceID == "" {
		return vo.GameMetadataFromWebVO{}, false
	}
	for _, match := range matches {
		if strings.ToLower(strings.TrimSpace(match.Game.SourceID)) == sourceID {
			return match, true
		}
	}
	return vo.GameMetadataFromWebVO{}, false
}

// fetchImportMetadataByID 按来源与 ID 获取元数据（组合策略要用到、但按名称没有搜到的来源）。
func (s *ImportService) fetchImportMetadataByID(ctx context.Context, source enums.SourceType, sourceID string) (vo.GameMetadataFromWebVO, bool) {
	if s.gameService == nil {
		return vo.GameMetadataFromWebVO{}, false
	}
	result, err := s.gameService.fetchMetadataResultBySource(ctx, source, strings.ToLower(sourceID))
	if err != nil {
		applog.LogWarningf(s.ctx, "FetchMetadataForCandidateWithPreference: fetch %s/%s by mapped ID failed: %v", source, sourceID, err)
		return vo.GameMetadataFromWebVO{}, false
	}
	if gamehelper.IsEmptyGame(result.Game) || strings.TrimSpace(result.Game.SourceID) == "" {
		return vo.GameMetadataFromWebVO{}, false
	}
	return vo.GameMetadataFromWebVO{Source: source, Game: result.Game, Tags: result.Tags}, true
}

type importMetadataSourceResult struct {
	source    enums.SourceType
	matches   []vo.GameMetadataFromWebVO
	sourceErr *vo.BatchImportMetadataSourceError
}

func fetchImportMetadataSources(sources []metadataSearchSource, searchName string) []importMetadataSourceResult {
	results := make([]importMetadataSourceResult, len(sources))
	var waitGroup sync.WaitGroup
	waitGroup.Add(len(sources))
	for index := range sources {
		go func(index int) {
			defer waitGroup.Done()
			matches, sourceErr := fetchImportMetadataSource(sources[index], searchName)
			results[index] = importMetadataSourceResult{
				source:    sources[index].source,
				matches:   matches,
				sourceErr: sourceErr,
			}
		}(index)
	}
	waitGroup.Wait()
	return results
}

func selectBestImportMetadataMatch(matches []vo.GameMetadataFromWebVO, referenceNames []string, minimumSimilarity float64) (vo.GameMetadataFromWebVO, bool) {
	bestIndex := -1
	bestScore := -1.0
	for index, match := range matches {
		if strings.TrimSpace(match.Game.SourceID) == "" {
			continue
		}
		score := importMetadataGameNameSimilarity(referenceNames, match.Game)
		if score > bestScore {
			bestIndex = index
			bestScore = score
		}
	}
	if bestIndex < 0 || bestScore < minimumSimilarity {
		return vo.GameMetadataFromWebVO{}, false
	}
	return matches[bestIndex], true
}

func importMetadataGameNameSimilarity(referenceNames []string, game models.Game) float64 {
	candidateNames := append([]string{game.Name}, game.Aliases...)
	bestScore := 0.0
	for _, referenceName := range referenceNames {
		for _, candidateName := range candidateNames {
			score := normalizedImportMetadataNameSimilarity(referenceName, candidateName)
			if score > bestScore {
				bestScore = score
			}
		}
	}
	return bestScore
}

func importMetadataMatchNames(match vo.GameMetadataFromWebVO) []string {
	return append([]string{match.Game.Name}, match.Game.Aliases...)
}

func normalizedImportMetadataNameSimilarity(left string, right string) float64 {
	leftRunes := []rune(normalizeImportMetadataName(left))
	rightRunes := []rune(normalizeImportMetadataName(right))
	if len(leftRunes) == 0 || len(rightRunes) == 0 {
		return 0
	}
	if string(leftRunes) == string(rightRunes) {
		return 1
	}
	maximumLength := len(leftRunes)
	if len(rightRunes) > maximumLength {
		maximumLength = len(rightRunes)
	}
	return 1 - float64(importMetadataLevenshteinDistance(leftRunes, rightRunes))/float64(maximumLength)
}

func normalizeImportMetadataName(name string) string {
	var builder strings.Builder
	for _, char := range strings.ToLower(strings.TrimSpace(name)) {
		if unicode.IsLetter(char) || unicode.IsDigit(char) {
			builder.WriteRune(char)
		}
	}
	return builder.String()
}

func importMetadataLevenshteinDistance(left []rune, right []rune) int {
	previous := make([]int, len(right)+1)
	current := make([]int, len(right)+1)
	for index := range previous {
		previous[index] = index
	}
	for leftIndex, leftChar := range left {
		current[0] = leftIndex + 1
		for rightIndex, rightChar := range right {
			cost := 0
			if leftChar != rightChar {
				cost = 1
			}
			deletion := previous[rightIndex+1] + 1
			insertion := current[rightIndex] + 1
			substitution := previous[rightIndex] + cost
			current[rightIndex+1] = min(deletion, insertion, substitution)
		}
		previous, current = current, previous
	}
	return previous[len(right)]
}

func attachImportMetadataSources(matches []vo.GameMetadataFromWebVO) []vo.GameMetadataFromWebVO {
	sources := make([]models.GameMetadataSource, 0, len(matches))
	seen := make(map[enums.SourceType]struct{}, len(matches))
	for _, match := range matches {
		sourceType := gamehelper.NormalizeMetadataSourceType(match.Source)
		sourceID := strings.TrimSpace(match.Game.SourceID)
		if sourceType == "" || sourceType == enums.Local || sourceID == "" {
			continue
		}
		if _, exists := seen[sourceType]; exists {
			continue
		}
		seen[sourceType] = struct{}{}
		sources = append(sources, models.GameMetadataSource{
			SourceType: sourceType,
			SourceID:   sourceID,
			CachedAt:   match.Game.CachedAt,
		})
	}

	for index := range matches {
		matches[index].Game.MetadataSources = append([]models.GameMetadataSource(nil), sources...)
	}
	return matches
}

func findMetadataSearchSource(sources []metadataSearchSource, source enums.SourceType) (metadataSearchSource, bool) {
	source = gamehelper.NormalizeMetadataSourceType(source)
	for _, item := range sources {
		if gamehelper.NormalizeMetadataSourceType(item.source) == source {
			return item, true
		}
	}
	return metadataSearchSource{}, false
}

func fetchImportMetadataSource(src metadataSearchSource, searchName string) ([]vo.GameMetadataFromWebVO, *vo.BatchImportMetadataSourceError) {
	metaResults, err := src.fetchCandidates(searchName)
	if err != nil {
		if isMetadataNoResultError(err) {
			return nil, nil
		}
		return nil, &vo.BatchImportMetadataSourceError{
			Source:      src.source,
			Error:       err.Error(),
			RateLimited: metadata.IsRateLimitError(err),
		}
	}
	matches := make([]vo.GameMetadataFromWebVO, 0, len(metaResults))
	for _, metaResult := range metaResults {
		if gamehelper.IsEmptyGame(metaResult.Game) {
			continue
		}
		matches = append(matches, vo.GameMetadataFromWebVO{
			Source: src.source,
			Game:   metaResult.Game,
			Tags:   metaResult.Tags,
		})
	}
	return matches, nil
}

func isMetadataNoResultError(err error) bool {
	if err == nil {
		return false
	}
	message := strings.ToLower(err.Error())
	return strings.Contains(message, "no results found") ||
		strings.Contains(message, "returned no game data") ||
		strings.Contains(message, "returned no data")
}

func (s *ImportService) getConfiguredMetadataSearchSources(ctx context.Context) []metadataSearchSource {
	getterOptions := gamehelper.MetadataGetterOptionsContext(ctx, s.config)
	vndbToken := ""
	language := ""
	if s.config != nil {
		vndbToken = s.config.VNDBAccessToken
		language = s.config.Language
	}

	configuredSources := gamehelper.ConfiguredMetadataSources(s.config)
	sources := make([]metadataSearchSource, 0, len(configuredSources))
	for _, source := range configuredSources {
		switch source {
		case enums.Bangumi:
			if s.bangumiService == nil {
				continue
			}
			sources = append(sources, metadataSearchSource{
				source: enums.Bangumi,
				fetchByName: func(name string) (metadata.MetadataResult, error) {
					return s.bangumiService.fetchMetadataByName(ctx, name)
				},
				fetchCandidatesByName: func(name string) ([]metadata.MetadataResult, error) {
					return s.bangumiService.fetchMetadataCandidatesByName(ctx, name)
				},
			})
		case enums.VNDB:
			getter := metadata.NewVNDBInfoGetterWithLanguage(language, getterOptions...)
			sources = append(sources, metadataSearchSource{
				source: enums.VNDB,
				fetchByName: func(name string) (metadata.MetadataResult, error) {
					return getter.FetchMetadataByName(name, vndbToken)
				},
				fetchCandidatesByName: func(name string) ([]metadata.MetadataResult, error) {
					return metadata.FetchMetadataCandidatesByName(getter, name, vndbToken)
				},
			})
		case enums.Ymgal:
			getter := metadata.NewYmgalInfoGetter(getterOptions...)
			sources = append(sources, metadataSearchSource{
				source: enums.Ymgal,
				fetchByName: func(name string) (metadata.MetadataResult, error) {
					return getter.FetchMetadataByName(name, "")
				},
				fetchCandidatesByName: func(name string) ([]metadata.MetadataResult, error) {
					return metadata.FetchMetadataCandidatesByName(getter, name, "")
				},
			})
		case enums.Steam:
			getter := metadata.NewSteamInfoGetterWithLanguage(language, getterOptions...)
			sources = append(sources, metadataSearchSource{
				source: enums.Steam,
				fetchByName: func(name string) (metadata.MetadataResult, error) {
					return getter.FetchMetadataByName(name, "")
				},
				fetchCandidatesByName: func(name string) ([]metadata.MetadataResult, error) {
					return metadata.FetchMetadataCandidatesByName(getter, name, "")
				},
			})
		case enums.DLsite:
			getter := metadata.NewDLsiteInfoGetter(getterOptions...)
			sources = append(sources, metadataSearchSource{
				source: enums.DLsite,
				fetchByName: func(name string) (metadata.MetadataResult, error) {
					return getter.FetchMetadataByName(name, "")
				},
				fetchCandidatesByName: func(name string) ([]metadata.MetadataResult, error) {
					return metadata.FetchMetadataCandidatesByName(getter, name, "")
				},
			})
		case enums.ErogameScape:
			getter := metadata.NewErogameScapeInfoGetter(getterOptions...)
			sources = append(sources, metadataSearchSource{
				source: enums.ErogameScape,
				fetchByName: func(name string) (metadata.MetadataResult, error) {
					return getter.FetchMetadataByName(name, "")
				},
				fetchCandidatesByName: func(name string) ([]metadata.MetadataResult, error) {
					return metadata.FetchMetadataCandidatesByName(getter, name, "")
				},
			})
		case enums.TouchGal:
			getter := metadata.NewTouchGalInfoGetter(getterOptions...)
			sources = append(sources, metadataSearchSource{
				source: enums.TouchGal,
				fetchByName: func(name string) (metadata.MetadataResult, error) {
					return getter.FetchMetadataByName(name, "")
				},
				fetchCandidatesByName: func(name string) ([]metadata.MetadataResult, error) {
					return metadata.FetchMetadataCandidatesByName(getter, name, "")
				},
			})
		case enums.Hikarinagi:
			if s.hikarinagiService == nil {
				continue
			}
			sources = append(sources, metadataSearchSource{
				source: enums.Hikarinagi,
				fetchByName: func(name string) (metadata.MetadataResult, error) {
					return s.hikarinagiService.fetchMetadataByName(ctx, name)
				},
				fetchCandidatesByName: func(name string) ([]metadata.MetadataResult, error) {
					return s.hikarinagiService.fetchMetadataCandidatesByName(ctx, name)
				},
			})
		case enums.Kungal:
			if s.kungalService == nil {
				continue
			}
			sources = append(sources, metadataSearchSource{
				source: enums.Kungal,
				fetchByName: func(name string) (metadata.MetadataResult, error) {
					return s.kungalService.fetchMetadataByName(ctx, name)
				},
				fetchCandidatesByName: func(name string) ([]metadata.MetadataResult, error) {
					return s.kungalService.fetchMetadataCandidatesByName(ctx, name)
				},
			})
		default:
			if ext, ok := metadata.LookupExternal(source); ok {
				extSource := ext
				srcType := source
				sources = append(sources, metadataSearchSource{
					source: srcType,
					fetchByName: func(name string) (metadata.MetadataResult, error) {
						if err := metadata.AcquireExternalRateLimit(ctx, srcType); err != nil {
							return metadata.MetadataResult{}, err
						}
						results, err := extSource.SearchContext(ctx, name, language, 5)
						if err != nil {
							return metadata.MetadataResult{}, err
						}
						if len(results) == 0 {
							return metadata.MetadataResult{}, nil
						}
						return results[0], nil
					},
					fetchCandidatesByName: func(name string) ([]metadata.MetadataResult, error) {
						if err := metadata.AcquireExternalRateLimit(ctx, srcType); err != nil {
							return nil, err
						}
						return extSource.SearchContext(ctx, name, language, 5)
					},
				})
			}
		}
	}
	return sources
}

// CheckImportMetadataDuplicates 批量检查元数据 source/id 是否已存在。
func (s *ImportService) CheckImportMetadataDuplicates(requests []vo.ImportMetadataDuplicateRequest) ([]vo.ImportMetadataDuplicateResult, error) {
	results := make([]vo.ImportMetadataDuplicateResult, 0, len(requests))
	if len(requests) == 0 {
		return results, nil
	}

	idx, err := s.importCommitter().LoadIndex()
	if err != nil {
		applog.LogErrorf(s.ctx, "CheckImportMetadataDuplicates: failed to load import index: %v", err)
		return results, fmt.Errorf("加载导入索引失败: %w", err)
	}

	for _, request := range requests {
		result := vo.ImportMetadataDuplicateResult{
			Source:   request.Source,
			SourceID: request.SourceID,
		}
		if ref, ok := idx.FindBySource(request.Source, request.SourceID); ok {
			result.Exists = true
			result.ExistingID = ref.ID
			result.ExistingName = ref.Name
		}
		results = append(results, result)
	}

	return results, nil
}

// BatchImportGames 批量导入游戏
func (s *ImportService) BatchImportGames(candidates []vo.BatchImportCandidate) (ImportResult, error) {
	result := ImportResult{
		FailedNames:  []string{},
		SkippedNames: []string{},
	}

	startedAt := time.Now()
	stepStartedAt := time.Now()
	committer := s.importCommitter()
	idx, err := committer.LoadIndex()
	if err != nil {
		applog.LogErrorf(s.ctx, "BatchImportGames: failed to load import index: %v", err)
		return result, fmt.Errorf("加载导入索引失败: %w", err)
	}
	applog.LogInfof(s.ctx, "BatchImportGames: loaded import index for candidates=%d elapsed=%s", len(candidates), time.Since(stepStartedAt))

	stepStartedAt = time.Now()
	items := make([]importer.CommitItem, 0, len(candidates))
	for _, candidate := range candidates {
		if !candidate.IsSelected {
			continue
		}

		if ref, exists := idx.FindByPathConflict(candidate.SelectedExe); exists {
			applog.LogWarningf(s.ctx, "BatchImportGames: path already exists for game %s, skipping: %s", ref.Name, candidate.SelectedExe)
			result.Skipped++
			result.SkippedNames = append(result.SkippedNames, candidate.SearchName+" (路径已存在: "+ref.Name+")")
			continue
		}

		gameName := candidate.SearchName
		if candidate.MatchedGame != nil && candidate.MatchedGame.Name != "" {
			gameName = candidate.MatchedGame.Name
		}

		if ref, exists := idx.FindByNamePath(gameName, candidate.SelectedExe); exists {
			applog.LogWarningf(s.ctx, "BatchImportGames: game already exists with same path, skipping: %s", gameName)
			result.Skipped++
			result.SkippedNames = append(result.SkippedNames, gameName+" (已存在: "+ref.Name+")")
			continue
		}
		if ref, exists := idx.FindByName(gameName); exists && importpath.Normalize(ref.Path) != importpath.Normalize(candidate.SelectedExe) {
			applog.LogInfof(s.ctx, "BatchImportGames: importing duplicate name %s with different path: %s", gameName, candidate.SelectedExe)
		}

		var game models.Game
		if candidate.MatchedGame != nil {
			game = *candidate.MatchedGame
		} else {
			game = models.Game{
				Name:       candidate.SearchName,
				SourceType: enums.Local,
			}
		}

		game.ID = uuid.New().String()
		game.Path = candidate.SelectedExe
		game.GameDirectory = strings.TrimSpace(candidate.GameDirectory)
		if game.GameDirectory == "" {
			game.GameDirectory = strings.TrimSpace(candidate.FolderPath)
		}
		game.CreatedAt = time.Now()
		game.CachedAt = time.Now()
		game.UpdatedAt = time.Now()

		source := candidate.MatchSource
		if source == "" {
			source = game.SourceType
		}
		if game.SourceType == "" {
			game.SourceType = source
		}
		sourceRefs := append([]models.GameMetadataSource(nil), game.MetadataSources...)
		if len(sourceRefs) == 0 && source != "" && source != enums.Local && strings.TrimSpace(game.SourceID) != "" {
			sourceRefs = append(sourceRefs, models.GameMetadataSource{SourceType: source, SourceID: game.SourceID})
		}
		if s.config == nil || !s.config.AllowDuplicateMetadataImport {
			duplicateName := ""
			for _, metadataSource := range sourceRefs {
				if sourceRef, exists := idx.FindBySource(metadataSource.SourceType, metadataSource.SourceID); exists {
					duplicateName = sourceRef.Name
					applog.LogWarningf(s.ctx, "BatchImportGames: source already exists for game %s, skipping: %s/%s", sourceRef.Name, metadataSource.SourceType, metadataSource.SourceID)
					break
				}
			}
			if duplicateName != "" {
				result.Skipped++
				result.SkippedNames = append(result.SkippedNames, gameName+" (元数据已存在: "+duplicateName+")")
				continue
			}
		}

		item := importer.CommitItem{
			Game:   game,
			Tags:   candidate.MatchedTags,
			Source: source,
			Action: importer.ImportActionCreate,
		}
		items = append(items, item)
		baseRef := importer.GameRef{
			ID:         game.ID,
			Name:       game.Name,
			Path:       game.Path,
			SourceType: game.SourceType,
			SourceID:   game.SourceID,
			CreatedAt:  game.CreatedAt,
		}
		idx.Add(baseRef)
		for _, metadataSource := range sourceRefs {
			baseRef.SourceType = metadataSource.SourceType
			baseRef.SourceID = metadataSource.SourceID
			idx.Add(baseRef)
		}
	}
	applog.LogInfof(s.ctx, "BatchImportGames: built commit items=%d skipped=%d elapsed=%s", len(items), result.Skipped, time.Since(stepStartedAt))

	stepStartedAt = time.Now()
	success, sessionsImported, err := committer.CommitItems(items)
	if err != nil {
		applog.LogErrorf(s.ctx, "BatchImportGames: batch import failed: %v", err)
		result.Failed += len(items)
		for _, item := range items {
			result.FailedNames = append(result.FailedNames, item.Game.Name)
		}
		return result, err
	}
	result.Success += success
	result.SessionsImported += sessionsImported
	applog.LogInfof(s.ctx, "BatchImportGames: complete success=%d skipped=%d failed=%d sessions=%d commit_elapsed=%s total=%s", result.Success, result.Skipped, result.Failed, result.SessionsImported, time.Since(stepStartedAt), time.Since(startedAt))

	if bus := hooks.SafeBus(s.hookBus); bus.HasListeners(hooks.EventGameAdded) {
		for _, item := range items {
			bus.Emit(hooks.EventGameAdded, item.Game)
		}
	}

	return result, nil
}

// ProcessDroppedPaths 处理拖拽导入的路径，支持文件夹和可执行文件
// 返回候选游戏列表供前端展示和确认
func (s *ImportService) ProcessDroppedPaths(paths []string) (vo.BatchImportScanResult, error) {
	return s.ProcessDroppedPathsWithOptions(paths, vo.BatchImportScanOptions{})
}

// ProcessDroppedPathsWithOptions 处理拖拽导入的路径，并复用批量导入的扫描命名选项。
func (s *ImportService) ProcessDroppedPathsWithOptions(paths []string, options vo.BatchImportScanOptions) (vo.BatchImportScanResult, error) {
	var candidates []vo.BatchImportCandidate
	var result vo.BatchImportScanResult

	excludeKeywords := defaultImportExcludeKeywords()
	const maxDepth = 3
	candidatesMap := make(map[string]vo.BatchImportCandidate)
	scanOptions := normalizeBatchImportScanOptions(options)

	for _, path := range paths {
		info, err := os.Stat(path)
		if err != nil {
			applog.LogWarningf(s.ctx, "ProcessDroppedPaths: failed to stat path %s: %v", path, err)
			continue
		}

		if info.IsDir() {
			beforeCount := len(candidatesMap)
			if scanOptions.ScanMode == "hierarchy" {
				s.scanDroppedDirectoryByHierarchy(path, scanOptions.HierarchyDepth, candidatesMap)
			} else if err := s.scanDroppedDirectoryRecursive(path, maxDepth, excludeKeywords, scanOptions, candidatesMap); err != nil {
				applog.LogWarningf(s.ctx, "ProcessDroppedPaths: failed to scan directory %s: %v", path, err)
				continue
			}

			if len(candidatesMap) == beforeCount {
				applog.LogInfof(s.ctx, "ProcessDroppedPaths: no executable found in folder %s", path)
			}
			continue
		}

		lowerName := strings.ToLower(path)
		if !strings.HasSuffix(lowerName, ".exe") && !strings.HasSuffix(lowerName, ".bat") {
			applog.LogInfof(s.ctx, "ProcessDroppedPaths: skipping non-executable file %s", path)
			continue
		}

		fileName := filepath.Base(path)
		if shouldExcludeExecutable(fileName, excludeKeywords) {
			applog.LogInfof(s.ctx, "ProcessDroppedPaths: skipping excluded file %s", path)
			continue
		}

		folderPath := filepath.Dir(path)
		candidatesMap[folderPath] = vo.BatchImportCandidate{
			FolderPath:    folderPath,
			GameDirectory: folderPath,
			FolderName:    filepath.Base(folderPath),
			Executables:   []string{path},
			SelectedExe:   path,
			SearchName:    searchNameForExecutable(fileName, folderPath),
			IsSelected:    true,
			MatchStatus:   "pending",
		}
	}

	for _, candidate := range candidatesMap {
		candidates = append(candidates, candidate)
	}

	idx, err := s.importCommitter().LoadIndex()
	if err != nil {
		applog.LogErrorf(s.ctx, "ProcessDroppedPaths: failed to load import index: %v", err)
		return result, fmt.Errorf("加载导入索引失败: %w", err)
	}

	result = importer.SplitScanCandidates(candidates, idx, s.config != nil && s.config.AllowDuplicateMetadataImport)
	applog.LogInfof(s.ctx, "ProcessDroppedPaths: processed %d paths, found %d candidates, %d importable, %d skipped", len(paths), len(candidates), len(result.Candidates), result.Skipped)
	return result, nil
}

func (s *ImportService) scanDroppedDirectoryRecursive(
	path string,
	maxDepth int,
	excludeKeywords []string,
	options vo.BatchImportScanOptions,
	candidatesMap map[string]vo.BatchImportCandidate,
) error {
	rootPath := path
	if options.ScanNameMode == "depth" {
		// A dragged directory is usually the user's top-level game folder.
		// Using its parent as the naming root makes name_depth=0 resolve to
		// that dropped folder instead of an inner executable directory.
		rootPath = filepath.Dir(path)
	}
	return s.scanDirectoryRecursive(rootPath, path, 0, maxDepth, excludeKeywords, options.ScanNameMode, options.NameDepth, candidatesMap)
}

func (s *ImportService) scanDroppedDirectoryByHierarchy(
	path string,
	hierarchyDepth int,
	candidatesMap map[string]vo.BatchImportCandidate,
) {
	currentDirs := []string{path}
	for depth := 0; depth < hierarchyDepth; depth++ {
		nextDirs := make([]string, 0)
		for _, dir := range currentDirs {
			entries, err := os.ReadDir(dir)
			if err != nil {
				applog.LogWarningf(s.ctx, "scanDroppedDirectoryByHierarchy: failed to read dir %s: %v", dir, err)
				continue
			}
			for _, entry := range entries {
				if !entry.IsDir() || shouldSkipImportDirectory(entry.Name()) {
					continue
				}
				nextDirs = append(nextDirs, filepath.Join(dir, entry.Name()))
			}
		}
		currentDirs = nextDirs
		if len(currentDirs) == 0 {
			return
		}
	}

	for _, dir := range currentDirs {
		candidatesMap[dir] = vo.BatchImportCandidate{
			FolderPath:    dir,
			GameDirectory: dir,
			FolderName:    filepath.Base(dir),
			Executables:   []string{},
			SelectedExe:   dir,
			SearchName:    importpath.CleanSearchName(filepath.Base(dir)),
			IsSelected:    true,
			MatchStatus:   "pending",
		}
	}
}

func defaultImportExcludeKeywords() []string {
	return []string{
		"unins", "setup", "config", "patch", "update", "crashpad",
		"vc_redist", "dxwebsetup", "directx", "vcredist", "dotnet",
		"redistributable", "installer", "launcher_helper", "crashreporter",
		"updater", "uninstall", "删除", "卸载",
	}
}

func shouldExcludeExecutable(fileName string, excludeKeywords []string) bool {
	lowerFileName := strings.ToLower(fileName)
	for _, keyword := range excludeKeywords {
		if strings.Contains(lowerFileName, keyword) {
			return true
		}
	}
	return false
}

func searchNameForExecutable(fileName string, folderPath string) string {
	return importpath.CleanSearchName(rawSearchNameForExecutable(fileName, folderPath))
}

func rawSearchNameForExecutable(fileName string, folderPath string) string {
	searchName := filepath.Base(folderPath)
	exeName := strings.TrimSuffix(fileName, filepath.Ext(fileName))
	genericNames := []string{"game", "main", "start", "launch", "run", "play"}
	for _, generic := range genericNames {
		if strings.ToLower(exeName) == generic {
			return searchName
		}
	}
	if len(exeName) > 3 {
		return exeName
	}
	return searchName
}
