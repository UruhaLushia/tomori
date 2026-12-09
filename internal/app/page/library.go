package page

import (
	"fmt"
	"strings"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/UruhaLushia/tomori/internal/instancecontent"
	"github.com/UruhaLushia/tomori/internal/kit"
	"github.com/UruhaLushia/tomori/internal/minecraft"
	"github.com/UruhaLushia/tomori/locales"
)

func MatchInstance(v minecraft.Instance, query string) bool {
	return strings.Contains(strings.ToLower(v.Name+" "+v.GameVersion+" "+v.Loader+" "+v.SourceName), strings.ToLower(strings.TrimSpace(query)))
}

type LibraryStatistics struct {
	Mods       int
	Known      bool
	Seconds    int64
	LastPlayed time.Time
}

func (p *Instances) viewSwitcher(data func() InstancesData, actions InstancesActions) {
	parts := ui.SegmentedBase(p.viewMode)
	sel := ui.NewSelector(p.viewMode)
	parts.Group.Style(
		s.Height(kit.ControlH()), s.NoShrink(true), s.Padding(4), s.Gap(4),
		s.Radius(kit.RadiusM), s.Background(kit.InsetColor),
	).OnChange(func() {
		p.reorder.cancel()
		mode := p.viewMode.Peek()
		p.inline.Set(mode == 0)
		p.detail.Set(false)
		if d := ui.Untrack(data); d.ViewMode != nil {
			*d.ViewMode = mode
		}
		if actions.ViewChanged != nil {
			actions.ViewChanged()
		}
	}).Children(func() {
		for i, item := range []struct {
			name func() string
			icon *ui.SVG
		}{{locales.List, kit.List}, {locales.Grid, kit.Grid}} {
			selected := func() bool { return sel.Is(i) }
			segment := kit.ControlMotion(parts.Segment()).Style(
				s.Height(kit.H(24, kit.Body)), s.Padding(0, 8), s.Radius(kit.RadiusS),
				s.Align(s.Center), s.Justify(s.Center),
				s.Background(s.Transparent),
				s.Hover(s.Background(kit.Hover)),
				s.Checked(s.Background(kit.AccentSoft)),
				s.When(selected, s.Hover(s.Background(kit.AccentSoft))),
				ui.Animate(&ui.Transition{Animation: kit.MotionFast, Colors: true, Pose: true, Position: true}),
			).Label(item.name())
			segment.Children(func() {
				ui.Icon(item.icon).Style(
					s.FontSize(16), s.TextColor(kit.Muted),
					s.When(selected, s.TextColor(kit.AccentText)),
					ui.Animate(&ui.Transition{Animation: kit.MotionFast, Colors: true}),
				)
			})
		}
	})
}

func (p *Instances) libraryOverview(vFn func() minecraft.Instance, data func() InstancesData, actions InstancesActions) {
	ui.ScrollView().Scrollbars(false).Style(s.Grow(1), s.Width(s.Fill), s.MinHeight(0)).Children(func() {
		ui.Column().Style(s.Width(s.Fill), s.NoShrink(true), s.Gap(12), s.Padding(0, 0, kit.Pad(), 0)).Children(func() {
			ui.Show(func() bool { return data().Content.Error != "" }, func() {
				kit.ErrorText(func() string { return data().Content.Error })
			})
			overviewInfo(vFn, data)
			ui.Row().Style(s.Width(s.Fill), s.Wrap(true), s.Gap(12), s.Align(s.Stretch)).Children(func() {
				p.overviewWorlds(data, actions).Style(s.Grow(3), s.Basis(kit.W(300)))
				ui.Show(func() bool { return len(data().Content.Summary.Screenshots) > 0 }, func() {
					p.overviewScreenshot(data, actions)
				})
			})
		})
	})
}

func overviewCard(key, title string, watermark func() *ui.SVG, trailing func(), body func()) ui.Element {
	card := ui.Column().Key(key).Style(s.MinWidth(0), s.Padding(12, 16, 16, 16), s.Gap(12), s.Radius(kit.RadiusL), s.Background(kit.Surface), s.BorderWidth(1), s.BorderColor(kit.LineSoft), s.Overflow(s.Clip))
	if watermark != nil {
		color := kit.Accent.Alpha(.07)
		card.Draw(func(p *ui.Painter, r ui.Rect) {
			if icon := ui.Untrack(watermark); icon != nil {
				p.Icon(icon, ui.Rect{X: r.X + r.W - 92, Y: r.Y + r.H - 92, W: 84, H: 84}, color)
			}
		})
		ui.Effect(func() {
			_ = watermark()
			card.Repaint()
		})
	}
	return kit.LayoutMotion(card).Children(func() {
		ui.Row().Style(s.Width(s.Fill), s.Height(kit.TabH()), s.Gap(8), s.Align(s.Center)).Children(func() {
			kit.Line(title, kit.Strong).Style(s.Grow(1))
			if trailing != nil {
				trailing()
			}
		})
		body()
	})
}

func overviewFact[V, D ui.StringValue](icon *ui.SVG, label string, value V, detail D) {
	ui.Row().Style(s.Grow(1), s.Basis(kit.W(180)), s.MinWidth(0), s.Gap(12), s.Align(s.Center)).Children(func() {
		kit.IconBadge(icon, 40, kit.AccentText)
		ui.Column().Style(s.Grow(1), s.MinWidth(0), s.Gap(2)).Children(func() {
			kit.Line(label, kit.Caption)
			kit.Line(value, kit.Strong)
			ui.Show(func() bool { return kit.ReadString(detail) != "" }, func() {
				kit.Line(detail, kit.Caption)
			})
		})
	})
}

func overviewInfo(vFn func() minecraft.Instance, data func() InstancesData) {
	overviewCard("info", locales.Information(), nil, nil, func() {
		ui.Row().Style(s.Width(s.Fill), s.Wrap(true), s.Gap(16)).Children(func() {
			overviewFact(kit.Cube, locales.GameVersion(), func() string { return vFn().GameVersion }, func() string {
				if loader := vFn().Loader; loader != "" {
					return loader
				}
				return locales.Vanilla()
			})
			overviewFact(kit.Clock, locales.PlayTime(), func() string {
				v, d := vFn(), data()
				stat := d.Statistics[v.Key()]
				if stat.Seconds > 0 || !stat.LastPlayed.IsZero() {
					return playDuration(float64(stat.Seconds))
				}
				return locales.NotPlayedYet()
			}, "")
			lastPlayedFn := func() string {
				v, d := vFn(), data()
				return relativePlayTime(d.Statistics[v.Key()].LastPlayed)
			}
			ui.Show(func() bool { return lastPlayedFn() != "" }, func() {
				overviewFact(kit.Play, locales.LastPlayed(), lastPlayedFn, "")
			})
			ui.Show(func() bool { return vFn().PackFormat != "" }, func() {
				overviewFact(kit.Layers, locales.Modpack(), func() string { return vFn().PackFormat }, func() string { return vFn().PackVersion })
			})
			overviewFact(kit.Folder, locales.Source3(), func() string { return vFn().SourceName }, func() string {
				return kit.MiddleEllipsis(instanceRoot(vFn(), data()), 32)
			})
		})
	}).Style(s.Width(s.Fill))
}

func (p *Instances) overviewWorlds(data func() InstancesData, actions InstancesActions) ui.Element {
	watermark := func() *ui.SVG {
		if len(data().Content.Summary.Worlds) > 0 {
			return kit.Globe
		}
		return nil
	}
	return overviewCard("worlds", locales.RecentWorlds(), watermark, func() {
		kit.TextButton(locales.All2(), func() { p.changeTab("worlds", actions) }).Style(s.Margin(0, -8, 0, 0))
	}, func() {
		ui.Show(func() bool { return len(data().Content.Summary.Worlds) == 0 }, func() {
			ui.Row().Style(s.Width(s.Fill), s.Height(kit.RowDoubleH()), s.Gap(12), s.Align(s.Center)).Children(func() {
				kit.Line(locales.NoWorlds(), kit.Body).Style(s.Grow(1), s.TextColor(kit.Muted))
				p.worldImportMenu(data, actions)
			})
		}, func() {
			ui.Column().Style(s.Width(s.Fill), s.Margin(-4, -8, -8, -8)).Children(func() {
				ui.For(func() []instancecontent.File {
					files := data().Content.Summary.Worlds
					return files[:min(3, len(files))]
				}, func(f instancecontent.File) string { return f.Path }, func(file instancecontent.File) {
					worldFn := func() instancecontent.World { return data().Content.Worlds[file.Path] }
					nameFn := func() string {
						if w := worldFn(); w.Name != "" {
							return w.Name
						}
						return file.Name
					}
					metaFn := func() string {
						w := worldFn()
						meta := w.Version
						if w.Valid {
							meta = kit.MetaLine(meta, worldMode(w))
						}
						return meta
					}
					whenFn := func() string {
						w := worldFn()
						when := file.Modified
						if !w.LastPlayed.IsZero() {
							when = w.LastPlayed
						}
						return relativePlayTime(when)
					}
					row := kit.RowButton(nameFn, false, func() { p.worldPath.Set(file.Path) }).
						Style(s.Width(s.Fill), s.Height(kit.RowDoubleH()), s.Padding(0, 8), s.Gap(12), s.Radius(kit.RadiusM))
					ui.Watch(row.InView(ui.InViewOptions{}).Get, func(visible, _ bool) {
						if visible && actions.LoadWorld != nil {
							actions.LoadWorld(file)
						}
					})
					row.Children(func() {
						ui.Box().Style(s.Width(32), s.Height(32), s.NoShrink(true), s.Radius(kit.RadiusS), s.Overflow(s.Clip)).Children(func() {
							mediaImage(file, data, actions, true)
						})
						ui.Column().Style(s.Grow(1), s.MinWidth(0)).Children(func() {
							kit.Line(nameFn, kit.Strong)
							kit.Line(metaFn, kit.Caption)
						})
						kit.Line(whenFn, kit.Caption).Style(s.NoShrink(true))
					})
				})
			})
		})
	})
}

func (p *Instances) overviewScreenshot(data func() InstancesData, actions InstancesActions) {
	card := ui.ButtonBase().Key("latest-screenshot").Style(s.Grow(2), s.Basis(kit.W(220)), s.MinWidth(0), s.MinHeight(150), s.Radius(kit.RadiusL), s.Overflow(s.Clip)).
		Label(locales.RecentScreenshots()).OnClick(func() { p.changeTab("screenshots", actions) })
	kit.CardMotion(card).Children(func() {
		ui.DynamicOn(func() string {
			if files := data().Content.Summary.Screenshots; len(files) > 0 {
				return files[0].Path
			}
			return ""
		}, func(path string) {
			if path == "" {
				return
			}
			files := ui.Untrack(data).Content.Summary.Screenshots
			if len(files) > 0 {
				mediaImage(files[0], data, actions, false)
			}
		})
		ui.Row().Style(s.Position(s.Absolute), s.Left(12), s.Top(12), s.Height(kit.H(24, kit.Caption)), s.Padding(0, 8), s.Gap(4), s.Radius(kit.RadiusS), s.Background(kit.Surface), s.Align(s.Center)).PassThrough(true).Children(func() {
			kit.Label(locales.Screenshots(), kit.Caption).Style(s.TextColor(kit.Text), s.SingleLine(true))
			kit.Label(func() string { return fmt.Sprint(len(data().Content.Summary.Screenshots)) }, kit.Caption).Style(s.SingleLine(true))
		})
	})
}

func (p *Instances) libraryListBody(v minecraft.Instance, data func() InstancesData, actions *InstancesActions, hovered func() bool) {
	ui.Row().Style(s.Width(s.Fill), s.Height(s.Fill), s.Gap(12), s.Align(s.Center)).Children(func() {
		ui.DynamicOn(func() *ui.Bitmap { return data().Icons[v.Key()] }, func(bmp *ui.Bitmap) {
			kit.InstanceIcon(bmp, 32)
		})
		ui.Column().Style(s.Grow(1), s.MinWidth(0), s.Gap(0)).Children(func() {
			kit.Line(v.Name, kit.Strong).Style(s.TextColor(func() s.Color {
				if v.Key() == p.selected.Get() {
					return kit.AccentText
				}
				return kit.Text
			}))
			kit.Line(kit.MetaLine(v.GameVersion, v.Loader), kit.Caption)
		})
		tailFn := func() int {
			activity := instanceActivity(v, data())
			switch {
			case actions != nil && hovered() && !p.reorder.dragging.Get() && (activity.Running || !activity.Active):
				return 1
			case activity.Active && !activity.Running:
				return 2
			case activity.Running:
				return 3
			default:
				return 0
			}
		}
		ui.DynamicOn(tailFn, func(tail int) {
			switch tail {
			case 1:
				if actions != nil {
					p.quickLaunch(v, data, *actions)
				}
			case 2:
				ui.Spinner().Key("launch-spinner").Style(s.Width(14), s.Height(14), s.TextColor(kit.Accent))
			case 3:
				kit.StatusDot(kit.Green)
			}
		})
	})
}

func (p *Instances) quickLaunch(v minecraft.Instance, data func() InstancesData, actions InstancesActions) ui.Element {
	key := v.Key()
	runningFn := func() bool { return instanceActivity(v, data()).Running }
	labelFn := func() string {
		if runningFn() {
			return locales.StopGame()
		}
		return locales.LaunchGame()
	}
	disabledFn := func() bool {
		d := data()
		activity := instanceActivity(v, d)
		if activity.Running {
			return activity.Canceling
		}
		busy := d.InstanceBusy
		if d.InUse != nil {
			busy = d.InUse(key)
		}
		return d.Busy || busy || !v.CanLaunch()
	}
	onClick := func() {
		if instanceActivity(v, ui.Untrack(data)).Running {
			if actions.Stop != nil {
				actions.Stop(key)
			}
			return
		}
		if actions.Launch != nil {
			actions.Launch(key)
		}
	}
	var el ui.Element
	button := kit.QuickAction(runningFn, labelFn, onClick).Key("quick-launch").Ref(&el).Disabled(disabledFn)
	p.reorder.passthrough[key] = el
	ui.OnCleanup(func() { delete(p.reorder.passthrough, key) })
	return button
}
