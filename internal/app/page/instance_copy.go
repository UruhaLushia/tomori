package page

import (
	"fmt"
	"strings"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/UruhaLushia/tomori/internal/config"
	"github.com/UruhaLushia/tomori/internal/kit"
	"github.com/UruhaLushia/tomori/internal/launcher"
	"github.com/UruhaLushia/tomori/locales"
)

type InstanceCopyData struct {
	Open, Busy, Settings bool
	Key, Source, Error   string
	Request              launcher.InstanceCopy
	Directories          []config.GameDirectory
	Bytes, TotalBytes    int64
	Files, TotalFiles    int
}

func InstanceCopy(data func() *InstanceCopyData, save, close func()) {
	open := dialogOpen(func() bool { return data().Open }, close)
	nameSig, _ := bindReader(func() string { return data().Request.Name }, func(v string) { data().Request.Name = v }, nil)
	dirSig, _ := bindReader(func() string { return data().Request.Directory }, func(v string) { data().Request.Directory = v }, nil)
	worldsSig, _ := bindReader(func() bool { return data().Request.Worlds }, func(v bool) { data().Request.Worlds = v }, nil)
	screenshotsSig, _ := bindReader(func() bool { return data().Request.Screenshots }, func(v bool) { data().Request.Screenshots = v }, nil)
	logsSig, _ := bindReader(func() bool { return data().Request.Logs }, func(v bool) { data().Request.Logs = v }, nil)
	personalSig, _ := bindReader(func() bool { return data().Request.Personal }, func(v bool) { data().Request.Personal = v }, nil)
	settingsSig, _ := bindReader(func() bool { return data().Settings }, func(v bool) { data().Settings = v }, nil)

	commit := func() {
		d := ui.Untrack(data)
		d.Request.Name = nameSig.Peek()
		d.Request.Directory = dirSig.Peek()
		d.Request.Worlds = worldsSig.Peek()
		d.Request.Screenshots = screenshotsSig.Peek()
		d.Request.Logs = logsSig.Peek()
		d.Request.Personal = personalSig.Peek()
		d.Settings = settingsSig.Peek()
	}
	doSave := func() {
		commit()
		if save != nil {
			save()
		}
	}
	busyFn := func() bool { return data().Busy }

	kit.Dialog(open, kit.DialogS, func(_, panel ui.Element) {
		panel.Key("instance-copy").Style(s.Height(490))
		panel.Children(func() {
			kit.DialogHeader(locales.CopyInstance(), close)
			ui.ScrollView().Scrollbars(false).Style(s.Grow(1), s.Width(s.Fill), s.MinHeight(0)).Children(func() {
				ui.Column().Style(s.Width(s.Fill), s.Gap(12)).Children(func() {
					kit.Line(func() string { return data().Source }, kit.Body).Style(s.TextColor(kit.Muted))
					kit.Input(nameSig).Placeholder(locales.InstanceName()).OnChange(commit).OnSubmit(doSave).Style(s.Width(s.Fill)).Label(locales.InstanceName()).Disabled(busyFn)
					ui.Row().Style(s.Gap(12), s.Width(s.Fill), s.Align(s.Center)).Children(func() {
						kit.Label(locales.InstallLocation(), kit.Body).Style(s.TextColor(kit.Muted))
						optionsFn := func() []kit.SelectOption[string] {
							dirs := data().Directories
							options := make([]kit.SelectOption[string], 0, len(dirs))
							for _, directory := range dirs {
								options = append(options, kit.SelectOption[string]{Value: directory.Path, Label: directory.Name + " · " + directory.Path})
							}
							return options
						}
						labelFn := func() string {
							cur := dirSig.Get()
							for _, directory := range data().Directories {
								if directory.Path == cur {
									return directory.Name
								}
							}
							return ""
						}
						kit.Select(dirSig, labelFn, optionsFn, 240, 420, commit).Style(s.Grow(1), s.MinWidth(0)).Disabled(busyFn).Label(locales.InstallLocation())
					})
					kit.Line(dirSig, kit.Body).Style(s.TextColor(kit.Muted))
					kit.Card(ui.Column().Style(s.Padding(12), s.Gap(12))).Children(func() {
						kit.Label(locales.Include(), kit.Body)
						for _, option := range []struct {
							label string
							sig   *ui.Signal[bool]
						}{
							{locales.WorldsAndBackups(), worldsSig},
							{locales.Screenshots(), screenshotsSig},
							{locales.LogsAndCrashReports(), logsSig},
							{locales.OtherPersonalData(), personalSig},
							{locales.InstanceSettings2(), settingsSig},
						} {
							ui.Checkbox(option.sig, option.label).Key(option.label).OnChange(commit).Disabled(busyFn)
						}
					})
				})
			})
			ui.Show(func() bool { return data().Error != "" }, func() {
				kit.ErrorText(func() string { return data().Error }).Style(s.MaxLines(3), s.Ellipsis("…"))
			})
			ui.Show(busyFn, func() {
				ui.Row().Style(s.Gap(8), s.Width(s.Fill), s.Align(s.Center)).Children(func() {
					ui.Spinner().Style(s.Width(16), s.Height(16))
					kit.Line(func() string {
						d := data()
						return fmt.Sprintf(locales.CopiedFilesMiB(), d.Files, float64(d.Bytes)/(1<<20))
					}, kit.Body).Style(s.TextColor(kit.Muted), s.Grow(1))
				})
			})
			kit.DialogFooter(func() {
				kit.Primary(locales.CreateCopy(), doSave).Disabled(func() bool {
					return data().Busy || strings.TrimSpace(nameSig.Get()) == "" || dirSig.Get() == ""
				})
			})
		})
	})
}
