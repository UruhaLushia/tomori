package page

import (
	"strings"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/UruhaLushia/tomori/internal/account"
	"github.com/UruhaLushia/tomori/internal/kit"
	"github.com/UruhaLushia/tomori/locales"
)

func (p *Accounts) clearExternal() {
	p.init()
	p.externalURL.Set("")
	p.externalName.Set("")
	p.externalPassword.Set("")
	p.externalProfile.Set("")
	p.externalID.Set("")
}

func (p *Accounts) CloseExternal() {
	p.init()
	if p.addKind.Peek() == "yggdrasil" {
		p.addOpen.Set(false)
		p.waiting = false
		p.clearExternal()
	}
}

func (p *Accounts) openExternal(identity account.Account) {
	p.init()
	p.clearExternal()
	p.addKind.Set("yggdrasil")
	p.addOpen.Set(true)
	p.waiting = false
	p.externalURL.Set(identity.ServerURL)
	p.externalName.Set(identity.LoginName)
	p.externalID.Set(identity.ID)
}

func (p *Accounts) externalDialog(data func() AccountData, actions AccountActions) {
	locked := func() bool { d := data(); return d.Locked || d.Busy }
	ui.Show(func() bool { return data().ExternalServer.URL == "" }, func() {
		kit.Label(locales.AuthenticationServer(), kit.Body).Style(s.TextColor(kit.Muted))
		kit.Input(p.externalURL).Placeholder("https://").OnSubmit(func() { actions.ExternalInspect(p.externalURL.Peek()) }).
			Key("external-server").Label(locales.AuthenticationServerAddress()).
			Disabled(func() bool { return locked() || p.externalID.Get() != "" }).
			Style(s.Width(s.Fill), s.Height(kit.ControlH()))
		ui.Show(func() bool { return strings.HasPrefix(strings.TrimSpace(p.externalURL.Get()), "http:") }, func() {
			kit.ErrorText(locales.HttpSendsYourAccountAndPasswordWithoutEncryption()).Style(s.NoWrap(false))
		})
		kit.DialogFooter(func() {
			kit.Primary(locales.Connect(), func() { actions.ExternalInspect(p.externalURL.Peek()) }).
				Disabled(func() bool { return locked() || strings.TrimSpace(p.externalURL.Get()) == "" })
		})
	}, func() {
		ui.Column().Style(s.Width(s.Fill), s.Gap(4)).Children(func() {
			kit.Label(func() string { return data().ExternalServer.Name }, kit.Body).
				Style(s.MaxLines(2), s.Ellipsis("…"), s.NoWrap(false)).
				Tooltip(func() string { return data().ExternalServer.Name })
			kit.Label(func() string { return data().ExternalServer.URL }, kit.Body).
				Style(s.TextColor(kit.Muted), s.MaxLines(2), s.Ellipsis("…"), s.NoWrap(false)).
				Tooltip(func() string { return data().ExternalServer.URL })
			ui.Show(func() bool { return strings.HasPrefix(data().ExternalServer.URL, "http:") }, func() {
				kit.ErrorText(locales.HttpSendsYourAccountAndPasswordWithoutEncryption()).Style(s.NoWrap(false))
			})
		})
		ui.Show(func() bool { return len(data().ExternalProfiles) > 0 }, func() {
			kit.Label(locales.ChooseProfile(), kit.Body).Style(s.TextColor(kit.Muted))
			profile := kit.SelectBase(p.externalProfile)
			label := func() string {
				cur := p.externalProfile.Get()
				for _, item := range data().ExternalProfiles {
					if item.ID == cur {
						return item.Name
					}
				}
				return locales.ChooseAProfile()
			}
			kit.SelectTrigger(profile.Trigger.Key("external-profile").Disabled(locked), profile.Open).
				Style(s.Width(s.Fill), s.NoShrink(true)).Role(ui.RoleMenuButton).Label(locales.ChooseProfile()).Value("").Children(func() {
				kit.Label(label, kit.Body).Style(s.SingleLine(true), s.NoShrink(true)).ContentTransition(kit.ValueMotion)
			})
			profile.Popup(func(panel ui.Element) {
				kit.PopupPanel(panel, 280, profile.Trigger)
				ui.ScrollView().Scrollbars(false).Style(s.Width(s.Fill), s.MaxHeight(240)).Children(func() {
					ui.Column().Style(s.Width(s.Fill)).Children(func() {
						ui.For(func() []account.YggdrasilProfile { return data().ExternalProfiles }, func(item account.YggdrasilProfile) string { return item.ID }, func(item account.YggdrasilProfile) {
							kit.MenuItem(profile.Item(item.ID).Key(item.ID), item.Name)
						})
					})
				})
			})
			kit.DialogFooter(func() {
				kit.Button(locales.Back(), func() {
					actions.ExternalBack()
					p.externalProfile.Set("")
				}).Disabled(locked)
				kit.Primary(locales.Add(), func() {
					actions.ExternalSelect(p.externalProfile.Peek())
					p.waiting = true
				}).Disabled(func() bool { return locked() || p.externalProfile.Get() == "" })
			})
		}, func() {
			login := func() {
				name := p.externalName.Peek()
				password := p.externalPassword.Peek()
				if ui.Untrack(locked) || strings.TrimSpace(name) == "" || password == "" {
					return
				}
				p.externalPassword.Set("")
				actions.ExternalLogin(name, password)
				p.waiting = true
			}
			ui.Column().Style(s.Width(s.Fill), s.Gap(8)).Children(func() {
				kit.Input(p.externalName).Placeholder(locales.LoginAccount()).
					Key("external-login").Label(locales.LoginAccount()).
					Disabled(func() bool { return locked() || p.externalID.Get() != "" }).
					Style(s.Width(s.Fill), s.Height(kit.ControlH()))
				kit.Input(p.externalPassword).Password(true).Placeholder(locales.Password()).OnSubmit(login).
					Key("external-password").Label(locales.Password()).Disabled(locked).
					Style(s.Width(s.Fill), s.Height(kit.ControlH()))
			})
			kit.DialogFooter(func() {
				kit.Button(locales.Back(), actions.ExternalBack).Disabled(locked)
				kit.Primary(locales.SignIn(), login).Disabled(func() bool {
					return locked() || strings.TrimSpace(p.externalName.Get()) == "" || p.externalPassword.Get() == ""
				})
			})
		})
	})
	ui.Show(func() bool { return data().Busy }, func() {
		ui.Row().Style(s.Width(s.Fill), s.Gap(8), s.Align(s.Center)).Children(func() {
			ui.Spinner()
			kit.Label(func() string { return data().Status }, kit.Body).Style(s.TextColor(kit.Muted), s.NoWrap(false))
		})
	})
}
