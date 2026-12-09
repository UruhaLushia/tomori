package page

import (
	"fmt"
	"math"
	"slices"
	"strings"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/UruhaLushia/tomori/internal/config"
	"github.com/UruhaLushia/tomori/internal/kit"
	"github.com/UruhaLushia/tomori/locales"
)

type Appearance struct {
	zoomIndex *ui.Signal[int]
	zoomModel int
}

func resetButtonWidth() float32 {
	return max(kit.W(96), kit.TextWidth(locales.RestoreDefault(), kit.Body)+kit.W(16))
}

func (p *Appearance) View(cfg *config.Appearance, rev *ui.Signal[uint64], fonts func() []string, zoom func() (current, max int), previewZoom, applyZoom func(int), save, gpuChanged, fpsChanged func()) {
	colorMode, commitColorMode := bindValue(&cfg.ColorMode, save, rev)
	nav, commitNav := bindValue(&cfg.Navigation, save, rev)
	gpu, commitGPU := bindValue(&cfg.GPU, gpuChanged, rev)
	showFPS, commitShowFPS := bindValue(&cfg.ShowFPS, fpsChanged, rev)
	fontSig, commitFont := bindValue(&cfg.Font, save, rev)
	logFontSig, commitLogFont := bindValue(&cfg.LogFont, save, rev)

	ui.Column().Style(s.Width(s.Fill), s.NoShrink(true), s.Gap(kit.S24)).Children(func() {
		kit.Group(locales.Theme(), func() {
			kit.SettingRow(locales.AccentColor(), "", func() {
				accentPicker(cfg, rev, save)
			})
			kit.Divider()
			kit.SettingRow(locales.ColorMode(), "", func() {
				kit.Segmented(colorMode, locales.System(), locales.Light(), locales.Dark()).OnChange(commitColorMode)
			})
		})
		kit.Group(locales.Layout(), func() {
			kit.SettingRow(locales.Navigation(), "", func() {
				kit.Segmented(nav, locales.Sidebar(), locales.TopBar(), locales.IconsOnly()).OnChange(commitNav)
			})
			kit.Divider()
			p.interfaceZoom(zoom, previewZoom, applyZoom)
		})
		kit.Group(locales.Rendering(), func() {
			kit.SettingRow(locales.GpuAcceleration(), "", func() {
				kit.Segmented(gpu, locales.Auto(), locales.ForceGpu(), locales.ForceCpu()).OnChange(commitGPU)
			})
		})
		kit.Group(locales.Debug(), func() {
			kit.SettingRow(locales.ShowFps(), "", func() {
				kit.Switch(showFPS).Label(locales.ShowFps()).OnChange(commitShowFPS)
			})
		})
		kit.Group(locales.Fonts(), func() {
			kit.SettingRow(locales.UiFont(), "", func() {
				fontChoiceInput(fontSig, fonts, locales.UiFont(), commitFont)
			})
			kit.Divider()
			fontWeightSetting(cfg, rev, save)
			kit.Divider()
			fontScaleSetting(cfg, rev, save)
			kit.Divider()
			kit.FormWideRow("", "", func() {
				ui.Row().Style(s.Width(s.Fill), s.Gap(16), s.Align(s.Center)).Children(func() {
					kit.Line(locales.LogFont(), kit.Body).Style(s.Grow(1))
					fontChoiceInput(logFontSig, fonts, locales.LogFont(), commitLogFont)
				})
				kit.Inset(ui.Box()).Style(s.Width(s.Fill), s.Padding(8, 12)).Children(func() {
					kit.Line("[12:34:56] [INFO] Preparing spawn area: 100%", kit.Mono).Style(s.TextColor(kit.Muted))
				})
			})
		})
	})
}

func (p *Appearance) CancelZoomPreview() {
	if p.zoomIndex != nil {
		p.zoomIndex.Set(max(0, slices.Index(config.ZoomSteps[:], p.zoomModel)))
	}
}

func (p *Appearance) interfaceZoom(zoom func() (current, max int), preview, apply func(int)) {
	currentNow := func() int {
		cur, m := zoom()
		return min(cur, m)
	}
	p.zoomModel = ui.Untrack(currentNow)
	if p.zoomIndex == nil {
		p.zoomIndex = ui.NewSignal(max(0, slices.Index(config.ZoomSteps[:], p.zoomModel)))
	}
	ui.Watch(currentNow, func(cur, _ int) {
		p.zoomModel = cur
		p.CancelZoomPreview()
	})

	ui.Row().Style(s.Width(s.Fill), s.MinHeight(kit.H(52, kit.Body)), s.Padding(12, 0), s.Gap(16), s.Align(s.Center)).Children(func() {
		kit.Line(locales.InterfaceScale(), kit.Body).Style(s.Grow(1), s.Basis(0), s.MinWidth(kit.W(120)))
		ui.DynamicOn(func() int {
			_, m := zoom()
			return m
		}, func(maximum int) {
			last := max(0, slices.Index(config.ZoomSteps[:], maximum))
			selected := func() int {
				idx := max(0, min(last, p.zoomIndex.Get()))
				return config.ZoomSteps[idx]
			}
			stage := func(index int) {
				idx := max(0, min(last, index))
				value := config.ZoomSteps[idx]
				if value == ui.Untrack(currentNow) {
					value = 0
				}
				preview(value)
			}
			commit := func(index int) {
				idx := max(0, min(last, index))
				p.zoomIndex.Set(idx)
				preview(0)
				apply(config.ZoomSteps[idx])
			}
			ui.Row().Style(s.Width(kit.W(420)), s.MinWidth(kit.W(252)), s.MaxWidth(s.Percent(100)), s.Shrink(1), s.Gap(8), s.Align(s.Center), s.Justify(s.End)).Children(func() {
				ui.Box().Style(s.Width(func() s.Length { return s.Px(resetButtonWidth()) }), s.Height(kit.TabH())).Children(func() {
					ui.Show(func() bool { return selected() != min(100, maximum) }, func() {
						kit.Ghost(locales.RestoreDefault(), func() { commit(slices.Index(config.ZoomSteps[:], min(100, maximum))) }).Style(s.Height(kit.TabH()))
					})
				})
				kit.StepSlider(p.zoomIndex, 0, max(1, last), 1, min(last, slices.Index(config.ZoomSteps[:], 100)), stage, commit).
					Key("interface-zoom").
					Style(s.Grow(1), s.MinWidth(kit.W(80)), s.MaxWidth(kit.W(240))).
					Label(locales.InterfaceScale()).
					Value(func() string { return fmt.Sprintf("%d%%", selected()) }).
					Range(75, float64(maximum), func() float64 { return float64(selected()) }).
					Disabled(last == 0)
				ui.Row().Style(s.Width(kit.W(88)), s.Height(kit.ControlH()), s.Padding(0, 10), s.Gap(8), s.NoShrink(true), s.Radius(kit.RadiusS), s.Background(kit.InsetColor), s.Align(s.Center)).Children(func() {
					kit.Line(func() string { return fmt.Sprint(selected()) }, kit.Strong).Style(s.Grow(1))
					kit.Label("%", kit.Caption)
				})
			})
		})
	})
}

func fontWeightSetting(cfg *config.Appearance, rev *ui.Signal[uint64], save func()) {
	readModel := func() int {
		readRev(rev)
		if cfg.FontWeight == 0 {
			return config.DefaultFontWeight
		}
		return cfg.FontWeight
	}
	pendingWeight := ui.NewSignal(ui.Untrack(readModel))
	ui.Watch(readModel, func(v, _ int) { pendingWeight.Set(v) })

	preview := func(v int) { pendingWeight.Set(v) }
	commit := func(v int) {
		v = max(100, min(900, int(math.Round(float64(v)/100))*100))
		preview(v)
		if cfg.FontWeight != v {
			cfg.FontWeight = v
			if save != nil {
				save()
			}
		}
	}
	ui.Row().Style(s.Width(s.Fill), s.MinHeight(kit.H(52, kit.Body)), s.Padding(12, 0), s.Gap(16), s.Align(s.Center)).Children(func() {
		kit.Line(locales.FontWeight(), kit.Body).Style(s.Grow(1), s.Basis(0), s.MinWidth(kit.W(120)))
		ui.Row().Style(s.Width(kit.W(420)), s.MinWidth(kit.W(252)), s.MaxWidth(s.Percent(100)), s.Shrink(1), s.Gap(8), s.Align(s.Center), s.Justify(s.End)).Children(func() {
			ui.Box().Style(s.Width(func() s.Length { return s.Px(resetButtonWidth()) }), s.Height(kit.TabH())).Children(func() {
				ui.Show(func() bool { return pendingWeight.Get() != config.DefaultFontWeight }, func() {
					kit.Ghost(locales.RestoreDefault(), func() { commit(config.DefaultFontWeight) }).Style(s.Height(kit.TabH()))
				})
			})
			kit.StepSlider(pendingWeight, 100, 900, 100, config.DefaultFontWeight, preview, commit).
				Key("font-weight").
				Style(s.Grow(1), s.MinWidth(kit.W(80)), s.MaxWidth(kit.W(240))).
				Label(locales.FontWeight())
			kit.NumberField(pendingWeight, 100, 900, 100, "", locales.FontWeightValue(), func() {
				commit(pendingWeight.Peek())
			}).Key("font-weight-value")
		})
	})
}

func fontScaleSetting(cfg *config.Appearance, rev *ui.Signal[uint64], save func()) {
	c := ui.Current()
	readModel := func() int {
		readRev(rev)
		if cfg.FontScale == 0 {
			return 100
		}
		return cfg.FontScale
	}
	pendingScale := ui.NewSignal(ui.Untrack(readModel))
	ui.Watch(readModel, func(v, _ int) { pendingScale.Set(v) })

	var cancelCommit func()
	stopTimer := func() {
		if cancelCommit != nil {
			cancelCommit()
			cancelCommit = nil
		}
	}
	ui.OnCleanup(stopTimer)

	preview := func(v int) { pendingScale.Set(v) }
	commit := func(v int) {
		stopTimer()
		v = max(75, min(config.MaxFontScale, int(math.Round(float64(v)/5))*5))
		preview(v)
		if cfg.FontScale != v {
			cfg.FontScale = v
			if save != nil {
				save()
			}
		}
	}

	ui.Column().Style(s.Width(s.Fill), s.Padding(12, 0), s.Gap(8)).Children(func() {
		ui.Row().Style(s.Width(s.Fill), s.MinHeight(kit.H(52, kit.Body)), s.Padding(8, 0), s.Gap(16), s.Align(s.Center)).Children(func() {
			kit.Line(locales.FontSize(), kit.Body).Style(s.Grow(1), s.Basis(0), s.MinWidth(kit.W(120)))
			ui.Row().Style(s.Width(kit.W(420)), s.MinWidth(kit.W(252)), s.MaxWidth(s.Percent(100)), s.Shrink(1), s.Gap(8), s.Align(s.Center), s.Justify(s.End)).Children(func() {
				// Keep this slot fixed so changing the scale never shifts the slider or input.
				ui.Box().Style(s.Width(func() s.Length { return s.Px(resetButtonWidth()) }), s.Height(kit.TabH())).Children(func() {
					ui.Show(func() bool { return pendingScale.Get() != 100 }, func() {
						kit.Ghost(locales.RestoreDefault(), func() { commit(100) }).Style(s.Height(kit.TabH()))
					})
				})
				kit.StepSlider(pendingScale, 75, config.MaxFontScale, 5, 100, preview, commit).
					Key("font-scale").
					Style(s.Grow(1), s.MinWidth(kit.W(80)), s.MaxWidth(kit.W(240))).
					Label(locales.FontSize())
				var scaleInput ui.Element
				kit.NumberField(pendingScale, 75, config.MaxFontScale, 5, "%", locales.FontScalePercentage(), func() {
					stopTimer()
					if pendingScale.Peek() != cfg.FontScale {
						cancelCommit = c.After(300*time.Millisecond, func() {
							cancelCommit = nil
							if scaleInput.Valid() && scaleInput.Focused() {
								commit(pendingScale.Peek())
							}
						})
					}
				}).Key("font-scale-value").Ref(&scaleInput).OnFocusLeave(func() {
					commit(pendingScale.Peek())
				})
			})
		})
		kit.Inset(ui.Column()).Style(s.Width(s.Fill), s.Padding(8, 16), s.Gap(4)).Children(func() {
			kit.Line(func() string { return fmt.Sprintf(locales.Preview2(), pendingScale.Get()) }, kit.SectionText)
			ui.Dynamic(func() {
				kit.WithFontScale(pendingScale.Get(), func() {
					kit.ListRow(kit.Row{Title: locales.NewWorld(), Subtitle: locales.Value1211Survival(), Lead: func() { kit.IconBadge(kit.Folder, 32) }}, nil)
				})
			})
		})
	})
}

func accentPicker(cfg *config.Appearance, rev *ui.Signal[uint64], save func()) {
	accent, commitAccent := bindReader(func() s.Color {
		readRev(rev)
		return kit.ParseColor(cfg.Accent)
	}, func(c s.Color) {
		cfg.Accent = kit.HexColor(c)
	}, save)
	accentOpen := ui.NewSignal(false)

	isPreset := func(c s.Color) bool {
		for _, v := range kit.AccentPresets {
			if kit.ParseColor(v) == c {
				return true
			}
		}
		return false
	}

	ui.Row().Style(s.Gap(12), s.Align(s.Center)).Children(func() {
		for _, value := range kit.AccentPresets {
			presetColor := kit.ParseColor(value)
			kit.ColorSwatch(presetColor, func() bool { return accent.Get() == presetColor }, func() {
				accent.Set(presetColor)
				cfg.Accent = value
				if save != nil {
					save()
				}
			}).Key(value)
		}
		custom := func() bool { return !isPreset(accent.Get()) }
		button := kit.ColorSwatch(kit.ProgressMuted, custom, func() { accentOpen.Set(!accentOpen.Peek()) }).
			Style(
				s.Align(s.Center), s.Justify(s.Center),
				s.Background(func() s.Color {
					if custom() {
						return accent.Get()
					}
					return kit.ProgressMuted
				}),
			).
			Label(locales.CustomAccentColor()).
			Expanded(accentOpen)
		button.Draw(func(p *ui.Painter, r ui.Rect) {
			cur := accent.Peek()
			if !isPreset(cur) || button.FocusVisible() {
				ring := kit.ProgressMuted
				if !isPreset(cur) {
					ring = cur
				}
				p.Border(ui.Rect{X: r.X - 2, Y: r.Y - 2, W: r.W + 4, H: r.H + 4}, kit.Surface, 2, kit.RadiusFull)
				p.Border(ui.Rect{X: r.X - 4, Y: r.Y - 4, W: r.W + 8, H: r.H + 8}, ring, 2, kit.RadiusFull)
			}
		})
		ui.Effect(func() {
			accent.Get()
			button.FocusVisible()
			button.Repaint()
		})
		button.Children(func() {
			ui.Icon(kit.Plus).Style(s.FontSize(12), s.TextColor(kit.Surface))
		})
		ui.PopoverBase(button, accentOpen, func(panel ui.Element) {
			kit.PopupPanel(panel, 240, button).Style(s.Padding(12))
			ui.ColorPicker(accent).Style(s.Width(s.Fill), s.MinWidth(0)).OnChange(commitAccent)
		}, ui.Placement{Side: ui.SideBottom, Align: s.End, Offset: 4, EdgeMargin: 8})
	})
}

func fontChoiceInput(valueSig *ui.Signal[string], fonts func() []string, label string, commitValue func()) {
	display := func(v string) string {
		if v == "" {
			return locales.Default()
		}
		return v
	}
	nameSig := ui.NewSignal(display(valueSig.Peek()))
	ui.Watch(valueSig.Get, func(v, _ string) {
		want := display(v)
		if nameSig.Peek() != want {
			nameSig.Set(want)
		}
	})

	options := ui.NewMemoFunc(func() []string {
		cur := display(valueSig.Get())
		list := make([]string, 0, 2+len(fonts()))
		list = append(list, locales.Default())
		list = append(list, fonts()...)
		if !slices.Contains(list, cur) {
			list = append(list, cur)
		}
		return list
	}, slices.Equal)

	parts := ui.ComboboxBase(nameSig)
	shown := ui.NewMemoFunc(func() []string {
		opts := options.Get()
		if !parts.Filtering() {
			return opts
		}
		query := strings.ToLower(strings.TrimSpace(nameSig.Get()))
		var starts, contains []string
		for _, option := range opts {
			lower := strings.ToLower(option)
			switch {
			case strings.HasPrefix(lower, query):
				starts = append(starts, option)
			case strings.Contains(lower, query):
				contains = append(contains, option)
			}
		}
		return append(starts, contains...)
	}, slices.Equal)

	ui.Watch(parts.Open, func(open, wasOpen bool) {
		if open && !wasOpen && !ui.Untrack(parts.Filtering) {
			parts.Input.SetTextSelection(0, math.MaxInt)
		}
	})
	ui.Watch(func() bool {
		return !parts.Input.Focused() && !parts.Open()
	}, func(idle, _ bool) {
		if !idle {
			return
		}
		want := display(valueSig.Peek())
		if nameSig.Peek() != want {
			nameSig.Set(want)
		}
	})

	input := parts.Input.Key(label).Style(
		s.Width(kit.W(240)),
		s.MaxWidth(s.Percent(100)),
		s.Height(kit.ControlH()),
		s.MinWidth(0),
		s.SingleLine(true),
		s.Radius(kit.RadiusS),
		s.Background(kit.InsetColor),
		s.TextColor(kit.Text),
		s.FontSize(kit.FontPx(kit.Body)),
		s.BorderWidth(1),
		s.BorderColor(kit.LineColor),
		s.Padding(0, 10),
		s.PaddingEnd(38),
	).Tooltip(nameSig).Label(label).FocusRing(false)
	input.DrawOver(func(p *ui.Painter, r ui.Rect) {
		size := float32(12)
		endWidth := kit.W(36)
		// Keep long font names from painting over the dropdown affordance.
		p.Fill(ui.Rect{X: r.X + r.W - endWidth, Y: r.Y + 1, W: endWidth - 1, H: r.H - 2}, kit.InsetColor, 0)
		p.Icon(kit.ChevronDown, ui.Rect{X: r.X + r.W - size - kit.W(10), Y: r.Y + (r.H-size)/2, W: size, H: size}, kit.Muted)
		if input.FocusVisible() {
			p.Border(ui.Rect{X: r.X - 4, Y: r.Y - 4, W: r.W + 8, H: r.H + 8}, kit.Accent, 2, kit.RadiusS+4)
		}
	})
	ui.Effect(func() {
		_ = input.FocusVisible()
		input.Repaint()
	})

	parts.Popup(func(panel ui.Element) {
		kit.PopupPanel(panel, kit.W(200), parts.Input.Element).Style(s.MaxHeight(kit.H(360)))
		ui.ScrollView().Scrollbars(false).Style(s.Width(s.Fill), s.Height(s.Fill), s.MinHeight(0), s.Background(kit.Surface)).Children(func() {
			ui.Column().Style(s.Width(s.Fill), s.Background(kit.Surface), s.Gap(2)).Children(func() {
				ui.For(shown, func(option string) string { return option }, func(option string) {
					parts.Item(option).Style(
						s.Width(s.Fill),
						s.Height(kit.ControlH()),
						s.Padding(0, 8),
						s.Radius(kit.RadiusS),
						s.Align(s.Center),
						s.Background(kit.Surface),
						s.Hover(s.Background(kit.Hover)),
						s.Checked(s.Background(kit.Hover)),
					).Label(option).OnClick(func() {
						chosen := option
						if chosen == locales.Default() {
							chosen = ""
						}
						valueSig.Set(chosen)
						if commitValue != nil {
							commitValue()
						}
					}).Children(func() {
						kit.Line(option, kit.Body).Style(s.Grow(1), s.Shrink(1)).Tooltip(option)
					})
				})
			})
		})
	})
}
