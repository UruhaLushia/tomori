package page

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/UruhaLushia/tomori/internal/instancecontent"
	"github.com/UruhaLushia/tomori/internal/kit"
	"github.com/UruhaLushia/tomori/internal/serverstatus"
	"github.com/UruhaLushia/tomori/locales"
)

func (p *Instances) serverMembersDialog(data func() *ServersData) {
	p.init()
	current := func() (entry instancecontent.Server, result ServerResult, ok bool) {
		d := data()
		idx := p.serverMembers.Get()
		if d == nil || idx < 0 || idx >= len(d.List.Entries) {
			return entry, result, false
		}
		res := d.Status[idx]
		if !res.Done || res.Error != "" {
			return entry, result, false
		}
		return d.List.Entries[idx], res, true
	}
	ui.Watch(func() bool {
		if !p.serverMembersOpen.Get() {
			return false
		}
		_, _, ok := current()
		return ok
	}, func(valid, _ bool) {
		if !valid && p.serverMembersOpen.Peek() {
			p.serverMembersOpen.Set(false)
		}
	})
	kit.Dialog(p.serverMembersOpen, kit.DialogM, func(_, panel ui.Element) {
		members := func() []serverstatus.Member {
			_, res, ok := current()
			if !ok {
				return nil
			}
			return res.Value.Members
		}
		panel.Children(func() {
			ui.DynamicOn(func() string {
				entry, _, _ := current()
				return entry.Name
			}, func(name string) {
				kit.DialogHeader(name, func() { p.serverMembersOpen.Set(false) })
			})
			ui.Row().Style(s.Width(s.Fill), s.Gap(12), s.Align(s.Center)).Children(func() {
				ui.DynamicOn(func() *ui.Bitmap {
					_, res, _ := current()
					return res.Icon
				}, func(icon *ui.Bitmap) {
					kit.ProjectIcon(icon, 44)
				})
				ui.Column().Style(s.Grow(1), s.MinWidth(0), s.Gap(4)).Children(func() {
					ui.Show(func() bool {
						_, res, ok := current()
						return ok && res.Value.Description != ""
					}, func() {
						kit.Line(func() string {
							_, res, _ := current()
							return res.Value.Description
						}, kit.Body).Style(s.MaxLines(2), s.Ellipsis("…"))
					})
					kit.Line(func() string {
						_, res, _ := current()
						return res.Value.Players()
					}, kit.Caption).Style(s.TextColor(kit.Green), s.NoShrink(true))
				})
			})
			kit.Divider()
			kit.Section(locales.Online(), nil)
			ui.Show(func() bool { return len(members()) == 0 }, func() {
				ui.DynamicOn(func() string {
					_, res, _ := current()
					return res.Value.Players()
				}, func(players string) {
					kit.EmptyState(kit.User, locales.Online(), players, nil).Style(s.MinHeight(96))
				})
			}, func() {
				ui.ScrollView().Style(
					s.Width(s.Fill),
					s.Height(func() s.Length { return s.Px(min(360, float32(len(members()))*kit.RowDoubleH())) }),
				).Scrollbars(false).Children(func() {
					ui.Column().Style(s.Width(s.Fill), s.NoShrink(true), s.Padding(0, kit.ScrollbarGutter), s.Gap(2)).Children(func() {
						ui.For(members, func(m serverstatus.Member) string {
							if m.UUID != "" {
								return m.UUID
							}
							return m.Name
						}, func(member serverstatus.Member) {
							id := member.UUID
							if id == "" {
								id = member.Name
							}
							ui.Row().Style(s.Width(s.Fill), s.Height(kit.RowDoubleH()), s.Padding(0, 8), s.Gap(12), s.Align(s.Center)).Children(func() {
								ui.DynamicOn(func() *ui.Bitmap {
									_, res, _ := current()
									return res.MemberIcons[id]
								}, func(avatar *ui.Bitmap) {
									kit.PlayerAvatar(avatar, member.Name, 28)
								})
								kit.Line(member.Name, kit.Strong).Style(s.Grow(1))
							})
						})
					})
				})
			})
		})
	})
}
