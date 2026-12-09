package page

import (
	"fmt"
	"math"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/UruhaLushia/tomori/internal/account"
	"github.com/UruhaLushia/tomori/internal/kit"
	"github.com/UruhaLushia/tomori/internal/minecraft"
	"github.com/UruhaLushia/tomori/locales"
)

type HomeData struct {
	Current                                        minecraft.Instance
	Instances                                      []minecraft.Instance
	Icons                                          map[string]*ui.Bitmap
	Recent                                         []HomeRecent
	Statistics                                     HomeStatistics
	Usage                                          HomeUsage
	Compact, Loading                               bool
	Account                                        account.Account
	Avatar                                         *ui.Bitmap
	Accounts                                       []kit.AccountItem
	Busy, Launching, Running, Finishing, Canceling bool
	Status, BusyStatus, Failure, OtherRunning      string
	FailureAction                                  string
	Since, OtherSince                              time.Time
	Progress                                       float64
	Activity                                       func(string) InstanceActivity
}

type HomeUsage struct {
	CPUTotal, CPUGame, CPULauncher                   float64
	MemUsedMiB, MemGameMiB, MemTotalMiB, LauncherMiB int
	Ready                                            bool
}

type HomeActions struct {
	Select                                                                                          func(string)
	SelectAccount                                                                                   func(string)
	OpenLibrary, OpenDirectory, OpenDetails, AddAccount, ManageAccounts, Launch, Stop, New, ViewLog func()
	OpenRecent, LaunchRecent                                                                        func(HomeRecent)
	LoadIcon                                                                                        func(minecraft.Instance)
	LaunchInstance                                                                                  func(string)
	Recover                                                                                         func()
	Menu                                                                                            func(ui.Element)
}

type HomeState struct {
	switching    *ui.Signal[bool]
	query        *ui.Signal[string]
	target       *ui.Signal[int]
	shown        int
	searchEl     ui.Element
	switchGrid   ui.Element
	switchScroll *ui.ScrollState
}

func (p *HomeState) init() {
	if p.switching == nil {
		p.switching = ui.NewSignal(false)
		p.query = ui.NewSignal("")
		p.target = ui.NewSignal(-1)
		p.shown = -1
		p.switchScroll = ui.NewScrollState()
	}
}

func (p *HomeState) CloseSwitcher() {
	p.init()
	p.switching.Set(false)
	p.query.Set("")
	p.target.Set(-1)
	p.shown = -1
}

func (p *HomeState) CancelInteractions() {}

func (p *HomeState) View(data func() HomeData, actions HomeActions) {
	p.init()
	pad, gap := kit.Pad(), kit.Gap()
	ui.Watch(func() string {
		v := data().Current
		if v.Name == "" {
			return ""
		}
		return v.Key()
	}, func(key, _ string) {
		if key != "" && actions.LoadIcon != nil {
			actions.LoadIcon(ui.Untrack(data).Current)
		}
	})

	ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.MinWidth(0), s.MinHeight(0)).Children(func() {
		ui.Box().Style(s.Width(s.Fill), s.Padding(pad, pad, 0, pad), s.NoShrink(true)).Children(func() {
			ui.DynamicOn(func() struct {
				key, name, meta string
				icon            *ui.Bitmap
				open            bool
			} {
				d := data()
				v := d.Current
				name := v.Name
				if name == "" {
					name = locales.ChooseAnInstance()
				}
				return struct {
					key, name, meta string
					icon            *ui.Bitmap
					open            bool
				}{
					key:  v.Key(),
					name: name,
					meta: kit.MetaLine(v.GameVersion, v.Loader, v.SourceName),
					icon: d.Icons[v.Key()],
					open: p.switching.Get(),
				}
			}, func(h struct {
				key, name, meta string
				icon            *ui.Bitmap
				open            bool
			}) {
				kit.IdentityHeader(kit.Identity{Icon: h.icon, Name: h.name, Meta: h.meta, Switch: true, Open: h.open}, func() { p.toggle() }, func() {
					if ui.Untrack(data).Current.Name != "" {
						kit.IconButton(kit.Folder, false, actions.OpenDirectory).Label(locales.OpenInstanceFolder()).Tooltip(locales.OpenInstanceFolder())
						if actions.Menu != nil {
							target := ui.Box().Style(s.Width(32), s.Height(32), s.NoShrink(true))
							target.Children(func() { kit.ContextMenuButton(target, locales.MoreInstanceActions()) })
							actions.Menu(target)
						}
					}
				})
			})
		})
		ui.Column().Style(s.Grow(1), s.Width(s.Fill), s.MinHeight(0), s.Padding(gap, pad, gap, pad)).Children(func() {
			ui.Show(p.switching, func() {
				kit.Crossfade(ui.Column().Key("home-switch").Style(s.Width(s.Fill), s.Height(s.Fill), s.MinWidth(0), s.MinHeight(0))).Children(func() {
					p.switchPanel(data, actions)
				})
			}, func() {
				kit.Crossfade(ui.Column().Key("home-main").Style(s.Width(s.Fill), s.Height(s.Fill), s.MinWidth(0), s.MinHeight(0))).Children(func() {
					ui.ScrollView().Scrollbars(false).Style(s.Width(s.Fill), s.Height(s.Fill), s.MinHeight(0)).Children(func() {
						ui.Row().Style(s.Width(s.Fill), s.Wrap(true), s.Gap(kit.ColGap()), s.Align(s.Start)).Children(func() {
							ui.Column().Style(s.Grow(3), s.Basis(kit.W(240)), s.MinWidth(0), s.NoShrink(true)).Children(func() { p.recent(data, actions) })
							ui.Column().Style(
								s.Grow(2),
								s.Basis(func() s.Length {
									if kit.CompactWidth() {
										return s.Px(kit.W(200))
									}
									return s.Px(kit.W(220))
								}),
								s.MinWidth(0),
								s.MaxWidth(func() s.Length {
									if kit.CompactWidth() {
										return s.Px(kit.W(240))
									}
									return s.Px(kit.W(300))
								}),
								s.NoShrink(true), s.Gap(24),
							).Children(func() {
								ui.Column().Style(s.Width(s.Fill)).Children(func() { homeSimpleStatistics(data) })
								ui.Column().Style(s.Width(s.Fill)).Children(func() { homeUsage(func() HomeUsage { return data().Usage }) })
							})
						})
					})
				})
			})
		})
		p.footer(data, actions)
	})
}

func (p *HomeState) toggle() {
	p.init()
	next := !p.switching.Peek()
	p.switching.Set(next)
	p.query.Set("")
	p.target.Set(-1)
	p.shown = -1
	if next && p.searchEl.Valid() {
		p.searchEl.Focus()
	}
}

func (p *HomeState) switchPanel(data func() HomeData, actions HomeActions) {
	selectInstance := func(v minecraft.Instance, launch bool) {
		p.CloseSwitcher()
		if actions.Select != nil {
			actions.Select(v.Key())
		}
		if launch && actions.LaunchInstance != nil {
			actions.LaunchInstance(v.Key())
		}
	}
	matches := func() []minecraft.Instance {
		q := p.query.Get()
		var list []minecraft.Instance
		for _, instance := range data().Instances {
			if MatchInstance(instance, q) {
				list = append(list, instance)
			}
		}
		return list
	}
	ui.Watch(p.query.Get, func(q, prev string) {
		if q == prev {
			return
		}
		p.shown = -1
		if q == "" {
			p.target.Set(-1)
		} else {
			p.target.Set(0)
		}
		p.switchScroll.ScrollTo(0, 0)
	})
	choose := func() {
		m := ui.Untrack(matches)
		idx := p.target.Peek()
		if idx >= 0 && idx < len(m) {
			selectInstance(m[idx], false)
		}
	}
	ui.Row().Style(s.Width(s.Fill), s.Height(kit.ControlH()), s.Gap(8), s.NoShrink(true)).Children(func() {
		kit.SearchInput(p.query, locales.SearchInstances()).OnSubmit(choose).AutoFocus().Ref(&p.searchEl).Style(s.Grow(1), s.MaxWidth(320))
		ui.Spacer()
		kit.Ghost(locales.ManageInstance(), actions.OpenLibrary)
		kit.IconLabel(kit.Plus, locales.New(), actions.New)
	})
	ui.Shortcut(0, ui.KeyEscape, func() {
		if p.query.Peek() != "" {
			p.query.Set("")
			p.target.Set(-1)
			p.shown = -1
		} else {
			p.CloseSwitcher()
		}
	})
	colsForWidth := func(w float32) int {
		return max(1, int((w+8)/(kit.W(kit.TileMinWidth)+8)))
	}
	for _, move := range []struct {
		key ui.Key
		dx  int
		dy  int
	}{{ui.KeyLeft, -1, 0}, {ui.KeyRight, 1, 0}, {ui.KeyUp, 0, -1}, {ui.KeyDown, 0, 1}} {
		ui.Shortcut(0, move.key, func() {
			m := ui.Untrack(matches)
			if len(m) == 0 {
				return
			}
			cols := colsForWidth(p.switchGrid.LayoutBounds().W)
			delta := move.dx + move.dy*cols
			cur := p.target.Peek()
			if cur < 0 {
				p.target.Set(0)
			} else {
				p.target.Set(max(0, min(len(m)-1, cur+delta)))
			}
		})
	}
	ui.Shortcut(0, ui.KeyEnter, choose)

	ui.Show(func() bool { return len(matches()) == 0 }, func() {
		ui.Show(func() bool { return len(data().Instances) == 0 }, func() {
			kit.EmptyState(kit.Cube, locales.NoGameInstances(), locales.CreateAnInstanceOrImportAModpackToGetStarted(), func() {
				kit.Button(locales.New(), actions.New)
			})
		}, func() {
			kit.EmptyState(kit.Cube, locales.NoMatchingInstances(), locales.TryAnotherNameVersionOrLoader(), nil)
		})
	}, func() {
		// Scroll content extends far enough to retain the tile's bleed and focus ring.
		scroll := ui.ScrollView().Scrollbars(false).Ref(&p.switchGrid).TrackScroll(p.switchScroll).Style(
			s.Grow(1), s.AlignSelf(s.Stretch), s.MinHeight(0), s.Margin(12, -12, 0, -12), s.Padding(0, 4),
		) // uilint:ignore U05 C-SWITCH-7 requires 12px scroll bleed
		gridSize := scroll.Size()
		scroll.Children(func() {
			ui.Box().Style(
				s.Width(s.Fill), s.Padding(4, 0, kit.Gap(), 0), s.Gap(8),
				s.Columns(func() s.TrackList { return s.Repeat(colsForWidth(gridSize.Get().Width), s.Fr(1)) }),
			).Children(func() {
				ui.For(matches, func(v minecraft.Instance) string { return v.Key() }, func(v minecraft.Instance) {
					key := v.Key()
					if actions.LoadIcon != nil {
						actions.LoadIcon(v)
					}
					var tileBox ui.Element
					tileBox = ui.Box().Key(key).Style(s.Width(s.Fill), s.MinWidth(0), s.Height(kit.H(56, kit.Strong, kit.Caption))).Ref(&tileBox).Children(func() {
						ui.DynamicOn(func() struct {
							icon                     *ui.Bitmap
							current, running, target bool
							disabled                 bool
						} {
							d := data()
							activity := InstanceActivity{}
							if d.Activity != nil {
								activity = d.Activity(key)
							}
							t := p.target.Get()
							isTarget := false
							if t >= 0 {
								for i, item := range matches() {
									if i == t && item.Key() == key {
										isTarget = true
										break
									}
								}
							}
							return struct {
								icon                     *ui.Bitmap
								current, running, target bool
								disabled                 bool
							}{
								icon:     d.Icons[key],
								current:  key == d.Current.Key(),
								running:  activity.Running,
								target:   isTarget,
								disabled: d.Busy || activity.Active || !v.CanLaunch(),
							}
						}, func(ts struct {
							icon                     *ui.Bitmap
							current, running, target bool
							disabled                 bool
						}) {
							kit.Tile(kit.TileData{
								Icon: ts.icon, Title: v.Name, Subtitle: kit.MetaLine(v.GameVersion, v.Loader),
								Current: ts.current, Running: ts.running, Target: ts.target, Disabled: ts.disabled,
							}, func() { selectInstance(v, false) }, func() { selectInstance(v, true) }).Style(s.Width(s.Fill), s.MinWidth(0))
						})
					})
					ui.Watch(func() int { return p.target.Get() }, func(t, _ int) {
						if t < 0 || p.shown == t {
							return
						}
						m := ui.Untrack(matches)
						if t < len(m) && m[t].Key() == key {
							p.shown = t
							tileBox.ScrollIntoView(ui.ScrollIntoViewOptions{})
						}
					})
				})
			})
		})
	})
}

func (p *HomeState) footer(data func() HomeData, actions HomeActions) {
	ui.Row().Style(s.Width(s.Fill), s.Height(kit.H(64, kit.Strong, kit.Caption)), s.NoShrink(true), s.BorderColor(kit.LineSoft), s.Padding(0, kit.Pad()), s.Gap(8), s.Align(s.Center), s.BorderWidth(1, 0, 0, 0)).Children(func() {
		ui.Box().Style(s.Grow(1), s.MinWidth(0), s.Margin(0, 16, 0, 0)).Children(func() { homeStatus(data, actions) })
		characterTile(data, actions)
		ui.DynamicOn(func() struct {
			noInstance, canceling, finishing, running, launching, busy bool
		} {
			d := data()
			return struct {
				noInstance, canceling, finishing, running, launching, busy bool
			}{
				noInstance: d.Current.Name == "",
				canceling:  d.Canceling,
				finishing:  d.Finishing,
				running:    d.Running,
				launching:  d.Launching,
				busy:       d.Busy,
			}
		}, func(st struct {
			noInstance, canceling, finishing, running, launching, busy bool
		}) {
			label, icon, face, click := locales.LaunchGame(), kit.Play, kit.LaunchPrimary, actions.Launch
			disabled := st.busy
			switch {
			case st.noInstance:
				label, icon, click, disabled = locales.ChooseAnInstance(), kit.ChevronDown, func() { p.toggle() }, false
			case st.canceling:
				label, icon, face, click, disabled = locales.StopGame(), kit.Stop, kit.LaunchDanger, actions.Stop, true
			case st.finishing:
				label, icon, face, click, disabled = locales.CancelCommand(), kit.Close, kit.LaunchSecondary, actions.Stop, false
			case st.running:
				label, icon, face, click, disabled = locales.StopGame(), kit.Stop, kit.LaunchDanger, actions.Stop, false
			case st.launching:
				label, icon, face, click, disabled = locales.CancelLaunch(), kit.Close, kit.LaunchSecondary, actions.Stop, false
			}
			kit.LaunchButton(face, icon, label, click).Disabled(disabled)
		})
	})
}

func homeStatus(data func() HomeData, actions HomeActions) {
	status := ui.Row().Style(s.Width(s.Fill), s.Gap(8), s.Align(s.Center))
	statusSize := status.Size()
	info := ui.NewMemo(func() struct {
		state, detail string
		icon          *ui.SVG
		color         s.Color
		spinner, dot  bool
		showState     bool
	} {
		d := data()
		state, detail, icon, color := locales.LastPlayed(), relativePlayTime(d.Statistics.LastPlayed), kit.Clock, kit.Muted
		spinner, dot, lastPlayed := false, false, false
		if detail == "" {
			state = locales.NotPlayedYet()
		}
		switch {
		case d.Current.Name == "":
			state, detail, icon = locales.NoInstanceSelected(), "", kit.Cube
		case d.Canceling:
			state, detail, spinner, color = locales.Stopping(), locales.WaitingForTheGameToExit(), true, kit.Accent
		case d.Finishing:
			state, detail, spinner, color = locales.RunningPostExitCommands(), d.Status, true, kit.Accent
		case d.Running:
			state, detail, dot, color = locales.Running2(), locales.RunningFor()+" "+elapsed(d.Since), true, kit.Green
		case d.Launching:
			state, detail, spinner, color = locales.Launching(), d.Status, true, kit.Accent
		case d.Busy:
			state, detail, spinner = d.BusyStatus, locales.ReadyToLaunchWhenTheCurrentTaskFinishes(), true
			if state == "" {
				state = locales.WaitingForOtherTasks()
			}
		case d.Failure != "":
			state, detail, dot, color = locales.LaunchFailed(), d.Failure, true, kit.Red
		case d.OtherRunning != "":
			state, detail, dot, color = d.OtherRunning+" "+locales.Running3(), elapsed(d.OtherSince), true, kit.Green
		default:
			lastPlayed = detail != ""
		}
		width := statusSize.Get().Width
		showState := !lastPlayed || width >= 16+8+kit.TextWidth(state, kit.Strong)+8+kit.TextWidth(detail, kit.Caption)
		return struct {
			state, detail string
			icon          *ui.SVG
			color         s.Color
			spinner, dot  bool
			showState     bool
		}{state: state, detail: detail, icon: icon, color: color, spinner: spinner, dot: dot, showState: showState}
	})

	status.Children(func() {
		ui.Box().Style(s.Width(16), s.Height(16), s.NoShrink(true), s.Align(s.Center), s.Justify(s.Center)).Children(func() {
			ui.DynamicOn(func() struct {
				spinner, dot bool
				icon         *ui.SVG
				color        s.Color
			} {
				v := info.Get()
				return struct {
					spinner, dot bool
					icon         *ui.SVG
					color        s.Color
				}{spinner: v.spinner, dot: v.dot, icon: v.icon, color: v.color}
			}, func(v struct {
				spinner, dot bool
				icon         *ui.SVG
				color        s.Color
			}) {
				if v.spinner {
					ui.Spinner().Key("status-spinner").Style(s.Width(16), s.Height(16), s.TextColor(v.color))
				} else if v.dot {
					kit.StatusDot(v.color)
				} else {
					ui.Icon(v.icon).Style(s.FontSize(16), s.TextColor(v.color))
				}
			})
		})
		ui.Row().Style(s.Grow(1), s.MinWidth(0), s.Gap(8), s.Align(s.Center)).Children(func() {
			ui.Show(func() bool { return info.Get().showState }, func() {
				kit.Line(func() string { return info.Get().state }, kit.Strong).Key("state").Style(s.Shrink(1)).ContentTransition(kit.ValueMotion)
			})
			ui.Show(func() bool { return info.Get().detail != "" }, func() {
				kit.Line(func() string { return info.Get().detail }, kit.Caption).Key("detail").Style(s.Shrink(1)).ContentTransition(kit.ValueMotion)
			})
			ui.Show(func() bool {
				d := data()
				return d.Launching && !d.Running && !d.Finishing && !d.Canceling
			}, func() {
				kit.Progress(func() float64 { return data().Progress }).Style(
					s.Position(s.Absolute), s.Left(0), s.Bottom(-8), s.Width(kit.W(240)), s.MaxWidth(s.Percent(100)), s.Height(4),
				)
			})
		})
		ui.Show(func() bool {
			d := data()
			return d.Failure != "" && !d.Launching && !d.Busy
		}, func() {
			ui.DynamicOn(func() string {
				d := data()
				if d.FailureAction != "" && actions.Recover != nil {
					return d.FailureAction
				}
				return "log"
			}, func(mode string) {
				if mode != "log" {
					label := locales.Repair()
					if mode == "login" {
						label = locales.SignInAgain()
					}
					kit.Ghost(label, actions.Recover).Style(s.Height(kit.TabH()))
				} else {
					kit.Ghost(locales.ViewLogs(), actions.ViewLog).Style(s.Height(kit.TabH()))
				}
			})
		})
	})
}

func characterTile(data func() HomeData, actions HomeActions) {
	c := ui.Current()
	winSize := c.Size()
	compact := func() bool {
		return winSize.Get().Width < kit.W(176)+kit.W(160)+2*kit.Pad()+240
	}
	el := kit.RowButton("", false, nil).Style(
		s.Width(func() s.Length {
			if compact() {
				return s.Px(40)
			}
			return s.Px(kit.W(176))
		}),
		s.Height(kit.H(40, kit.Strong, kit.Caption)), s.NoShrink(true), s.Radius(kit.RadiusM),
		s.Padding(func() s.Edges {
			if compact() {
				return s.Pad(0)
			}
			return s.Pad(0, 8)
		}),
		s.Justify(func() s.Alignment {
			if compact() {
				return s.Center
			}
			return s.Start
		}),
		s.Gap(8), s.BorderWidth(1), s.BorderColor(kit.LineColor),
	).Label(locales.ChooseAccount()).Tooltip(func() string {
		if compact() {
			return data().Account.Name
		}
		return ""
	})
	el.Children(func() {
		ui.Show(func() bool { return data().Account.ID == "" }, func() {
			ui.Box().Style(s.Width(28), s.Height(28), s.NoShrink(true), s.Radius(kit.RadiusS), s.Align(s.Center), s.Justify(s.Center), s.Background(kit.AccentSoft)).Children(func() {
				ui.Icon(kit.User).Style(s.FontSize(16), s.TextColor(kit.AccentText))
			})
		}, func() {
			ui.DynamicOn(func() struct {
				avatar  *ui.Bitmap
				initial string
			} {
				d := data()
				return struct {
					avatar  *ui.Bitmap
					initial string
				}{avatar: d.Avatar, initial: d.Account.Initial()}
			}, func(a struct {
				avatar  *ui.Bitmap
				initial string
			}) {
				kit.PlayerAvatar(a.avatar, a.initial, 28)
			})
		})
		ui.Show(func() bool { return !compact() }, func() {
			ui.Column().Style(s.Grow(1), s.MinWidth(0)).Children(func() {
				kit.Line(func() string {
					if name := data().Account.Name; name != "" {
						return name
					}
					return locales.AddAccount()
				}, kit.Strong).ContentTransition(kit.ValueMotion)
				ui.Show(func() bool { return data().Account.ID != "" }, func() {
					kit.Line(func() string { return data().Account.Label() }, kit.Caption)
				})
			})
			ui.Icon(kit.UpDown).Style(s.FontSize(16), s.TextColor(kit.Muted))
		})
	})
	kit.AccountMenu(el, func() []kit.AccountItem { return data().Accounts }, actions.SelectAccount, actions.AddAccount, actions.ManageAccounts)
}

type HomeRecent struct {
	Instance                    minecraft.Instance
	Name, Detail, Path, Address string
	Played                      time.Time
}

type HomeStatistics struct {
	Days                                 [7]float64
	DayLaunches                          [7]int
	Activity                             [24]float64
	Packs                                []HomePackStatistics
	Launches                             int
	LastPlayed                           time.Time
	Running                              string
	CPU                                  float64
	CPUReady                             bool
	MemoryUsed, MemoryTotal, LauncherMiB int
}

type HomePackStatistics struct {
	Key, Name     string
	Days          [7]float64
	LaunchesByDay [7]int
	Total         float64
	Launches      int
}

func (p *HomeState) recent(data func() HomeData, actions HomeActions) {
	kit.SectionHeader(locales.RecentlyPlayed(), func() { kit.Ghost(locales.All2(), actions.OpenLibrary).Style(s.Height(kit.TabH())) })
	ui.Show(func() bool { return len(data().Recent) == 0 }, func() {
		ui.Show(func() bool { return data().Loading }, func() {
			kit.Loading()
		}, func() {
			kit.EmptyState(kit.Clock, locales.NoPlayHistory(), "", func() { kit.Button(locales.OpenLibrary(), actions.OpenLibrary) })
		})
	}, func() {
		// Keep the list height stable while the window is resized; the page scroll
		// carries any rows that do not fit in the current viewport.
		ui.Column().Style(s.Width(s.Fill), s.NoShrink(true), s.Margin(4, -8, 0, -8)).Children(func() {
			ui.Column().Style(s.Width(s.Fill)).Children(func() {
				ui.For(func() []HomeRecent {
					r := data().Recent
					return r[:min(6, len(r))]
				}, func(r HomeRecent) string {
					return r.Instance.Key() + r.Path + r.Address
				}, func(recent HomeRecent) {
					row := kit.RowButton(recent.Name, false, func() {
						if actions.OpenRecent != nil {
							actions.OpenRecent(recent)
						}
					}).Style(s.Height(kit.RowDoubleH()), s.Padding(0, 8), s.Gap(12), s.Radius(kit.RadiusM))
					hovered := ui.NewSignal(false)
					row.OnHover(hovered.Set)
					row.Children(func() {
						icon := kit.Folder
						if recent.Address != "" {
							icon = kit.Grid
						}
						kit.IconBadge(icon, 32)
						ui.Column().Style(s.Grow(1), s.MinWidth(0)).Children(func() {
							kit.Line(recent.Name, kit.Strong)
							ui.Row().Style(s.Gap(4), s.Align(s.Center)).Children(func() {
								ui.DynamicOn(func() *ui.Bitmap { return data().Icons[recent.Instance.Key()] }, func(bmp *ui.Bitmap) {
									kit.InstanceIcon(bmp, 12)
								})
								kit.Line(kit.MetaLine(recent.Instance.Name, recent.Detail), kit.Caption)
							})
						})
						ui.Box().Style(s.Width(kit.W(72)), s.NoShrink(true), s.Align(s.End)).Children(func() {
							ui.Show(func() bool {
								d := data()
								return (hovered.Get() || row.FocusVisible()) && !d.Launching && !d.Running
							}, func() {
								kit.QuickAction(false, locales.LaunchGame(), func() {
									if actions.LaunchRecent != nil {
										actions.LaunchRecent(recent)
									}
								}).Disabled(func() bool { return data().Busy })
							}, func() {
								kit.Line(relativePlayTime(recent.Played), kit.Caption).Style(s.TextAlign(s.End))
							})
						})
					})
				})
			})
		})
	})
}

func homeSimpleStatistics(data func() HomeData) {
	c := ui.Current()
	winSize := c.Size()
	stats := ui.NewMemo(func() struct {
		days             [7]float64
		launches         int
		total, scalePeak float64
		label            string
	} {
		days, _, launches := playSummary(data().Statistics)
		var total, peak float64
		for _, value := range days {
			total += value
			peak = max(peak, value)
		}
		scalePeak := max(1, math.Ceil(peak/3600/4)) * 4 * 3600
		return struct {
			days             [7]float64
			launches         int
			total, scalePeak float64
			label            string
		}{days: days, launches: launches, total: total, scalePeak: scalePeak, label: fmt.Sprintf("%.0fh", scalePeak/3600)}
	})
	kit.SectionHeader(locales.Last7Days(), func() {
		kit.Label(func() string { return fmt.Sprintf(locales.Launches(), stats.Get().launches) }, kit.Caption).Style(s.SingleLine(true), s.NoShrink(true))
	})
	ui.Row().Style(s.Gap(8), s.Align(s.Baseline), s.Margin(4, 0, 16, 0)).Children(func() {
		kit.Label(func() string { return playDuration(stats.Get().total) }, kit.Heading).Style(s.SingleLine(true), s.NoShrink(true)).ContentTransition(kit.NumberMotion)
	})
	height := func() float32 {
		return max(48, min(72, 48+(winSize.Get().Height-480)*0.1))
	}
	today := time.Now()
	ui.Row().Style(s.Width(s.Fill), s.Gap(6), s.Align(s.Start)).Children(func() {
		ui.Box().Style(
			s.Width(func() s.Length { return s.Px(kit.TextWidth(stats.Get().label, kit.Caption)) }),
			s.Height(func() s.Length { return s.Px(height()) }),
			s.NoShrink(true),
		).Children(func() {
			kit.Label(func() string { return stats.Get().label }, kit.Caption).Style(
				s.Position(s.Absolute), s.Right(0), s.Top(-kit.LinePx(kit.Caption)/2), s.SingleLine(true),
			)
			kit.Label("0h", kit.Caption).Style(
				s.Position(s.Absolute), s.Right(0),
				s.Top(func() s.Length { return s.Px(height() - kit.LinePx(kit.Caption)/2) }),
				s.SingleLine(true),
			)
		})
		ui.Box().Style(s.Grow(1), s.MinWidth(0)).Children(func() {
			ui.Box().Style(s.Position(s.Absolute), s.Left(0), s.Right(0), s.Top(0), s.Height(1), s.Background(kit.LineSoft)).PassThrough(true)
			ui.Box().Style(
				s.Position(s.Absolute), s.Left(0), s.Right(0),
				s.Top(func() s.Length { return s.Px(height()) }),
				s.Height(1), s.Background(kit.LineSoft),
			).PassThrough(true)
			ui.Row().Style(s.Width(s.Fill), s.Gap(8)).Children(func() {
				for i := range 7 {
					ui.Column().Key(i).Style(s.Grow(1), s.Basis(0), s.MinWidth(0), s.Gap(4), s.Align(s.Center)).Children(func() {
						ui.Box().Style(
							s.Width(s.Fill),
							s.Height(func() s.Length { return s.Px(height()) }),
						).Tooltip(func() string { return playDuration(stats.Get().days[i]) }).Children(func() {
							ui.Box().Style(
								s.Position(s.Absolute), s.Left(0), s.Right(0), s.Bottom(0),
								s.Height(func() s.Length {
									v, p := stats.Get().days[i], stats.Get().scalePeak
									if v > 0 && p > 0 {
										return s.Px(max(4, height()*float32(v/p)))
									}
									return s.Px(2)
								}),
								s.Background(func() s.Color {
									if stats.Get().days[i] > 0 && stats.Get().scalePeak > 0 {
										if i == 6 {
											return kit.Accent
										}
										return kit.ChartMuted
									}
									return kit.LineColor
								}),
								ui.Animate(&ui.Transition{Animation: kit.MotionFast, Height: true, Colors: true}),
								s.Radius(3, 3, 0, 0),
							)
						})
						day := today.AddDate(0, 0, i-6).Weekday()
						label := []func() string{locales.Sun, locales.Mon, locales.Tue, locales.Wed, locales.Thu, locales.Fri, locales.Sat}[day]
						color := kit.Muted
						if i == 6 {
							label, color = locales.TodayCompact, kit.AccentText
						}
						kit.Label(label(), kit.Caption).Style(s.SingleLine(true), s.NoShrink(true), s.TextColor(color))
					})
				}
			})
		})
	})
}

func elapsed(at time.Time) string {
	if at.IsZero() {
		return "00:00:00"
	}
	seconds := max(0, int(time.Since(at).Seconds()))
	return fmt.Sprintf("%02d:%02d:%02d", seconds/3600, seconds/60%60, seconds%60)
}

func relativePlayTime(at time.Time) string {
	if at.IsZero() {
		return ""
	}
	now := time.Now()
	at = at.Local()
	today := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, now.Location())
	if !at.Before(today) {
		return locales.Today() + " " + at.Format("15:04")
	}
	if !at.Before(today.AddDate(0, 0, -1)) {
		return locales.Yesterday() + " " + at.Format("15:04")
	}
	if at.Year() != now.Year() {
		return at.Format("2006-01-02")
	}
	return at.Format("01-02 15:04")
}
