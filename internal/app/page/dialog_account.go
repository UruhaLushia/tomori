package page

import (
	"strings"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/UruhaLushia/tomori/internal/kit"
	"github.com/UruhaLushia/tomori/locales"
)

func (p *Accounts) addDialog(data func() AccountData, actions AccountActions) {
	ui.Watch(p.addOpen.Get, func(open, prev bool) {
		if !open && prev {
			if p.addKind.Peek() == "yggdrasil" {
				p.clearExternal()
				if actions.ExternalClose != nil {
					actions.ExternalClose()
				}
				return
			}
			if ui.Untrack(data).Busy && actions.Cancel != nil {
				actions.Cancel()
			}
		}
	})
	kit.Dialog(p.addOpen, kit.DialogS, func(back, panel ui.Element) {
		panel.Key("add-account").Children(func() {
			ui.DynamicOn(p.addKind.Get, func(kind string) {
				title := locales.AddOfflineAccount()
				switch kind {
				case "":
					title = locales.AddAccount()
				case "microsoft":
					title = locales.SignInWithMicrosoft()
				case "yggdrasil":
					title = locales.ExternalLogin()
				}
				kit.DialogHeader(title, func() { p.addOpen.Set(false) }).Label(locales.CloseAddAccount())
			})
			ui.DynamicOn(p.addKind.Get, func(kind string) {
				kit.SlideMotion(ui.Column().Key("account-kind:"+kind).Style(s.Width(s.Fill), s.MinHeight(0), s.Shrink(1), s.Gap(16)), kind != "").Children(func() {
					if kind == "" {
						for _, option := range []struct{ kind, label string }{
							{"microsoft", locales.MicrosoftAccount()},
							{"offline", locales.OfflineAccount()},
							{"yggdrasil", locales.ExternalLogin()},
						} {
							kit.ListRow(kit.Row{Key: option.kind, Title: option.label, OnClick: func() { p.chooseKind(option.kind, actions) }}, nil)
						}
						return
					}
					ui.Show(func() bool { return data().Error != "" }, func() {
						kit.ErrorText(func() string { return data().Error }).Style(s.NoWrap(false))
					})
					if kind == "microsoft" {
						p.microsoftDialog(data, actions)
						return
					}
					if kind == "yggdrasil" {
						p.externalDialog(data, actions)
						return
					}
					locked := func() bool { d := data(); return d.Locked || d.Busy }
					add := func() {
						name := p.name.Peek()
						if ui.Untrack(locked) || strings.TrimSpace(name) == "" {
							return
						}
						if actions.AddOffline(name) {
							p.name.Set("")
							p.addOpen.Set(false)
						}
					}
					ui.Column().Style(s.Width(s.Fill), s.Gap(8)).Children(func() {
						kit.Label(locales.PlayerName(), kit.Body).Style(s.TextColor(kit.Muted))
						kit.Input(p.name).Placeholder(locales.EnterPlayerName()).OnSubmit(add).Key("offline-name").Label(locales.OfflinePlayerName()).Disabled(locked).Style(s.Width(s.Fill), s.Height(kit.ControlH()))
					})
					kit.DialogFooter(func() {
						kit.Primary(locales.Add(), add).Disabled(func() bool { return locked() || strings.TrimSpace(p.name.Get()) == "" })
					})
				})
			})
		})
	})
}

func (p *Accounts) microsoftDialog(data func() AccountData, actions AccountActions) {
	c := ui.Current()
	ui.Show(func() bool { return data().Busy }, func() {
		ui.Row().Style(s.Gap(12), s.Align(s.Center)).Children(func() {
			ui.Spinner()
			kit.Label(func() string { return data().Status }, kit.Body).Style(s.TextColor(kit.Muted), s.Grow(1), s.MinWidth(0), s.NoWrap(false))
		})
		ui.Show(func() bool { return data().Code != "" }, func() {
			ui.Column().Style(s.Width(s.Fill), s.Padding(16), s.Gap(8), s.Radius(kit.RadiusL), s.Background(kit.SurfaceHi)).Children(func() {
				kit.Label(locales.SignInCode(), kit.Body).Style(s.TextColor(kit.Muted))
				ui.Row().Style(s.Width(s.Fill), s.Gap(12), s.Align(s.Center)).Children(func() {
					kit.Label(func() string { return data().Code }, kit.Body).Style(s.Grow(1))
					kit.Button(locales.Copy(), func() { c.WriteClipboard(ui.Untrack(data).Code) }).Label(locales.CopySignInCode())
				})
			})
			kit.Primary(locales.OpenSignInPage(), func() { c.OpenURL(ui.Untrack(data).URL) }).Style(s.Width(s.Fill), s.Height(kit.ControlH()))
		})
	}, func() {
		ui.Row().Style(s.Width(s.Fill), s.Justify(s.End)).Children(func() {
			kit.Primary(locales.Retry(), func() {
				actions.Login()
				p.waiting = true
			}).Disabled(func() bool { return data().Locked })
		})
	})
}
