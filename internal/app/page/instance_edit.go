package page

import (
	"strings"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/UruhaLushia/tomori/internal/kit"
	"github.com/UruhaLushia/tomori/locales"
)

type InstanceEditData struct {
	Open, Saving, Changed         bool
	Mode, Key, Name, Path, Source string
	Error, Notice                 string
	Icon                          *ui.Bitmap
}

type InstanceEditActions struct {
	Save, Close, Browse, Reset func()
}

func InstanceEdit(data func() *InstanceEditData, actions InstanceEditActions) {
	var open *ui.Signal[bool]
	open = dialogOpen(func() bool { return data().Open }, func() {
		if ui.Untrack(data).Saving {
			open.Set(true)
			return
		}
		if actions.Close != nil {
			actions.Close()
		}
	})
	nameSig, _ := bindReader(func() string { return data().Name }, func(v string) { data().Name = v }, nil)
	syncName := func() { ui.Untrack(data).Name = nameSig.Peek() }
	save := func() {
		syncName()
		if actions.Save != nil {
			actions.Save()
		}
	}
	savingFn := func() bool { return data().Saving }

	kit.Dialog(open, kit.DialogS, func(_, panel ui.Element) {
		panel.Key("instance-edit")
		panel.Children(func() {
			ui.DynamicOn(func() string { return data().Mode }, func(mode string) {
				title, confirm := locales.RenameInstance(), locales.Save()
				switch mode {
				case "icon":
					title = locales.ChangeIcon()
				case "delete":
					title, confirm = locales.DeleteInstance(), locales.MoveToTrash()
				}
				kit.DialogHeader(title, actions.Close).Disabled(savingFn)
				switch mode {
				case "rename":
					kit.Input(nameSig).OnChange(syncName).OnSubmit(save).Key("instance-name").Style(s.Width(s.Fill)).Label(locales.InstanceName()).Disabled(savingFn)
				case "icon":
					ui.Row().Style(s.Width(s.Fill), s.Gap(16), s.Align(s.Center)).Children(func() {
						ui.DynamicOn(func() *ui.Bitmap { return data().Icon }, func(icon *ui.Bitmap) {
							kit.InstanceIcon(icon, 64)
						})
						ui.Column().Style(s.Grow(1), s.MinWidth(0), s.Gap(8)).Children(func() {
							kit.Line(func() string { return data().Name }, kit.Body)
							ui.Row().Style(s.Gap(8)).Children(func() {
								kit.Button(locales.ChooseImage(), actions.Browse).Disabled(savingFn)
								kit.Button(locales.Restore(), actions.Reset).Disabled(savingFn)
							})
						})
					})
				default:
					kit.Label(func() string { return data().Name }, kit.Body).Style(s.MaxLines(2), s.NoWrap(false))
					kit.Label(locales.InstanceFilesWillBeMovedToTheTrashSharedAssetsAndLibrariesWillBeKept(), kit.Body).Style(s.NoWrap(false), s.TextColor(kit.Muted))
				}
				if mode != "icon" {
					kit.Label(func() string { return data().Path }, kit.Body).Style(s.TextColor(kit.Muted), s.NoWrap(false), s.MaxLines(3))
				}
				ui.Show(func() bool { return data().Notice != "" }, func() {
					kit.Label(func() string { return data().Notice }, kit.Body).Style(s.TextColor(kit.Muted), s.NoWrap(false))
				})
				ui.Show(func() bool { return data().Error != "" }, func() {
					kit.ErrorText(func() string { return data().Error })
				})
				kit.DialogFooter(func() {
					ui.Show(savingFn, func() { ui.Spinner() })
					ui.Spacer()
					disabledFn := func() bool {
						d := data()
						return d.Saving || mode == "rename" && strings.TrimSpace(nameSig.Get()) == "" || mode == "icon" && !d.Changed
					}
					if mode == "delete" {
						kit.Danger(confirm, save).Disabled(disabledFn)
					} else {
						kit.Primary(confirm, save).Disabled(disabledFn)
					}
				})
			})
		})
	})
}
