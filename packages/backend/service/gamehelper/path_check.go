package gamehelper

import (
	"context"
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"lunabox/backend/common/enums"
	"lunabox/backend/common/vo"
	"lunabox/backend/models"
)

const (
	pathCheckWorkers     = 8
	volumeCheckTimeout   = 3 * time.Second // 断开的网络共享上 os.Stat 可能卡很久
	missingPathCheckSkip = "://"           // URL 形式的路径不是本地文件
)

// LocalPathStatus 表示单个游戏在本机上的启动路径存在状态。
type LocalPathStatus uint8

const (
	LocalPathUnknown      LocalPathStatus = iota // 所在磁盘或挂载点不可用，无法判断，不改 local_exists
	LocalPathExists                              // 本机存在（文件/目录存在，或 URL / 本机 Steam / 插件启动方式）
	LocalPathMissing                             // 已配置本地路径但文件已不存在（且磁盘可用）
	LocalPathUnconfigured                        // 未配置本地路径且非本机 Steam / 插件启动（如刚云同步下来的游戏）
)

// CheckGamePath 检查单个游戏在当前设备上的本地启动路径状态。
func CheckGamePath(g models.Game) LocalPathStatus {
	return checkGamePathWithVolumes(g, newVolumeChecker())
}

// InitialLocalExists 计算新建或导入游戏时的初始 local_exists：明确缺失或未配置路径时为 false，
// 存在或磁盘不可用（无法判断）时为 true。
func InitialLocalExists(g models.Game) bool {
	switch CheckGamePath(g) {
	case LocalPathMissing, LocalPathUnconfigured:
		return false
	default:
		return true
	}
}

func checkGamePathWithVolumes(g models.Game, volumes *volumeChecker) LocalPathStatus {
	path := strings.TrimSpace(g.Path)
	if path == "" {
		if (g.LaunchMode == enums.LaunchModeSteam && strings.TrimSpace(g.SteamLaunchID) != "") ||
			enums.IsPluginLaunchMode(g.LaunchMode) {
			return LocalPathExists
		}
		return LocalPathUnconfigured
	}
	if strings.Contains(path, missingPathCheckSkip) {
		return LocalPathExists
	}
	clean := filepath.Clean(path)
	if !volumes.available(volumeRoot(clean)) {
		return LocalPathUnknown
	}
	if _, err := os.Stat(clean); errors.Is(err, fs.ErrNotExist) {
		return LocalPathMissing
	}
	return LocalPathExists
}

// CheckGamePaths 检查每个游戏的启动路径（game.Path）是否还存在。
//
// 路径为空或是 URL 的游戏跳过，不计入 Checked。所在磁盘或挂载点不可用（移动硬盘没插、网络共享断开）时
// 无法判断文件是否真的不在了，归入 Unavailable 而不是 Missing，避免被当成失效游戏删掉。
// 除“不存在”以外的错误（如没有权限）视为存在。
func CheckGamePaths(ctx context.Context, games []models.Game) vo.MissingPathScanResult {
	result, _ := CheckGamePathsDetailed(ctx, games)
	return result
}

// CheckGamePathsDetailed 在 CheckGamePaths 基础上同时返回每个可判定游戏的 local_exists 结果
// （key 为 game.ID；所在磁盘不可用的游戏不包含在 map 中，调用方应保留其原值）。
func CheckGamePathsDetailed(ctx context.Context, games []models.Game) (vo.MissingPathScanResult, map[string]bool) {
	result := vo.MissingPathScanResult{
		Missing:     []vo.MissingPathGame{},
		Unavailable: []vo.MissingPathGame{},
	}
	existsByID := make(map[string]bool, len(games))

	type job struct {
		index int
		game  vo.MissingPathGame
		clean string
	}
	jobs := make([]job, 0, len(games))
	for _, g := range games {
		path := strings.TrimSpace(g.Path)
		if path == "" {
			if (g.LaunchMode == enums.LaunchModeSteam && strings.TrimSpace(g.SteamLaunchID) != "") ||
				enums.IsPluginLaunchMode(g.LaunchMode) {
				existsByID[g.ID] = true
			} else {
				existsByID[g.ID] = false
			}
			continue
		}
		if strings.Contains(path, missingPathCheckSkip) {
			existsByID[g.ID] = true
			continue
		}
		jobs = append(jobs, job{
			index: len(jobs),
			game:  vo.MissingPathGame{GameID: g.ID, Name: g.Name, Path: path},
			clean: filepath.Clean(path),
		})
	}
	result.Checked = len(jobs)
	if len(jobs) == 0 {
		return result, existsByID
	}

	volumes := newVolumeChecker()
	states := make([]pathState, len(jobs))
	work := make(chan job)
	var wg sync.WaitGroup
	for range min(pathCheckWorkers, len(jobs)) {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for j := range work {
				if !volumes.available(volumeRoot(j.clean)) {
					states[j.index] = pathVolumeUnavailable
					continue
				}
				if _, err := os.Stat(j.clean); errors.Is(err, fs.ErrNotExist) {
					states[j.index] = pathMissing
					continue
				}
				states[j.index] = pathOK
			}
		}()
	}
	for _, j := range jobs {
		if ctx.Err() != nil {
			break
		}
		work <- j
	}
	close(work)
	wg.Wait()

	for _, j := range jobs {
		switch states[j.index] {
		case pathOK:
			existsByID[j.game.GameID] = true
		case pathMissing:
			result.Missing = append(result.Missing, j.game)
			existsByID[j.game.GameID] = false
		case pathVolumeUnavailable:
			result.Unavailable = append(result.Unavailable, j.game)
		}
	}
	return result, existsByID
}

type pathState uint8

const (
	pathUnchecked pathState = iota
	pathOK
	pathMissing
	pathVolumeUnavailable
)

// volumeChecker 对每个磁盘根目录或挂载点只检查一次，并给检查加上超时。
type volumeChecker struct {
	mu    sync.Mutex
	cache map[string]*volumeCheck
}

type volumeCheck struct {
	once sync.Once
	ok   bool
}

func newVolumeChecker() *volumeChecker {
	return &volumeChecker{cache: map[string]*volumeCheck{}}
}

func (v *volumeChecker) available(root string) bool {
	if root == "" {
		return true
	}
	v.mu.Lock()
	check, ok := v.cache[root]
	if !ok {
		check = &volumeCheck{}
		v.cache[root] = check
	}
	v.mu.Unlock()

	check.once.Do(func() {
		done := make(chan bool, 1)
		go func() { done <- volumeReachable(root) }()
		select {
		case check.ok = <-done:
		case <-time.After(volumeCheckTimeout):
			check.ok = false
		}
	})
	return check.ok
}

// volumeReachable 报告根目录存在且不是空目录：Linux 上没挂载的 /mnt/x 通常是一个空目录。
func volumeReachable(root string) bool {
	entries, err := os.ReadDir(root)
	return err == nil && len(entries) > 0
}

// volumeRoot 返回路径所在的磁盘根目录或挂载点；在系统盘上（或无法判断）时返回空字符串，表示不需要检查。
//
//   - Windows：盘符根目录（D:\）或网络共享（\\server\share\）
//   - macOS：/Volumes/<名称>
//   - Linux：/media/<用户>/<名称>、/run/media/<用户>/<名称>、/mnt/<名称>
func volumeRoot(path string) string {
	if vol := filepath.VolumeName(path); vol != "" {
		return vol + string(filepath.Separator)
	}
	if !strings.HasPrefix(path, "/") {
		return ""
	}
	parts := strings.Split(strings.TrimPrefix(path, "/"), "/")
	depth := 0
	switch {
	case len(parts) >= 1 && parts[0] == "Volumes", len(parts) >= 1 && parts[0] == "mnt":
		depth = 2
	case len(parts) >= 1 && parts[0] == "media":
		depth = 3
	case len(parts) >= 2 && parts[0] == "run" && parts[1] == "media":
		depth = 4
	}
	if depth == 0 || len(parts) < depth {
		return ""
	}
	return "/" + strings.Join(parts[:depth], "/")
}
