package page

import (
	"fmt"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/UruhaLushia/tomori/internal/kit"
	"github.com/UruhaLushia/tomori/internal/modpack"
	"github.com/UruhaLushia/tomori/locales"
)

type PackRestoreData struct {
	Open, Busy, Ready                bool
	Key, Name, Error, Status, Backup string
	Backups                          []modpack.BackupInfo
	Info                             modpack.BackupInfo
	Space                            SpaceData
}

type PackRestoreActions struct {
	Close, Refresh, Apply, Back, OpenBackup func()
	Choose                                  func(modpack.BackupInfo)
}

type PackRestore struct{}

func (p *PackRestore) View(data func() *PackRestoreData, actions PackRestoreActions) {
	open := dialogOpen(func() bool { return data().Open }, actions.Close)
	kit.Dialog(open, kit.DialogM, func(_, panel ui.Element) {
		panel.Key("pack-restore:" + ui.Untrack(func() string { return data().Key })).
			Style(s.Height(func() s.Length {
				d := data()
				if d.Ready || d.Backup != "" {
					return s.Px(320)
				}
				return s.Px(420)
			})).
			Children(func() {
				kit.DialogHeader(locales.RestoreModpack(), actions.Close).Label(locales.CloseModpackRestore())
				kit.Label(func() string { return data().Name }, kit.Body).Style(s.TextColor(kit.Muted), s.MaxLines(1), s.Ellipsis("…"))
				ui.Show(func() bool { return data().Error != "" }, func() {
					kit.ErrorText(func() string { return data().Error }).Style(s.MaxLines(3), s.Ellipsis("…"))
				})
				type restoreStage int
				const (
					stageList restoreStage = iota
					stageBackup
					stageBusy
					stageReady
					stageEmpty
				)
				ui.DynamicOn(func() restoreStage {
					d := data()
					switch {
					case d.Backup != "":
						return stageBackup
					case d.Busy:
						return stageBusy
					case d.Ready:
						return stageReady
					case len(d.Backups) == 0:
						return stageEmpty
					default:
						return stageList
					}
				}, func(st restoreStage) {
					switch st {
					case stageBackup:
						ui.Column().Style(s.Grow(1), s.Width(s.Fill), s.Justify(s.Center), s.Gap(12)).Children(func() {
							kit.Label(locales.RestoreComplete(), kit.Body)
							kit.Label(func() string { return data().Backup }, kit.Body).Style(s.TextColor(kit.Muted), s.MaxLines(2), s.Wrap(true))
						})
						kit.DialogFooter(func() { kit.Button(locales.OpenBackupFolder(), actions.OpenBackup) })
					case stageBusy:
						ui.Column().Style(s.Grow(1), s.Width(s.Fill), s.Align(s.Center), s.Justify(s.Center), s.Gap(12)).Children(func() {
							ui.Spinner()
							kit.Label(func() string { return data().Status }, kit.Body).Style(s.TextColor(kit.Muted), s.Wrap(true), s.MaxLines(2))
						})
					case stageReady:
						ui.Column().Style(s.Grow(1), s.Width(s.Fill), s.Justify(s.Center), s.Gap(12)).Children(func() {
							kit.Label(func() string {
								info := data().Info
								return packVersion(info.From) + " → " + packVersion(info.To)
							}, kit.Body).Style(s.MaxLines(1), s.Ellipsis("…"))
							kit.Label(func() string {
								info := data().Info
								label := info.CreatedAt.Local().Format("2006-01-02 15:04") + " · " + fmt.Sprintf(locales.Files3(), info.Files)
								if info.Interrupted {
									label = locales.UpdateInterrupted() + " · " + label
								}
								return label
							}, kit.Body).Style(s.TextColor(kit.Muted), s.Wrap(true), s.MaxLines(2))
						})
						SpaceSummary(func() SpaceData { return data().Space })
						kit.DialogFooter(func() {
							kit.Button(locales.Back(), actions.Back)
							kit.Primary(locales.Restore2(), actions.Apply).Disabled(func() bool { return data().Space.Blocked() })
						})
					case stageEmpty:
						ui.Column().Style(s.Grow(1), s.Width(s.Fill), s.Align(s.Center), s.Justify(s.Center)).Children(func() {
							kit.Label(locales.NoModpackBackups(), kit.Body).Style(s.TextColor(kit.Muted))
						})
						kit.DialogFooter(func() { kit.Button(locales.Refresh(), actions.Refresh) })
					default:
						ui.List(func() []modpack.BackupInfo { return data().Backups }, func(b modpack.BackupInfo) string { return b.Name }, func(item modpack.BackupInfo, _ ui.ListRow) {
							button := kit.RowButton("", false, func() { actions.Choose(item) }).Style(
								s.Width(s.Fill), s.Padding(12, 8), s.Gap(8),
								s.Hover(s.Background(kit.SurfaceHi)),
							).Disabled(item.Issue != "")
							button.Children(func() {
								ui.Column().Style(s.Grow(1), s.MinWidth(0), s.Gap(4)).Children(func() {
									kit.Label(backupVersion(item), kit.Body).Style(s.MaxLines(1), s.Ellipsis("…"))
									label := item.CreatedAt.Local().Format("2006-01-02 15:04") + " · " + fmt.Sprintf(locales.Files3(), item.Files)
									if item.Issue != "" {
										label = item.Issue
									}
									kit.Label(label, kit.Body).Style(s.TextColor(kit.Muted), s.MaxLines(2), s.Wrap(true))
								})
								ui.Icon(kit.ChevronRight).Style(s.FontSize(16), s.TextColor(kit.Muted), s.NoShrink(true))
							})
						}).Scrollbars(false).Style(s.Grow(1), s.Width(s.Fill), s.MinHeight(0), s.Padding(0, kit.ScrollbarGutter, 0, 0))
						kit.DialogFooter(func() { kit.Button(locales.Refresh(), actions.Refresh) })
					}
				})
			})
	})
}

func backupVersion(info modpack.BackupInfo) string {
	label := packVersion(info.From) + " → " + packVersion(info.To)
	if info.Interrupted {
		label = locales.UpdateInterrupted() + " · " + label
	}
	return label
}
