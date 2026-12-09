package page

import (
	"fmt"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/UruhaLushia/tomori/internal/config"
	"github.com/UruhaLushia/tomori/internal/kit"
	"github.com/UruhaLushia/tomori/locales"
)

type DirectoryActions struct {
	Add                func()
	Edit, Remove, Open func(string)
}

func directorySettings(dirs func() config.Directories, counts func() map[string]int, locked func() bool, actions DirectoryActions) {
	kit.FormGroup(locales.GameDirectories(), func() {
		kit.Ghost(locales.AddFolder2(), actions.Add).Style(s.Height(kit.TabH())).Disabled(locked)
	}, func() {
		ui.Column().Style(s.Width(s.Fill), s.Margin(4, -8, 4, -8)).Disabled(locked).Children(func() {
			ui.For(func() []config.GameDirectory { return dirs().Entries }, func(e config.GameDirectory) string { return e.Path }, func(entry config.GameDirectory) {
				isDefault := entry.Path == config.DefaultGameDirectory()
				row := ui.Row().Key(entry.Path).Style(s.Width(s.Fill), s.Height(kit.RowDoubleH()), s.Padding(0, 0, 0, 8), s.Gap(12), s.Radius(kit.RadiusM))
				row.Children(func() {
					kit.IconBadge(kit.Folder, 32)
					ui.Column().Style(s.Grow(1), s.MinWidth(0)).Children(func() {
						ui.Row().Style(s.Width(s.Fill), s.Gap(8), s.Align(s.Center)).Children(func() {
							kit.Line(entry.Name, kit.Strong)
							if isDefault {
								kit.Badge(locales.Default(), kit.Dim)
							}
						})
						kit.Line(kit.MiddleEllipsis(entry.Path, 64), kit.Caption).Tooltip(entry.Path)
					})
					ui.Row().Style(s.Width(kit.W(88)), s.NoShrink(true), s.Gap(4), s.Justify(s.End), s.Align(s.Center)).Children(func() {
						kit.Label(func() string { return fmt.Sprintf(locales.Instances(), counts()[entry.Path]) }, kit.Caption).Style(s.SingleLine(true), s.NoShrink(true))
						kit.ContextMenuButton(row, locales.FolderActions()).Style(s.Size(24, 24))
					})
				})
				kit.ContextMenu(row, func(menu *kit.ContextActions) {
					isLocked := ui.Untrack(locked)
					menu.Item("open", locales.Open(), false, func() { actions.Open(entry.Path) })
					if !isDefault {
						menu.Item("edit", locales.Edit(), isLocked, func() { actions.Edit(entry.Path) })
						menu.Separator()
						menu.Item("remove", locales.Remove(), isLocked, func() { actions.Remove(entry.Path) }, kit.DangerTone)
					}
				})
			})
		})
	})
}
