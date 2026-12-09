package page

import (
	"fmt"
	"path/filepath"
	"strings"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/UruhaLushia/tomori/internal/kit"
	"github.com/UruhaLushia/tomori/internal/launcher"
	"github.com/UruhaLushia/tomori/internal/storage"
	"github.com/UruhaLushia/tomori/locales"
)

type WorldArchiveData struct {
	Open, Busy, Loading                                bool
	Mode, Key, Source, Root, Path, Name, Error, Result string
	Info                                               launcher.WorldSource
	Space                                              SpaceData
	Done, Total                                        int64
	Files                                              int
}

type WorldArchiveActions struct {
	Save, Close, Browse, Open func()
	Drop                      func([]string)
}

func WorldArchive(data func() *WorldArchiveData, actions WorldArchiveActions) {
	open := dialogOpen(func() bool { return data().Open }, actions.Close)
	nameSig, _ := bindReader(func() string { return data().Name }, func(v string) { data().Name = v }, nil)
	commit := func() { ui.Untrack(data).Name = nameSig.Peek() }
	doSave := func() {
		commit()
		if actions.Save != nil {
			actions.Save()
		}
	}
	busyFn := func() bool { return data().Busy }
	dragOver := ui.NewSignal(false)

	kit.Dialog(open, kit.DialogS, func(_, panel ui.Element) {
		panel.Key("world-archive").Style(
			s.When(func() bool { return dragOver.Get() && !data().Busy }, s.BorderWidth(1), s.BorderColor(kit.Accent)),
		).OnFileDragOver(func(over bool) {
			if ui.Untrack(data).Busy {
				dragOver.Set(false)
				return
			}
			dragOver.Set(over)
		}).OnFileDrop(func(paths []string) {
			dragOver.Set(false)
			if !ui.Untrack(data).Busy && len(paths) > 0 && actions.Drop != nil {
				actions.Drop(paths)
			}
		})

		panel.Children(func() {
			ui.DynamicOn(func() string { return data().Mode }, func(mode string) {
				title := locales.ImportWorld()
				switch mode {
				case "backup":
					title = locales.BackUpWorld()
				case "restore":
					title = locales.RestoreWorld()
				}
				kit.DialogHeader(title, actions.Close)
			})
			kit.Line(func() string { return data().Source }, kit.Body).Style(s.TextColor(kit.Muted))
			ui.Show(func() bool { return data().Mode != "backup" }, func() {
				ui.Row().Style(s.Width(s.Fill), s.Gap(12), s.Align(s.Center)).Children(func() {
					labelFn := func() string {
						d := data()
						if d.Path != "" {
							return d.Path
						}
						if d.Mode == "directory" {
							return locales.ChooseWorldFolder()
						}
						return locales.ChooseWorldArchive()
					}
					kit.Label(labelFn, kit.Body).Style(s.TextColor(kit.Muted), s.Grow(1), s.MinWidth(0), s.MaxLines(2), s.Ellipsis("…"), s.NoWrap(false)).Tooltip(func() string { return data().Path })
					kit.Button(locales.Browse(), actions.Browse).Disabled(busyFn)
				})
			})
			ui.DynamicOn(func() int {
				d := data()
				if d.Loading {
					return 1
				}
				if d.Info.Path != "" {
					return 2
				}
				return 0
			}, func(state int) {
				switch state {
				case 1:
					ui.Box().Style(s.Width(s.Fill), s.Height(64), s.Align(s.Center), s.Justify(s.Center)).Children(func() { ui.Spinner() })
				case 2:
					ui.Show(func() bool { return data().Mode == "backup" }, func() {
						kit.Label(func() string { return data().Info.World.Name }, kit.Body).Style(s.MaxLines(2), s.Ellipsis("…"), s.NoWrap(false))
						kit.Line(func() string { return filepath.Join(data().Root, "backups", "worlds") }, kit.Body).Style(s.TextColor(kit.Muted))
					}, func() {
						kit.Input(nameSig).Placeholder(locales.WorldName()).OnChange(commit).OnSubmit(doSave).Style(s.Width(s.Fill)).Label(locales.WorldName()).Disabled(busyFn)
					})
					kit.Line(func() string {
						info := data().Info
						metadata := fmt.Sprintf(locales.Files(), info.Files, storage.Size(info.Bytes))
						if info.World.Version != "" {
							metadata = info.World.Version + " · " + metadata
						}
						return metadata
					}, kit.Body).Style(s.TextColor(kit.Muted))
					ui.Show(func() bool { return data().Result == "" }, func() {
						SpaceSummary(func() SpaceData { return data().Space })
					})
				}
			})
			ui.Show(func() bool { return data().Result != "" }, func() {
				kit.Label(func() string { return data().Result }, kit.Body).Style(s.TextColor(kit.Muted), s.MaxLines(2), s.Ellipsis("…"), s.NoWrap(false))
			})
			ui.Show(func() bool { return data().Error != "" }, func() {
				kit.ErrorText(func() string { return data().Error }).Style(s.MaxLines(3), s.Ellipsis("…"))
			})
			ui.Show(busyFn, func() {
				ui.Row().Style(s.Width(s.Fill), s.Gap(8), s.Align(s.Center)).Children(func() {
					ui.Spinner().Style(s.Width(16), s.Height(16))
					kit.Label(func() string {
						d := data()
						return fmt.Sprintf(locales.Files(), d.Files, storage.Size(uint64(max(0, d.Done))))
					}, kit.Body).Style(s.TextColor(kit.Muted))
				})
				ui.Show(func() bool { return data().Total > 0 }, func() {
					kit.Progress(func() float64 {
						d := data()
						if d.Total <= 0 {
							return 0
						}
						return min(1, float64(d.Done)/float64(d.Total))
					}).Style(s.Width(s.Fill), s.Height(4))
				})
			})
			kit.DialogFooter(func() {
				ui.Show(func() bool { return data().Result != "" }, func() {
					kit.Button(locales.OpenFolder(), actions.Open)
				}, func() {
					confirmFn := func() string {
						switch data().Mode {
						case "backup":
							return locales.CreateBackup()
						case "restore":
							return locales.RestoreAsANewWorld()
						default:
							return locales.Import()
						}
					}
					kit.Primary(confirmFn, doSave).Disabled(func() bool {
						d := data()
						return d.Busy || d.Loading || d.Info.Path == "" || d.Space.Blocked() || d.Mode != "backup" && strings.TrimSpace(nameSig.Get()) == ""
					})
				})
			})
		})
	})
}
