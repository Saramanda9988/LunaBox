package components

import (
	"math"
	"slices"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"

	"lunabox/backend/service"
	"lunabox/desktop/ui/locales"
	"lunabox/desktop/ui/theme"
)

func testUpdateInfo() *service.UpdateCheckResult {
	return &service.UpdateCheckResult{
		HasUpdate: true, CurrentVer: "1.0.0", LatestVer: "1.1.0", ReleaseDate: "2026-10-01",
		Changelog:         []string{"line 1", "line 2"},
		Downloads:         map[string]string{"github": "https://github.com/x/releases", "gitee": "https://gitee.com/x/releases"},
		UpdateManifestURL: "https://example.invalid/manifest.json",
	}
}

// Linux：没有应用内更新，GitHub 与 Gitee 两个下载按钮打开下载页。
func TestUpdateDialogManualDownload(t *testing.T) {
	var st UpdateDialogState
	info := testUpdateInfo()
	th := theme.New(true, 1)
	var skipped []string
	closed := 0
	tt := ui.NewTester(func(c *ui.Context) {
		UpdateDialog(c, th, "update", &st, UpdateDialogProps{
			Info: info, Platform: "linux",
			OnSkip:  func(v string) { skipped = append(skipped, v) },
			OnClose: func() { closed++ },
		})
	}, 800, 800)
	tt.Frame()
	tt.Advance(400 * time.Millisecond)
	for _, s := range []string{locales.UpdateDialogGithubDownload(), locales.UpdateDialogGiteeDownload(), "line 1", "line 2", "v1.1.0"} {
		if !tt.HasText(s) {
			t.Errorf("missing %q in %q", s, tt.Texts())
		}
	}
	if tt.HasText(locales.UpdateDialogUpdateNow()) {
		t.Error("in-app update shown on Linux")
	}
	if err := tt.Click(locales.UpdateDialogGiteeDownload()); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if got := tt.OpenedURLs(); !slices.Equal(got, []string{"https://gitee.com/x/releases"}) {
		t.Errorf("opened %q", got)
	}
	if err := tt.Click(locales.UpdateDialogSkipVersion()); err != nil {
		t.Fatal(err)
	}
	tt.Advance(300 * time.Millisecond)
	tt.Frame()
	if !slices.Equal(skipped, []string{"1.1.0"}) || closed != 1 {
		t.Fatalf("skipped %q, closed %d", skipped, closed)
	}
	if tt.HasText(locales.UpdateDialogSkipVersion()) {
		t.Error("dialog still shown after closing")
	}
}

// macOS：有更新清单时显示应用内更新；失败或缺少清单时露出手动下载兜底按钮。
func TestUpdateDialogMacOSInAppAndManualFallback(t *testing.T) {
	var st UpdateDialogState
	info := testUpdateInfo()
	th := theme.New(true, 1)
	var updates []string
	tt := ui.NewTester(func(c *ui.Context) {
		UpdateDialog(c, th, "update", &st, UpdateDialogProps{
			Info:          info,
			Platform:      "darwin",
			OnInAppUpdate: func(u string) { updates = append(updates, u) },
		})
	}, 800, 800)
	tt.Frame()
	tt.Advance(400 * time.Millisecond)
	if !tt.HasText(locales.UpdateDialogUpdateNow()) {
		t.Fatalf("missing in-app update button on macOS: %q", tt.Texts())
	}
	if tt.HasText(locales.UpdateDialogGithubDownload()) {
		t.Fatal("manual download should stay hidden before failure when manifest is present")
	}
	if err := tt.Click(locales.UpdateDialogUpdateNow()); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if !slices.Equal(updates, []string{"https://example.invalid/manifest.json"}) {
		t.Fatalf("updates = %q", updates)
	}

	st.Error = "LunaBox.app is not writable"
	tt.Frame()
	for _, s := range []string{locales.UpdateDialogUpdateFailed(), locales.UpdateDialogManualFallback(), locales.UpdateDialogGithubDownload(), locales.UpdateDialogGiteeDownload()} {
		if !tt.HasText(s) {
			t.Errorf("missing fallback text %q in %q", s, tt.Texts())
		}
	}

	st.Error = ""
	info.UpdateManifestURL = ""
	tt.Frame()
	if tt.HasText(locales.UpdateDialogUpdateNow()) {
		t.Fatal("in-app update button should hide without manifest URL")
	}
	if !tt.HasText(locales.UpdateDialogGithubDownload()) {
		t.Fatal("manual download should show when manifest URL is absent")
	}
}

// 更新中：显示进度与速度，关闭与跳过都被忽略。
func TestUpdateDialogProgress(t *testing.T) {
	st := UpdateDialogState{Updating: true}
	start := time.Unix(1000, 0)
	st.SetProgress(service.UpdateProgress{Phase: "downloading", File: "LunaBox.exe", Downloaded: 0, Total: 4 << 20, Percent: 0}, start)
	st.SetProgress(service.UpdateProgress{Phase: "downloading", File: "LunaBox.exe", Downloaded: 2 << 20, Total: 4 << 20, Percent: 50}, start.Add(2*time.Second))
	if st.Speed != 1<<20 {
		t.Fatalf("speed = %v", st.Speed)
	}
	th := theme.New(false, 1)
	closed, update := 0, 0
	tt := ui.NewTester(func(c *ui.Context) {
		UpdateDialog(c, th, "update", &st, UpdateDialogProps{
			Info: testUpdateInfo(), Platform: "windows",
			OnClose: func() { closed++ }, OnInAppUpdate: func(string) { update++ },
		})
	}, 800, 800)
	tt.Frame()
	tt.Advance(400 * time.Millisecond)
	for _, s := range []string{locales.UpdateDialogDownloading(), "50%", "LunaBox.exe", locales.UpdateDialogCurrentSpeed("1.0 MB/s"),
		locales.UpdateDialogDownloadingButton()} {
		if !tt.HasText(s) {
			t.Errorf("missing %q in %q", s, tt.Texts())
		}
	}
	if err := tt.Click(locales.UpdateDialogClose()); err != nil {
		t.Fatal(err)
	}
	tt.Advance(300 * time.Millisecond)
	if closed != 0 || st.closing {
		t.Fatal("closed while updating")
	}

	st.SetProgress(service.UpdateProgress{Phase: "ready"}, start.Add(3*time.Second))
	st.Error = "network down"
	tt.Frame()
	for _, s := range []string{locales.UpdateDialogRestarting(), locales.UpdateDialogUpdateFailed(), "network down"} {
		if !tt.HasText(s) {
			t.Errorf("missing %q in %q", s, tt.Texts())
		}
	}
	if st.Speed != 0 || tt.HasText("50%") {
		t.Errorf("speed %v after download", st.Speed)
	}

	st.Updating, st.Progress = false, nil
	tt.Frame()
	if err := tt.Click(locales.UpdateDialogUpdateNow()); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if update != 1 {
		t.Errorf("in-app update called %d times", update)
	}
}

func TestFormatFileSize(t *testing.T) {
	for _, tc := range []struct {
		in   float64
		want string
	}{
		{0, "0 B"}, {-5, "0 B"}, {math.NaN(), "0 B"}, {math.Inf(1), "0 B"},
		{512, "512.0 B"}, {1024, "1.0 KB"}, {1280, "1.3 KB"}, {1536 * 1024, "1.5 MB"}, {5 << 30, "5.0 GB"},
	} {
		if got := FormatFileSize(tc.in); got != tc.want {
			t.Errorf("FormatFileSize(%v) = %q, want %q", tc.in, got, tc.want)
		}
	}
}

// version.json 的 changelog 逐行拼成 Markdown：相邻列表项留在同一个紧凑列表里，其余各行各自成段。
func TestChangelogMarkdown(t *testing.T) {
	got := changelogMarkdown([]string{
		"迁移说明第一段",
		"迁移说明第二段",
		"新增",
		"- 第一项 `lunabox://`",
		"- 第二项（#86 by @404-GCross）",
		"  续行",
		"修复",
		"1. 有序项",
		"2. 有序项",
	})
	want := "迁移说明第一段\n\n迁移说明第二段\n\n新增\n\n- 第一项 `lunabox://`\n- 第二项（#86 by @404-GCross）\n  续行\n\n修复\n\n1. 有序项\n2. 有序项"
	if got != want {
		t.Errorf("got\n%q\nwant\n%q", got, want)
	}
}

// 更新内容按 Markdown 显示：没有列表标记与反引号，#86、@login 是指向 GitHub 的链接。
func TestUpdateDialogChangelogMarkdown(t *testing.T) {
	var st UpdateDialogState
	info := testUpdateInfo()
	info.Changelog = []string{"新增", "- 支持 `lunabox://` 协议（#86 by @404-GCross）"}
	th := theme.New(false, 1)
	tt := ui.NewTester(func(c *ui.Context) {
		UpdateDialog(c, th, "update", &st, UpdateDialogProps{Info: info, Platform: "darwin"})
	}, 800, 800)
	tt.Frame()
	tt.Advance(400 * time.Millisecond)
	if !tt.HasText("新增") {
		t.Errorf("missing heading line in %q", tt.Texts())
	}
	for _, s := range []string{"- 支持", "`lunabox://`"} {
		if tt.HasText(s) {
			t.Errorf("markdown source %q shown in %q", s, tt.Texts())
		}
	}
	if err := tt.Click("#86"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if err := tt.Click("@404-GCross"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	want := []string{changelogRepo + "/issues/86", "https://github.com/404-GCross"}
	if got := tt.OpenedURLs(); !slices.Equal(got, want) {
		t.Errorf("opened %q, want %q", got, want)
	}
}
