package page

import (
	"strings"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/UruhaLushia/tomori/internal/kit"
	"github.com/UruhaLushia/tomori/locales"
)

type DirectoryEditorData struct {
	Open, Saving             bool
	Title, Name, Path, Error string
}

type DirectoryEditorActions struct {
	Browse, Save, Cancel func()
}

func DirectoryEditor(data func() *DirectoryEditorData, actions DirectoryEditorActions) {
	open := dialogOpen(func() bool {
		d := data()
		return d != nil && d.Open
	}, actions.Cancel)

	nameSig, commitName := bindReader(func() string {
		if d := data(); d != nil {
			return d.Name
		}
		return ""
	}, func(v string) {
		if d := data(); d != nil {
			d.Name = v
		}
	}, nil)

	pathSig, commitPath := bindReader(func() string {
		if d := data(); d != nil {
			return d.Path
		}
		return ""
	}, func(v string) {
		if d := data(); d != nil {
			d.Path = v
		}
	}, nil)

	saving := func() bool {
		d := data()
		return d != nil && d.Saving
	}

	kit.Dialog(open, kit.DialogS, func(back, panel ui.Element) {
		panel.Key("directory-editor")
		panel.Children(func() {
			ui.DynamicOn(func() string {
				if d := data(); d != nil {
					return d.Title
				}
				return ""
			}, func(title string) {
				kit.DialogHeader(title, actions.Cancel)
			})
			ui.Column().Style(s.Width(s.Fill), s.Gap(8)).Children(func() {
				kit.Label(locales.Name(), kit.Body).Style(s.TextColor(kit.Muted))
				kit.Input(nameSig).Placeholder(locales.DirectoryName()).OnChange(commitName).Key("directory-name").Style(s.Width(s.Fill)).Disabled(saving)
			})
			ui.Column().Style(s.Width(s.Fill), s.Gap(8)).Children(func() {
				kit.Label(locales.Path(), kit.Body).Style(s.TextColor(kit.Muted))
				ui.Row().Style(s.Width(s.Fill), s.Gap(8), s.Align(s.Center)).Children(func() {
					kit.Input(pathSig).OnChange(commitPath).Key("directory-path").Style(s.Grow(1), s.MinWidth(0)).Label(locales.DirectoryPath()).Disabled(saving)
					kit.Button(locales.Browse(), actions.Browse).Disabled(saving)
				})
			})
			ui.Show(func() bool {
				d := data()
				return d != nil && d.Error != ""
			}, func() {
				kit.ErrorText(func() string {
					if d := data(); d != nil {
						return d.Error
					}
					return ""
				})
			})
			kit.DialogFooter(func() {
				ui.Show(saving, func() {
					ui.Spinner()
				})
				ui.Spacer()
				kit.Primary(locales.Save(), actions.Save).Disabled(func() bool {
					return saving() || strings.TrimSpace(pathSig.Get()) == ""
				})
			})
		})
	})
}
