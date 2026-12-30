package pluginui

import (
	"fmt"
	"math"
	"slices"
	"strings"

	"github.com/egoist/mygo/ui"

	"lunabox/backend/plugin"
	"lunabox/desktop/ui/components"
	"lunabox/desktop/ui/components/better"
	"lunabox/desktop/ui/env"
	"lunabox/desktop/ui/locales"
	"lunabox/desktop/ui/theme"
)

// RenderConfigSchemaForm 为 ctx.config.define(schema) 自动渲染原生的设置表单分区。
func RenderConfigSchemaForm(c *ui.Context, t *theme.Theme, e *env.Env, pluginID string, schema *plugin.ConfigSchema) {
	if e == nil || e.Svc == nil || e.Svc.Plugin == nil || schema == nil {
		return
	}
	svc := e.Svc.Plugin
	values := svc.GetConfigValues(pluginID)

	ui.Column(c.Key("plugin-cfg-" + pluginID)).FillWidth().Gap(16).Children(func() {
		if schema.Description != "" {
			components.Text(c, schema.Description, theme.TextSM, theme.WeightNormal, t.TextMuted)
		}
		for _, field := range schema.Fields {
			f := field
			fKey := "cfg-" + pluginID + "-" + f.Key
			cur := values[f.Key]

			switch f.Type {
			case "boolean":
				checked, _ := cur.(bool)
				better.SettingSwitchRow(c, t, fKey, better.SettingSwitchRowProps{
					Label:   f.Label,
					Hint:    f.Description,
					Checked: checked,
					OnChange: func(v bool) {
						_ = svc.SetConfigValues(pluginID, map[string]any{f.Key: v})
					},
				})

			case "enum":
				valStr := strVal(cur)
				opts := make([]better.SelectOption, 0, len(f.Options))
				for _, o := range f.Options {
					opts = append(opts, better.SelectOption{Value: o.Value, Label: o.Label})
				}
				ui.Column(c.Key(fKey)).FillWidth().Gap(6).Children(func() {
					renderConfigFieldHeader(c, t, f)
					better.Select(c, t, fKey+"-sel", better.SelectProps{
						Value:   valStr,
						Options: opts,
						OnChange: func(v string) {
							_ = svc.SetConfigValues(pluginID, map[string]any{f.Key: v})
						},
					})
				})

			case "multi-enum":
				selected := strSliceVal(cur)
				ui.Column(c.Key(fKey)).FillWidth().Gap(6).Children(func() {
					renderConfigFieldHeader(c, t, f)
					ui.Row(c.Key(fKey + "-chips")).FillWidth().Wrap().Gap(6).Children(func() {
						for _, opt := range f.Options {
							o := opt
							active := slices.Contains(selected, o.Value)
							bg, fg, border := t.ChipBg, t.ChipText, ui.Transparent
							if active {
								bg, fg, border = t.ChipActiveBg, t.ChipActiveText, t.ChipRing
							}
							btn := ui.ButtonBase(c.Key(fKey + "-opt-" + o.Value)).
								Padding(5, 10).Radius(t.ControlRadius(999)).
								Border(t.HL, border).FocusRing(false).Label(o.Label)
							if !active && btn.Hovered() {
								bg = t.ChipHover
							}
							btn.Background(bg).OnClick(func() {
								next := toggleMultiEnumValue(selected, o.Value, f.Options)
								_ = svc.SetConfigValues(pluginID, map[string]any{f.Key: next})
							}).Children(func() {
								components.Text(c, o.Label, theme.TextXS, theme.WeightMedium, fg).NoWrap()
							})
						}
					})
				})

			case "number":
				numVal := 0
				if fv, ok := cur.(float64); ok {
					numVal = int(math.Round(fv))
				} else if iv, ok := cur.(int); ok {
					numVal = iv
				}
				np := better.NumberInputProps{
					OnChange: func(v int) {
						_ = svc.SetConfigValues(pluginID, map[string]any{f.Key: v})
					},
				}
				if f.Min != nil {
					np.Min = better.Bound(int(*f.Min))
				}
				if f.Max != nil {
					np.Max = better.Bound(int(*f.Max))
				}
				if f.Step != nil && *f.Step > 0 {
					np.Step = int(*f.Step)
				}
				ui.Column(c.Key(fKey)).FillWidth().Gap(6).Children(func() {
					renderConfigFieldHeader(c, t, f)
					better.NumberInput(c, t, fKey+"-num", numVal, np)
				})

			case "file", "directory":
				valStr := strVal(cur)
				icon := "file-search-outline"
				if f.Type == "directory" {
					icon = "folder-open-outline"
				}
				ui.Column(c.Key(fKey)).FillWidth().Gap(6).Children(func() {
					renderConfigFieldHeader(c, t, f)
					row := ui.Row(c.Key(fKey + "-row")).FillWidth().Gap(6).AlignItems(ui.Center)
					draft := ui.Local(row, "draft", func() string { return valStr })
					synced := ui.Local(row, "synced", func() string { return valStr })
					if *synced != valStr {
						*draft = valStr
						*synced = valStr
					}
					row.Children(func() {
						ui.Box(c.Key(fKey + "-in-wrap")).Grow(1).Basis(0).MinWidth(0).Children(func() {
							in := better.Input(c, t, fKey+"-in", draft, better.InputProps{
								Placeholder: f.Placeholder,
								Label:       f.Label,
							})
							if in.Changed() {
								*synced = *draft
								_ = svc.SetConfigValues(pluginID, map[string]any{f.Key: *draft})
							}
						})
						browseLabel := locales.CommonSelect()
						browseBtn := better.IconButton(c, t, fKey+"-browse", icon, 8, false, true)
						browseBtn.Label(browseLabel).OnClick(func() {
							currentPath := *draft
							e.Async(func() func() {
								var picked string
								var err error
								if f.Type == "directory" {
									picked, err = svc.OpenConfigDirectoryDialog(f.Label, currentPath)
								} else {
									picked, err = svc.OpenConfigFileDialog(f.Label, currentPath, f.Filters)
								}
								return func() {
									if err != nil || picked == "" {
										return
									}
									*draft = picked
									*synced = picked
									_ = svc.SetConfigValues(pluginID, map[string]any{f.Key: picked})
								}
							})
						})
						better.Tooltip(c, t, browseBtn, browseLabel)
						if *draft != "" {
							clearLabel := locales.SettingsAppearanceClearBtn()
							clearBtn := better.IconButton(c, t, fKey+"-clear", "close", 8, false, true)
							clearBtn.Label(clearLabel).OnClick(func() {
								*draft = ""
								*synced = ""
								_ = svc.SetConfigValues(pluginID, map[string]any{f.Key: ""})
							})
							better.Tooltip(c, t, clearBtn, clearLabel)
						}
					})
				})

			case "textarea":
				valStr := strVal(cur)
				rows := max(3, f.Rows)
				ui.Column(c.Key(fKey)).FillWidth().Gap(6).Children(func() {
					renderConfigFieldHeader(c, t, f)
					wrap := ui.Box(c.Key(fKey + "-wrap")).FillWidth()
					draft := ui.Local(wrap, "draft", func() string { return valStr })
					synced := ui.Local(wrap, "synced", func() string { return valStr })
					if *synced != valStr {
						*draft = valStr
						*synced = valStr
					}
					wrap.Children(func() {
						ta := better.Textarea(c, t, fKey+"-ta", draft, better.TextareaProps{
							Rows:        rows,
							Placeholder: f.Placeholder,
							Label:       f.Label,
						})
						if ta.Changed() {
							*synced = *draft
							_ = svc.SetConfigValues(pluginID, map[string]any{f.Key: *draft})
						}
					})
				})

			case "color":
				valStr := strVal(cur)
				presets := f.Presets
				if len(presets) == 0 {
					presets = defaultColorPresets
				}
				placeholder := f.Placeholder
				if placeholder == "" {
					placeholder = "#6366f1"
				}
				ui.Column(c.Key(fKey)).FillWidth().Gap(6).Children(func() {
					renderConfigFieldHeader(c, t, f)
					wrap := ui.Column(c.Key(fKey + "-wrap")).FillWidth().Gap(8)
					draft := ui.Local(wrap, "draft", func() string { return valStr })
					synced := ui.Local(wrap, "synced", func() string { return valStr })
					if *synced != valStr {
						*draft = valStr
						*synced = valStr
					}
					wrap.Children(func() {
						swatchBg := t.ChipBg
						if parsed, _, ok := parseHexColor(*draft); ok {
							swatchBg = parsed
						}
						ui.Row(c.Key(fKey + "-input-row")).FillWidth().Gap(8).AlignItems(ui.Center).Children(func() {
							ui.Box(c.Key(fKey + "-swatch")).Size(24, 24).Shrink(0).
								Radius(t.ControlRadius(6)).Background(swatchBg).
								Border(t.HL, t.CardBorder)
							ui.Box(c.Key(fKey + "-in-wrap")).Grow(1).Basis(0).MinWidth(0).Children(func() {
								in := better.Input(c, t, fKey+"-in", draft, better.InputProps{
									Placeholder: placeholder,
									Label:       f.Label,
								})
								if in.Changed() {
									*synced = *draft
									_ = svc.SetConfigValues(pluginID, map[string]any{f.Key: *draft})
								}
							})
						})
						ui.Row(c.Key(fKey + "-presets")).FillWidth().Wrap().Gap(6).AlignItems(ui.Center).Children(func() {
							for i, rawPreset := range presets {
								preset := strings.TrimSpace(rawPreset)
								col, _, ok := parseHexColor(preset)
								if !ok {
									continue
								}
								active := strings.EqualFold(strings.TrimSpace(*draft), preset)
								btn := ui.ButtonBase(c.Key(fmt.Sprintf("%s-preset-%d", fKey, i))).
									Size(22, 22).Radius(t.ControlRadius(6)).Background(col).
									FocusRing(false).Label(preset)
								if active {
									btn.Border(2, t.CardBg).Shadow(0, 0, 0, 2, t.Accent)
								} else {
									btn.Border(t.HL, t.CardBorder)
								}
								btn.OnClick(func() {
									*draft = preset
									*synced = preset
									_ = svc.SetConfigValues(pluginID, map[string]any{f.Key: preset})
								})
							}
						})
					})
				})

			default: // string | secret
				valStr := strVal(cur)
				ui.Column(c.Key(fKey)).FillWidth().Gap(6).Children(func() {
					renderConfigFieldHeader(c, t, f)
					row := ui.Box(c.Key(fKey + "-wrap")).FillWidth()
					draft := ui.Local(row, "draft", func() string { return valStr })
					synced := ui.Local(row, "synced", func() string { return valStr })
					if *synced != valStr {
						*draft = valStr
						*synced = valStr
					}
					row.Children(func() {
						in := better.Input(c, t, fKey+"-in", draft, better.InputProps{
							Placeholder: f.Placeholder,
							Label:       f.Label,
							Password:    f.Type == "secret",
						})
						if in.Changed() {
							*synced = *draft
							_ = svc.SetConfigValues(pluginID, map[string]any{f.Key: *draft})
						}
					})
				})
			}
		}
		if len(schema.Fields) == 0 {
			components.Text(c, fmt.Sprintf("(%s)", pluginID), theme.TextXS, theme.WeightNormal, t.TextFaint)
		}
	})
}

func renderConfigFieldHeader(c *ui.Context, t *theme.Theme, f plugin.ConfigFieldSchema) {
	components.Text(c, f.Label, theme.TextSM, theme.WeightMedium, t.TextStrong)
	if f.Description != "" {
		components.Text(c, f.Description, theme.TextXS, theme.WeightNormal, t.TextMuted)
	}
}

func strSliceVal(v any) []string {
	if v == nil {
		return nil
	}
	var out []string
	switch x := v.(type) {
	case []string:
		for _, item := range x {
			if s := strings.TrimSpace(item); s != "" && !slices.Contains(out, s) {
				out = append(out, s)
			}
		}
	case []any:
		for _, item := range x {
			if s := strings.TrimSpace(strVal(item)); s != "" && !slices.Contains(out, s) {
				out = append(out, s)
			}
		}
	}
	return out
}

func toggleMultiEnumValue(selected []string, value string, options []plugin.ConfigFieldOption) []string {
	had := slices.Contains(selected, value)
	nextSet := make(map[string]bool, len(selected)+1)
	for _, s := range selected {
		nextSet[s] = true
	}
	if had {
		delete(nextSet, value)
	} else {
		nextSet[value] = true
	}
	next := make([]string, 0, len(nextSet))
	for _, o := range options {
		if nextSet[o.Value] {
			next = append(next, o.Value)
			delete(nextSet, o.Value)
		}
	}
	for _, s := range selected {
		if nextSet[s] {
			next = append(next, s)
			delete(nextSet, s)
		}
	}
	if !had && nextSet[value] {
		next = append(next, value)
	}
	return next
}
