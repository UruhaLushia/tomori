package page

import (
	"fmt"
	"strings"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/UruhaLushia/tomori/internal/kit"
	"github.com/UruhaLushia/tomori/internal/launcher"
	"github.com/UruhaLushia/tomori/internal/storage"
	"github.com/UruhaLushia/tomori/locales"
)

type WorldBackupsData struct {
	Open, Busy, Loading, Ready, Delete                           bool
	Key, Source, Root, Mode, Target, Name, Error, Result, Backup string
	Backups                                                      []launcher.WorldBackup
	Selected                                                     launcher.WorldBackup
	Info, TargetInfo                                             launcher.WorldSource
	Targets                                                      []kit.SelectOption[string]
	Space                                                        SpaceData
	Done, Total                                                  int64
	Files                                                        int
}

type WorldBackupsActions struct {
	Close, Refresh, Back, Changed, Save, Open, OpenResult func()
	Choose, Delete                                        func(launcher.WorldBackup)
}

type WorldBackups struct{}

func (p *WorldBackups) View(data func() *WorldBackupsData, actions WorldBackupsActions) {
	open := dialogOpen(func() bool { return data().Open }, actions.Close)
	kit.Dialog(open, kit.DialogM, func(_, panel ui.Element) {
		panel.Key("world-backups:" + ui.Untrack(func() string { return data().Key })).
			Style(s.Height(520)).
			Children(func() {
				kit.DialogHeader(locales.WorldBackups(), actions.Close)
				kit.Label(func() string { return data().Source }, kit.Body).Style(s.TextColor(kit.Muted), s.MaxLines(1), s.Ellipsis("…"))
				ui.Show(func() bool { return data().Error != "" }, func() {
					kit.ErrorText(func() string { return data().Error }).Style(s.MaxLines(3), s.Wrap(true), s.Ellipsis("…"))
				})
				type viewStage int
				const (
					stageList viewStage = iota
					stageEmpty
					stageBusy
					stageReady
					stageResult
				)
				stage := func() viewStage {
					d := data()
					switch {
					case d.Result != "":
						return stageResult
					case d.Busy || d.Loading:
						return stageBusy
					case d.Ready:
						return stageReady
					case len(d.Backups) == 0:
						return stageEmpty
					default:
						return stageList
					}
				}
				ui.DynamicOn(stage, func(st viewStage) {
					switch st {
					case stageResult:
						ui.Column().Style(s.Grow(1), s.Width(s.Fill), s.Justify(s.Center), s.Gap(12)).Children(func() {
							kit.Label(locales.RestoreComplete(), kit.Body)
							kit.Label(func() string { return data().Result }, kit.Body).Style(s.TextColor(kit.Muted), s.Width(s.Fill), s.Wrap(true), s.MaxLines(2))
							ui.Show(func() bool { return data().Backup != "" }, func() {
								kit.Label(locales.OriginalWorldBackedUp(), kit.Body).Style(s.TextColor(kit.Muted))
							})
						})
						kit.DialogFooter(func() {
							kit.Button(locales.Back(), actions.Back)
							kit.Primary(locales.OpenFolder(), actions.OpenResult)
						})
					case stageBusy:
						ui.Column().Style(s.Grow(1), s.Width(s.Fill), s.Align(s.Center), s.Justify(s.Center), s.Gap(12)).Children(func() {
							ui.Spinner()
							ui.Show(func() bool { return data().Busy }, func() {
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
					case stageReady:
						p.readyView(data, actions)
					case stageEmpty:
						ui.Box().Style(s.Grow(1), s.Width(s.Fill), s.Align(s.Center), s.Justify(s.Center)).Children(func() {
							kit.Label(locales.NoWorldBackups(), kit.Body).Style(s.TextColor(kit.Muted))
						})
						p.listFooter(data, actions)
					default:
						ui.List(func() []launcher.WorldBackup { return data().Backups }, func(b launcher.WorldBackup) string { return b.Name }, func(item launcher.WorldBackup, _ ui.ListRow) {
							button := kit.RowButton("", false, func() { actions.Choose(item) }).Style(
								s.Width(s.Fill), s.Padding(12, 8), s.Gap(8),
								s.Hover(s.Background(kit.SurfaceHi)),
							)
							button.Children(func() {
								ui.Column().Style(s.Grow(1), s.MinWidth(0), s.Gap(4)).Children(func() {
									kit.Label(item.Name, kit.Body).Style(s.MaxLines(1), s.Ellipsis("…"))
									kit.Label(item.Modified.Local().Format("2006-01-02 15:04")+" · "+storage.Size(uint64(max(0, item.Size))), kit.Body).
										Style(s.TextColor(kit.Muted), s.SingleLine(true))
								})
								ui.Icon(kit.ChevronRight).Style(s.FontSize(12), s.TextColor(kit.Muted), s.NoShrink(true))
							})
							kit.ContextMenu(button, func(menu *kit.ContextActions) {
								menu.Item("restore", locales.Restore2(), false, func() { actions.Choose(item) })
								menu.Item("trash", locales.MoveToTrash(), false, func() { actions.Delete(item) })
							})
						}).Scrollbars(false).Style(s.Grow(1), s.Width(s.Fill), s.MinHeight(0), s.Padding(0, kit.ScrollbarGutter, 0, 0))
						p.listFooter(data, actions)
					}
				})
			})
	})
}

func (p *WorldBackups) readyView(data func() *WorldBackupsData, actions WorldBackupsActions) {
	modeSig, commitMode := bindReader(func() string { return data().Mode }, func(v string) { data().Mode = v }, actions.Changed)
	targetSig, commitTarget := bindReader(func() string { return data().Target }, func(v string) { data().Target = v }, actions.Changed)
	nameSig, commitName := bindReader(func() string { return data().Name }, func(v string) { data().Name = v }, nil)
	save := func() {
		commitName()
		if actions.Save != nil {
			actions.Save()
		}
	}
	ui.ScrollView().Scrollbars(false).Style(s.Width(s.Fill), s.Grow(1), s.MinHeight(0)).Children(func() {
		ui.Column().Style(s.Width(s.Fill), s.Padding(0, kit.ScrollbarGutter, 0, 0), s.Gap(12)).Children(func() {
			kit.Label(func() string { return data().Selected.Name }, kit.Body).Style(s.TextColor(kit.Muted), s.MaxLines(2), s.Wrap(true))
			ui.Show(func() bool { return data().Delete }, func() {
				kit.Label(locales.MoveThisBackupToTrash(), kit.Body).Style(s.Wrap(true))
			}, func() {
				ui.Show(func() bool { return data().Info.Path != "" }, func() {
					kit.Label(func() string { return data().Info.World.Name }, kit.Body).Style(s.Wrap(true), s.MaxLines(2))
					kit.Label(func() string {
						d := data()
						meta := fmt.Sprintf(locales.Files(), d.Info.Files, storage.Size(d.Info.Bytes))
						if d.Info.World.Version != "" {
							meta = d.Info.World.Version + " · " + meta
						}
						return meta
					}, kit.Body).Style(s.TextColor(kit.Muted), s.Wrap(true), s.MaxLines(2))
					modeLabel := func() string {
						if modeSig.Get() == "replace" {
							return locales.ReplaceExistingWorld()
						}
						return locales.RestoreAsANewWorld()
					}
					modeOptions := func() []kit.SelectOption[string] {
						options := []kit.SelectOption[string]{{Value: "new", Label: locales.RestoreAsANewWorld()}}
						if len(data().Targets) > 0 {
							options = append(options, kit.SelectOption[string]{Value: "replace", Label: locales.ReplaceExistingWorld()})
						}
						return options
					}
					kit.Select(modeSig, modeLabel, modeOptions, 200, 240, commitMode).
						Style(s.Width(s.Fill), s.MinWidth(0)).Label(locales.RestoreMode())
					ui.Show(func() bool { return modeSig.Get() == "replace" }, func() {
						targetLabel := func() string {
							val := targetSig.Get()
							for _, option := range data().Targets {
								if option.Value == val {
									return option.Label
								}
							}
							return ""
						}
						kit.Select(targetSig, targetLabel, func() []kit.SelectOption[string] { return data().Targets }, 200, 280, commitTarget).
							Style(s.Width(s.Fill), s.MinWidth(0)).Label(locales.TargetWorld())
						kit.Label(locales.TheCurrentWorldWillBeBackedUpAutomaticallyBeforeReplacement(), kit.Body).
							Style(s.TextColor(kit.Muted), s.Wrap(true))
					}, func() {
						kit.Input(nameSig).
							Placeholder(locales.WorldName()).
							OnChange(func() { data().Name = nameSig.Peek() }).
							OnSubmit(save).
							Style(s.Width(s.Fill)).Label(locales.WorldName())
					})
					SpaceSummary(func() SpaceData { return data().Space })
				})
			})
		})
	})
	kit.DialogFooter(func() {
		kit.Button(locales.Back(), actions.Back)
		ui.Show(func() bool { return !data().Delete }, func() {
			kit.IconButton(kit.Trash, false, func() { actions.Delete(data().Selected) }).Label(locales.MoveToTrash())
		})
		label := func() string {
			if data().Delete {
				return locales.MoveToTrash()
			}
			return locales.Restore2()
		}
		disabled := func() bool {
			d := data()
			return !d.Delete && (d.Info.Path == "" || d.Space.Blocked() || modeSig.Get() == "new" && strings.TrimSpace(nameSig.Get()) == "" || modeSig.Get() == "replace" && d.TargetInfo.Path == "")
		}
		kit.Primary(label, save).Disabled(disabled)
	})
}

func (p *WorldBackups) listFooter(data func() *WorldBackupsData, actions WorldBackupsActions) {
	kit.DialogFooter(func() {
		kit.Button(locales.OpenBackupFolder(), actions.Open).Disabled(func() bool { return len(data().Backups) == 0 })
		kit.Button(locales.Refresh(), actions.Refresh)
	})
}
