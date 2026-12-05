//go:build !windows

package updateclient

import (
	"fmt"
	"os"
	"os/exec"
	"runtime"
	"syscall"
)

func configureUpdateHelperCommand(command *exec.Cmd) {}

func prepareRunnerBinary(runnerPath string) error {
	if err := os.Chmod(runnerPath, 0755); err != nil {
		return err
	}
	if runtime.GOOS == "darwin" {
		_ = exec.Command("/usr/bin/xattr", "-d", "com.apple.quarantine", runnerPath).Run()
	}
	return nil
}

func startUpdaterCommit(updaterPath string, taskPath string, workDir string) error {
	command := exec.Command(updaterPath, "commit", "--task", taskPath)
	command.Dir = workDir
	command.SysProcAttr = &syscall.SysProcAttr{Setsid: true}
	if err := command.Start(); err != nil {
		return fmt.Errorf("start updater commit: %w", err)
	}
	return command.Process.Release()
}
