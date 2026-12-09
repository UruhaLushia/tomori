package page

import (
	"fmt"
	"strings"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/UruhaLushia/tomori/internal/kit"
	"github.com/UruhaLushia/tomori/locales"
)

type WorldEditData struct {
	Open, Busy                                           bool
	Mode, Key, Folder, Name, Source, Path, Target, Error string
	Targets                                              []kit.SelectOption[string]
	Bytes, TotalBytes                                    int64
	Files                                                int
}

type WorldEditActions struct {
	Save, Close func()
}

func WorldEdit(data func() *WorldEditData, actions WorldEditActions) {
	open := dialogOpen(func() bool { return data().Open }, actions.Close)
	kit.Dialog(open, kit.DialogS, func(_, panel ui.Element) {
		panel.Key("world-edit").Children(func() {
			nameSig, commitName := bindReader(func() string { return data().Name }, func(v string) { data().Name = v }, nil)
			targetSig, commitTarget := bindReader(func() string { return data().Target }, func(v string) { data().Target = v }, nil)
			save := func() {
				commitName()
				commitTarget()
				if actions.Save != nil {
					actions.Save()
				}
			}
			confirmLabel := func() string {
				switch data().Mode {
				case "copy":
					return locales.CreateCopy()
				case "delete":
					return locales.MoveToTrash()
				default:
					return locales.Save()
				}
			}
			ui.DynamicOn(func() string { return data().Mode }, func(mode string) {
				title := locales.RenameWorld()
				switch mode {
				case "copy":
					title = locales.CopyWorld()
				case "delete":
					title = locales.DeleteWorld()
				}
				kit.DialogHeader(title, actions.Close)
			})
			kit.Label(func() string { return data().Source }, kit.Body).Style(s.TextColor(kit.Muted), s.MaxLines(1), s.Ellipsis("…"))
			ui.Show(func() bool { return data().Mode == "delete" }, func() {
				kit.Label(func() string { return data().Name }, kit.Body).Style(s.MaxLines(2), s.Ellipsis("…"), s.Wrap(true))
			}, func() {
				ui.Column().Style(s.Width(s.Fill), s.Gap(8)).Children(func() {
					kit.Label(locales.WorldName(), kit.Body).Style(s.TextColor(kit.Muted))
					kit.Input(nameSig).
						OnChange(func() { data().Name = nameSig.Peek() }).
						OnSubmit(save).
						Style(s.Width(s.Fill)).Label(locales.WorldName()).Disabled(func() bool { return data().Busy })
				})
			})
			ui.Show(func() bool { return data().Mode == "copy" }, func() {
				ui.Column().Style(s.Width(s.Fill), s.Gap(8)).Children(func() {
					kit.Label(locales.TargetInstance(), kit.Body).Style(s.TextColor(kit.Muted))
					targetLabel := func() string {
						val := targetSig.Get()
						for _, target := range data().Targets {
							if target.Value == val {
								return target.Label
							}
						}
						return ""
					}
					kit.Select(targetSig, targetLabel, func() []kit.SelectOption[string] { return data().Targets }, 0, 420, func() {
						data().Target = targetSig.Peek()
					}).Style(s.Width(s.Fill), s.MinWidth(0), s.Shrink(1)).Disabled(func() bool { return data().Busy }).Label(locales.TargetInstance())
				})
			})
			kit.Label(func() string { return data().Path }, kit.Body).
				Style(s.TextColor(kit.Muted), s.MaxLines(1), s.Ellipsis("…")).
				Tooltip(func() string { return data().Path })
			ui.Show(func() bool { return data().Error != "" }, func() {
				kit.ErrorText(func() string { return data().Error }).Style(s.MaxLines(3), s.Ellipsis("…"))
			})
			ui.Show(func() bool { d := data(); return d.Busy && d.Mode == "copy" }, func() {
				ui.Row().Style(s.Width(s.Fill), s.Gap(8), s.Align(s.Center)).Children(func() {
					ui.Spinner().Style(s.Width(16), s.Height(16))
					kit.Label(func() string {
						d := data()
						if d.Files > 0 || d.Bytes > 0 {
							return fmt.Sprintf(locales.CopiedFilesMiB(), d.Files, float64(d.Bytes)/(1<<20))
						}
						return locales.Preparing()
					}, kit.Body).Style(s.TextColor(kit.Muted), s.Grow(1), s.MinWidth(0), s.MaxLines(1), s.Ellipsis("…"))
				})
				ui.Show(func() bool { return data().TotalBytes > 0 }, func() {
					kit.Progress(func() float64 {
						d := data()
						if d.TotalBytes <= 0 {
							return 0
						}
						return min(1, float64(d.Bytes)/float64(d.TotalBytes))
					}).Style(s.Width(s.Fill), s.Height(4))
				})
			})
			kit.DialogFooter(func() {
				ui.Show(func() bool { d := data(); return d.Busy && d.Mode != "copy" }, func() {
					ui.Spinner().Style(s.Width(16), s.Height(16))
				})
				disabled := func() bool {
					d := data()
					return d.Busy || d.Mode != "delete" && strings.TrimSpace(nameSig.Get()) == "" || d.Mode == "copy" && targetSig.Get() == ""
				}
				ui.Show(func() bool { return data().Mode == "delete" }, func() {
					kit.Danger(confirmLabel, save).Disabled(disabled)
				}, func() {
					kit.Primary(confirmLabel, save).Disabled(disabled)
				})
			})
		})
	})
}
