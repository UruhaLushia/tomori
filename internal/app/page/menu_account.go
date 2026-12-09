package page

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/UruhaLushia/tomori/internal/kit"
	"github.com/UruhaLushia/tomori/locales"
)

func (p *Accounts) addMenu(data func() AccountData, actions AccountActions) {
	p.init()
	menu := kit.SelectBase(p.addAction)
	locked := func() bool { d := data(); return d.Locked || d.Busy }
	kit.MenuButton(menu.Trigger.Disabled(locked), locales.AddAccount(), menu.Open).
		Key("add-account-menu").
		Style(s.Height(kit.H(24, kit.Body))).
		OnChange(func() {
			kind := p.addAction.Peek()
			p.addAction.Set("")
			if kind != "microsoft" && kind != "offline" && kind != "yggdrasil" {
				return
			}
			p.chooseKind(kind, actions)
		})
	menu.Popup(func(panel ui.Element) {
		kit.PopupPanel(panel, 168, menu.Trigger).Role(ui.RoleMenu)
		for _, option := range []struct{ value, label string }{
			{"microsoft", locales.MicrosoftAccount()},
			{"offline", locales.OfflineAccount()},
			{"yggdrasil", locales.ExternalLogin()},
		} {
			kit.MenuItem(menu.Item(option.value).Key(option.value).Disabled(locked), option.label)
		}
	})
}
