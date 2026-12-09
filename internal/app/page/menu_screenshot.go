package page

import (
	"path/filepath"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/UruhaLushia/tomori/internal/instancecontent"
	"github.com/UruhaLushia/tomori/internal/kit"
	"github.com/UruhaLushia/tomori/locales"
)

type screenshotOption struct {
	id, label string
	disabled  bool
}

func screenshotOptions(locked bool) [5]screenshotOption {
	return [5]screenshotOption{{"open", locales.OpenExternally(), false}, {"directory", locales.OpenFolder(), false}, {"path", locales.CopyPath(), false}, {"export", locales.ExportScreenshot(), locked}, {"delete", locales.MoveToTrash(), locked}}
}

func screenshotAction(file instancecontent.File, mode string, actions InstancesActions, clipboard func(string)) {
	switch mode {
	case "open":
		actions.OpenFile(file.Path)
	case "directory":
		actions.Open(filepath.Dir(file.Path))
	case "path":
		clipboard(file.Path)
	case "export", "delete":
		actions.EditScreenshot(file, mode)
	}
}

func screenshotContext(element ui.Element, file instancecontent.File, locked func() bool, actions InstancesActions) {
	c := ui.Current()
	kit.ContextMenu(element, func(menu *kit.ContextActions) {
		isLocked := ui.Untrack(locked)
		menu.Item("preview", locales.Preview(), false, func() { actions.Preview(file.Path) })
		for _, option := range screenshotOptions(isLocked) {
			if option.id == "delete" {
				menu.Separator()
			}
			menu.Item(option.id, option.label, option.disabled, func() { screenshotAction(file, option.id, actions, c.WriteClipboard) })
		}
	})
}

func screenshotMenu(fileFn func() instancecontent.File, locked func() bool, actions InstancesActions) {
	c := ui.Current()
	value := ui.NewSignal("")
	ui.Row().Key("screenshot-menu").Style(s.NoShrink(true)).Children(func() {
		menu := kit.SelectBase(value)
		kit.MenuButton(menu.Trigger, locales.Manage(), menu.Open).Label(locales.ScreenshotActions()).OnChange(func() {
			mode := value.Peek()
			value.Set("")
			if mode == "" {
				return
			}
			screenshotAction(ui.Untrack(fileFn), mode, actions, c.WriteClipboard)
		})
		menu.Popup(func(panel ui.Element) {
			kit.PopupPanel(panel, 168, menu.Trigger).Role(ui.RoleMenu)
			isLocked := ui.Untrack(locked)
			for _, option := range screenshotOptions(isLocked) {
				if option.id == "delete" {
					kit.Divider()
				}
				kit.MenuItem(menu.Item(option.id).Disabled(option.disabled), option.label).Key(option.id)
			}
		})
	})
}
