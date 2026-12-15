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

// RunPicker runs before the single-instance lock and database startup.
// Options and the selected path travel over private pipes, not the command line.
func RunPicker() error {
	var opts appruntime.OpenDialogOptions
	if err := json.NewDecoder(os.Stdin).Decode(&opts); err != nil {
		return err
	}
	done := make(chan error, 1)
	mygo.App.WhenReady(func() {
		go func() {
			path, err := (&Runtime{}).open(opts, false)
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

func isolatedFile(ctx context.Context, o appruntime.OpenDialogOptions) (string, error) {
	exe, err := os.Executable()
	if err != nil {
		return "", err
	}
	data, err := json.Marshal(o)
	if err != nil {
		return "", err
	}
	cmd := exec.CommandContext(ctx, exe, PickerArg)
	cmd.Stdin = bytes.NewReader(data)
	out, err := cmd.Output()
	if err != nil {
		// 调用方可能把错误展示给用户，子进程的诊断信息仅记入日志。
		var exit *exec.ExitError
		if errors.As(err, &exit) {
			if detail := strings.TrimSpace(string(exit.Stderr)); detail != "" {
				applog.LogErrorf(ctx, "isolated file picker: %v, stderr=%.2048q", err, detail)
			}
		}
		return "", fmt.Errorf("isolated file picker: %w", err)
	}
	var path string
	if err = json.Unmarshal(out, &path); err != nil {
		return "", err
	}
	return path, nil
}
