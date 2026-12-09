package page

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/UruhaLushia/tomori/internal/instancecontent"
	"github.com/UruhaLushia/tomori/internal/kit"
	"github.com/UruhaLushia/tomori/locales"
)

type worldOption struct {
	mode, label string
	disabled    bool
}

func worldEditOptions(world instancecontent.World, locked bool) [6]worldOption {
	return [6]worldOption{
		{"datapacks", locales.DataPacks(), locked || !world.Valid},
		{"rename", locales.Rename(), locked || !world.Valid},
		{"copy", locales.CopyWorld(), locked || !world.Valid},
		{"backup", locales.BackUpWorld(), locked || !world.Valid},
		{"backups", locales.WorldBackups(), locked},
		{"delete", locales.MoveToTrash(), locked},
	}
}

func (p *Instances) editWorld(file instancecontent.File, mode string, actions InstancesActions) {
	p.worldPath.Set("")
	if mode == "datapacks" {
		actions.WorldPacks(file)
		return
	}
	if mode == "backup" || mode == "backups" {
		actions.WorldArchive(mode, file)
		return
	}
	actions.EditWorld(file, mode)
}

func (p *Instances) worldImportMenu(data func() InstancesData, actions InstancesActions) {
	value := ui.NewSignal("")
	ui.Row().Key("world-import").Style(s.NoShrink(true)).Children(func() {
		menu := kit.SelectBase(value)
		kit.MenuButton(menu.Trigger, locales.Import(), menu.Open).
			Disabled(func() bool { d := data(); return d.Busy || d.InstanceBusy }).
			Label(locales.ImportWorld()).
			OnChange(func() {
				mode := value.Peek()
				value.Set("")
				if mode == "" {
					return
				}
				actions.WorldArchive(mode, instancecontent.File{})
			})
		menu.Popup(func(panel ui.Element) {
			kit.PopupPanel(panel, 168, menu.Trigger).Role(ui.RoleMenu)
			for _, item := range []struct{ mode, label string }{
				{"file", locales.Archive()},
				{"directory", locales.Folder()},
				{"backups", locales.RestoreFromBackup()},
			} {
				kit.MenuItem(menu.Item(item.mode), item.label).Key(item.mode)
			}
		})
	})
}

func (p *Instances) worldMenu(fileFn func() instancecontent.File, worldFn func() instancecontent.World, data func() InstancesData, actions InstancesActions) {
	value := ui.NewSignal("")
	ui.Row().Style(s.NoShrink(true)).Children(func() {
		menu := kit.SelectBase(value)
		kit.MenuButton(menu.Trigger, locales.Manage(), menu.Open).
			Label(func() string { return locales.WorldActions() + " · " + fileFn().Name }).
			OnChange(func() {
				mode := value.Peek()
				value.Set("")
				if mode == "" {
					return
				}
				file := ui.Untrack(fileFn)
				if mode == "open" {
					actions.Open(file.Path)
				} else {
					p.editWorld(file, mode, actions)
				}
			})
		menu.Popup(func(panel ui.Element) {
			kit.PopupPanel(panel, 168, menu.Trigger).Role(ui.RoleMenu)
			kit.MenuItem(menu.Item("open"), locales.OpenFolder()).Key("open")
			kit.Divider()
			d := ui.Untrack(data)
			w := ui.Untrack(worldFn)
			for _, option := range worldEditOptions(w, d.Busy || d.InstanceBusy) {
				if option.mode == "delete" {
					kit.Divider()
				}
				kit.MenuItem(menu.Item(option.mode).Disabled(option.disabled), option.label).Key(option.mode)
			}
		})
	})
}
