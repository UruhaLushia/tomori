package page

import (
	"fmt"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/UruhaLushia/tomori/internal/account"
	"github.com/UruhaLushia/tomori/internal/config"
	"github.com/UruhaLushia/tomori/internal/kit"
	"github.com/UruhaLushia/tomori/locales"
)

type AccountData struct {
	Accounts         config.Accounts
	TopNavigation    bool
	Avatar           func(string) *ui.Bitmap
	Locked           bool
	Busy             bool
	Code             string
	URL              string
	Status           string
	Error            string
	ExternalServer   account.YggdrasilServer
	ExternalProfiles []account.YggdrasilProfile
}

type AccountActions struct {
	AddOffline      func(string) bool
	Login           func()
	Select          func(string)
	Remove          func(string)
	Cancel          func()
	ClearError      func()
	Appearance      func(string)
	ExternalBegin   func(string)
	ExternalInspect func(string)
	ExternalLogin   func(string, string)
	ExternalSelect  func(string)
	ExternalClose   func()
	ExternalBack    func()
	SaveServer      func(string, string) bool
	RemoveServer    func(string)
}

type Accounts struct {
	name             *ui.Signal[string]
	addAction        *ui.Signal[string]
	addKind          *ui.Signal[string]
	addOpen          *ui.Signal[bool]
	waiting          bool
	externalURL      *ui.Signal[string]
	externalName     *ui.Signal[string]
	externalPassword *ui.Signal[string]
	externalProfile  *ui.Signal[string]
	externalID       *ui.Signal[string]
	serversOpen      *ui.Signal[bool]
	serverName       *ui.Signal[string]
	serverURL        *ui.Signal[string]
}

func (p *Accounts) init() {
	if p.addOpen == nil {
		p.name = ui.NewSignal("")
		p.addAction = ui.NewSignal("")
		p.addKind = ui.NewSignal("")
		p.addOpen = ui.NewSignal(false)
		p.externalURL = ui.NewSignal("")
		p.externalName = ui.NewSignal("")
		p.externalPassword = ui.NewSignal("")
		p.externalProfile = ui.NewSignal("")
		p.externalID = ui.NewSignal("")
		p.serversOpen = ui.NewSignal(false)
		p.serverName = ui.NewSignal("")
		p.serverURL = ui.NewSignal("")
	}
}

func (p *Accounts) View(data func() AccountData, actions AccountActions) {
	p.init()
	ui.Show(func() bool { return !data().TopNavigation }, func() {
		kit.PageTitle(locales.AccountsPage(), "", func() { p.addMenu(data, actions) })
	})
	ui.Column().Style(s.Width(s.Fill), s.Grow(1), s.MinHeight(0), s.Gap(kit.Gap())).Children(func() {
		ui.Show(func() bool { return data().Error != "" && !p.addOpen.Get() }, func() {
			kit.ErrorText(func() string { return data().Error })
		})
		kit.FormGroup(locales.AccountsPage(), func() {
			ui.Show(func() bool { return data().TopNavigation }, func() {
				p.addMenu(data, actions)
			})
		}, func() {
			ui.Show(func() bool { return len(data().Accounts.Entries) == 0 }, func() {
				ui.Box().Style(s.Width(s.Fill), s.Padding(24)).Children(func() {
					kit.EmptyState(kit.User, locales.NoAccountsAdded(), locales.AddAMicrosoftOfflineOrThirdPartyAccountAbove(), nil)
				})
			}, func() {
				kit.PresenceMotion(ui.Column().Key("account-results").Style(s.Width(s.Fill), s.Margin(4, -8))).Children(func() {
					ui.For(func() []account.Account { return data().Accounts.Entries }, func(identity account.Account) string { return identity.ID }, func(identity account.Account) {
						p.accountRow(identity, data, actions)
					})
				})
			})
		})
		kit.FormGroup(locales.ExternalLogin(), nil, func() {
			ui.DynamicOn(func() int { return len(data().Accounts.Servers) }, func(n int) {
				kit.FormValueRow(locales.AuthenticationServers(), fmt.Sprintf(locales.Servers2(), n), func() {
					kit.Button(locales.ManageServers(), func() { p.serversOpen.Set(true) }).Disabled(func() bool { d := data(); return d.Locked || d.Busy })
				})
			})
		})
	})
}

func (p *Accounts) AddOpen() bool {
	p.init()
	return p.addOpen.Get()
}

func (p *Accounts) ShowAdd() {
	p.init()
	p.addKind.Set("")
	p.addOpen.Set(true)
}

func (p *Accounts) Dialogs(data func() AccountData, actions AccountActions) {
	p.init()
	ui.Watch(func() bool { return data().Busy }, func(busy, _ bool) {
		if p.waiting && !busy {
			p.waiting = false
			d := ui.Untrack(data)
			if d.Error == "" && len(d.ExternalProfiles) == 0 {
				p.addOpen.Set(false)
				p.clearExternal()
			}
		}
	})
	p.addDialog(data, actions)
	p.serversDialog(data, actions)
}

func (p *Accounts) chooseKind(kind string, actions AccountActions) {
	p.init()
	if actions.ClearError != nil {
		actions.ClearError()
	}
	p.addKind.Set(kind)
	p.addOpen.Set(true)
	if kind == "yggdrasil" {
		p.clearExternal()
		actions.ExternalBegin("")
	}
	if kind == "microsoft" {
		actions.Login()
		p.waiting = true
	}
}

func (p *Accounts) Reauthenticate(identity account.Account, actions AccountActions) {
	p.init()
	if identity.Kind == account.Yggdrasil {
		p.openExternal(identity)
		actions.ExternalBegin(identity.ID)
		return
	}
	p.chooseKind("microsoft", actions)
}

func (p *Accounts) accountRow(identity account.Account, data func() AccountData, actions AccountActions) {
	selected := func() bool { return identity.ID == data().Accounts.Selected }
	locked := func() bool { d := data(); return d.Locked || d.Busy }
	row := kit.LayoutMotion(ui.Row().Style(s.Width(s.Fill), s.Height(kit.RowDoubleH()), s.Padding(0, 8), s.Gap(12), s.Radius(kit.RadiusS), s.Align(s.Center))).Label(locales.Account() + identity.Name)
	hovered := ui.NewSignal(false)
	row.OnHover(hovered.Set)
	row.Children(func() {
		ui.DynamicOn(func() *ui.Bitmap {
			d := data()
			if d.Avatar != nil {
				return d.Avatar(identity.ID)
			}
			return nil
		}, func(avatar *ui.Bitmap) {
			kit.PlayerAvatar(avatar, identity.Initial(), 32)
		})
		ui.Column().Style(s.Grow(1), s.MinWidth(0), s.Gap(0)).Children(func() {
			kit.Line(identity.Name, kit.Strong)
			kit.Line(identity.Label(), kit.Caption)
		})
		ui.Row().Style(s.Width(kit.W(104)), s.NoShrink(true), s.Gap(8), s.Align(s.Center), s.Justify(s.End)).Children(func() {
			ui.Show(selected, func() {
				kit.Badge(locales.Current(), kit.AccentTone)
			}, func() {
				ui.Show(func() bool { return hovered.Get() && identity.Kind == account.Yggdrasil }, func() {
					kit.Ghost(locales.SignInAgain(), func() {
						p.openExternal(identity)
						actions.ExternalBegin(identity.ID)
					}).Style(s.Height(kit.TabH())).Disabled(locked)
				}, func() {
					kit.Ghost(locales.Use(), func() { actions.Select(identity.ID) }).Style(s.Height(kit.TabH())).Disabled(locked)
				})
			})
			kit.ContextMenuButton(row, locales.MoreAccountActions())
		})
	})
	kit.ContextMenu(row, func(menu *kit.ContextActions) {
		d := ui.Untrack(data)
		isLocked := d.Locked || d.Busy
		isSelected := identity.ID == d.Accounts.Selected
		menu.Item("select", locales.Use(), isLocked || isSelected, func() { actions.Select(identity.ID) })
		if identity.Kind == account.Microsoft {
			menu.Item("appearance", locales.SkinAndCape(), isLocked, func() { actions.Appearance(identity.ID) })
		}
		if identity.Kind == account.Yggdrasil {
			menu.Item("login", locales.SignInAgain(), isLocked, func() {
				p.openExternal(identity)
				actions.ExternalBegin(identity.ID)
			})
		}
		menu.Separator()
		menu.Item("delete", locales.Delete(), isLocked, func() { actions.Remove(identity.ID) }, kit.DangerTone)
	})
}

func (p *Accounts) serversDialog(data func() AccountData, actions AccountActions) {
	kit.Dialog(p.serversOpen, kit.DialogM, func(back, panel ui.Element) {
		locked := func() bool { d := data(); return d.Locked || d.Busy }
		panel.Children(func() {
			kit.DialogHeader(locales.AuthenticationServers(), func() { p.serversOpen.Set(false) })
			ui.Column().Style(s.Width(s.Fill), s.Gap(8)).Children(func() {
				kit.Input(p.serverName).Placeholder(locales.ServerNameOptional()).Label(locales.ServerName()).Style(s.Height(kit.ControlH()), s.Width(s.Fill))
				ui.Row().Style(s.Width(s.Fill), s.Gap(8)).Children(func() {
					kit.Input(p.serverURL).Placeholder("https://").Label(locales.AuthenticationServerAddress()).Style(s.Height(kit.ControlH()), s.Grow(1), s.MinWidth(0))
					kit.Button(locales.Add(), func() {
						if actions.SaveServer != nil && actions.SaveServer(p.serverName.Peek(), p.serverURL.Peek()) {
							p.serverName.Set("")
							p.serverURL.Set("")
						}
					}).Disabled(func() bool { return locked() || p.serverURL.Get() == "" })
				})
			})
			ui.Show(func() bool { return data().Error != "" }, func() {
				kit.ErrorText(func() string { return data().Error })
			})
			ui.ScrollView().Scrollbars(false).Style(s.Width(s.Fill), s.MaxHeight(320)).Children(func() {
				ui.Column().Style(s.Width(s.Fill)).Children(func() {
					ui.For(func() []config.AuthServer { return data().Accounts.Servers }, func(server config.AuthServer) string { return server.URL }, func(server config.AuthServer) {
						used := func() bool {
							for _, identity := range data().Accounts.Entries {
								if identity.ServerURL == server.URL {
									return true
								}
							}
							return false
						}
						kit.ListRow(kit.Row{Key: server.URL, Title: server.Name, Subtitle: kit.MiddleEllipsis(server.URL, 64), Lead: func() { kit.IconBadge(kit.Cube, 32) }}, func(bool) {
							kit.Ghost(locales.SignIn(), func() {
								p.serversOpen.Set(false)
								p.openExternal(account.Account{ServerURL: server.URL})
								actions.ExternalBegin("")
							}).Style(s.Height(kit.TabH())).Disabled(locked)
							kit.IconButton(kit.Trash, false, func() {
								if actions.RemoveServer != nil {
									actions.RemoveServer(server.URL)
								}
							}).Style(s.Size(28, 28)).Label(locales.RemoveServer()).Tooltip(locales.RemoveServer()).Disabled(func() bool { return locked() || used() })
						})
					})
				})
			})
		})
	})
}
