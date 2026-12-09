package page

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/UruhaLushia/tomori/internal/kit"
	"github.com/UruhaLushia/tomori/internal/launcher"
	"github.com/UruhaLushia/tomori/locales"
)

type PackRecoveryData struct {
	Open, Busy bool
	Error      string
	Entries    []launcher.PackRecovery
}

type PackRecoveryActions struct {
	Close, Refresh func()
	Choose         func(launcher.PackRecovery)
	OpenDirectory  func(string)
}

func PackRecovery(data func() *PackRecoveryData, actions PackRecoveryActions) {
	open := dialogOpen(func() bool { return data().Open }, actions.Close)
	kit.Dialog(open, kit.DialogM, func(_, panel ui.Element) {
		panel.Key("pack-recovery").Style(s.Height(420)).Children(func() {
			kit.DialogHeader(locales.InterruptedUpdates(), actions.Close)
			ui.Show(func() bool { return data().Error != "" }, func() {
				kit.ErrorText(func() string { return data().Error }).Style(s.MaxLines(3), s.Wrap(true))
			})
			type recoveryStage int
			const (
				stageList recoveryStage = iota
				stageBusy
				stageEmpty
			)
			ui.DynamicOn(func() recoveryStage {
				d := data()
				if d.Busy {
					return stageBusy
				}
				if len(d.Entries) == 0 {
					return stageEmpty
				}
				return stageList
			}, func(st recoveryStage) {
				switch st {
				case stageBusy:
					ui.Box().Style(s.Grow(1), s.Width(s.Fill), s.Align(s.Center), s.Justify(s.Center)).Children(func() { ui.Spinner() })
				case stageEmpty:
					ui.Box().Style(s.Grow(1), s.Width(s.Fill), s.Align(s.Center), s.Justify(s.Center)).Children(func() {
						kit.Label(locales.NoInterruptedUpdates(), kit.Body).Style(s.TextColor(kit.Muted))
					})
				default:
					ui.List(func() []launcher.PackRecovery { return data().Entries }, func(r launcher.PackRecovery) string { return r.Info.Name }, func(item launcher.PackRecovery, _ ui.ListRow) {
						ui.Row().Style(s.Width(s.Fill), s.Gap(8), s.Align(s.Center)).Children(func() {
							button := kit.RowButton("", false, func() { actions.Choose(item) }).Style(
								s.Grow(1), s.MinWidth(0), s.Padding(12, 8),
								s.Hover(s.Background(kit.SurfaceHi)),
							).Disabled(item.Info.Issue != "")
							button.Children(func() {
								ui.Column().Style(s.Grow(1), s.MinWidth(0), s.Gap(4)).Children(func() {
									kit.Label(item.Instance.Name, kit.Body).Style(s.MaxLines(1), s.Ellipsis("…"))
									label := packVersion(item.Info.From) + " → " + packVersion(item.Info.To)
									if item.Info.Issue != "" {
										label = item.Info.Issue
									}
									kit.Label(label, kit.Body).Style(s.TextColor(kit.Muted), s.MaxLines(2), s.Wrap(true))
									kit.Label(item.Content, kit.Body).Style(s.TextColor(kit.Muted), s.MaxLines(1), s.Ellipsis("…"))
								})
								ui.Icon(kit.ChevronRight).Style(s.FontSize(16), s.TextColor(kit.Muted), s.NoShrink(true))
							})
							kit.IconButton(kit.Folder, false, func() { actions.OpenDirectory(item.Instance.InstanceDir) }).Label(locales.OpenInstanceFolder())
						})
					}).Scrollbars(false).Style(s.Grow(1), s.Width(s.Fill), s.MinHeight(0), s.Padding(0, kit.ScrollbarGutter, 0, 0))
				}
			})
			kit.DialogFooter(func() { kit.Button(locales.Refresh(), actions.Refresh).Disabled(func() bool { return data().Busy }) })
		})
	})
}
