package page

import (
	"strings"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/UruhaLushia/tomori/internal/kit"
	"github.com/UruhaLushia/tomori/locales"
)

func ServerEdit(data func() *ServerEditData, save, close func()) {
	open := dialogOpen(func() bool {
		d := data()
		return d != nil && d.Open
	}, close)
	kit.Dialog(open, kit.DialogS, func(back, panel ui.Element) {
		name, commitName := bindReader(func() string {
			if d := data(); d != nil {
				return d.Name
			}
			return ""
		}, func(v string) {
			if d := data(); d != nil {
				d.Name = v
			}
		}, nil)
		addr, commitAddr := bindReader(func() string {
			if d := data(); d != nil {
				return d.Address
			}
			return ""
		}, func(v string) {
			if d := data(); d != nil {
				d.Address = v
			}
		}, nil)
		textures, commitTex := bindReader(func() int {
			if d := data(); d != nil {
				return d.Textures
			}
			return 0
		}, func(v int) {
			if d := data(); d != nil {
				d.Textures = v
			}
		}, nil)
		submit := func() {
			commitName()
			commitAddr()
			commitTex()
			if save != nil {
				save()
			}
		}
		busy := func() bool { d := data(); return d != nil && d.Busy }
		remove := func() bool { d := data(); return d != nil && d.Remove }

		panel.Key("server-edit").Children(func() {
			ui.DynamicOn(func() int {
				d := data()
				if d == nil {
					return 0
				}
				if d.New {
					return 1
				}
				if d.Remove {
					return 2
				}
				return 0
			}, func(mode int) {
				title := locales.EditServer()
				switch mode {
				case 1:
					title = locales.AddServer()
				case 2:
					title = locales.DeleteServer()
				}
				kit.DialogHeader(title, close)
			})
			ui.Show(remove, func() {
				kit.Label(func() string {
					if d := data(); d != nil {
						return d.Name
					}
					return ""
				}, kit.Body).Style(s.MaxLines(2), s.Ellipsis("…"))
				kit.Label(func() string {
					if d := data(); d != nil {
						return d.Address
					}
					return ""
				}, kit.Body).Style(s.TextColor(kit.Muted), s.MaxLines(1), s.Ellipsis("…"))
			}, func() {
				for _, field := range []struct {
					label string
					value *ui.Signal[string]
				}{{locales.ServerName(), name}, {locales.ServerAddress(), addr}} {
					ui.Column().Key(field.label).Style(s.Width(s.Fill), s.Gap(8)).Children(func() {
						kit.Label(field.label, kit.Body).Style(s.TextColor(kit.Muted))
						kit.Input(field.value).OnSubmit(submit).Label(field.label).Disabled(busy).Style(s.Width(s.Fill))
					})
				}
				ui.Row().Style(s.Width(s.Fill), s.Gap(12), s.Align(s.Center)).Children(func() {
					kit.Label(locales.ServerResourcePack(), kit.Body).Style(s.Grow(1), s.MinWidth(0))
					options := []kit.SelectOption[int]{
						{Value: 0, Label: locales.Ask()},
						{Value: 1, Label: locales.Enable()},
						{Value: 2, Label: locales.Disable()},
					}
					kit.Select(textures, func() string { return options[max(0, min(2, textures.Get()))].Label }, options, 90, 140, commitTex).
						Label(locales.ServerResourcePack()).Disabled(busy)
				})
			})
			ui.Show(func() bool { d := data(); return d != nil && d.Error != "" }, func() {
				kit.ErrorText(func() string {
					if d := data(); d != nil {
						return d.Error
					}
					return ""
				}).Style(s.MaxLines(3), s.Ellipsis("…"))
			})
			kit.DialogFooter(func() {
				ui.Show(busy, func() {
					ui.Spinner().Style(s.Width(16), s.Height(16))
				})
				ui.Show(remove, func() {
					kit.Danger(locales.Delete(), submit).Disabled(busy)
				}, func() {
					kit.Primary(locales.Save(), submit).Disabled(func() bool {
						return busy() || strings.TrimSpace(name.Get()) == "" || strings.TrimSpace(addr.Get()) == ""
					})
				})
			})
		})
	})
}
