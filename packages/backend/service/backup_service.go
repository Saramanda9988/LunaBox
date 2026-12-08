package service

import (
	"archive/zip"
	"bufio"
	"context"
	"database/sql"
	"errors"
	"fmt"
	"lunabox/backend/appconf"
	"lunabox/backend/applog"
	"lunabox/backend/common/vo"
	"lunabox/backend/models"
	"lunabox/backend/service/cloudprovider"
	"lunabox/backend/service/cloudprovider/onedrive"
	umbraprovider "lunabox/backend/service/cloudprovider/umbra"
	"lunabox/backend/service/importer"
	"lunabox/backend/utils"
	"lunabox/backend/utils/apputils"
	"lunabox/backend/utils/archiveutils"
	"lunabox/backend/version"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"sync"
	"time"

	"lunabox/backend/appruntime"
)

type BackupService struct {
	ctx     context.Context
	db      *sql.DB
	config  *appconf.AppConfig
	runtime appruntime.Runtime

	cloudProviderFactory  func() (cloudprovider.CloudStorageProvider, error)
	dbBackupMu            sync.Mutex
	gameSaveSyncMu        sync.Mutex
	scheduledDBBackupMu   sync.Mutex
	scheduledDBBackupStop chan struct{}
	scheduledDBBackupDone chan struct{}

	umbraAuthMu      sync.Mutex
	umbraAuthSession *umbraAuthSession

	onQuitSyncDBBackupStart        func()
	onQuitSyncDBBackupLocalCreated func()
	onQuitSyncDBBackupFinish       func()
}

const scheduledDBBackupEvent = "database-backup:scheduled"

type scheduledDBBackupEventPayload struct {
	Status string `json:"status"`
	Name   string `json:"name,omitempty"`
	Error  string `json:"error,omitempty"`
}

type umbraAuthSession struct {
	cancel context.CancelFunc
}

var (
	duckDBExportCreateTablePattern = regexp.MustCompile(`(?i)^CREATE\s+(?:TEMP\s+)?TABLE\s+(?:IF\s+NOT\s+EXISTS\s+)?"?([A-Za-z_][A-Za-z0-9_]*)"?\b`)
	duckDBExportCopyPattern        = regexp.MustCompile(`(?i)^COPY\s+"?([A-Za-z_][A-Za-z0-9_]*)"?\s+FROM\s+'`)
)

func duckDBPathLiteral(path string) string {
	normalizedPath := filepath.ToSlash(path)
	return "'" + strings.ReplaceAll(normalizedPath, "'", "''") + "'"
}

func importDuckDBDatabase(db *sql.DB, importDir string) error {
	_, err := db.Exec(fmt.Sprintf("IMPORT DATABASE %s", duckDBPathLiteral(importDir)))
	return err
}

func NewBackupService() *BackupService {
	return &BackupService{runtime: appruntime.Unavailable()}
}

//wails:ignore
func (s *BackupService) Init(ctx context.Context, db *sql.DB, config *appconf.AppConfig) {
	s.ctx = ctx
	s.db = db
	s.config = config
}

//wails:ignore
func (s *BackupService) SetRuntime(runtime appruntime.Runtime) {
	if runtime != nil {
		s.runtime = runtime
	}
}

func ConfigureBackupServiceQuitSyncDBBackupHooks(s *BackupService, onStart func(), onLocalCreated func(), onFinish func()) {
	s.onQuitSyncDBBackupStart = onStart
	s.onQuitSyncDBBackupLocalCreated = onLocalCreated
	s.onQuitSyncDBBackupFinish = onFinish
}

// getCloudProvider 获取云备份提供商
func (s *BackupService) getCloudProvider() (cloudprovider.CloudStorageProvider, error) {
	if s.cloudProviderFactory != nil {
		return s.cloudProviderFactory()
	}
	return cloudprovider.NewCloudProvider(s.ctx, s.config)
}

// SetCloudProviderFactoryForTest replaces cloud provider construction in service tests.
//
//wails:ignore
func (s *BackupService) SetCloudProviderFactoryForTest(factory func() (cloudprovider.CloudStorageProvider, error)) {
	s.cloudProviderFactory = factory
}

func isPathWithinBase(basePath, targetPath string) bool {
	absBase, err := filepath.Abs(basePath)
	if err != nil {
		return false
	}
	absTarget, err := filepath.Abs(targetPath)
	if err != nil {
		return false
	}

	if resolvedBase, err := filepath.EvalSymlinks(absBase); err == nil {
		absBase = resolvedBase
	}
	if resolvedTarget, err := filepath.EvalSymlinks(absTarget); err == nil {
		absTarget = resolvedTarget
	}

	relPath, err := filepath.Rel(absBase, absTarget)
	if err != nil {
		return false
	}

	return relPath == "." || (!strings.HasPrefix(relPath, ".."+string(filepath.Separator)) && relPath != "..")
}

func isValidCloudPathSegment(value string) bool {
	if value == "" {
		return false
	}

	return !strings.ContainsAny(value, `/\`) && value != "." && value != ".."
}

func (s *BackupService) validateGameCloudKey(provider cloudprovider.CloudStorageProvider, gameID, cloudKey string) error {
	if !isValidCloudPathSegment(gameID) {
		return fmt.Errorf("无效的游戏标识")
	}
	if cloudKey == "" || !strings.HasSuffix(strings.ToLower(cloudKey), ".zip") {
		return fmt.Errorf("无效的云端备份 key")
	}

	expectedPrefix := provider.GetCloudPath(s.config.BackupUserID, fmt.Sprintf("saves/%s/", gameID))
	if !strings.HasPrefix(cloudKey, expectedPrefix) {
		return fmt.Errorf("云端备份 key 不属于当前游戏")
	}

	return nil
}

func (s *BackupService) validateDBCloudKey(provider cloudprovider.CloudStorageProvider, cloudKey string) error {
	if cloudKey == "" || !strings.HasSuffix(strings.ToLower(cloudKey), ".zip") {
		return fmt.Errorf("无效的云端数据库备份 key")
	}

	expectedPrefix := provider.GetCloudPath(s.config.BackupUserID, "database/")
	if !strings.HasPrefix(cloudKey, expectedPrefix) {
		return fmt.Errorf("云端数据库备份 key 不属于当前用户")
	}

	return nil
}

// SelectBackupSavePath 选择全量备份保存路径
func (s *BackupService) SelectBackupSavePath() (string, error) {
	timestamp := time.Now().Format("2006-01-02T15-04-05")
	defaultFileName := fmt.Sprintf("lunabox_full_%s.zip", timestamp)

	selection, err := s.runtime.SaveFile(appruntime.SaveDialogOptions{
		Title:    "选择全量备份保存位置",
		Filename: defaultFileName,
		Filters: []appruntime.FileFilter{
			{
				DisplayName: "ZIP 压缩包 (*.zip)",
				Pattern:     "*.zip",
			},
		},
	})
	if err != nil {
		applog.LogErrorf(s.ctx, "failed to open save file dialog: %v", err)
	}
	return selection, err
}

// SelectBackupRestorePath 选择要恢复的全量备份文件
func (s *BackupService) SelectBackupRestorePath() (string, error) {
	selection, err := s.runtime.OpenFile(appruntime.OpenDialogOptions{
		Title: "选择要恢复的全量备份文件",
		Filters: []appruntime.FileFilter{
			{
				DisplayName: "ZIP 压缩包 (*.zip)",
				Pattern:     "*.zip",
			},
		},
	})
	if err != nil {
		applog.LogErrorf(s.ctx, "failed to open file dialog: %v", err)
	}
	return selection, err
}

// ========== 云备份配置相关方法 ==========

// SetupCloudBackup 设置云备份密码（只能设置一次）
func (s *BackupService) SetupCloudBackup(password string) (string, error) {
	// 检查是否已经设置过密码
	if s.config.BackupUserID != "" {
		applog.LogWarningf(s.ctx, "SetupCloudBackup: backup password already set")
		return "", fmt.Errorf("备份密码已设置，无法修改")
	}

	if password == "" {
		applog.LogWarningf(s.ctx, "SetupCloudBackup: backup password is empty")
		return "", fmt.Errorf("备份密码不能为空")
	}

	// 生成用户ID
	userID := utils.GenerateUserID(password)

	// 更新配置
	s.config.BackupUserID = userID

	// 立即保存配置到文件
	if err := appconf.SaveConfig(s.config); err != nil {
		applog.LogErrorf(s.ctx, "SetupCloudBackup: failed to save config: %v", err)
		return "", fmt.Errorf("保存配置失败: %w", err)
	}

	applog.LogInfof(s.ctx, "SetupCloudBackup: backup password set successfully")
	return userID, nil
}

// TestS3Connection 测试 S3 连接
func (s *BackupService) TestS3Connection(config appconf.AppConfig) error {
	if err := cloudprovider.TestConnection(s.ctx, cloudprovider.ProviderS3, &config); err != nil {
		applog.LogErrorf(s.ctx, "TestS3Connection: connection test failed: %v", err)
		return fmt.Errorf("连接测试失败: %w", err)
	}
	return nil
}

// TestOneDriveConnection 测试 OneDrive 连接
func (s *BackupService) TestOneDriveConnection(config appconf.AppConfig) error {
	return cloudprovider.TestConnection(s.ctx, cloudprovider.ProviderOneDrive, &config)
}

// TestWebDAVConnection 测试 WebDAV 连接
func (s *BackupService) TestWebDAVConnection(config appconf.AppConfig) error {
	if err := cloudprovider.TestConnection(s.ctx, cloudprovider.ProviderWebDAV, &config); err != nil {
		applog.LogErrorf(s.ctx, "TestWebDAVConnection: connection test failed: %v", err)
		return fmt.Errorf("连接测试失败: %w", err)
	}
	return nil
}

// StartUmbraAuth 启动 Umbra OAuth 与设备注册流程。
// OAuth client ID 与安装令牌由发行构建注入，不接受用户手动填写。
func (s *BackupService) StartUmbraAuth(config appconf.AppConfig) error {
	s.umbraAuthMu.Lock()
	if s.umbraAuthSession != nil {
		s.umbraAuthMu.Unlock()
		return fmt.Errorf("Umbra 授权正在进行中")
	}
	authCtx, cancel := context.WithTimeout(s.ctx, 5*time.Minute)
	session := &umbraAuthSession{cancel: cancel}
	s.umbraAuthSession = session
	s.umbraAuthMu.Unlock()
	defer func() {
		cancel()
		s.umbraAuthMu.Lock()
		if s.umbraAuthSession == session {
			s.umbraAuthSession = nil
		}
		s.umbraAuthMu.Unlock()
	}()

	err := umbraprovider.Authenticate(authCtx, umbraprovider.Config{
		BaseURL:           config.UmbraBaseURL,
		ClientID:          version.UmbraOAuthClientID,
		RegistrationToken: version.UmbraRegistrationToken,
		ProxyConfig:       &config,
	}, version.Version, func(_ context.Context, url string) error {
		return s.runtime.OpenURL(url)
	})
	if !errors.Is(err, context.Canceled) {
		s.runtime.RestoreWindow()
		s.runtime.ShowWindow()
	}
	if err != nil {
		if errors.Is(err, context.Canceled) {
			applog.LogInfof(s.ctx, "StartUmbraAuth: authorization cancelled")
			return fmt.Errorf("Umbra 授权已取消: %w", err)
		}
		applog.LogErrorf(s.ctx, "StartUmbraAuth: authorization failed: %v", err)
		return err
	}
	return nil
}

// CancelUmbraAuth 取消当前正在等待回调的 Umbra 授权流程。
func (s *BackupService) CancelUmbraAuth() bool {
	s.umbraAuthMu.Lock()
	defer s.umbraAuthMu.Unlock()
	if s.umbraAuthSession == nil {
		return false
	}
	s.umbraAuthSession.cancel()
	return true
}

// LogoutUmbra 撤销 Umbra OAuth 并清除本机加密凭据。
func (s *BackupService) LogoutUmbra(config appconf.AppConfig) error {
	return umbraprovider.Logout(s.ctx, umbraprovider.Config{
		BaseURL:     config.UmbraBaseURL,
		ClientID:    version.UmbraOAuthClientID,
		ProxyConfig: &config,
	})
}

// GetUmbraUserProfile 获取当前授权的 Umbra 账户与存储空间信息。
func (s *BackupService) GetUmbraUserProfile(config appconf.AppConfig) (*vo.UmbraUserProfile, error) {
	profile, err := umbraprovider.GetUserProfile(s.ctx, umbraprovider.Config{
		BaseURL:     config.UmbraBaseURL,
		ClientID:    version.UmbraOAuthClientID,
		ProxyConfig: &config,
	})
	if err != nil {
		return nil, err
	}
	return &vo.UmbraUserProfile{
		ID:             fmt.Sprintf("%d", profile.ID),
		Username:       profile.Username,
		QuotaBytes:     profile.QuotaBytes,
		UsedBytes:      profile.UsedBytes,
		AvailableBytes: profile.AvailableBytes,
	}, nil
}

// TestUmbraConnection 测试 Umbra OAuth、设备签名与备份 API。
func (s *BackupService) TestUmbraConnection(config appconf.AppConfig) error {
	return cloudprovider.TestConnection(s.ctx, cloudprovider.ProviderUmbra, &config)
}

// TestCloudProviderConnection 测试任意云存储提供商（含插件注册的云同步源）的连接。
func (s *BackupService) TestCloudProviderConnection(provider string, config appconf.AppConfig) error {
	if err := cloudprovider.TestConnection(s.ctx, cloudprovider.ProviderType(provider), &config); err != nil {
		applog.LogErrorf(s.ctx, "TestCloudProviderConnection(%s): connection test failed: %v", provider, err)
		return err
	}
	return nil
}

// GetOneDriveAuthURL 获取 OneDrive 授权 URL
func (s *BackupService) GetOneDriveAuthURL() string {
	return onedrive.GetOneDriveAuthURL(s.config.OneDriveClientID)
}

// StartOneDriveAuth 启动 OneDrive 授权流程（使用本地回调服务器）
func (s *BackupService) StartOneDriveAuth(clientID string) (string, error) {
	return s.StartOneDriveAuthContext(s.ctx, clientID)
}

// StartOneDriveAuthContext 同 StartOneDriveAuth，ctx 取消时停止等待授权回调并返回 ctx 的错误。
func (s *BackupService) StartOneDriveAuthContext(ctx context.Context, clientID string) (string, error) {
	effectiveClientID := strings.TrimSpace(clientID)
	if effectiveClientID == "" {
		effectiveClientID = strings.TrimSpace(s.config.OneDriveClientID)
	}

	code, redirectURI, err := onedrive.StartOneDriveAuthFlow(ctx, effectiveClientID, 5*time.Minute, func(url string) error {
		return s.runtime.OpenURL(url)
	})
	if err != nil {
		if errors.Is(err, context.Canceled) {
			applog.LogInfof(s.ctx, "StartOneDriveAuth: authorization cancelled")
			return "", err
		}
		applog.LogErrorf(s.ctx, "StartOneDriveAuth: failed to get auth code: %v", err)
		return "", err
	}
	tokenResp, err := onedrive.ExchangeOneDriveCodeForTokenWithRedirectAndProxy(ctx, effectiveClientID, code, redirectURI, s.config)
	if err != nil {
		applog.LogErrorf(s.ctx, "StartOneDriveAuth: failed to exchange code for token: %v", err)
		return "", err
	}
	return tokenResp.RefreshToken, nil
}

// ExchangeOneDriveCode 用授权码换取 OneDrive token
func (s *BackupService) ExchangeOneDriveCode(code string) (string, error) {
	tokenResp, err := onedrive.ExchangeOneDriveCodeForTokenWithProxy(s.ctx, s.config.OneDriveClientID, code, s.config)
	if err != nil {
		applog.LogErrorf(s.ctx, "ExchangeOneDriveCode: failed to exchange code for token: %v", err)
		return "", err
	}
	return tokenResp.RefreshToken, nil
}

// GetCloudBackupStatus 获取云备份状态
func (s *BackupService) GetCloudBackupStatus() vo.CloudBackupStatus {
	return vo.CloudBackupStatus{
		Enabled:    s.config.CloudBackupEnabled,
		Configured: cloudprovider.IsConfigured(s.config),
		UserID:     s.config.BackupUserID,
		Provider:   s.config.CloudBackupProvider,
	}
}

// ========== 本地备份目录相关方法 ==========

// GetBackupDir 获取备份根目录
func (s *BackupService) GetBackupDir() (string, error) {
	return apputils.GetSubDir("backups")
}

// GetDBBackupDir 获取数据库备份目录
func (s *BackupService) GetDBBackupDir() (string, error) {
	return apputils.GetSubDir(filepath.Join("backups", "database"))
}

// GetFullBackupDir 获取全量数据备份目录
func (s *BackupService) GetFullBackupDir() (string, error) {
	return apputils.GetSubDir(filepath.Join("backups", "full"))
}

func exportDuckDBDatabaseSnapshot(ctx context.Context, db *sql.DB, dbExportDir string) error {
	conn, err := db.Conn(ctx)
	if err != nil {
		return fmt.Errorf("获取数据库导出连接失败: %w", err)
	}
	defer conn.Close()

	// DuckDB TEMP tables are connection-scoped. If database/sql reuses a
	// connection that previously ran an import, clear staging tables before
	// EXPORT DATABASE so they cannot leak into load.sql.
	importer.CleanupStagingTables(ctx, conn)

	if _, err := conn.ExecContext(ctx, fmt.Sprintf("EXPORT DATABASE %s", duckDBPathLiteral(dbExportDir))); err != nil {
		return fmt.Errorf("导出数据库失败: %w", err)
	}

	removedTables, err := sanitizeDuckDBExportDir(dbExportDir)
	if err != nil {
		return fmt.Errorf("清理数据库导出临时表失败: %w", err)
	}
	if len(removedTables) > 0 {
		applog.LogWarningf(ctx, "exportDuckDBDatabaseSnapshot: removed orphan export tables: %s", strings.Join(removedTables, ", "))
	}
	return nil
}

func sanitizeDuckDBExportDir(exportDir string) ([]string, error) {
	removedTables, err := findDuckDBExportTablesAbsentFromSchema(exportDir)
	if err != nil || len(removedTables) == 0 {
		return removedTables, err
	}

	removeSet := make(map[string]struct{}, len(removedTables))
	for _, tableName := range removedTables {
		removeSet[strings.ToLower(tableName)] = struct{}{}
	}

	loadPath := filepath.Join(exportDir, "load.sql")
	loadFile, err := os.Open(loadPath)
	if err != nil {
		return nil, err
	}

	var sanitized strings.Builder
	scanner := bufio.NewScanner(loadFile)
	for scanner.Scan() {
		line := scanner.Text()
		tableName := duckDBExportCopyTableName(line)
		if tableName != "" {
			if _, remove := removeSet[strings.ToLower(tableName)]; remove {
				continue
			}
		}
		sanitized.WriteString(line)
		sanitized.WriteByte('\n')
	}
	if err := scanner.Err(); err != nil {
		loadFile.Close()
		return nil, err
	}
	if err := loadFile.Close(); err != nil {
		return nil, err
	}
	if err := os.WriteFile(loadPath, []byte(sanitized.String()), 0644); err != nil {
		return nil, err
	}

	for _, tableName := range removedTables {
		if err := os.Remove(filepath.Join(exportDir, tableName+".csv")); err != nil && !os.IsNotExist(err) {
			return nil, err
		}
	}
	return removedTables, nil
}

func findDuckDBExportTablesAbsentFromSchema(exportDir string) ([]string, error) {
	schemaPath := filepath.Join(exportDir, "schema.sql")
	loadPath := filepath.Join(exportDir, "load.sql")
	if _, err := os.Stat(schemaPath); err != nil {
		if os.IsNotExist(err) {
			return nil, nil
		}
		return nil, err
	}
	if _, err := os.Stat(loadPath); err != nil {
		if os.IsNotExist(err) {
			return nil, nil
		}
		return nil, err
	}

	formalTables, err := readDuckDBExportSchemaTables(schemaPath)
	if err != nil {
		return nil, err
	}
	if len(formalTables) == 0 {
		return nil, nil
	}

	file, err := os.Open(loadPath)
	if err != nil {
		return nil, err
	}
	defer file.Close()

	seen := make(map[string]struct{})
	var tables []string
	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		tableName := duckDBExportCopyTableName(scanner.Text())
		if tableName == "" {
			continue
		}
		key := strings.ToLower(tableName)
		if _, ok := formalTables[key]; ok {
			continue
		}
		if _, ok := seen[key]; ok {
			continue
		}
		seen[key] = struct{}{}
		tables = append(tables, tableName)
	}
	if err := scanner.Err(); err != nil {
		return nil, err
	}
	sort.Strings(tables)
	return tables, nil
}

func readDuckDBExportSchemaTables(schemaPath string) (map[string]struct{}, error) {
	file, err := os.Open(schemaPath)
	if err != nil {
		return nil, err
	}
	defer file.Close()

	tables := make(map[string]struct{})
	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		if tableName := duckDBExportCreateTableName(scanner.Text()); tableName != "" {
			tables[strings.ToLower(tableName)] = struct{}{}
		}
	}
	return tables, scanner.Err()
}

func duckDBExportCreateTableName(line string) string {
	matches := duckDBExportCreateTablePattern.FindStringSubmatch(strings.TrimSpace(line))
	if len(matches) != 2 {
		return ""
	}
	return matches[1]
}

func duckDBExportCopyTableName(line string) string {
	matches := duckDBExportCopyPattern.FindStringSubmatch(strings.TrimSpace(line))
	if len(matches) != 2 {
		return ""
	}
	return matches[1]
}

// OpenBackupFolder 打开备份文件夹
func (s *BackupService) OpenBackupFolder(gameID string) error {
	backupDir, err := s.GetBackupDir()
	if err != nil {
		return err
	}
	gameBackupDir := filepath.Join(backupDir, gameID)
	return apputils.OpenDirectory(gameBackupDir)
}

// ========== 游戏存档本地备份方法 ==========

// GetGameBackups 获取游戏的备份历史（直接读取文件夹，不使用数据库）
func (s *BackupService) GetGameBackups(gameID string) ([]models.GameBackup, error) {
	backupDir, err := s.GetBackupDir()
	if err != nil {
		return nil, err
	}

	gameBackupDir := filepath.Join(backupDir, gameID)
	entries, err := os.ReadDir(gameBackupDir)
	if err != nil {
		if os.IsNotExist(err) {
			return []models.GameBackup{}, nil
		}
		return nil, err
	}

	var backups []models.GameBackup
	for _, entry := range entries {
		// 只处理 .zip 文件，跳过目录（如 pre_restore、cloud_download）
		if entry.IsDir() || !strings.HasSuffix(entry.Name(), ".zip") {
			continue
		}
		info, err := entry.Info()
		if err != nil {
			continue
		}
		backups = append(backups, models.GameBackup{
			Path:      filepath.Join(gameBackupDir, entry.Name()),
			Name:      entry.Name(),
			GameID:    gameID,
			Size:      info.Size(),
			CreatedAt: info.ModTime(), // 使用文件修改时间
		})
	}

	// 按创建时间降序排序
	sort.Slice(backups, func(i, j int) bool {
		return backups[i].CreatedAt.After(backups[j].CreatedAt)
	})

	return backups, nil
}

// CreateBackup 创建游戏存档备份
func (s *BackupService) CreateBackup(gameID string) (*models.GameBackup, error) {
	var savePath string
	err := s.db.QueryRowContext(s.ctx, "SELECT COALESCE(save_path, '') FROM games WHERE id = ?", gameID).Scan(&savePath)
	if err != nil {
		return nil, fmt.Errorf("failed to get game: %w", err)
	}
	if savePath == "" {
		return nil, fmt.Errorf("the save path is not set for this game")
	}
	if _, err := os.Stat(savePath); os.IsNotExist(err) {
		return nil, fmt.Errorf("the save path is not exist: %s", savePath)
	}

	backupDir, err := s.GetBackupDir()
	if err != nil {
		return nil, err
	}
	gameBackupDir := filepath.Join(backupDir, gameID)
	if err := os.MkdirAll(gameBackupDir, 0755); err != nil {
		return nil, err
	}

	timestamp := time.Now().Format("2006-01-02T15-04-05")
	backupFileName := fmt.Sprintf("%s.zip", timestamp)
	backupPath := filepath.Join(gameBackupDir, backupFileName)
	// Two short sessions can end in the same second. Never truncate a prior ZIP
	// (it may also be pinned for a deferred SteamOS upload).
	if _, err := os.Stat(backupPath); err == nil {
		backupFileName = time.Now().Format("2006-01-02T15-04-05.000000000") + ".zip"
		backupPath = filepath.Join(gameBackupDir, backupFileName)
	}

	size, err := archiveutils.ZipFileOrDirectory(savePath, backupPath)
	if err != nil {
		return nil, fmt.Errorf("fail to backup: %w", err)
	}

	// 获取文件信息以得到准确的修改时间
	stat, err := os.Stat(backupPath)
	if err != nil {
		return nil, err
	}

	backup := &models.GameBackup{
		Path:      backupPath,
		Name:      backupFileName,
		GameID:    gameID,
		Size:      size,
		CreatedAt: stat.ModTime(),
	}

	s.cleanupOldLocalBackups(gameID, backupPath)

	return backup, nil
}

// cleanupOldLocalBackups 清理旧的本地游戏备份
func (s *BackupService) cleanupOldLocalBackups(gameID, keep string) {
	retention := s.config.LocalBackupRetention
	if retention <= 0 {
		retention = 20
	}

	backups, err := s.GetGameBackups(gameID)
	if err != nil || len(backups) <= retention {
		return
	}

	// A restored archive may be dated in the future on this device. Always
	// retain the backup just created, even with a retention limit of one.
	remaining := retention - 1
	for _, b := range backups {
		if b.Path == keep {
			continue
		}
		if remaining > 0 {
			remaining--
			continue
		}
		s.DeleteBackup(b.Path)
	}
}

// RestoreBackup 恢复备份到指定时间点（参数改为备份路径）
func (s *BackupService) RestoreBackup(backupPath string) error {
	// 从路径中提取 gameID（路径格式: backups/{gameID}/{timestamp}.zip）
	backupDir, err := s.GetBackupDir()
	if err != nil {
		return err
	}

	// 验证备份路径在合法目录下
	if !isPathWithinBase(backupDir, backupPath) {
		return fmt.Errorf("无效的备份路径")
	}

	// 从路径提取 gameID
	relPath, _ := filepath.Rel(backupDir, backupPath)
	parts := strings.Split(relPath, string(filepath.Separator))
	if len(parts) < 2 {
		return fmt.Errorf("无效的备份路径格式")
	}
	gameID := parts[0]

	// 检查备份文件是否存在
	if _, err := os.Stat(backupPath); os.IsNotExist(err) {
		return fmt.Errorf("备份文件不存在: %s", backupPath)
	}

	var savePath string
	err = s.db.QueryRowContext(s.ctx, "SELECT COALESCE(save_path, '') FROM games WHERE id = ?", gameID).Scan(&savePath)
	if err != nil || savePath == "" {
		return fmt.Errorf("存档路径未设置")
	}

	// 先备份当前存档（恢复前备份）
	if _, err := os.Stat(savePath); err == nil {
		preRestoreDir := filepath.Join(backupDir, gameID, "pre_restore")
		os.MkdirAll(preRestoreDir, 0755)
		preRestorePath := filepath.Join(preRestoreDir, fmt.Sprintf("%s_before_restore.zip", time.Now().Format("2006-01-02T15-04-05")))
		_, err := archiveutils.ZipFileOrDirectory(savePath, preRestorePath)
		if err != nil {
			return err
		}
	}

	// 检查原始存档路径是文件还是目录
	// 根据备份前的路径类型来决定恢复方式
	parentDir := filepath.Dir(savePath)
	if err := os.RemoveAll(savePath); err != nil {
		return fmt.Errorf("删除原存档失败: %w", err)
	}

	// 临时解压目录
	tempDir := filepath.Join(backupDir, gameID, "temp_restore")
	os.RemoveAll(tempDir)
	if err := os.MkdirAll(tempDir, 0755); err != nil {
		return fmt.Errorf("创建临时目录失败: %w", err)
	}
	defer os.RemoveAll(tempDir)

	// 解压到临时目录
	if err := archiveutils.UnzipFile(backupPath, tempDir); err != nil {
		return fmt.Errorf("解压备份失败: %w", err)
	}

	// 检查解压后的内容
	entries, err := os.ReadDir(tempDir)
	if err != nil {
		return fmt.Errorf("读取临时目录失败: %w", err)
	}

	// 如果只有一个文件且不是目录，说明备份的是单个文件
	if len(entries) == 1 && !entries[0].IsDir() {
		// 恢复单个文件
		if err := os.MkdirAll(parentDir, 0755); err != nil {
			return fmt.Errorf("创建父目录失败: %w", err)
		}
		srcFile := filepath.Join(tempDir, entries[0].Name())
		if err := apputils.CopyFile(srcFile, savePath); err != nil {
			return fmt.Errorf("恢复文件失败: %w", err)
		}
	} else {
		// 恢复整个目录
		if err := os.MkdirAll(savePath, 0755); err != nil {
			return fmt.Errorf("创建存档目录失败: %w", err)
		}
		if err := apputils.CopyDir(tempDir, savePath); err != nil {
			return fmt.Errorf("恢复目录失败: %w", err)
		}
	}

	return nil
}

// DeleteBackup 删除备份（参数改为备份路径）
func (s *BackupService) DeleteBackup(backupPath string) error {
	backupDir, err := s.GetBackupDir()
	if err != nil {
		return err
	}

	// 验证备份路径在合法目录下
	if !isPathWithinBase(backupDir, backupPath) {
		return fmt.Errorf("无效的备份路径")
	}

	return os.Remove(backupPath)
}

// ========== 游戏存档云备份方法 ==========

// UploadGameBackupToCloud 上传游戏存档到云端（参数改为 backupPath）
func (s *BackupService) UploadGameBackupToCloud(gameID string, backupPath string) error {
	return s.uploadGameBackup(gameID, backupPath, false)
}

func (s *BackupService) uploadGameBackup(gameID string, backupPath string, queued bool) error {
	if !cloudprovider.HasRequiredBackupUserID(s.config) {
		return fmt.Errorf("备份用户 ID 未设置")
	}
	if !isValidCloudPathSegment(gameID) {
		return fmt.Errorf("无效的游戏标识")
	}

	provider, err := s.getCloudProvider()
	if err != nil {
		return err
	}

	// 验证备份文件存在
	if _, err := os.Stat(backupPath); os.IsNotExist(err) {
		return fmt.Errorf("备份文件不存在: %s", backupPath)
	}

	sourceModifiedAt, err := latestZipEntryModTime(backupPath)
	if err != nil {
		return fmt.Errorf("读取备份源存档修改时间失败: %w", err)
	}
	// OneDrive needs the collection to exist before either listing or uploading.
	folderPath := provider.GetCloudPath(s.config.BackupUserID, fmt.Sprintf("saves/%s", gameID))
	if err := provider.EnsureDir(s.ctx, folderPath); err != nil {
		return fmt.Errorf("创建云端目录失败: %w", err)
	}
	cloudFileName := cloudGameBackupFileName(time.Now(), sourceModifiedAt)
	historical := false
	if queued {
		// An offline snapshot can arrive after newer progress from another device.
		// Keep it in history, without promoting it to latest or pruning the winner.
		items, err := s.GetCloudGameBackups(gameID)
		if err != nil {
			return err
		}
		_, newest := newestCloudGameBackupBySourceTime(items)
		historical = newest.After(sourceModifiedAt.Truncate(time.Second))
		info, err := os.Stat(backupPath)
		if err != nil {
			return err
		}
		// The stable creation timestamp also makes retries idempotent if uploading
		// the archive succeeded but updating latest.zip did not. Go's time parser
		// accepts fractional seconds with the existing timestamp layout.
		cloudFileName = info.ModTime().In(time.Local).Format(cloudBackupTimestampFormat+".000000000") + cloudGameBackupSourceSeparator + sourceModifiedAt.In(time.Local).Format(cloudBackupTimestampFormat) + ".zip"
	}
	cloudPath := provider.GetCloudPath(s.config.BackupUserID, fmt.Sprintf("saves/%s/%s", gameID, cloudFileName))

	if err := provider.UploadFile(s.ctx, cloudPath, backupPath); err != nil {
		return fmt.Errorf("上传失败: %w", err)
	}
	if historical {
		return nil
	}

	// 更新 latest
	latestPath := provider.GetCloudPath(s.config.BackupUserID, fmt.Sprintf("saves/%s/latest.zip", gameID))
	if err := provider.UploadFile(s.ctx, latestPath, backupPath); err != nil {
		return fmt.Errorf("更新 latest 备份失败: %w", err)
	}
	if err := s.writeLastSyncedCloudGameBackup(gameID, cloudPath); err != nil {
		applog.LogWarningf(s.ctx, "UploadGameBackupToCloud: failed to record synced backup: %v", err)
	}

	s.cleanupOldCloudBackups(gameID)
	return nil
}

// GetCloudGameBackups 获取云端游戏备份列表
func (s *BackupService) GetCloudGameBackups(gameID string) ([]vo.CloudBackupItem, error) {
	if !cloudprovider.HasRequiredBackupUserID(s.config) {
		return nil, fmt.Errorf("备份用户 ID 未设置")
	}
	if !isValidCloudPathSegment(gameID) {
		return nil, fmt.Errorf("无效的游戏标识")
	}

	provider, err := s.getCloudProvider()
	if err != nil {
		return nil, err
	}

	listPath := provider.GetCloudPath(s.config.BackupUserID, fmt.Sprintf("saves/%s/", gameID))
	keys, err := provider.ListObjects(s.ctx, listPath)
	if err != nil {
		return nil, err
	}

	return s.parseCloudBackupItems(keys, ""), nil
}

// DownloadCloudBackup 从云端下载备份
func (s *BackupService) DownloadCloudBackup(cloudKey string, gameID string) (string, error) {
	provider, err := s.getCloudProvider()
	if err != nil {
		return "", err
	}
	if err := s.validateGameCloudKey(provider, gameID, cloudKey); err != nil {
		return "", err
	}

	backupDir, err := s.GetBackupDir()
	if err != nil {
		return "", err
	}
	cloudDownloadDir := filepath.Join(backupDir, gameID, "cloud_download")
	if err := os.MkdirAll(cloudDownloadDir, 0755); err != nil {
		return "", fmt.Errorf("创建云端下载目录失败: %w", err)
	}

	destPath := filepath.Join(cloudDownloadDir, filepath.Base(cloudKey))
	if err := provider.DownloadFile(s.ctx, cloudKey, destPath); err != nil {
		return "", fmt.Errorf("下载失败: %w", err)
	}
	return destPath, nil
}

// RestoreFromCloud 从云端恢复备份
func (s *BackupService) RestoreFromCloud(cloudKey string, gameID string) error {
	localPath, err := s.DownloadCloudBackup(cloudKey, gameID)
	if err != nil {
		return err
	}

	var savePath string
	err = s.db.QueryRowContext(s.ctx, "SELECT COALESCE(save_path, '') FROM games WHERE id = ?", gameID).Scan(&savePath)
	if err != nil || savePath == "" {
		return fmt.Errorf("存档路径未设置")
	}

	// A selected directory can legitimately contain a single save file.
	previous, statErr := os.Stat(savePath)
	if statErr != nil && !os.IsNotExist(statErr) {
		return statErr
	}
	if previous != nil {
		backupDir, _ := s.GetBackupDir()
		preRestoreDir := filepath.Join(backupDir, gameID, "pre_restore")
		os.MkdirAll(preRestoreDir, 0755)
		preRestorePath := filepath.Join(preRestoreDir, fmt.Sprintf("%s_before_cloud_restore.zip", time.Now().Format("2006-01-02T15-04-05")))
		_, err := archiveutils.ZipFileOrDirectory(savePath, preRestorePath)
		if err != nil {
			return err
		}
	}

	// 获取备份目录用于临时解压
	backupDir, _ := s.GetBackupDir()
	parentDir := filepath.Dir(savePath)

	// 临时解压目录
	tempDir := filepath.Join(backupDir, gameID, "temp_restore")
	os.RemoveAll(tempDir)
	if err := os.MkdirAll(tempDir, 0755); err != nil {
		return fmt.Errorf("创建临时目录失败: %w", err)
	}
	defer os.RemoveAll(tempDir)

	// 解压到临时目录
	if err := archiveutils.UnzipForRestore(localPath, tempDir); err != nil {
		return fmt.Errorf("解压备份失败: %w", err)
	}

	// 检查解压后的内容
	entries, err := os.ReadDir(tempDir)
	if err != nil {
		return fmt.Errorf("读取临时目录失败: %w", err)
	}

	// Validate the archive before replacing the local copy. With no existing
	// target, a lone differently-named entry belongs inside the save directory.
	if err := os.RemoveAll(savePath); err != nil {
		return fmt.Errorf("删除原存档失败: %w", err)
	}
	if len(entries) == 1 && !entries[0].IsDir() && ((previous != nil && !previous.IsDir()) || (previous == nil && entries[0].Name() == filepath.Base(savePath))) {
		// 恢复单个文件
		if err := os.MkdirAll(parentDir, 0755); err != nil {
			return fmt.Errorf("创建父目录失败: %w", err)
		}
		srcFile := filepath.Join(tempDir, entries[0].Name())
		if err := apputils.CopyFile(srcFile, savePath); err != nil {
			return fmt.Errorf("恢复文件失败: %w", err)
		}
		if err := copyFileModTime(srcFile, savePath); err != nil {
			return fmt.Errorf("恢复文件修改时间失败: %w", err)
		}
	} else {
		// 恢复整个目录
		if err := os.MkdirAll(savePath, 0755); err != nil {
			return fmt.Errorf("创建存档目录失败: %w", err)
		}
		if err := apputils.CopyDir(tempDir, savePath); err != nil {
			return fmt.Errorf("恢复目录失败: %w", err)
		}
		if err := copyTreeModTimes(tempDir, savePath); err != nil {
			return fmt.Errorf("恢复存档修改时间失败: %w", err)
		}
	}

	if err := s.recordSyncedCloudGameBackup(gameID, cloudKey, localPath); err != nil {
		return fmt.Errorf("记录本地云端备份失败: %w", err)
	}

	return nil
}

const syncedCloudGameBackupMarker = ".last_synced_cloud_backup"

func (s *BackupService) recordSyncedCloudGameBackup(gameID, cloudKey, backupPath string) error {
	backupDir, err := s.GetBackupDir()
	if err != nil {
		return err
	}
	gameBackupDir := filepath.Join(backupDir, gameID)
	if err := os.MkdirAll(gameBackupDir, 0755); err != nil {
		return err
	}

	localBackupPath := filepath.Join(gameBackupDir, filepath.Base(cloudKey))
	if filepath.Clean(backupPath) != filepath.Clean(localBackupPath) {
		if err := apputils.CopyFile(backupPath, localBackupPath); err != nil {
			return err
		}
	}
	if backupTime, ok := cloudGameBackupSourceTimeFromName(filepath.Base(cloudKey)); ok {
		_ = os.Chtimes(localBackupPath, backupTime, backupTime)
	}

	if err := s.writeLastSyncedCloudGameBackup(gameID, cloudKey); err != nil {
		return err
	}
	s.cleanupOldLocalBackups(gameID, localBackupPath)
	return nil
}

func (s *BackupService) writeLastSyncedCloudGameBackup(gameID, cloudKey string) error {
	backupDir, err := s.GetBackupDir()
	if err != nil {
		return err
	}
	gameBackupDir := filepath.Join(backupDir, gameID)
	if err := os.MkdirAll(gameBackupDir, 0755); err != nil {
		return err
	}
	return os.WriteFile(filepath.Join(gameBackupDir, syncedCloudGameBackupMarker), []byte(cloudKey), 0644)
}

func (s *BackupService) lastSyncedCloudGameBackup(gameID string) string {
	backupDir, err := s.GetBackupDir()
	if err != nil {
		return ""
	}
	data, err := os.ReadFile(filepath.Join(backupDir, gameID, syncedCloudGameBackupMarker))
	if err != nil {
		return ""
	}
	return strings.TrimSpace(string(data))
}

func shouldRestoreCloudGameBackup(latest vo.CloudBackupItem, cloudSourceTime, latestLocalTime time.Time, lastSyncedKey string) bool {
	if latest.Key == "" || latest.Key == lastSyncedKey {
		return false
	}
	if latestLocalTime.IsZero() {
		return true
	}
	return cloudSourceTime.After(latestLocalTime)
}

func latestPathModTime(path string) (time.Time, error) {
	var latest time.Time
	err := filepath.Walk(path, func(_ string, info os.FileInfo, err error) error {
		if err != nil {
			if os.IsNotExist(err) {
				return nil
			}
			return err
		}
		// Selecting/creating an empty directory is not newer game progress.
		if !info.IsDir() && info.ModTime().After(latest) {
			latest = info.ModTime()
		}
		return nil
	})
	return latest, err
}

func (s *BackupService) latestGameLaunchTime(gameID string) (time.Time, error) {
	var lastLaunchTime sql.NullTime
	err := s.db.QueryRowContext(s.ctx, "SELECT MAX(start_time) FROM play_sessions WHERE game_id = ?", gameID).Scan(&lastLaunchTime)
	if err != nil {
		return time.Time{}, err
	}
	if !lastLaunchTime.Valid {
		return time.Time{}, nil
	}
	return lastLaunchTime.Time, nil
}

// RestoreLatestCloudGameBackupIfNewer restores the cloud save with the newest source modification time when it is newer than the local save, backup history, and latest game launch.
//
//wails:ignore
func (s *BackupService) RestoreLatestCloudGameBackupIfNewer(gameID string) (bool, error) {
	return s.restoreLatestCloudGameBackup(gameID, false)
}

func (s *BackupService) restoreLatestCloudGameBackup(gameID string, allowOffline bool) (bool, error) {
	s.gameSaveSyncMu.Lock()
	defer s.gameSaveSyncMu.Unlock()

	cloudBackups, err := s.GetCloudGameBackups(gameID)
	if err != nil {
		if allowOffline {
			applog.LogWarningf(s.ctx, "Steam launch: cloud save check unavailable; using local save: %v", err)
			return false, nil // No local files have been touched.
		}
		return false, err
	}
	if len(cloudBackups) == 0 {
		return false, nil
	}

	localBackups, err := s.GetGameBackups(gameID)
	if err != nil {
		return false, err
	}
	var savePath string
	if err := s.db.QueryRowContext(s.ctx, "SELECT COALESCE(save_path, '') FROM games WHERE id = ?", gameID).Scan(&savePath); err != nil {
		return false, fmt.Errorf("读取游戏存档路径失败: %w", err)
	}
	latestLocalTime, err := latestPathModTime(savePath)
	if err != nil {
		return false, fmt.Errorf("读取本地存档修改时间失败: %w", err)
	}
	if len(localBackups) > 0 && localBackups[0].CreatedAt.After(latestLocalTime) {
		latestLocalTime = localBackups[0].CreatedAt
	}
	lastLaunchTime, err := s.latestGameLaunchTime(gameID)
	if err != nil {
		return false, fmt.Errorf("读取最近游戏启动时间失败: %w", err)
	}
	if lastLaunchTime.After(latestLocalTime) {
		latestLocalTime = lastLaunchTime
	}
	latest, sourceModifiedAt := newestCloudGameBackupBySourceTime(cloudBackups)
	if !shouldRestoreCloudGameBackup(latest, sourceModifiedAt, latestLocalTime, s.lastSyncedCloudGameBackup(gameID)) {
		return false, nil
	}

	if err := s.RestoreFromCloud(latest.Key, gameID); err != nil {
		return false, err
	}
	return true, nil
}

// cleanupOldCloudBackups 清理旧的云端备份
func (s *BackupService) cleanupOldCloudBackups(gameID string) {
	retention := s.config.CloudBackupRetention
	if retention <= 0 {
		retention = 20
	}

	items, err := s.GetCloudGameBackups(gameID)
	if err != nil || len(items) <= retention {
		return
	}

	provider, err := s.getCloudProvider()
	if err != nil {
		return
	}

	for i := retention; i < len(items); i++ {
		provider.DeleteObject(s.ctx, items[i].Key)
	}
}

// ========== 数据库本地备份方法 ==========

// CreateDBBackup 创建数据库备份（包含 covers 文件夹）
func (s *BackupService) CreateDBBackup() (*vo.DBBackupInfo, error) {
	return s.createDBBackup(s.ctx)
}

// CreateDBBackupForShutdown 使用独立上下文创建退出阶段的数据库备份。
//
//wails:ignore
func (s *BackupService) CreateDBBackupForShutdown() (*vo.DBBackupInfo, error) {
	return s.createDBBackup(context.Background())
}

func (s *BackupService) createDBBackup(ctx context.Context) (*vo.DBBackupInfo, error) {
	s.dbBackupMu.Lock()
	defer s.dbBackupMu.Unlock()

	backupDir, err := s.GetDBBackupDir()
	if err != nil {
		return nil, err
	}

	dataDir, err := apputils.GetDataDir()
	if err != nil {
		return nil, err
	}

	timestamp := time.Now().Format("2006-01-02T15-04-05")
	// 创建临时打包目录，包含数据库导出和 covers
	packDir := filepath.Join(backupDir, fmt.Sprintf("pack_%s", timestamp))
	dbExportDir := filepath.Join(packDir, "database")
	coversDestDir := filepath.Join(packDir, "covers")

	if err := os.MkdirAll(dbExportDir, 0755); err != nil {
		return nil, fmt.Errorf("创建临时目录失败: %w", err)
	}

	// 导出数据库
	if err := exportDuckDBDatabaseSnapshot(ctx, s.db, dbExportDir); err != nil {
		os.RemoveAll(packDir)
		return nil, err
	}

	// 复制 covers 文件夹（如果存在）
	coversSourceDir := filepath.Join(dataDir, "covers")
	if _, err := os.Stat(coversSourceDir); err == nil {
		if err := apputils.CopyDir(coversSourceDir, coversDestDir); err != nil {
			applog.LogWarningf(ctx, "CreateDBBackup: failed to copy covers: %v", err)
			// 封面复制失败不影响整体备份，继续执行
		}
	}

	// 打包整个目录
	backupFileName := fmt.Sprintf("lunabox_%s.zip", timestamp)
	backupPath := filepath.Join(backupDir, backupFileName)

	_, err = archiveutils.ZipDirectory(packDir, backupPath)
	os.RemoveAll(packDir)
	if err != nil {
		return nil, fmt.Errorf("压缩备份失败: %w", err)
	}

	stat, err := os.Stat(backupPath)
	if err != nil {
		return nil, err
	}

	s.config.LastDBBackupTime = time.Now().Format(time.RFC3339)
	retention := appconf.NormalizeLocalDBBackupRetention(s.config.LocalDBBackupRetention)
	if err := s.cleanupOldDBBackups(retention); err != nil {
		applog.LogWarningf(ctx, "CreateDBBackup: failed to remove expired database backups: %v", err)
	}

	return &vo.DBBackupInfo{
		Path:      backupPath,
		Name:      backupFileName,
		Size:      stat.Size(),
		CreatedAt: time.Now(),
	}, nil
}

// GetDBBackups 获取数据库备份列表
func (s *BackupService) GetDBBackups() (*vo.DBBackupStatus, error) {
	backupDir, err := s.GetDBBackupDir()
	if err != nil {
		return nil, err
	}

	entries, err := os.ReadDir(backupDir)
	if err != nil {
		return nil, err
	}

	var backups []vo.DBBackupInfo
	for _, entry := range entries {
		if entry.IsDir() || !strings.HasSuffix(entry.Name(), ".zip") {
			continue
		}
		info, err := entry.Info()
		if err != nil {
			continue
		}
		backups = append(backups, vo.DBBackupInfo{
			Path:      filepath.Join(backupDir, entry.Name()),
			Name:      entry.Name(),
			Size:      info.Size(),
			CreatedAt: info.ModTime(), // 使用本地时间
		})
	}

	sort.Slice(backups, func(i, j int) bool {
		return backups[i].CreatedAt.After(backups[j].CreatedAt)
	})

	return &vo.DBBackupStatus{
		LastBackupTime: s.config.LastDBBackupTime,
		Backups:        backups,
	}, nil
}

// ScheduleDBRestore 安排数据库恢复（下次启动时执行）
func (s *BackupService) ScheduleDBRestore(backupPath string) error {
	if _, err := os.Stat(backupPath); os.IsNotExist(err) {
		return fmt.Errorf("备份文件不存在: %s", backupPath)
	}
	s.config.PendingDBRestore = backupPath
	return nil
}

// DeleteDBBackup 删除数据库备份
func (s *BackupService) DeleteDBBackup(backupPath string) error {
	backupDir, err := s.GetDBBackupDir()
	if err != nil {
		return err
	}
	if !isPathWithinBase(backupDir, backupPath) {
		return fmt.Errorf("无效的备份路径")
	}
	return os.Remove(backupPath)
}

// EnforceLocalDBBackupRetention removes database backups exceeding the configured retention count.
//
//wails:ignore
func (s *BackupService) EnforceLocalDBBackupRetention() error {
	s.dbBackupMu.Lock()
	defer s.dbBackupMu.Unlock()

	retention := appconf.NormalizeLocalDBBackupRetention(s.config.LocalDBBackupRetention)
	return s.cleanupOldDBBackups(retention)
}

// cleanupOldDBBackups 清理旧的数据库备份。调用方需持有 dbBackupMu。
func (s *BackupService) cleanupOldDBBackups(retention int) error {
	status, err := s.GetDBBackups()
	if err != nil {
		return fmt.Errorf("获取数据库备份列表失败: %w", err)
	}
	if len(status.Backups) <= retention {
		return nil
	}
	return removeDBBackupFiles(status.Backups[retention:])
}

func removeDBBackupFiles(backups []vo.DBBackupInfo) error {
	var removeErrors []error
	for _, backup := range backups {
		if err := os.Remove(backup.Path); err != nil && !errors.Is(err, os.ErrNotExist) {
			removeErrors = append(removeErrors, fmt.Errorf("删除备份 %s 失败: %w", backup.Name, err))
		}
	}
	return errors.Join(removeErrors...)
}

// ========== 全量数据本地备份方法 ==========

// CreateFullDataBackup 创建全量数据备份（数据库 + 应用设置 + 数据目录）
// savePath: 用户选择的保存路径（完整的 .zip 文件路径）
func (s *BackupService) CreateFullDataBackup(savePath string) error {
	if savePath == "" {
		return fmt.Errorf("保存路径不能为空")
	}
	if !strings.HasSuffix(strings.ToLower(savePath), ".zip") {
		return fmt.Errorf("备份文件必须是 .zip 格式")
	}

	dataDir, err := apputils.GetDataDir()
	if err != nil {
		return err
	}
	configDir, err := apputils.GetConfigDir()
	if err != nil {
		return err
	}

	// 创建临时打包目录
	tempDir, err := os.MkdirTemp("", "lunabox_full_backup_*")
	if err != nil {
		return fmt.Errorf("创建临时目录失败: %w", err)
	}
	defer os.RemoveAll(tempDir)

	packDir := filepath.Join(tempDir, "pack")
	dbExportDir := filepath.Join(packDir, "database")

	if err := os.MkdirAll(dbExportDir, 0755); err != nil {
		return fmt.Errorf("创建临时目录失败: %w", err)
	}

	// 先用 DuckDB EXPORT 获取一致性的数据库快照
	if err := exportDuckDBDatabaseSnapshot(s.ctx, s.db, dbExportDir); err != nil {
		return err
	}

	// 复制配置文件
	configPath := filepath.Join(configDir, "appconf.json")
	if _, err := os.Stat(configPath); err == nil {
		if err := apputils.CopyFile(configPath, filepath.Join(packDir, "appconf.json")); err != nil {
			return fmt.Errorf("复制配置文件失败: %w", err)
		}
	}

	// 复制关键数据目录
	for _, dirName := range []string{"covers", "backgrounds", "logs"} {
		srcDir := filepath.Join(dataDir, dirName)
		if _, err := os.Stat(srcDir); err != nil {
			continue
		}
		if err := apputils.CopyDir(srcDir, filepath.Join(packDir, dirName)); err != nil {
			return fmt.Errorf("复制目录 %s 失败: %w", dirName, err)
		}
	}

	// 复制 backups 目录（包含游戏存档备份和数据库备份）
	backupsSourceDir := filepath.Join(dataDir, "backups")
	if _, err := os.Stat(backupsSourceDir); err == nil {
		backupsDestDir := filepath.Join(packDir, "backups")
		if err := os.MkdirAll(backupsDestDir, 0755); err != nil {
			return fmt.Errorf("创建备份目录失败: %w", err)
		}
		if err := apputils.CopyDir(backupsSourceDir, backupsDestDir); err != nil {
			return fmt.Errorf("复制备份目录失败: %w", err)
		}
	}

	// 打包到用户指定的路径
	_, err = archiveutils.ZipDirectory(packDir, savePath)
	if err != nil {
		return fmt.Errorf("压缩全量备份失败: %w", err)
	}

	s.config.LastFullBackupTime = time.Now().Format(time.RFC3339)
	return nil
}

// ScheduleFullDataRestore 安排全量数据恢复（下次启动时执行）
// backupPath: 用户选择的备份文件完整路径
func (s *BackupService) ScheduleFullDataRestore(backupPath string) error {
	if backupPath == "" {
		return fmt.Errorf("备份路径不能为空")
	}
	if _, err := os.Stat(backupPath); os.IsNotExist(err) {
		return fmt.Errorf("备份文件不存在: %s", backupPath)
	}
	if !strings.HasSuffix(strings.ToLower(backupPath), ".zip") {
		return fmt.Errorf("备份文件必须是 .zip 格式")
	}

	// 全量恢复包含数据库，清理数据库待恢复任务，避免重复恢复
	s.config.PendingDBRestore = ""
	s.config.PendingFullRestore = backupPath
	return nil
}

// ========== 数据库云备份方法 ==========

// UploadDBBackupToCloud 上传数据库备份到云端
func (s *BackupService) UploadDBBackupToCloud(backupPath string) error {
	if !cloudprovider.HasRequiredBackupUserID(s.config) {
		return fmt.Errorf("备份用户 ID 未设置")
	}

	provider, err := s.getCloudProvider()
	if err != nil {
		return err
	}

	if _, err := os.Stat(backupPath); os.IsNotExist(err) {
		return fmt.Errorf("备份文件不存在: %s", backupPath)
	}

	fileName := filepath.Base(backupPath)
	cloudKey := provider.GetCloudPath(s.config.BackupUserID, fmt.Sprintf("database/%s", fileName))

	folderPath := provider.GetCloudPath(s.config.BackupUserID, "database")
	if err := provider.EnsureDir(s.ctx, folderPath); err != nil {
		return fmt.Errorf("创建云端目录失败: %w", err)
	}

	if err := provider.UploadFile(s.ctx, cloudKey, backupPath); err != nil {
		return fmt.Errorf("上传失败: %w", err)
	}

	latestKey := provider.GetCloudPath(s.config.BackupUserID, "database/latest.zip")
	if err := provider.UploadFile(s.ctx, latestKey, backupPath); err != nil {
		return fmt.Errorf("更新 latest 数据库备份失败: %w", err)
	}

	s.cleanupOldCloudDBBackups()
	return nil
}

// GetCloudDBBackups 获取云端数据库备份列表
func (s *BackupService) GetCloudDBBackups() ([]vo.CloudBackupItem, error) {
	if !cloudprovider.HasRequiredBackupUserID(s.config) {
		return nil, fmt.Errorf("备份用户 ID 未设置")
	}

	provider, err := s.getCloudProvider()
	if err != nil {
		return nil, err
	}

	prefix := provider.GetCloudPath(s.config.BackupUserID, "database/")
	keys, err := provider.ListObjects(s.ctx, prefix)
	if err != nil {
		return nil, err
	}

	return s.parseCloudBackupItems(keys, "lunabox_"), nil
}

// DownloadCloudDBBackup 从云端下载数据库备份
// TODO: 前端提供此功能的按钮
func (s *BackupService) DownloadCloudDBBackup(cloudKey string) (string, error) {
	provider, err := s.getCloudProvider()
	if err != nil {
		return "", err
	}
	if err := s.validateDBCloudKey(provider, cloudKey); err != nil {
		return "", err
	}

	backupDir, err := s.GetDBBackupDir()
	if err != nil {
		return "", err
	}
	cloudDownloadDir := filepath.Join(backupDir, "cloud_download")
	if err := os.MkdirAll(cloudDownloadDir, 0755); err != nil {
		return "", fmt.Errorf("创建云端下载目录失败: %w", err)
	}

	destPath := filepath.Join(cloudDownloadDir, filepath.Base(cloudKey))
	if err := provider.DownloadFile(s.ctx, cloudKey, destPath); err != nil {
		return "", fmt.Errorf("下载失败: %w", err)
	}
	return destPath, nil
}

// ScheduleDBRestoreFromCloud 从云端下载并安排数据库恢复
func (s *BackupService) ScheduleDBRestoreFromCloud(cloudKey string) error {
	localPath, err := s.DownloadCloudDBBackup(cloudKey)
	if err != nil {
		return err
	}
	return s.ScheduleDBRestore(localPath)
}

// cleanupOldCloudDBBackups 清理旧的云端数据库备份
func (s *BackupService) cleanupOldCloudDBBackups() {
	retention := s.config.CloudDBBackupRetention
	if retention <= 0 {
		retention = 5
	}

	items, err := s.GetCloudDBBackups()
	if err != nil || len(items) <= retention {
		return
	}

	provider, err := s.getCloudProvider()
	if err != nil {
		return
	}

	for i := retention; i < len(items); i++ {
		provider.DeleteObject(s.ctx, items[i].Key)
	}
}

func scheduledDBBackupInterval(config *appconf.AppConfig) time.Duration {
	minutes := appconf.DefaultScheduledDBBackupIntervalMinutes
	if config != nil {
		minutes = config.ScheduledDBBackupIntervalMinutes
	}
	if minutes < appconf.MinScheduledDBBackupIntervalMinutes {
		minutes = appconf.DefaultScheduledDBBackupIntervalMinutes
	}
	if minutes > appconf.MaxScheduledDBBackupIntervalMinutes {
		minutes = appconf.MaxScheduledDBBackupIntervalMinutes
	}
	return time.Duration(minutes) * time.Minute
}

func scheduledDBBackupTimeOfDay(config *appconf.AppConfig) (int, int) {
	value := appconf.DefaultScheduledDBBackupTime
	if config != nil && strings.TrimSpace(config.ScheduledDBBackupTime) != "" {
		value = strings.TrimSpace(config.ScheduledDBBackupTime)
	}
	parsed, err := time.Parse("15:04", value)
	if err != nil {
		parsed, _ = time.Parse("15:04", appconf.DefaultScheduledDBBackupTime)
	}
	return parsed.Hour(), parsed.Minute()
}

func scheduledDBBackupLocation(config *appconf.AppConfig) *time.Location {
	if config != nil && strings.TrimSpace(config.TimeZone) != "" {
		if location, err := time.LoadLocation(strings.TrimSpace(config.TimeZone)); err == nil {
			return location
		}
	}
	return time.Local
}

func nextScheduledDBBackup(now time.Time, config *appconf.AppConfig, lastBackup time.Time) time.Time {
	if config != nil && config.ScheduledDBBackupMode == appconf.ScheduledDBBackupModeDaily {
		hour, minute := scheduledDBBackupTimeOfDay(config)
		today := time.Date(now.Year(), now.Month(), now.Day(), hour, minute, 0, 0, now.Location())
		if now.Before(today) {
			return today
		}
		if lastBackup.Before(today) {
			return now
		}
		return today.AddDate(0, 0, 1)
	}

	interval := scheduledDBBackupInterval(config)
	if lastBackup.IsZero() {
		return now.Add(interval)
	}
	next := lastBackup.Add(interval)
	if next.Before(now) {
		return now
	}
	return next
}

func nextScheduledDBBackupAfterAttempt(now time.Time, config *appconf.AppConfig) time.Time {
	if config != nil && config.ScheduledDBBackupMode == appconf.ScheduledDBBackupModeDaily {
		hour, minute := scheduledDBBackupTimeOfDay(config)
		next := time.Date(now.Year(), now.Month(), now.Day(), hour, minute, 0, 0, now.Location())
		if !next.After(now) {
			next = next.AddDate(0, 0, 1)
		}
		return next
	}
	return now.Add(scheduledDBBackupInterval(config))
}

func scheduledDBBackupConfigKey(config *appconf.AppConfig) string {
	if config == nil || !config.ScheduledDBBackupEnabled {
		return ""
	}
	return fmt.Sprintf("%s:%d:%s", config.ScheduledDBBackupMode, config.ScheduledDBBackupIntervalMinutes, config.ScheduledDBBackupTime)
}

func parseLastDBBackupTime(value string) time.Time {
	parsed, err := time.Parse(time.RFC3339, strings.TrimSpace(value))
	if err != nil {
		return time.Time{}
	}
	return parsed
}

// StartScheduledDBBackups starts the database backup scheduler for the application lifetime.
//
//wails:ignore
func (s *BackupService) StartScheduledDBBackups() {
	s.scheduledDBBackupMu.Lock()
	if s.scheduledDBBackupStop != nil {
		s.scheduledDBBackupMu.Unlock()
		return
	}
	stop := make(chan struct{})
	done := make(chan struct{})
	s.scheduledDBBackupStop = stop
	s.scheduledDBBackupDone = done
	s.scheduledDBBackupMu.Unlock()

	go func() {
		defer close(done)
		ticker := time.NewTicker(15 * time.Second)
		defer ticker.Stop()

		var configKey string
		var nextBackup time.Time
		for {
			select {
			case <-stop:
				return
			case now := <-ticker.C:
				now = now.In(scheduledDBBackupLocation(s.config))
				key := scheduledDBBackupConfigKey(s.config)
				if key == "" {
					configKey = ""
					nextBackup = time.Time{}
					continue
				}
				if key != configKey || nextBackup.IsZero() {
					configKey = key
					nextBackup = nextScheduledDBBackup(now, s.config, parseLastDBBackupTime(s.config.LastDBBackupTime))
				}
				if now.Before(nextBackup) {
					continue
				}

				s.runtime.Emit(scheduledDBBackupEvent, scheduledDBBackupEventPayload{Status: "started"})
				backup, err := s.CreateAndUploadDBBackup()
				if err != nil {
					applog.LogWarningf(s.ctx, "BackupService.StartScheduledDBBackups: database backup failed: %v", err)
					s.runtime.Emit(scheduledDBBackupEvent, scheduledDBBackupEventPayload{
						Status: "failed",
						Error:  err.Error(),
					})
				} else {
					s.runtime.Emit(scheduledDBBackupEvent, scheduledDBBackupEventPayload{
						Status: "completed",
						Name:   backup.Name,
					})
					if err := appconf.SaveConfig(s.config); err != nil {
						applog.LogWarningf(s.ctx, "BackupService.StartScheduledDBBackups: save backup timestamp failed: %v", err)
					}
				}
				nextBackup = nextScheduledDBBackupAfterAttempt(time.Now().In(scheduledDBBackupLocation(s.config)), s.config)
			}
		}
	}()
}

// StopScheduledDBBackups stops the scheduler before database shutdown.
//
//wails:ignore
func (s *BackupService) StopScheduledDBBackups() {
	s.scheduledDBBackupMu.Lock()
	stop := s.scheduledDBBackupStop
	done := s.scheduledDBBackupDone
	if stop == nil {
		s.scheduledDBBackupMu.Unlock()
		return
	}
	s.scheduledDBBackupStop = nil
	s.scheduledDBBackupDone = nil
	s.scheduledDBBackupMu.Unlock()

	close(stop)
	if done != nil {
		<-done
	}
}

// CreateAndUploadDBBackup 创建数据库备份并上传到云端
func (s *BackupService) CreateAndUploadDBBackup() (*vo.DBBackupInfo, error) {
	return s.createAndUploadDBBackup(false)
}

// CreateAndUploadDBBackupForQuit 创建数据库备份并上传到云端（退出流程专用）
func (s *BackupService) CreateAndUploadDBBackupForQuit() (*vo.DBBackupInfo, error) {
	return s.createAndUploadDBBackup(true)
}

func (s *BackupService) createAndUploadDBBackup(trackQuitSync bool) (*vo.DBBackupInfo, error) {
	if trackQuitSync && s.onQuitSyncDBBackupStart != nil {
		s.onQuitSyncDBBackupStart()
	}
	if trackQuitSync && s.onQuitSyncDBBackupFinish != nil {
		defer s.onQuitSyncDBBackupFinish()
	}

	backup, err := s.CreateDBBackup()
	if err != nil {
		return nil, err
	}
	if trackQuitSync && s.onQuitSyncDBBackupLocalCreated != nil {
		s.onQuitSyncDBBackupLocalCreated()
	}

	// 只有在启用云备份、配置完整且开启数据库自动上传时才上传
	if s.config.AutoUploadDBToCloud && cloudprovider.IsConfigured(s.config) {
		if err := s.UploadDBBackupToCloud(backup.Path); err != nil {
			return backup, fmt.Errorf("本地备份成功，但云端上传失败: %w", err)
		}
	}
	return backup, nil
}

// ========== 辅助方法 ==========

const (
	cloudBackupTimestampFormat     = "2006-01-02T15-04-05"
	cloudGameBackupSourceSeparator = "__source_"
)

func cloudGameBackupFileName(createdAt, sourceModifiedAt time.Time) string {
	return fmt.Sprintf(
		"%s%s%s.zip",
		createdAt.In(time.Local).Format(cloudBackupTimestampFormat),
		cloudGameBackupSourceSeparator,
		sourceModifiedAt.In(time.Local).Format(cloudBackupTimestampFormat),
	)
}

func cloudBackupTimesFromName(name string) (createdAt, sourceModifiedAt time.Time, hasSourceTime, ok bool) {
	stem := strings.TrimSuffix(filepath.Base(name), ".zip")
	createdText, sourceText, hasSourceTime := strings.Cut(stem, cloudGameBackupSourceSeparator)
	createdAt, err := time.ParseInLocation(cloudBackupTimestampFormat, createdText, time.Local)
	if err != nil {
		return time.Time{}, time.Time{}, false, false
	}
	if !hasSourceTime {
		return createdAt, createdAt, false, true
	}

	sourceModifiedAt, err = time.ParseInLocation(cloudBackupTimestampFormat, sourceText, time.Local)
	if err != nil {
		return time.Time{}, time.Time{}, false, false
	}
	return createdAt, sourceModifiedAt, true, true
}

func cloudGameBackupSourceTimeFromName(name string) (time.Time, bool) {
	_, sourceModifiedAt, _, ok := cloudBackupTimesFromName(name)
	return sourceModifiedAt, ok
}

func latestZipEntryModTime(backupPath string) (time.Time, error) {
	reader, err := zip.OpenReader(backupPath)
	if err != nil {
		return time.Time{}, err
	}
	defer reader.Close()

	var latest time.Time
	for _, file := range reader.File {
		if file.FileInfo().IsDir() {
			continue
		}
		if file.ModTime().After(latest) {
			latest = file.ModTime()
		}
	}
	if !latest.IsZero() {
		return latest, nil
	}

	info, err := os.Stat(backupPath)
	if err != nil {
		return time.Time{}, err
	}
	return info.ModTime(), nil
}

func newestCloudGameBackupBySourceTime(backups []vo.CloudBackupItem) (vo.CloudBackupItem, time.Time) {
	var latest vo.CloudBackupItem
	var latestSourceTime time.Time
	for _, backup := range backups {
		// Name is a display label; only the object key retains the source timestamp.
		sourceModifiedAt, ok := cloudGameBackupSourceTimeFromName(filepath.Base(backup.Key))
		if !ok {
			sourceModifiedAt, ok = cloudGameBackupSourceTimeFromName(backup.Name)
		}
		if !ok {
			continue
		}
		if sourceModifiedAt.After(latestSourceTime) || (sourceModifiedAt.Equal(latestSourceTime) && backup.CreatedAt.After(latest.CreatedAt)) {
			latest = backup
			latestSourceTime = sourceModifiedAt
		}
	}
	return latest, latestSourceTime
}

func copyFileModTime(sourcePath, targetPath string) error {
	info, err := os.Stat(sourcePath)
	if err != nil {
		return err
	}
	return os.Chtimes(targetPath, info.ModTime(), info.ModTime())
}

func copyTreeModTimes(sourceRoot, targetRoot string) error {
	return filepath.Walk(sourceRoot, func(sourcePath string, info os.FileInfo, err error) error {
		if err != nil {
			return err
		}
		relPath, err := filepath.Rel(sourceRoot, sourcePath)
		if err != nil || relPath == "." {
			return err
		}
		return os.Chtimes(filepath.Join(targetRoot, relPath), info.ModTime(), info.ModTime())
	})
}

// parseCloudBackupItems 解析云端备份列表
func (s *BackupService) parseCloudBackupItems(keys []string, prefix string) []vo.CloudBackupItem {
	var items []vo.CloudBackupItem
	for _, key := range keys {
		if strings.HasSuffix(key, "latest.zip") {
			continue
		}
		fileName := filepath.Base(key)
		displayName := fileName
		name := strings.TrimPrefix(fileName, prefix)
		createdAt, _, hasSourceTime, ok := cloudBackupTimesFromName(name)
		if !ok {
			continue
		}
		if hasSourceTime {
			displayName = fmt.Sprintf("%s.zip", createdAt.Format(cloudBackupTimestampFormat))
		}

		items = append(items, vo.CloudBackupItem{
			Key:       key,
			Name:      displayName,
			CreatedAt: createdAt,
		})
	}

	sort.Slice(items, func(i, j int) bool {
		return items[i].CreatedAt.After(items[j].CreatedAt)
	})
	return items
}

func cloudBackupTimeFromName(name string) (time.Time, bool) {
	createdAt, _, _, ok := cloudBackupTimesFromName(name)
	return createdAt, ok
}

// ========== 启动时恢复的进度 ==========

// RestoreStage 是启动时恢复备份的阶段。
type RestoreStage string

const (
	RestoreStageExtract  RestoreStage = "extract"  // 解压备份到暂存目录
	RestoreStageDatabase RestoreStage = "database" // 在暂存目录里导入数据库
	RestoreStageApply    RestoreStage = "apply"    // 用暂存的数据替换现有数据（见 commitRestoreSwap）
	RestoreStageDone     RestoreStage = "done"     // 恢复成功，之后打开数据库并启动
)

// RestoreProgress 是启动时恢复备份的进度。Step 是当前阶段的序号（从 1 开始），Steps 是这次恢复的阶段数；
// Done、Total 是阶段内已处理与总的字节数，Total 为 0 时阶段内的进度未知（如导入数据库）。
type RestoreProgress struct {
	Stage RestoreStage
	Step  int
	Steps int
	Done  int64
	Total int64
}

// RestoreProgressFunc 接收恢复进度，在执行恢复的 goroutine 上同步调用；解压时每写一段数据调用一次，接收方自己节流。
type RestoreProgressFunc func(RestoreProgress)

func (f RestoreProgressFunc) report(stage RestoreStage, step, steps int, done, total int64) {
	if f != nil {
		f(RestoreProgress{Stage: stage, Step: step, Steps: steps, Done: done, Total: total})
	}
}

const restoreSteps = 3 // 解压、导入数据库、替换

// ========== 全量数据恢复（启动时调用）==========

// ExecuteFullDataRestore 执行全量数据恢复（在 OnStartup 中、打开数据库前调用），进度交给 progress（可为 nil）。
// 恢复是原子的（见 commitRestoreSwap）：失败时现有数据保持不变，并清掉待恢复标记，下次正常启动，不会反复重试。
func ExecuteFullDataRestore(config *appconf.AppConfig, progress RestoreProgressFunc) (bool, error) {
	if config.PendingFullRestore == "" {
		return false, nil
	}
	dirs, err := currentRestoreDirs()
	if err == nil {
		err = executeFullDataRestore(dirs, config.PendingFullRestore, progress)
	}
	if err != nil {
		config.PendingFullRestore = ""
		_ = appconf.SaveConfig(config)
		return false, restoreFailure("恢复全量备份", err)
	}

	// 重新加载（备份里的）配置并清理待恢复标记，避免重复执行
	restoredConfig, err := appconf.LoadConfig()
	if err != nil {
		restoredConfig = config
	}
	restoredConfig.PendingFullRestore = ""
	restoredConfig.PendingDBRestore = ""
	if err := appconf.SaveConfig(restoredConfig); err != nil {
		return false, fmt.Errorf("保存恢复后配置失败: %w", err)
	}
	*config = *restoredConfig
	return true, nil
}

func executeFullDataRestore(dirs restoreDirs, backupPath string, progress RestoreProgressFunc) error {
	if _, err := os.Stat(backupPath); err != nil {
		return fmt.Errorf("备份文件不存在: %s", backupPath)
	}
	staging, err := dirs.prepareStaging()
	if err != nil {
		return err
	}
	defer os.RemoveAll(staging)
	defer os.Remove(filepath.Join(dirs.configDir, restoreStagedConfigName))

	extracted := filepath.Join(staging, "extracted")
	if err := archiveutils.UnzipForRestoreWithProgress(backupPath, extracted, func(done, total int64) {
		progress.report(RestoreStageExtract, 1, restoreSteps, done, total)
	}); err != nil {
		return fmt.Errorf("解压全量备份失败: %w", err)
	}

	progress.report(RestoreStageDatabase, 2, restoreSteps, 0, 0)
	importDir, rawDB := filepath.Join(extracted, "database"), filepath.Join(extracted, "lunabox.db")
	if _, err := os.Stat(importDir); err == nil {
		rawDB = ""
	} else if _, err := os.Stat(rawDB); err == nil {
		importDir = ""
	} else {
		return fmt.Errorf("全量备份中缺少数据库内容")
	}
	stagedDB, err := stageRestoreDatabase(staging, importDir, rawDB)
	if err != nil {
		return err
	}

	progress.report(RestoreStageApply, 3, restoreSteps, 0, 0)
	items := dirs.databaseItems(stagedDB)
	// 备份里有的数据目录整个替换，没有的保留现有的。
	for _, name := range []string{"covers", "backgrounds", "backups"} {
		if src := filepath.Join(extracted, name); isDir(src) {
			items = append(items, dirs.dataItem(name, src))
		}
	}
	if backupConfig := filepath.Join(extracted, "appconf.json"); fileExists(backupConfig) {
		item, err := dirs.configItem(backupConfig)
		if err != nil {
			return err
		}
		items = append(items, item)
	}
	if err := commitRestoreSwap(dirs.journal(), items); err != nil {
		return err
	}

	// logs 目录里当前的日志文件被本进程占用，不能整个替换，只尽量复制，不影响恢复结果。
	if logsSrcDir := filepath.Join(extracted, "logs"); isDir(logsSrcDir) {
		logsDstDir := filepath.Join(dirs.dataDir, "logs")
		if err := os.RemoveAll(logsDstDir); err != nil {
			fmt.Printf("警告: 跳过恢复 logs 目录，当前日志文件可能被占用: %v\n", err)
		} else if err := apputils.CopyDir(logsSrcDir, logsDstDir); err != nil {
			fmt.Printf("警告: 恢复 logs 目录失败，已跳过: %v\n", err)
		}
	}
	return nil
}

// ========== 数据库恢复（启动时调用）==========

// ExecuteDBRestore 执行数据库恢复（在 OnStartup 中、打开数据库前调用），进度交给 progress（可为 nil）。
// 支持新格式（包含 database/ 和 covers/ 子目录）和旧格式（直接是数据库导出文件）。
// 恢复是原子的（见 commitRestoreSwap）：失败时现有数据保持不变，并清掉待恢复标记。
func ExecuteDBRestore(config *appconf.AppConfig, progress RestoreProgressFunc) (bool, error) {
	if config.PendingDBRestore == "" {
		return false, nil
	}
	dirs, err := currentRestoreDirs()
	if err == nil {
		err = executeDBRestore(dirs, config.PendingDBRestore, progress)
	}
	config.PendingDBRestore = ""
	saveErr := appconf.SaveConfig(config)
	if err != nil {
		return false, restoreFailure("恢复数据库备份", err)
	}
	if saveErr != nil {
		return false, fmt.Errorf("保存恢复后配置失败: %w", saveErr)
	}
	return true, nil
}

func executeDBRestore(dirs restoreDirs, backupPath string, progress RestoreProgressFunc) error {
	if _, err := os.Stat(backupPath); err != nil {
		return fmt.Errorf("备份文件不存在: %s", backupPath)
	}
	staging, err := dirs.prepareStaging()
	if err != nil {
		return err
	}
	defer os.RemoveAll(staging)

	extracted := filepath.Join(staging, "extracted")
	if err := archiveutils.UnzipForRestoreWithProgress(backupPath, extracted, func(done, total int64) {
		progress.report(RestoreStageExtract, 1, restoreSteps, done, total)
	}); err != nil {
		return fmt.Errorf("解压备份失败: %w", err)
	}

	// 检测备份格式：新格式有 database/ 子目录，旧格式直接是数据库导出文件
	importDir, coversDir := extracted, ""
	if newFormat := filepath.Join(extracted, "database"); isDir(newFormat) {
		importDir, coversDir = newFormat, filepath.Join(extracted, "covers")
	}

	progress.report(RestoreStageDatabase, 2, restoreSteps, 0, 0)
	stagedDB, err := stageRestoreDatabase(staging, importDir, "")
	if err != nil {
		return err
	}

	progress.report(RestoreStageApply, 3, restoreSteps, 0, 0)
	items := dirs.databaseItems(stagedDB)
	if coversDir != "" && isDir(coversDir) {
		items = append(items, dirs.dataItem("covers", coversDir))
	}
	return commitRestoreSwap(dirs.journal(), items)
}

func isDir(path string) bool {
	info, err := os.Stat(path)
	return err == nil && info.IsDir()
}

func fileExists(path string) bool {
	info, err := os.Stat(path)
	return err == nil && !info.IsDir()
}
