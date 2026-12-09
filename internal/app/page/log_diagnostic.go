package page

import (
	"fmt"

	"github.com/UruhaLushia/tomori/internal/diagnostic"
	"github.com/UruhaLushia/tomori/internal/kit"
	"github.com/UruhaLushia/tomori/locales"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

type LogDiagnosticData struct {
	Open, Loading, Busy              bool
	Report                           diagnostic.Report
	Directory, Format, Error, Result string
}
type LogDiagnosticActions struct{ Close, Browse, Export, Open func() }

func LogDiagnostic(data func() *LogDiagnosticData, actions LogDiagnosticActions) {
	open := dialogOpen(func() bool {
		d := data()
		return d != nil && d.Open
	}, actions.Close)
	kit.Dialog(open, kit.DialogM, func(back, panel ui.Element) {
		format, commitFormat := bindReader(func() string {
			if d := data(); d != nil && d.Format != "" {
				return d.Format
			}
			return "report"
		}, func(v string) {
			if d := data(); d != nil {
				d.Format = v
			}
		}, nil)
		panel.Key("log-diagnostic").Style(s.Height(560)).Children(func() {
			kit.DialogHeader(locales.LogDiagnostics(), actions.Close)
			ui.Show(func() bool { d := data(); return d != nil && d.Loading }, func() {
				ui.Box().Style(s.Width(s.Fill), s.Grow(1), s.Align(s.Center), s.Justify(s.Center)).Children(func() { ui.Spinner() })
			}, func() {
				ui.Row().Style(s.Width(s.Fill), s.Gap(8), s.Align(s.Center)).Children(func() {
					kit.Label(func() string {
						if d := data(); d != nil {
							return d.Report.Source
						}
						return ""
					}, kit.Body).Style(s.TextColor(kit.Muted), s.Grow(1), s.MinWidth(0), s.MaxLines(1), s.Ellipsis("…"))
					kit.Label(func() string {
						n := 0
						if d := data(); d != nil {
							n = len(d.Report.Records)
						}
						return fmt.Sprintf(locales.Entries(), n)
					}, kit.Body).Style(s.TextColor(kit.Muted))
				})
				ui.Show(func() bool { d := data(); return d != nil && d.Report.Truncated }, func() {
					kit.Label(locales.RecentRecordsOnly(), kit.Body).Style(s.TextColor(kit.Muted))
				})
				ui.ScrollView().Scrollbars(false).Style(s.Grow(1), s.Width(s.Fill), s.MinHeight(0)).Children(func() {
					ui.Column().Style(s.Width(s.Fill), s.Padding(0, kit.ScrollbarGutter, 4, 0), s.Gap(12)).Children(func() {
						ui.Show(func() bool { d := data(); return d == nil || len(d.Report.Findings) == 0 }, func() {
							kit.Label(locales.NoClearCauseIdentified(), kit.Body).Style(s.TextColor(kit.Muted), s.Padding(16, 0))
						})
						ui.For(func() []diagnostic.Finding {
							if d := data(); d != nil {
								return d.Report.Findings
							}
							return nil
						}, func(f diagnostic.Finding) string { return f.ID }, func(finding diagnostic.Finding) {
							kit.Card(ui.Column().Key(finding.ID).Style(s.Padding(12), s.Gap(8))).Children(func() {
								kit.Label(finding.Title, kit.Body).Style(s.NoWrap(false))
								label := locales.ReportedByLog()
								if finding.Possible {
									label = locales.PossibleCause()
								}
								kit.Label(label, kit.Body).Style(s.TextColor(kit.Muted))
								kit.Label(finding.Advice, kit.Body).Style(s.NoWrap(false))
								for i, evidence := range finding.Evidence {
									kit.Label(evidence, kit.Mono).Key(i).Style(s.TextColor(kit.Muted), s.Width(s.Fill), s.NoWrap(false)).Selectable()
								}
							})
						})
					})
				})
			})
			ui.Show(func() bool { d := data(); return d != nil && d.Error != "" }, func() {
				kit.ErrorText(func() string {
					if d := data(); d != nil {
						return d.Error
					}
					return ""
				})
			})
			ui.Show(func() bool { d := data(); return d != nil && d.Result != "" }, func() {
				kit.Label(func() string {
					if d := data(); d != nil {
						return d.Result
					}
					return ""
				}, kit.Body).Style(s.TextColor(kit.Muted), s.Width(s.Fill), s.NoWrap(false), s.MaxLines(2), s.Ellipsis("…"))
				kit.DialogFooter(func() { kit.Primary(locales.OpenExportFolder(), actions.Open) })
			}, func() {
				busyOrLoading := func() bool { d := data(); return d == nil || d.Loading || d.Busy }
				ui.Row().Style(s.Width(s.Fill), s.Gap(8), s.Align(s.Center)).Children(func() {
					kit.Label(func() string {
						if d := data(); d != nil {
							return d.Directory
						}
						return ""
					}, kit.Body).Style(s.TextColor(kit.Muted), s.Grow(1), s.MinWidth(0), s.MaxLines(1), s.Ellipsis("…")).Tooltip(func() string {
						if d := data(); d != nil {
							return d.Directory
						}
						return ""
					})
					kit.Button(locales.Browse(), actions.Browse).Disabled(busyOrLoading)
				})
				kit.DialogFooter(func() {
					label := func() string {
						if format.Get() == "log" {
							return locales.Logs()
						}
						return locales.DiagnosticReport()
					}
					kit.Select(format, label, []kit.SelectOption[string]{
						{Value: "report", Label: locales.DiagnosticReport()},
						{Value: "log", Label: locales.Logs()},
					}, 140, 160, commitFormat).Disabled(busyOrLoading).Label(locales.ExportFormat())
					ui.Show(func() bool { d := data(); return d != nil && d.Busy }, func() {
						ui.Spinner().Style(s.Width(16), s.Height(16))
					})
					kit.Primary(locales.Export(), func() {
						commitFormat()
						if actions.Export != nil {
							actions.Export()
						}
					}).Disabled(func() bool {
						d := data()
						return d == nil || d.Loading || d.Busy || d.Directory == "" || len(d.Report.Records) == 0
					}).Label(func() string { return fmt.Sprintf(locales.Export2(), label()) })
				})
			})
		})
	})
}
