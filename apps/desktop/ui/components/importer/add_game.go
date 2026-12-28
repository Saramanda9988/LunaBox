package importer

import (
	"log"
	"slices"
	"strings"
	"time"

	"github.com/egoist/mygo/ui"

	"lunabox/backend/appconf"
	"lunabox/backend/common/enums"
	"lunabox/backend/common/importpath"
	"lunabox/backend/common/vo"
	"lunabox/backend/models"
	"lunabox/backend/service/gamehelper"
	"lunabox/desktop/ui/assets"
	"lunabox/desktop/ui/components"
	"lunabox/desktop/ui/components/better"
	metadatapanel "lunabox/desktop/ui/components/panel/metadata"
	"lunabox/desktop/ui/env"
	"lunabox/desktop/ui/locales"
	"lunabox/desktop/ui/theme"
)

// AddGame 是 AddGameModal 的状态：选择本地或远程游戏，按名称或 ID 获取元数据，或手动填写。
type AddGame struct {
	env  *env.Env
	open bool
	step string // type、local、results、id、remote、manual
	// remote 对应 importMode === "remote"：没有可执行文件，状态是“想玩”。
	remote    bool
	exe       string // executablePath
	name      string // gameName
	results   []vo.GameMetadataFromWebVO
	resultsUI SearchResults
	browser   SourceBrowser
	leadBase  enums.SourceType // 组合卡片上选的基底；为空时用默认的（见 StrategyLead）
	loading      bool
	checkingExe  bool
	exeCheckSeq  int
	pastedExe    string
	hasPastedExe bool
	search       env.Request // 进行中的按名称或 ID 获取元数据，可以取消
	searchBy  string      // 进行中的是 "name" 还是 "id"：对应的按钮显示加载并可以点击取消
	manualID  string
	source    enums.SourceType // manualSource
	form      manualForm       // 手动填写的字段
	gen       int
}

// NewAddGame 创建弹窗（关闭状态）。
func NewAddGame(e *env.Env) *AddGame { return &AddGame{env: e, step: "type", source: enums.Local} }

// Open 打开弹窗。
func (a *AddGame) Open() { a.open = true }

// IsOpen 报告弹窗是否打开。
func (a *AddGame) IsOpen() bool { return a.open }

// close 对应 resetAndClose：同时取消进行中的元数据请求。
func (a *AddGame) close() {
	a.search.Cancel()
	a.browser.Reset()
	src := a.source
	*a = AddGame{env: a.env, step: "type", source: src, gen: a.gen + 1}
}

// sourceOptions 对应 sourceOptions：启用的元数据来源；一个都没有时只有“无元数据来源”。
func (a *AddGame) sourceOptions() ([]better.SelectOption, enums.SourceType) {
	enabled := metadatapanel.EnabledSources(a.env.Config())
	var opts []better.SelectOption
	for _, s := range enabled {
		opts = append(opts, better.SelectOption{Label: SourceLabel(s), Value: string(s)})
	}
	if len(opts) == 0 {
		opts = []better.SelectOption{{Label: locales.FilterBarNoMetadataSource(), Value: string(enums.Local)}}
	}
	selected := a.source
	if !slices.Contains(enabled, selected) {
		selected = enums.Local
		if len(enabled) > 0 {
			selected = enabled[0]
		}
	}
	return opts, selected
}

// entryStep 是本地或远程导入的第一步。
func (a *AddGame) entryStep() string {
	if a.remote {
		return "remote"
	}
	return "local"
}

// inferName 对应 inferGameNameFromPath：.app 去掉扩展名，否则取可执行文件所在的文件夹名；
// 再清洗掉日期、品牌、版本等与搜索无关的内容。
func inferName(path string) string {
	return importpath.CleanSearchName(rawInferName(path))
}

func rawInferName(path string) string {
	parts := strings.FieldsFunc(strings.ReplaceAll(path, "\\", "/"), func(r rune) bool { return r == '/' })
	if len(parts) == 0 {
		return ""
	}
	file := parts[len(parts)-1]
	if strings.HasSuffix(strings.ToLower(file), ".app") {
		return file[:len(file)-len(".app")]
	}
	if len(parts) > 1 {
		return parts[len(parts)-2]
	}
	return file
}

func (a *AddGame) cancelExeCheck() {
	if a.checkingExe {
		a.checkingExe = false
		a.exeCheckSeq++
	}
}

func (a *AddGame) editExecutable(path string) {
	a.cancelExeCheck()
	path = gamehelper.StripOuterQuotes(path)
	if a.name == "" || a.name == inferName(a.exe) {
		a.name = inferName(path)
	}
	a.exe = path
}

func (a *AddGame) pasteExecutable(text string) bool {
	if a.loading || a.checkingExe {
		return true
	}
	trimmed := strings.TrimSpace(text)
	if strings.ContainsAny(trimmed, "\r\n") {
		return true
	}
	cleaned := gamehelper.StripOuterQuotes(trimmed)
	if cleaned == text {
		return false
	}
	a.pastedExe, a.hasPastedExe = cleaned, true
	return true
}

// 网络盘上的路径检查可能较慢，只在进入下一步时异步检查。
func (a *AddGame) withExecutable(next func()) {
	if a.checkingExe {
		return
	}
	if strings.TrimSpace(a.exe) == "" {
		a.env.Notify(env.Error(locales.AddGameModalToastSelectExecutableRequired()))
		return
	}
	path, gen := a.exe, a.gen
	a.checkingExe = true
	a.exeCheckSeq++
	seq := a.exeCheckSeq
	a.env.Async(func() func() {
		clean, valid := gamehelper.ValidateExecutablePath(path)
		return func() {
			if gen != a.gen || seq != a.exeCheckSeq {
				return
			}
			a.checkingExe = false
			if a.step != "local" || path != a.exe {
				return
			}
			if !valid {
				a.env.Notify(env.Error(locales.NativeAddGameInvalidExecutablePath()))
				return
			}
			a.exe = clean
			next()
		}
	})
}

// selectExecutable 对应 handleSelectExecutable。
func (a *AddGame) selectExecutable(c *ui.Context) {
	svc, cur, gen, seq := a.env.Svc.Game, a.exe, a.gen, a.exeCheckSeq
	a.env.Async(func() func() {
		path, err := svc.SelectGameExecutable(cur)
		return func() {
			// 文件选择期间可能发生手动编辑或开始校验，保留较新的输入。
			if gen != a.gen || a.step != "local" || cur != a.exe || seq != a.exeCheckSeq {
				return
			}
			if err != nil {
				log.Printf("add game: select executable: %v", err)
				a.env.Toast(c, env.Error(locales.AddGameModalToastOpenSelectorFailed()))
				return
			}
			if path != "" {
				a.editExecutable(path)
			}
		}
	})
}

// cancelSearch 取消进行中的按名称或 ID 获取元数据，回到可以重新搜索的状态（不提示）。
func (a *AddGame) cancelSearch() {
	if a.search.Cancel() {
		a.loading, a.searchBy = false, ""
	}
}

// back 是各步骤的“返回”：先取消进行中的搜索，否则结果回来时会跳到结果步骤。
func (a *AddGame) back(step string) {
	a.cancelSearch()
	a.browser.Cancel()
	a.cancelExeCheck()
	a.step = step
}

// openBrowse 打开单源“浏览全部结果 / ID 查找”面板，按当前游戏名称自动搜索。
func (a *AddGame) openBrowse(c *ui.Context) {
	a.cancelSearch()
	preferred := PreferredBrowseSource(a.env.Config(), a.results, a.source)
	a.source = preferred
	a.step = "id"
	a.browser.Open(c, a.env, preferred, a.name)
}

// searchByName 对应 handleSearchByName：按名称获取各来源的元数据，进入结果。可以用 cancelSearch 取消。
func (a *AddGame) searchByName(c *ui.Context) {
	if strings.TrimSpace(a.name) == "" || a.loading {
		return
	}
	a.cancelExeCheck()
	a.loading, a.searchBy = true, "name"
	exe := a.exe
	if a.remote {
		exe = ""
	}
	svc, name, gen, ctx := a.env.Svc.Game, a.name, a.gen, a.search.Start()
	a.env.Async(func() func() {
		results, err := svc.FetchMetadataByNameContext(ctx, name, exe)
		return func() {
			if gen != a.gen || !a.search.Finish(ctx) {
				return
			}
			a.loading, a.searchBy = false, ""
			if err != nil {
				log.Printf("add game: fetch metadata %q: %v", name, err)
				a.env.Toast(c, env.Error(locales.AddGameModalToastFetchMetaFailed()))
				return
			}
			a.results, a.leadBase = results, ""
			a.resultsUI.Reset()
			a.step = "results"
		}
	})
}

// applyImportFields 对应 applyImportFields：远程游戏没有路径、状态是“想玩”。
func (a *AddGame) applyImportFields(g *models.Game) {
	if a.remote {
		g.Path, g.Status = "", enums.StatusWantToPlay
		return
	}
	g.Path = a.exe
	if g.Status == "" {
		g.Status = enums.StatusNotStarted
	}
}

// saveFromMetadata 对应 saveGameFromWebMetadata：选中的元数据作为默认来源，associated 里各来源的 ID 都记下。
func (a *AddGame) saveFromMetadata(c *ui.Context, meta vo.GameMetadataFromWebVO, associated []vo.GameMetadataFromWebVO, onAdded func()) {
	g := meta.Game
	g.SourceType = meta.Source
	g.MetadataSources = nil
	for _, item := range associated {
		id := strings.TrimSpace(item.Game.SourceID)
		if id == "" || item.Source == enums.Local || (item.Game.Name == "" && item.Game.SourceID == "") {
			continue
		}
		g.MetadataSources = append(g.MetadataSources, models.GameMetadataSource{SourceType: item.Source, SourceID: id})
	}
	a.applyImportFields(&g)
	a.save(c, vo.GameMetadataFromWebVO{Source: meta.Source, Game: g, Tags: meta.Tags}, onAdded)
}

// save 是 AddGameFromWebMetadata：成功后刷新游戏库并关闭弹窗。
func (a *AddGame) save(c *ui.Context, meta vo.GameMetadataFromWebVO, onAdded func()) {
	a.loading = true
	svc, gen := a.env.Svc.Game, a.gen
	a.env.Async(func() func() {
		err := svc.AddGameFromWebMetadata(meta)
		return func() {
			if gen != a.gen {
				return
			}
			a.loading = false
			if err != nil {
				log.Printf("add game: save %q: %v", meta.Game.Name, err)
				a.env.Toast(c, env.Error(locales.AddGameModalToastSaveGameFailed()))
				return
			}
			if onAdded != nil {
				onAdded()
			}
			a.close()
		}
	})
}

// selectResult 对应 handleSelectMetadataResult：每个来源只能留一个结果，否则提示先移除重复的。
func (a *AddGame) selectResult(c *ui.Context, selected vo.GameMetadataFromWebVO, onAdded func()) {
	if selected.Alternative {
		a.saveFromMetadata(c, selected, []vo.GameMetadataFromWebVO{selected}, onAdded)
		return
	}
	seen := map[enums.SourceType]bool{}
	for _, item := range a.results {
		if seen[item.Source] {
			a.env.Toast(c, env.Error(locales.AddGameModalToastDuplicateSource(SourceLabel(item.Source))))
			return
		}
		seen[item.Source] = true
	}
	a.saveFromMetadata(c, selected, a.results, onAdded)
}

// searchByID 对应 handleSearchById：按来源与 ID 获取元数据后直接保存。获取可以用 cancelSearch 取消。
func (a *AddGame) searchByID(c *ui.Context, source enums.SourceType, onAdded func()) {
	if a.manualID == "" || source == enums.Local || a.loading {
		return
	}
	a.loading, a.searchBy = true, "id"
	svc, id, gen, ctx := a.env.Svc.Game, a.manualID, a.gen, a.search.Start()
	a.env.Async(func() func() {
		meta, err := svc.FetchMetadataFromWebContext(ctx, vo.MetadataRequest{Source: source, ID: id})
		return func() {
			if gen != a.gen || !a.search.Finish(ctx) {
				return
			}
			a.loading, a.searchBy = false, ""
			if err != nil {
				log.Printf("add game: fetch %s/%s: %v", source, id, err)
				a.env.Toast(c, env.Error(locales.AddGameModalToastFetchMetaByIdFailed()))
				return
			}
			if meta.Game.Name != "" || meta.Game.SourceID != "" {
				a.saveFromMetadata(c, meta, []vo.GameMetadataFromWebVO{meta}, onAdded)
			}
		}
	})
}

// View 对应 AddGameModal：w-full max-w-2xl rounded-xl bg-white p-6 shadow-2xl，text-4xl 的标题与关闭按钮
// （结果步骤 mb-2，其余 mb-6）。onAdded 在保存后调用（onGameAdded）。要在页面最后构建。
func (a *AddGame) View(c *ui.Context, t *theme.Theme, onAdded func()) {
	width := float32(672)
	switch a.step {
	case "manual":
		width = manualWidth
	case "id":
		width = BrowseModalWidth
	}
	components.Modal(c, t, "add-game", components.ModalProps{Open: a.open, TopOffset: env.TopbarHeight, MaxWidth: width}, func(pnl ui.Element) {
		pnl.Radius(12).Padding(24).Background(t.PanelBg).Shadow(0, 25, 50, -12, ui.RGBA(0, 0, 0, 0.25)).Children(func() {
			mb := float32(24)
			switch a.step {
			case "results":
				mb = 8
			case "id":
				mb = 16
			}
			ui.Row(c.Key("header")).Margin(0, 0, mb, 0).AlignItems(ui.Center).Justify(ui.SpaceBetween).Children(func() {
				components.Text(c, locales.LibraryAddGame(), theme.Text4XL, theme.WeightBold, t.TextStrong)
				btn := ui.ButtonBase(c.Key("close")).Size(32, 32).Radius(t.ControlRadius(8)).Center().Shrink(0).FocusRing(false).Label(locales.CommonCancel())
				color := t.Pick(theme.Brand500, theme.Brand400)
				if btn.Hovered() {
					color = t.Pick(theme.Brand100, theme.Brand700) // 按钮本身是 mask 图标，hover:bg 盖过了文字颜色
				}
				btn.OnClick(a.close).Children(func() { components.Icon(c, "close", 32, color) })
			})
			opts, source := a.sourceOptions()
			switch a.step {
			case "type":
				a.typeStep(c, t)
			case "local":
				a.localStep(c, t)
			case "remote":
				a.remoteStep(c, t, opts, source, onAdded)
			case "results":
				a.resultsStep(c, t, onAdded)
			case "id":
				a.idStep(c, t, onAdded)
			case "manual":
				a.manualStep(c, t, onAdded)
			}
		})
	})
}

// typeStep：space-y-4，text-sm 的说明，grid gap-4 sm:grid-cols-2 的本地、远程两张卡片。
func (a *AddGame) typeStep(c *ui.Context, t *theme.Theme) {
	ui.Column(c.Key("type-step")).Gap(16).Children(func() {
		components.Text(c, locales.AddGameModalChooseImportType(), theme.TextSM, theme.WeightNormal, t.Pick(theme.Brand600, theme.Brand300))
		ui.Row(c).Gap(16).Children(func() {
			a.typeCard(c, t, "local", 0, locales.AddGameModalLocalGame(), locales.AddGameModalLocalGameHint(), func() {
				a.remote, a.manualID, a.results, a.step = false, "", nil, "local"
			})
			a.typeCard(c, t, "remote", 1, locales.AddGameModalRemoteGame(), locales.AddGameModalRemoteGameHint(), func() {
				a.remote, a.exe, a.manualID, a.results, a.step = true, "", "", nil, "remote"
			})
		})
	})
}

// typeCard：relative min-h-56 overflow-hidden rounded-xl border p-5 text-left shadow-sm，悬停上移 2px、shadow-md。
// 右下角 h-[92%] w-[78%] object-contain object-bottom opacity-65 的插画，上面盖一层从左到右变淡的渐变
// （from-white/80 via-white/42 to-transparent，深色 brand-900/72、/36），文字贴底：text-lg font-semibold 的标题与
// mt-2 text-xs leading-5 的说明。
func (a *AddGame) typeCard(c *ui.Context, t *theme.Theme, key string, art int, title, hint string, onClick func()) {
	btn := ui.ButtonBase(c.Key(key)).Column().Grow(1).Basis(0).MinWidth(0).MinHeight(224).Padding(20).Radius(12).Clip().
		AlignItems(ui.Stretch).Justify(ui.End).FocusRing(false).Label(title).Border(t.HL, t.Pick(theme.Brand200, theme.Brand700))
	hovered := btn.Hovered()
	lift := btn.AnimateWith("lift", theme.Bool(hovered), 150*time.Millisecond, theme.EaseTailwind)
	btn.Translate(0, -2*lift)
	if hovered {
		btn.Shadow(0, 4, 6, -1, ui.RGBA(0, 0, 0, 0.1)).Shadow(0, 2, 4, -2, ui.RGBA(0, 0, 0, 0.1))
	} else {
		btn.Shadow(0, 1, 2, 0, ui.RGBA(0, 0, 0, 0.05))
	}
	from, via, to := theme.White.Alpha(0.8), theme.White.Alpha(0.42), theme.White.Alpha(0)
	if t.Dark {
		from, via, to = theme.Brand900.Alpha(0.72), theme.Brand900.Alpha(0.36), theme.Brand900.Alpha(0)
	}
	btn.OnClick(onClick).Children(func() {
		// object-contain object-bottom：按比例缩进右下角 78% × 92% 的框里，在框里水平居中、贴着底边
		img := assets.Luna(art)
		boxW, boxH := btn.Bounds().W*0.78, btn.Bounds().H*0.92
		if iw, ih := img.Size(); iw > 0 && ih > 0 && boxW > 0 {
			s := min(boxW/float32(iw), boxH/float32(ih))
			w, h := float32(iw)*s, float32(ih)*s
			ui.Image(c.Key("art"), img).Absolute().Bottom(0).Right((boxW-w)/2).Size(w, h).Opacity(0.65).PassThrough()
		}
		ui.Box(c.Key("fade")).Absolute().Top(0).Left(0).Right(0).Bottom(0).PassThrough().
			LinearGradient(ui.LinearGradient{Angle: 90, Stops: []ui.GradientStop{{Color: from, At: 0}, {Color: via, At: 0.5}, {Color: to, At: 1}}})
		// 文字是 relative 的，画在插画与渐变之上：MyGo 里绝对定位的元素画在流内元素之上，所以文字也绝对定位，贴着 p-5 的底边。
		ui.Column(c.Key("text")).Absolute().Left(20).Right(20).Bottom(20).Children(func() {
			components.Text(c, title, theme.TextLG, theme.WeightSemibold, t.TextStrong)
			components.TextMargin(c, hint, theme.FontStep{Size: 12, Line: 20}, theme.WeightNormal, t.Pick(theme.Brand700, theme.Brand200), 8, 0, 0, 0)
		})
	})
}

// field 是弹窗里 box-border block w-full rounded-lg border border-brand-300 bg-brand-50 p-3 text-brand-900
// dark:border-brand-600 dark:bg-brand-700 dark:text-white 的输入框（text-base）。
func field(c *ui.Context, t *theme.Theme, key string, value *string, label, placeholder string) ui.Element {
	in := ui.TextInputBase(c.Key(key), value).FillWidth().Padding(12).Radius(t.ControlRadius(8)).
		FontSize(theme.TextBase.Size).FixedLineHeight(theme.TextBase.Line).TextColor(t.TextStrong).
		Background(t.Themed("inputBg", t.InputBg, t.Pick(theme.Brand50, theme.Brand700))).Border(t.HL, t.Themed("inputBorder", t.InputBorder, t.Pick(theme.Brand300, theme.Brand600))).Label(label)
	if placeholder != "" {
		in.Placeholder(placeholder)
	}
	if theme.UIFont != "" {
		in.Font(theme.UIFont)
	}
	return in
}

// labeled 是 mb-2 block text-sm font-medium text-brand-900 dark:text-white 的标题加上内容。
func labeled(c *ui.Context, t *theme.Theme, key, label string, content func()) {
	ui.Column(c.Key(key)).Children(func() {
		components.TextMargin(c, label, theme.TextSM, theme.WeightMedium, t.TextStrong, 0, 0, 8, 0)
		content()
	})
}

// primary 是 rounded-lg bg-neutral-600 px-5 py-2.5 text-sm font-medium text-white hover:bg-neutral-700 disabled:opacity-50。
func primary(c *ui.Context, t *theme.Theme, key, label string, disabled bool, onClick func()) ui.Element {
	btn := solidButton(c, t, key, label, t.PrimaryBtn, t.PrimaryBtnHover, t.PrimaryBtnText, disabled, false, 20, 10)
	if !disabled {
		btn.OnClick(onClick)
	}
	return btn
}

func (a *AddGame) searchLabel(idle string) string {
	if a.loading {
		return locales.CommonSearching()
	}
	return idle
}

// searchButton 是按名称搜索（by 为 "name"）或按 ID 获取（"id"）的按钮：这个搜索进行中时显示旋转图标与“点击取消”，
// 点击取消搜索；其余时候同 primary。
func (a *AddGame) searchButton(c *ui.Context, t *theme.Theme, key, by, idle string, disabled bool, onClick func()) ui.Element {
	if a.searchBy != by || !a.search.Active() {
		return primary(c, t, key, a.searchLabel(idle), disabled, onClick)
	}
	label := locales.NativeClickToCancel()
	btn := ui.ButtonBase(c.Key(key)).Padding(10, 20).Radius(t.ControlRadius(8)).Gap(8).Center().FocusRing(false).Label(label)
	bg := t.PrimaryBtn
	if btn.Hovered() {
		bg = t.PrimaryBtnHover
	}
	btn.Background(bg).Transition(theme.ColorsTransition(150 * time.Millisecond)).OnClick(a.cancelSearch)
	btn.Children(func() {
		components.Spinner(c, 14, t.PrimaryBtnText)
		components.Text(c, label, theme.TextSM, theme.WeightMedium, t.PrimaryBtnText).NoWrap()
	})
	return btn
}

// localStep（space-y-6）：选择可执行文件（w-full py-4 bg-neutral-500 的按钮）、可粘贴的路径、游戏名，底部返回、手动添加与搜索。
func (a *AddGame) localStep(c *ui.Context, t *theme.Theme) {
	ui.Column(c.Key("local-step")).Gap(24).Children(func() {
		busy := a.loading || a.checkingExe
		btn := ui.ButtonBase(c.Key("select-exe")).FillWidth().Padding(16, 0).Radius(t.ControlRadius(8)).Center().Gap(8).FocusRing(false)
		bg := theme.Neutral500
		if btn.Hovered() && !busy {
			bg = theme.Neutral600
		}
		btn.Background(bg).Transition(theme.ColorsTransition(150 * time.Millisecond))
		if busy {
			components.Disable(btn, 0.5)
		} else {
			btn.OnClick(func() { a.selectExecutable(c) })
		}
		btn.Children(func() {
			components.Icon(c, "file-find", 20, theme.White)
			components.Text(c, locales.AddGameModalSelectExecutable(), theme.TextBase, theme.WeightNormal, theme.White)
		})
		exe := a.exe
		input := field(c, t, "exe", &exe, locales.AddGameModalExecutablePlaceholder(), locales.AddGameModalExecutablePlaceholder())
		input.ReadOnly(busy).OnPaste(a.pasteExecutable)
		if a.hasPastedExe {
			start, end := input.TextSelection()
			input.ReplaceText(start, end, a.pastedExe)
			a.pastedExe, a.hasPastedExe = "", false
		}
		if input.Changed() {
			a.editExecutable(exe)
		}
		labeled(c, t, "name", locales.AddGameModalGameName(), func() {
			field(c, t, "name-input", &a.name, locales.AddGameModalGameName(), "")
		})
		ui.Row(c).Justify(ui.SpaceBetween).Gap(16).Children(func() {
			outlineButton(c, t, "back", locales.CommonBack(), false, 20, 10).OnClick(func() { a.back("type") })
			ui.Row(c).Gap(16).Children(func() {
				hasExe := strings.TrimSpace(a.exe) != ""
				manualDisabled := !hasExe || a.checkingExe
				manual := outlineButton(c, t, "manual", locales.CommonManualAdd(), manualDisabled, 20, 10)
				if !manualDisabled {
					manual.OnClick(func() { a.withExecutable(a.toManual) })
				}
				a.searchButton(c, t, "search", "name", locales.AddGameModalSearchMeta(), !hasExe || strings.TrimSpace(a.name) == "" || busy, func() {
					a.withExecutable(func() { a.searchByName(c) })
				})
			})
		})
	})
}

// sourceSelect 是 BetterSelect 的元数据来源；tall 时是远程步骤的 [&>button]:h-12 rounded-lg py-0。
func (a *AddGame) sourceSelect(c *ui.Context, t *theme.Theme, opts []better.SelectOption, source enums.SourceType, tall bool) {
	p := better.SelectProps{Value: string(source), Options: opts, OnChange: func(v string) { a.source = enums.SourceType(v) }}
	if tall {
		p.Style = func(btn ui.Element) {
			btn.Height(48).Padding(0, 40, 0, 12).AlignItems(ui.Center).Radius(t.ControlRadius(8))
		}
	}
	better.Select(c, t, "source", p)
}

// remoteStep（space-y-6）：grid sm:grid-cols-2 的来源与 ID（h-12，右边确定），“或按名称搜索”的分隔线，名称与搜索，
// 底部返回与手动添加。
func (a *AddGame) remoteStep(c *ui.Context, t *theme.Theme, opts []better.SelectOption, source enums.SourceType, onAdded func()) {
	ui.Column(c.Key("remote-step")).Gap(24).Children(func() {
		ui.Row(c).Gap(20).AlignItems(ui.Start).Children(func() {
			ui.Column(c).Grow(1).Basis(0).MinWidth(0).Children(func() {
				labeled(c, t, "source", locales.AddGameModalDataSource(), func() { a.sourceSelect(c, t, opts, source, true) })
			})
			ui.Column(c).Grow(1).Basis(0).MinWidth(0).Children(func() {
				labeled(c, t, "id", locales.AddGameModalGameId(), func() {
					ui.Row(c).Gap(12).AlignItems(ui.Stretch).Children(func() {
						field(c, t, "id-input", &a.manualID, locales.AddGameModalGameId(), locales.AddGameModalGameIdPlaceholder()).
							Height(48).Padding(0, 12).Grow(1).Basis(0).MinWidth(0)
						a.searchButton(c, t, "confirm-id", "id", locales.CommonConfirm(), a.manualID == "" || source == enums.Local || a.loading,
							func() { a.searchByID(c, source, onAdded) }).Height(48).Shrink(0)
					})
				})
			})
		})
		// flex items-center gap-3：h-px flex-1 bg-brand-200 的两条线，中间 text-xs 的说明
		ui.Row(c.Key("or")).Gap(12).AlignItems(ui.Center).Children(func() {
			line := t.Pick(theme.Brand200, theme.Brand700)
			ui.Box(c).Height(1).Grow(1).Background(line)
			components.Text(c, locales.AddGameModalOrSearchByName(), theme.TextXS, theme.WeightNormal, t.Pick(theme.Brand500, theme.Brand400)).NoWrap()
			ui.Box(c).Height(1).Grow(1).Background(line)
		})
		labeled(c, t, "name", locales.AddGameModalGameName(), func() {
			ui.Row(c).Gap(12).AlignItems(ui.Stretch).Children(func() { // flex gap-3：按钮拉伸到输入框的高度
				field(c, t, "name-input", &a.name, locales.AddGameModalGameName(), "").Grow(1).Basis(0).MinWidth(0)
				a.searchButton(c, t, "search", "name", locales.AddGameModalSearchMeta(), a.name == "" || a.loading, func() { a.searchByName(c) })
			})
		})
		ui.Row(c).Justify(ui.SpaceBetween).Gap(16).Children(func() {
			outlineButton(c, t, "back", locales.CommonBack(), false, 20, 10).OnClick(func() { a.back("type") })
			outlineButton(c, t, "manual", locales.CommonManualAdd(), false, 20, 10).OnClick(a.toManual)
		})
	})
}

// leadResult 是排在候选最前面的组合结果（见 StrategyLead）：默认基底是策略里指定字段最多的来源，一样多时优先必选数据源。
// 选中它时以基底作为默认来源，各候选的 ID 都记下。
func (a *AddGame) leadResult(c *ui.Context, onAdded func()) *LeadResult {
	cfg := a.env.Config()
	return StrategyLead(cfg, a.results, &a.leadBase, []enums.SourceType{cfg.Strategy().Base},
		func(composed vo.GameMetadataFromWebVO) { a.selectResult(c, composed, onAdded) })
}

// StrategyLead 是候选最前面的组合结果卡片（添加游戏与详情页按名称重新搜索（更新元数据）共用）：打开了“刮削时使用组合策略”，
// 并且候选里有能作基底的来源时，用基底的第一个结果与其余候选（用户移除的不算）组合；否则为 nil。
// 能作基底的来源：以它组合时至少有一个字段实际取自其他候选（否则组合结果就是它自己的卡片）。卡片上只列这些来源。
// 基底是 *base（卡片上选的）；没有选或者不能作基底时，用策略里手动指定字段最多的来源，一样多时按 preferred 的顺序，
// 再按候选的顺序。
func StrategyLead(cfg *appconf.AppConfig, results []vo.GameMetadataFromWebVO, base *enums.SourceType, preferred []enums.SourceType,
	onSelect func(composed vo.GameMetadataFromWebVO)) *LeadResult {
	strategy := cfg.Strategy()
	if !strategy.Enabled || len(results) > 0 && results[0].Alternative {
		return nil
	}
	var order []enums.SourceType // 候选里的来源，按出现的顺序
	first := map[enums.SourceType]int{}
	for i, r := range results {
		if r.Game.Name == "" && r.Game.SourceID == "" {
			continue
		}
		if _, ok := first[r.Source]; !ok {
			first[r.Source] = i
			order = append(order, r.Source)
		}
	}
	if len(order) < 2 {
		return nil
	}
	enabled := metadatapanel.EnabledSources(cfg)
	type option struct {
		composed vo.GameMetadataFromWebVO
		fields   string
	}
	options := map[enums.SourceType]option{}
	var bases []enums.SourceType
	for _, src := range order {
		if !gamehelper.StrategyActiveFor(strategy, src, enabled) {
			continue
		}
		i := first[src]
		composed, sources := gamehelper.ComposeMetadata(strategy, results[i], slices.Delete(slices.Clone(results), i, i+1))
		if fields := leadFieldSources(sources, src); fields != "" { // 为空：指定的来源都不在候选里
			options[src] = option{composed, fields}
			bases = append(bases, src)
		}
	}
	if len(bases) == 0 {
		return nil
	}
	cur := *base
	if _, ok := options[cur]; !ok {
		cur = defaultLeadBase(strategy, bases, preferred)
	}
	opt := options[cur]
	return &LeadResult{
		Result: opt.composed, Base: cur, Bases: bases, Fields: opt.fields,
		OnBase:   func(s enums.SourceType) { *base = s },
		OnSelect: func() { onSelect(opt.composed) },
	}
}

// defaultLeadBase 是组合卡片默认的基底：bases 里策略手动指定字段最多的来源；一样多时 preferred 里靠前的优先，
// 再按 bases 的顺序。
func defaultLeadBase(strategy appconf.MetadataStrategy, bases, preferred []enums.SourceType) enums.SourceType {
	count := map[enums.SourceType]int{}
	for _, f := range enums.DefaultMetadataUpdateFields {
		count[strategy.FieldSource(f)]++
	}
	rank := func(s enums.SourceType) int {
		if i := slices.Index(preferred, s); i >= 0 {
			return i
		}
		return len(preferred) + slices.Index(bases, s)
	}
	best := bases[0]
	for _, s := range bases[1:] {
		if count[s] > count[best] || (count[s] == count[best] && rank(s) < rank(best)) {
			best = s
		}
	}
	return best
}

// leadFieldSources 是组合卡片的悬停提示：取自基底以外来源的字段，每个来源一行，如“名称来自 Bangumi”“评分来自 TouchGAL”；
// 别名合并所有来源时加上“别名合并所有来源”。没有这样的字段时为空。
func leadFieldSources(sources gamehelper.FieldSources, base enums.SourceType) string {
	var order []enums.SourceType
	groups := map[enums.SourceType][]string{}
	merge := false
	for _, f := range enums.DefaultMetadataUpdateFields {
		switch src := sources[f]; src {
		case "", base:
		case appconf.MetadataStrategyAllSources:
			merge = true
		default:
			if _, ok := groups[src]; !ok {
				order = append(order, src)
			}
			groups[src] = append(groups[src], locales.Key("metadataUpdateFields."+string(f)+".label"))
		}
	}
	var clauses []string
	for _, src := range order {
		clauses = append(clauses, locales.NativeMetadataStrategySummaryField(
			strings.Join(groups[src], locales.NativeMetadataStrategyListSeparator()), SourceLabel(src)))
	}
	if merge {
		clauses = append(clauses, locales.NativeMetadataStrategySummaryAliasesAll())
	}
	return strings.Join(clauses, "\n")
}

// resultsStep 是 MetadataSearchResultsStep：底部 border-t pt-4 的“← 返回”与“都不是？手动填写 / 按 ID 搜索”。
func (a *AddGame) resultsStep(c *ui.Context, t *theme.Theme, onAdded func()) {
	a.resultsUI.View(c, t, SearchResultsProps{
		Results:  a.results,
		Covers:   a.env.Covers,
		Disabled: a.loading,
		OnSelect: func(r vo.GameMetadataFromWebVO) { a.selectResult(c, r, onAdded) },
		OnRemove: func(i int) { a.results = slices.Delete(slices.Clone(a.results), i, i+1) },
		Lead:     a.leadResult(c, onAdded),
		Footer: func() {
			ui.Row(c.Key("footer")).Padding(16, 0, 0, 0).AlignItems(ui.Center).Justify(ui.SpaceBetween).
				BorderWidth(t.HL, 0, 0, 0).BorderColor(t.Pick(theme.Brand200, theme.Brand700)).Children(func() {
				linkButton(c, t, "back", "←"+locales.AddGameModalGoBack(), false, func() { a.step = a.entryStep() })
				ui.Row(c).Gap(16).AlignItems(ui.Center).Children(func() {
					components.Text(c, locales.AddGameModalNoneOfAbove(), theme.TextSM, theme.WeightNormal, t.Pick(theme.Brand500, theme.Brand400)).NoWrap()
					linkButton(c, t, "fill", locales.AddGameModalFillManually(), false, a.toManual)
					linkButton(c, t, "by-id", locales.NativeBrowseAllSearchResults(), true, func() {
						a.openBrowse(c)
					})
				})
			})
		},
	})
}

// linkButton 是 text-sm text-brand-500 hover:text-brand-700 的文字按钮（accent 时 text-neutral-600 hover:text-neutral-800）。
func linkButton(c *ui.Context, t *theme.Theme, key, label string, accent bool, onClick func()) {
	btn := ui.ButtonBase(c.Key(key)).FocusRing(false).Label(label)
	fg, hover := t.Pick(theme.Brand500, theme.Brand400), t.Pick(theme.Brand700, theme.Brand200)
	if accent {
		fg, hover = t.Pick(theme.Neutral600, theme.Neutral400), t.Pick(theme.Neutral800, theme.Neutral300)
	}
	if btn.Hovered() {
		fg = hover
	}
	btn.OnClick(onClick).Children(func() { components.Text(c, label, theme.TextSM, theme.WeightNormal, fg).NoWrap() })
}

// idStep 是拓展后的“浏览全部结果 / ID 查找”步骤（类 vnite 单源列表搜索 + 手动填 ID）。
func (a *AddGame) idStep(c *ui.Context, t *theme.Theme, onAdded func()) {
	a.browser.View(c, t, SourceBrowserProps{
		Env:         a.env,
		Disabled:    a.loading,
		DirectBusy:  a.loading,
		DirectLabel: locales.NativeBrowseSearchResultsDirectImport(),
		DirectIcon:  "import",
		TopOffset:   env.TopbarHeight,
		OnBack: func() {
			a.source = a.browser.Source()
			a.step = "results"
		},
		OnAddCandidate: func(meta vo.GameMetadataFromWebVO) {
			a.source = a.browser.Source()
			a.results = UpsertMetadataCandidate(a.results, meta)
			a.leadBase = ""
			a.resultsUI.Reset()
			a.step = "results"
			a.env.Toast(c, env.Success(locales.NativeBrowseSearchResultsToastAddedCandidate()))
		},
		OnDirectApply: func(meta vo.GameMetadataFromWebVO) {
			a.source = a.browser.Source()
			a.saveFromMetadata(c, meta, []vo.GameMetadataFromWebVO{meta}, onAdded)
		},
	})
}
