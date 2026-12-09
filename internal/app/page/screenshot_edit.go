package page

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/UruhaLushia/tomori/internal/instancecontent"
	"github.com/UruhaLushia/tomori/internal/kit"
	"github.com/UruhaLushia/tomori/internal/storage"
	"github.com/UruhaLushia/tomori/locales"
)

type ScreenshotEditData struct {
	Open, Busy                                bool
	Mode, Key, Root, Directory, Error, Result string
	File                                      instancecontent.File
}

type ScreenshotEditActions struct{ Close, Browse, Save, Open func() }

func ScreenshotEdit(data func() *ScreenshotEditData, actions ScreenshotEditActions) {
	open := dialogOpen(func() bool { return data().Open }, actions.Close)
	busyFn := func() bool { return data().Busy }

	kit.Dialog(open, kit.DialogS, func(_, panel ui.Element) {
		panel.Key("screenshot-edit")
		panel.Children(func() {
			ui.DynamicOn(func() string { return data().Mode }, func(mode string) {
				title := locales.ExportScreenshot()
				if mode == "delete" {
					title = locales.DeleteScreenshot()
				}
				kit.DialogHeader(title, actions.Close)
			})
			kit.Label(func() string { return data().File.Name }, kit.Body).Style(s.Width(s.Fill), s.NoWrap(false), s.MaxLines(2), s.Ellipsis("…"))
			kit.Label(func() string {
				f := data().File
				return f.Modified.Local().Format("2006-01-02 15:04") + " · " + storage.Size(uint64(max(0, f.Size)))
			}, kit.Body).Style(s.TextColor(kit.Muted))
			ui.Show(func() bool { return data().Error != "" }, func() {
				kit.ErrorText(func() string { return data().Error }).Style(s.NoWrap(false), s.MaxLines(3), s.Ellipsis("…"))
			})
			ui.Show(func() bool { return data().Result != "" }, func() {
				kit.Label(func() string { return data().Result }, kit.Body).Style(s.TextColor(kit.Muted), s.Width(s.Fill), s.NoWrap(false), s.MaxLines(2), s.Ellipsis("…"))
				kit.DialogFooter(func() { kit.Primary(locales.OpenExportFolder(), actions.Open) })
			}, func() {
				ui.DynamicOn(func() string { return data().Mode }, func(mode string) {
					if mode == "delete" {
						kit.Label(locales.MoveThisScreenshotToTrash(), kit.Body).Style(s.NoWrap(false))
					} else {
						ui.Row().Style(s.Width(s.Fill), s.Gap(8), s.Align(s.Center)).Children(func() {
							dirFn := func() string { return data().Directory }
							kit.Line(dirFn, kit.Body).Style(s.TextColor(kit.Muted), s.Grow(1)).Tooltip(dirFn)
							kit.Button(locales.Browse(), actions.Browse).Disabled(busyFn).Label(locales.ExportFolder())
						})
					}
					kit.DialogFooter(func() {
						ui.Show(busyFn, func() {
							ui.Spinner().Style(s.Width(16), s.Height(16))
						})
						if mode == "delete" {
							kit.Danger(locales.MoveToTrash(), actions.Save).Disabled(busyFn)
						} else {
							kit.Primary(locales.Export(), actions.Save).Disabled(func() bool {
								d := data()
								return d.Busy || d.Directory == ""
							})
						}
					})
				})
			})
		})
	})
}
