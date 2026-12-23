package host

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"strings"

	"github.com/egoist/mygo"

	"lunabox/backend/applog"
	"lunabox/backend/appruntime"
)

const PickerArg = "--lunabox-file-picker"

type pickerRequest struct {
	Options   appruntime.OpenDialogOptions `json:"options"`
	Owner     uintptr                      `json:"owner,omitempty"`
	ParentPID uint32                       `json:"parent_pid,omitempty"`
}

// RunPicker runs before the single-instance lock and database startup.
// Options and the selected path travel over private pipes, not the command line.
func RunPicker() error {
	var req pickerRequest
	if err := json.NewDecoder(os.Stdin).Decode(&req); err != nil {
		return err
	}
	done := make(chan error, 1)
	mygo.App.WhenReady(func() {
		unhook := installPickerHandoff(req.Owner, req.ParentPID)
		go func() {
			path, err := (&Runtime{}).open(req.Options, false)
			mygo.RunOnMain(unhook)
			if err == nil {
				err = json.NewEncoder(os.Stdout).Encode(path)
			}
			done <- err
			mygo.App.Quit()
		}()
	})
	if err := mygo.App.Run(); err != nil {
		return err
	}
	return <-done
}

func isolatedFile(ctx context.Context, req pickerRequest) (string, error) {
	exe, err := os.Executable()
	if err != nil {
		return "", err
	}
	data, err := json.Marshal(req)
	if err != nil {
		return "", err
	}
	cmd := exec.CommandContext(ctx, exe, PickerArg)
	cmd.Stdin = bytes.NewReader(data)
	var stdout, stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr
	if err := cmd.Start(); err != nil {
		return "", fmt.Errorf("isolated file picker: %w", err)
	}
	if cmd.Process != nil {
		allowPickerForeground(cmd.Process.Pid)
	}
	if err := cmd.Wait(); err != nil {
		// 调用方可能把错误展示给用户，子进程的诊断信息仅记入日志。
		var exit *exec.ExitError
		if errors.As(err, &exit) {
			if detail := strings.TrimSpace(stderr.String()); detail != "" {
				applog.LogErrorf(ctx, "isolated file picker: %v, stderr=%.2048q", err, detail)
			}
		}
		return "", fmt.Errorf("isolated file picker: %w", err)
	}
	var path string
	if err = json.Unmarshal(stdout.Bytes(), &path); err != nil {
		return "", err
	}
	return path, nil
}
