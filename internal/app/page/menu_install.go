package page

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/UruhaLushia/tomori/internal/kit"
	"github.com/UruhaLushia/tomori/locales"
)

func (p *Instances) installMenu(busy func() bool, newInstall, importPack, browsePacks func()) {
	menu := kit.SelectBase(p.installAction)
	var trigger ui.Element
	if p.inline.Peek() {
		trigger = kit.SelectTrigger(menu.Trigger.Disabled(busy), menu.Open).Key("install-menu").
			Style(s.Size(32, 32), s.Padding(0), s.Align(s.Center), s.Justify(s.Center)).Label(locales.NewInstance())
		trigger.Children(func() { ui.Icon(kit.Plus).Style(s.FontSize(16)) })
	} else {
		trigger = kit.PrimaryMenuButton(menu.Trigger.Disabled(busy), locales.New2(), menu.Open).Key("install-menu")
	}
	trigger.OnChange(func() {
		action := p.installAction.Peek()
		p.installAction.Set("")
		switch action {
		case "new":
			newInstall()
		case "import":
			importPack()
		case "browse":
			if browsePacks != nil {
				browsePacks()
			}
		}
	})
	menu.Popup(func(panel ui.Element) {
		kit.PopupPanel(panel, 168, menu.Trigger).Role(ui.RoleMenu)
		for _, option := range []struct{ value, label string }{
			{"new", locales.NewInstance()},
			{"import", locales.ImportModpack()},
			{"browse", locales.BrowseOnlineModpacks()},
		} {
			kit.MenuItem(menu.Item(option.value).Disabled(busy), option.label).Key(option.value)
		}
	})
}
