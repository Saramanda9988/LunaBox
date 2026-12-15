package host

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"lunabox/backend/appruntime"
)

// 测试进程充当文件选择子进程，使用相同的管道协议，无需弹出系统窗口。
func TestMain(m *testing.M) {
	if len(os.Args) != 2 || os.Args[1] != PickerArg {
		os.Exit(m.Run())
	}
	var opts appruntime.OpenDialogOptions
	if err := json.NewDecoder(os.Stdin).Decode(&opts); err != nil {
		os.Exit(2)
	}
	if opts.Title == "fail" {
		fmt.Fprintln(os.Stderr, "dialog failed\n"+strings.Repeat("x", 4096)+"end-of-stderr")
		os.Exit(3)
	}
	if err := json.NewEncoder(os.Stdout).Encode(opts.Directory); err != nil {
		os.Exit(4)
	}
	os.Exit(0)
}

func TestIsolatedFile(t *testing.T) {
	for _, path := range []string{"", `D:\ゲーム\中文 目录\game.exe`} {
		got, err := isolatedFile(t.Context(), appruntime.OpenDialogOptions{Directory: path})
		if err != nil || got != path {
			t.Fatalf("picker returned %q, %v, want %q", got, err, path)
		}
	}
}

func TestIsolatedFileFailure(t *testing.T) {
	// 未设置文件日志器时，applog 将错误输出到标准错误流。
	f, err := os.Create(filepath.Join(t.TempDir(), "picker.log"))
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	prev := os.Stderr
	os.Stderr = f
	defer func() { os.Stderr = prev }()
	_, err = isolatedFile(t.Context(), appruntime.OpenDialogOptions{Title: "fail"})
	var exit *exec.ExitError
	if !errors.As(err, &exit) || exit.ExitCode() != 3 || strings.Contains(err.Error(), "dialog failed") {
		t.Fatalf("unexpected picker error: %v", err)
	}
	data, err := os.ReadFile(f.Name())
	if err != nil {
		t.Fatal(err)
	}
	if log := string(data); !strings.Contains(log, `dialog failed\n`) || strings.Contains(log, "end-of-stderr") {
		t.Fatalf("unexpected picker log: %.120q", log)
	}
}
