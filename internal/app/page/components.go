package page

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/UruhaLushia/tomori/internal/kit"
	"github.com/UruhaLushia/tomori/internal/minecraft"
	"github.com/UruhaLushia/tomori/internal/modpack"
	"github.com/UruhaLushia/tomori/locales"
)

type ComponentsData struct {
	Open, Loading, Saving  bool
	Key, Name, Game, Error string
	Current                minecraft.InstanceComponents
	Versions               []minecraft.VersionSummary
	Loaders                LoaderCatalogData
}

type ComponentsActions struct {
	Close, Retry, Manifest func()
	Loaders                func(string, string)
	Save                   func(string, modpack.Loader)
}

type Components struct {
	initialized bool
	gameFilter  InstallDialog
	editor      InstallDialog
}

func (p *Components) Reset() {
	p.initialized = false
	p.gameFilter.reset()
	p.editor.reset()
}

func (p *Components) View(data func() *ComponentsData, actions ComponentsActions) {
	p.gameFilter.init()
	p.editor.init()
	open := dialogOpen(func() bool { return data().Open }, actions.Close)
	gameSig, _ := bindReader(func() string { return data().Game }, func(v string) { data().Game = v }, nil)

	ui.Watch(open.Get, func(isOpen, _ bool) {
		if !isOpen {
			p.initialized = false
		}
	})

	ui.Watch(func() bool {
		d := data()
		return d.Open && !d.Loading && d.Current.Game != ""
	}, func(ready, _ bool) {
		if !ready || p.initialized {
			return
		}
		p.initialized = true
		d := ui.Untrack(data)
		p.editor.loader.Set(d.Current.Loader)
		p.editor.loaderVersion.Set(d.Current.LoaderVersion)
		if d.Current.Reason == "" && actions.Loaders != nil {
			actions.Loaders(d.Game, d.Current.Loader)
		}
	})

	ui.Watch(gameSig.Get, func(game, _ string) {
		p.editor.version.Set(game)
		if len(p.editor.filtered) == 0 {
			p.editor.filtered = []minecraft.VersionSummary{{ID: game}}
		} else {
			p.editor.filtered[0].ID = game
		}
	})

	ui.Watch(func() struct {
		n    int
		kind string
	} {
		d := data().Loaders
		return struct {
			n    int
			kind string
		}{len(d.Versions), d.Kind}
	}, func(st, _ struct {
		n    int
		kind string
	}) {
		d := ui.Untrack(data).Loaders
		if p.editor.loader.Peek() != "" && st.kind == p.editor.loader.Peek() && len(d.Versions) > 0 && p.editor.loaderVersion.Peek() == "" {
			p.editor.loaderVersion.Set(d.Versions[0].ID)
		}
	})

	kit.Dialog(open, kit.DialogS, func(_, panel ui.Element) {
		panel.Key("instance-components")
		panel.Children(func() {
			kit.DialogHeader(locales.InstanceComponents(), actions.Close)
			kit.Line(func() string { return data().Name }, kit.Body).Style(s.TextColor(kit.Muted))
			ui.Show(func() bool { return data().Loading }, func() {
				ui.Row().Style(s.Width(s.Fill), s.Height(120), s.Align(s.Center), s.Justify(s.Center)).Children(func() { ui.Spinner() })
			}, func() {
				ui.Show(func() bool { return len(data().Current.Items) > 0 }, func() {
					ui.ScrollView().Scrollbars(false).Style(
						s.Width(s.Fill),
						s.Height(func() s.Length { return s.Px(float32(min(len(data().Current.Items), 5)) * kit.RowSingleH()) }),
					).Children(func() {
						ui.Column().Style(s.Width(s.Fill), s.NoShrink(true), s.Padding(0, kit.ScrollbarGutter, 0, 0)).Children(func() {
							ui.Dynamic(func() {
								for i, component := range data().Current.Items {
									if i > 0 {
										kit.Divider()
									}
									ui.Row().Style(s.Width(s.Fill), s.Padding(12, 0), s.Gap(12), s.Align(s.Center)).Children(func() {
										kit.Line(component.Name, kit.Body).Style(s.Grow(1))
										if component.Disabled {
											kit.Pill(locales.Disabled2(), kit.Dim)
										}
										kit.Line(component.Version, kit.Body).Style(s.TextColor(kit.Muted))
									})
								}
							})
						})
					})
				})
				ui.DynamicOn(func() struct {
					reason, game string
				} {
					d := data()
					return struct{ reason, game string }{d.Current.Reason, d.Current.Game}
				}, func(st struct{ reason, game string }) {
					if st.reason != "" {
						kit.ErrorText(st.reason)
						return
					}
					if st.game == "" {
						return
					}
					kit.Divider()
					p.gameInput(gameSig, data, actions)
					p.editor.loaderInput(func() InstancesData {
						d := data()
						return InstancesData{Loaders: d.Loaders, Busy: d.Saving}
					}, InstancesActions{Loaders: actions.Loaders})
					kit.Label(locales.InstalledModsMayNoLongerBeCompatibleAfterChangingTheGameVersionOrLoader(), kit.Body).Style(s.TextColor(kit.Muted), s.NoWrap(false))
				})
				ui.Show(func() bool { return data().Error != "" }, func() {
					kit.ErrorText(func() string { return data().Error })
					ui.Show(func() bool { return data().Current.Game == "" }, func() {
						kit.Button(locales.Retry(), actions.Retry)
					})
				})
				ui.Show(func() bool {
					d := data()
					return d.Current.Game != "" && d.Current.Reason == ""
				}, func() {
					kit.DialogFooter(func() {
						ui.Show(func() bool { return data().Saving }, func() {
							ui.Spinner()
							kit.Label(locales.PreparingComponents(), kit.Body).Style(s.TextColor(kit.Muted))
						})
						ui.Spacer()
						kit.Primary(locales.ApplyChanges(), func() {
							actions.Save(gameSig.Peek(), modpack.Loader{ID: p.editor.loader.Peek(), Version: p.editor.loaderVersion.Peek()})
						}).Disabled(func() bool {
							d := data()
							g := gameSig.Get()
							l := p.editor.loader.Get()
							lv := p.editor.loaderVersion.Get()
							changed := g != d.Current.Game || l != d.Current.Loader || l != "" && lv != d.Current.LoaderVersion
							return d.Saving || !changed || !p.editor.loaderReady(d.Loaders, g)
						})
					})
				})
			})
		})
	})
}

func (p *Components) gameInput(gameSig *ui.Signal[string], data func() *ComponentsData, actions ComponentsActions) {
	ui.Row().Style(s.Width(s.Fill), s.Gap(12), s.Align(s.Center)).Children(func() {
		kit.Label(locales.GameVersion(), kit.Body).Style(s.TextColor(kit.Muted))
		input := kit.SelectBase(gameSig)
		kit.SelectTrigger(input.Trigger, input.Open).Key("component-game").
			Style(s.Grow(1), s.MinWidth(0)).
			Disabled(func() bool { return data().Saving }).
			Label(locales.SelectGameVersion()).
			OnChange(func() {
				g := gameSig.Peek()
				ui.Untrack(data).Game = g
				p.editor.loaderVersion.Set("")
				if actions.Loaders != nil {
					actions.Loaders(g, p.editor.loader.Peek())
				}
			}).Children(func() {
			kit.Line(gameSig, kit.Body).Style(s.Grow(1))
			ui.Icon(kit.ChevronRight).Style(s.FontSize(12), s.TextColor(kit.Muted), s.Rotate(90))
		})
		input.Popup(func(panel ui.Element) {
			filteredFn := func() []minecraft.VersionSummary {
				return p.gameFilter.filterVersions(data().Versions)
			}
			kit.PopupPanel(panel, 320, input.Trigger)
			kit.SearchInput(p.gameFilter.query, locales.SearchVersions())
			ui.Show(func() bool { return len(data().Versions) == 0 }, func() {
				kit.Button(locales.LoadVersionList(), actions.Manifest)
			})
			ui.List(filteredFn, func(v minecraft.VersionSummary) string { return v.ID }, func(v minecraft.VersionSummary, _ ui.ListRow) {
				kit.MenuItem(input.Item(v.ID), v.ID)
			}).Style(
				s.Width(s.Fill), s.Padding(0, kit.ScrollbarGutter, 0, 0),
				s.Height(func() s.Length { return s.Px(min(240, float32(len(filteredFn())*34))) }),
			).Scrollbars(false)
		})
	})
}
