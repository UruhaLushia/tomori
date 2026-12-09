package page

import (
	"path/filepath"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/UruhaLushia/tomori/internal/instancecontent"
	"github.com/UruhaLushia/tomori/internal/kit"
	"github.com/UruhaLushia/tomori/internal/minecraft"
	"github.com/UruhaLushia/tomori/internal/resource"
	"github.com/UruhaLushia/tomori/locales"
)

type ResourceImportData struct {
	Open, Loading bool
	Error         string
	Files         []resource.LocalFile
	Instances     []minecraft.Instance
	Worlds        []instancecontent.File
	Target, World string
	Icons         map[string]*ui.Bitmap
}

type ResourceImportActions struct {
	Cancel         func()
	SelectInstance func(string)
	SelectWorld    func(string)
}

func ResourceImport(data func() *ResourceImportData, actions ResourceImportActions) {
	open := dialogOpen(func() bool { return data().Open }, actions.Cancel)
	kit.Dialog(open, kit.DialogM, func(_, panel ui.Element) {
		panel.Style(s.MaxHeight(s.Percent(85))).Children(func() {
			kit.DialogHeader(locales.Import(), actions.Cancel)
			type importStage int
			const (
				stageLoading importStage = iota
				stageError
				stageTarget
				stageWorld
				stageReady
			)
			ui.DynamicOn(func() importStage {
				d := data()
				switch {
				case d.Loading:
					return stageLoading
				case d.Error != "":
					return stageError
				case d.Target == "":
					return stageTarget
				case len(d.Worlds) > 0 && d.World == "":
					return stageWorld
				default:
					return stageReady
				}
			}, func(st importStage) {
				switch st {
				case stageLoading:
					kit.Loading()
				case stageError:
					kit.ErrorText(func() string { return data().Error }).Style(s.MaxLines(4), s.Ellipsis("…"))
				default:
					ui.Show(func() bool { return len(data().Files) > 0 }, func() {
						ui.Column().Style(s.Width(s.Fill), s.Gap(2)).Children(func() {
							ui.For(func() []resource.LocalFile { return data().Files }, func(f resource.LocalFile) string { return f.Path }, func(file resource.LocalFile) {
								name := filepath.Base(file.Path)
								kit.Label(name+" · "+file.Kind.Label(), kit.Caption).Style(s.TextColor(kit.Muted), s.MaxLines(1), s.Ellipsis("…"))
							})
						})
					})
					switch st {
					case stageTarget:
						kit.Label(locales.ChooseTargetInstance(), kit.Body)
						ui.Show(func() bool { return len(data().Instances) == 0 }, func() {
							kit.EmptyState(kit.Cube, locales.NoAvailableInstances(), locales.CreateAnInstanceOrImportAModpackToGetStarted(), nil)
						}, func() {
							ui.ScrollView().Scrollbars(false).Style(s.Width(s.Fill), s.Grow(1), s.MinHeight(0)).Children(func() {
								ui.Column().Style(s.Width(s.Fill), s.Gap(4)).Children(func() {
									ui.For(func() []minecraft.Instance { return data().Instances }, func(m minecraft.Instance) string { return m.Key() }, func(instance minecraft.Instance) {
										row := kit.RowButton("", false, func() { actions.SelectInstance(instance.Key()) }).Style(s.Padding(10, 12), s.Gap(10))
										row.Children(func() {
											kit.InstanceIcon(ui.Untrack(func() *ui.Bitmap { return data().Icons[instance.Key()] }), 32)
											ui.Column().Style(s.Grow(1), s.MinWidth(0), s.Gap(2)).Children(func() {
												kit.Label(instance.Name, kit.Strong).Style(s.MaxLines(1), s.Ellipsis("…"))
												kit.Label(kit.MetaLine(instance.GameVersion, instance.Loader), kit.Caption).Style(s.TextColor(kit.Muted), s.MaxLines(1), s.Ellipsis("…"))
											})
										})
									})
								})
							})
						})
					case stageWorld:
						kit.Label(locales.ChooseWorldFolder(), kit.Body)
						ui.ScrollView().Scrollbars(false).Style(s.Width(s.Fill), s.Grow(1), s.MinHeight(0)).Children(func() {
							ui.Column().Style(s.Width(s.Fill), s.Gap(4)).Children(func() {
								ui.For(func() []instancecontent.File { return data().Worlds }, func(w instancecontent.File) string { return w.Path }, func(world instancecontent.File) {
									row := kit.RowButton(world.Name, false, func() { actions.SelectWorld(world.Path) }).Style(s.Padding(10, 12))
									row.Children(func() { kit.Label(world.Name, kit.Strong).Style(s.MaxLines(1), s.Ellipsis("…")) })
								})
							})
						})
					}
				}
			})
		})
	})
}
