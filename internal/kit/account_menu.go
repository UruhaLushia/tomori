package kit

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/UruhaLushia/tomori/locales"
)

type AccountItem struct {
	ID, Name, Kind string
	Avatar         *ui.Bitmap
	Initial        string
	Current        bool
}

func AccountMenu[I ui.ListValue[AccountItem]](trigger ui.Element, items I, onSelect func(string), onAdd, onManage func()) {
	open := ui.NewSignal(false)
	trigger.Role(ui.RoleMenuButton).Style(
		s.When(open, s.Background(Press), s.Hover(s.Background(Press))),
	).OnClick(func() {
		open.Set(!open.Peek())
	})
	closeMenu := func(run func()) {
		open.Set(false)
		trigger.Focus()
		if run != nil {
			run()
		}
	}
	winSize := ui.Current().Size()
	ui.PopoverBase(trigger, open, func(panel ui.Element) {
		contentHeight := func() float32 {
			list := readList[AccountItem](items)
			h := float32(len(list))*H(40, Strong, Caption) + 2*ControlH() + 8
			if len(list) > 0 {
				h += 9
			}
			return h
		}
		PopupPanel(panel, max(trigger.Bounds().W, W(240)), trigger).Style(
			s.MinWidth(0),
			s.MaxWidth(func() s.Length {
				w := winSize.Get().Width
				return s.Px(min(max(W(160), max(trigger.Bounds().W, W(240))), min(W(320), max(0, w-16))))
			}),
			s.Height(func() s.Length {
				h := winSize.Get().Height
				return s.Px(min(contentHeight(), max(0, min(360, h-16))))
			}),
			s.MaxHeight(func() s.Length {
				h := winSize.Get().Height
				return s.Px(max(0, min(360, h-16)))
			}),
		)
		panel.Role(ui.RoleMenu).FocusGroup(ui.Vertical)
		ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill)).Children(func() {
			ui.Show(func() bool { return len(readList[AccountItem](items)) > 0 }, func() {
				ui.ScrollView().Scrollbars(false).Style(s.Grow(1), s.Width(s.Fill), s.MinHeight(0)).Children(func() {
					ui.Column().Style(s.Width(s.Fill)).Children(func() {
						ui.For(items, func(it AccountItem) string { return it.ID }, func(item AccountItem) {
							row := RowButton(item.Name, item.Current, func() {
								closeMenu(func() {
									if !item.Current && onSelect != nil {
										onSelect(item.ID)
									}
								})
							}).Role(ui.RoleMenuItem).Style(
								s.Width(s.Fill), s.Height(H(40, Strong, Caption)),
								s.Padding(0, 8), s.Gap(8), s.Radius(RadiusM),
							)
							if item.Current {
								row.AutoFocus()
							}
							row.Children(func() {
								PlayerAvatar(item.Avatar, item.Initial, 28)
								ui.Column().Style(s.Grow(1), s.MinWidth(0)).Children(func() {
									color := Text
									if item.Current {
										color = AccentText
									}
									Line(item.Name, Strong).Style(s.TextColor(color))
									Line(item.Kind, Caption)
								})
								ui.Box().Style(s.Width(16), s.Height(16), s.NoShrink(true), s.Align(s.Center), s.Justify(s.Center)).Children(func() {
									if item.Current {
										ui.Icon(Check).Style(s.FontSize(16), s.TextColor(AccentText))
									}
								})
							})
						})
					})
				})
				Divider().Style(s.Margin(4, 8), s.NoShrink(true))
			})
			for i, action := range []struct {
				label string
				icon  *ui.SVG
				run   func()
			}{{locales.AddAccount(), Plus, onAdd}, {locales.ManageAccounts(), Sliders, onManage}} {
				row := RowButton(action.label, false, func() { closeMenu(action.run) }).Key(action.label).Role(ui.RoleMenuItem).Style(
					s.Width(s.Fill), s.Height(ControlH()), s.Padding(0, 8), s.Gap(8),
					s.Radius(RadiusM), s.Justify(s.Start), s.NoShrink(true),
				).Disabled(action.run == nil)
				if i == 0 && len(ui.Untrack(func() []AccountItem { return readList[AccountItem](items) })) == 0 {
					row.AutoFocus()
				}
				row.Children(func() {
					ui.Icon(action.icon).Style(s.FontSize(16), s.TextColor(Muted))
					Line(action.label, Body)
				})
			}
		})
	}, ui.Placement{Offset: 4, EdgeMargin: 8})
}
