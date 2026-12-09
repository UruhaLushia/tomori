package page

import (
	"fmt"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/UruhaLushia/tomori/internal/instancecontent"
	"github.com/UruhaLushia/tomori/internal/kit"
	"github.com/UruhaLushia/tomori/internal/serverstatus"
	"github.com/UruhaLushia/tomori/locales"
)

type ServerResult struct {
	Value         serverstatus.Status
	Icon          *ui.Bitmap
	MemberIcons   map[string]*ui.Bitmap
	Done, Loading bool
	Error         string
}

type ServersData struct {
	Key, Root, Error       string
	Loading, Ready, Locked bool
	Protocol               int
	List                   instancecontent.ServerList
	Status                 map[int]ServerResult
	Edit                   ServerEditData
}

type ServerEditData struct {
	Open, Busy, Remove, New bool
	Name, Address, Error    string
	Textures                int
}

type ServersActions struct {
	Refresh func()
	Query   func(int)
	Members func(int)
	Edit    func(int, bool)
}

type serverListItem struct {
	key   string
	index int
	entry instancecontent.Server
}

func (p *Instances) servers(data func() *ServersData, actions ServersActions) {
	p.init()
	c := ui.Current()
	kit.Toolbar(func() {
		kit.Label(func() string {
			n := 0
			if d := data(); d != nil {
				n = len(d.List.Entries)
			}
			return fmt.Sprintf(locales.Servers2(), n)
		}, kit.Caption).Style(s.Grow(1))
		kit.IconButton(kit.Refresh, false, actions.Refresh).Label(locales.RefreshServers()).Tooltip(locales.Refresh()).
			Disabled(func() bool { d := data(); return d == nil || d.Loading || d.Edit.Open })
		kit.IconLabel(kit.Plus, locales.Add(), func() {
			if actions.Edit != nil {
				actions.Edit(-1, false)
			}
		}).Label(locales.AddServer()).Disabled(func() bool { d := data(); return d == nil || d.Locked || !d.Ready })
	})
	ui.Show(func() bool { d := data(); return d != nil && d.Error != "" }, func() {
		kit.ErrorText(func() string {
			if d := data(); d != nil {
				return d.Error
			}
			return ""
		}).Style(s.MaxLines(3), s.Ellipsis("…"))
	})
	ui.DynamicOn(func() int {
		d := data()
		if d == nil || d.Loading {
			return 0
		}
		if len(d.List.Entries) == 0 {
			return 1
		}
		return 2
	}, func(state int) {
		switch state {
		case 0:
			kit.Loading()
		case 1:
			kit.EmptyState(nil, locales.NoServers(), "", nil)
		default:
			items := func() []serverListItem {
				d := data()
				if d == nil {
					return nil
				}
				out := make([]serverListItem, len(d.List.Entries))
				for i, entry := range d.List.Entries {
					out[i] = serverListItem{
						key:   fmt.Sprintf("%x:%d", d.List.Revision[:8], i),
						index: i,
						entry: entry,
					}
				}
				return out
			}
			kit.PresenceMotion(ui.List(items, func(it serverListItem) string { return it.key }, func(it serverListItem, _ ui.ListRow) {
				i, entry := it.index, it.entry
				result := func() ServerResult {
					if d := data(); d != nil {
						return d.Status[i]
					}
					return ServerResult{}
				}
				locked := func() bool { d := data(); return d == nil || d.Locked || !d.Ready }
				mismatch := func() bool {
					d := data()
					r := result()
					return d != nil && r.Done && r.Error == "" && !r.Value.Compatible(d.Protocol)
				}
				panel := kit.RowButton(entry.Name, false, func() {
					r := ui.Untrack(result)
					if r.Done && r.Error == "" && actions.Members != nil {
						actions.Members(i)
					}
				}).Style(s.Width(s.Fill), s.Height(kit.RowDoubleH()), s.Padding(0, 8), s.Gap(12), s.Radius(kit.RadiusM))
				hovered := ui.NewSignal(false)
				panel.OnHover(hovered.Set)
				inView := panel.InView(ui.InViewOptions{})
				ui.Watch(func() bool {
					r := result()
					return inView.Get() && !r.Done && !r.Loading && actions.Query != nil
				}, func(want, _ bool) {
					if want {
						actions.Query(i)
					}
				})
				panel.Children(func() {
					ui.Box().Style(s.Width(32), s.Height(32), s.NoShrink(true)).Children(func() {
						ui.DynamicOn(func() *ui.Bitmap { return result().Icon }, func(icon *ui.Bitmap) {
							kit.ProjectIcon(icon, 32)
						})
						ui.Show(func() bool { r := result(); return r.Done && r.Error == "" }, func() {
							ui.Box().Style(s.Position(s.Absolute), s.Right(0), s.Bottom(0), s.Width(8), s.Height(8), s.Radius(kit.RadiusFull), s.Background(kit.Green))
						})
					})
					ui.Column().Style(s.Grow(1), s.MinWidth(0)).Children(func() {
						kit.Line(entry.Name, kit.Strong)
						kit.Line(func() string {
							r := result()
							if r.Value.Description != "" {
								return r.Value.Description
							}
							if !r.Done {
								return locales.Searching()
							}
							if r.Error != "" {
								return locales.Offline()
							}
							return ""
						}, kit.Caption).Style(s.MaxLines(1), s.Ellipsis("…"))
					})
					ui.Row().Style(s.Width(kit.W(104)), s.NoShrink(true), s.Gap(8), s.Align(s.Center), s.Justify(s.End)).Children(func() {
						ui.Show(func() bool { return hovered.Get() || panel.FocusVisible() }, func() {
							kit.ContextMenuButton(panel, locales.ServerActions())
						}, func() {
							ui.Show(func() bool { r := result(); return !r.Done }, func() {
								kit.Line(locales.Searching(), kit.Caption)
							}, func() {
								ui.Show(func() bool { return result().Error != "" }, func() {
									kit.Line(locales.Offline(), kit.Caption)
								}, func() {
									ui.Column().Style(s.Align(s.End)).Children(func() {
										kit.Line(func() string {
											if mismatch() {
												return locales.IncompatibleVersion()
											}
											return fmt.Sprintf("%d ms", result().Value.Latency.Milliseconds())
										}, kit.Caption).Style(s.TextColor(func() s.Color {
											if mismatch() {
												return kit.Red
											}
											return kit.Muted
										}))
										kit.Line(func() string { return result().Value.Players() }, kit.Caption)
									})
								})
							})
						})
					})
				})
				kit.ContextMenu(panel, func(menu *kit.ContextActions) {
					isLocked := ui.Untrack(locked)
					menu.Item("edit", locales.Edit(), isLocked, func() { actions.Edit(i, false) })
					menu.Item("copy", locales.CopyAddress(), false, func() { c.WriteClipboard(entry.Address) })
					menu.Separator()
					menu.Item("delete", locales.Delete(), isLocked, func() { actions.Edit(i, true) }, kit.DangerTone)
				})
			}).Key("server-results").Style(s.Grow(1), s.Width(s.Fill), s.Padding(0, kit.ScrollbarGutter, 0, 0)).Scrollbars(false))
		}
	})
}
