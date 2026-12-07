//go:build windows

package updateclient

import (
	"fmt"
	"os/exec"
	"syscall"

	"lunabox/backend/utils/processutils"

	"golang.org/x/sys/windows"
)

func configureUpdateHelperCommand(command *exec.Cmd) {
	command.SysProcAttr = &syscall.SysProcAttr{
		HideWindow:    true,
		CreationFlags: windows.CREATE_NO_WINDOW,
	}
}

func prepareRunnerBinary(runnerPath string) error {
	return nil
}

func startUpdaterCommit(updaterPath string, taskPath string, workDir string) error {
	args := []string{"commit", "--task", taskPath}
	started, err := processutils.StartProcessHidden(updaterPath, args, workDir)
	if err != nil {
		return fmt.Errorf("start updater commit: %w", err)
	}
	if started != nil && started.Handle != 0 {
		_ = processutils.CloseProcessHandle(started.Handle)
	}
	return nil
}
