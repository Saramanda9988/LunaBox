//go:build darwin

package updateutils

import (
	"fmt"
	"os"
	"os/exec"
	"syscall"
	"time"
)

func waitForProcessExit(pid int, timeout time.Duration) error {
	deadline := time.Now().Add(timeout)
	for {
		process, err := os.FindProcess(pid)
		if err != nil {
			return nil
		}
		err = process.Signal(syscall.Signal(0))
		if err != nil {
			return nil
		}
		if timeout > 0 && time.Now().After(deadline) {
			return fmt.Errorf("timed out after %s", timeout)
		}
		time.Sleep(100 * time.Millisecond)
	}
}

func replaceFile(targetPath string, replacementPath string, backupPath string) (bool, error) {
	_, err := os.Stat(targetPath)
	if os.IsNotExist(err) {
		return false, os.Rename(replacementPath, targetPath)
	}
	if err != nil {
		return false, err
	}
	if err := os.Rename(targetPath, backupPath); err != nil {
		return true, err
	}
	if err := os.Rename(replacementPath, targetPath); err != nil {
		_ = os.Rename(backupPath, targetPath)
		return true, err
	}
	return true, nil
}

func restoreBackup(targetPath string, backupPath string) error {
	_ = os.Remove(targetPath)
	return os.Rename(backupPath, targetPath)
}

func updateInstallMetadata(buildMode string, version string) error {
	return nil
}

func finalizeCommittedTarget(task *Task) error {
	if task == nil || !task.IsMacOSBundle() {
		return nil
	}
	now := time.Now()
	_ = os.Chtimes(task.AppDir, now, now)
	// Clear quarantine extended attributes if present so LaunchServices does
	// not re-prompt Gatekeeper on the freshly replaced bundle.
	_ = exec.Command("/usr/bin/xattr", "-dr", "com.apple.quarantine", task.AppDir).Run()
	return nil
}

func restartTarget(task *Task) error {
	if task.IsMacOSBundle() {
		args := []string{"-n", task.AppDir}
		if len(task.RestartArgs) > 0 {
			args = append(args, "--args")
			args = append(args, task.RestartArgs...)
		}
		command := exec.Command("/usr/bin/open", args...)
		if err := command.Start(); err != nil {
			return fmt.Errorf("relaunch macOS app bundle: %w", err)
		}
		return command.Process.Release()
	}

	restartPath := localPath(task.AppDir, task.RestartPath)
	command := exec.Command(restartPath, task.RestartArgs...)
	command.Dir = task.AppDir
	if err := command.Start(); err != nil {
		return fmt.Errorf("restart LunaBox: %w", err)
	}
	return command.Process.Release()
}

func CanRetryElevated(err error) bool {
	return false
}

func StartElevatedCommit(taskPath string, workDir string) error {
	return fmt.Errorf("elevated updater retry is only supported on Windows")
}
