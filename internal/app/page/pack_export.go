package page

import (
	"fmt"
	"strings"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/UruhaLushia/tomori/internal/kit"
	"github.com/UruhaLushia/tomori/internal/launcher"
	"github.com/UruhaLushia/tomori/locales"
)

type PackExportData struct {
	Open, Busy, Identifying  bool
	Key, Source, Error, Path string
	Request                  launcher.PackExport
	Bytes                    int64
	Files                    int
}

type PackExportActions struct{ Save, Close, Browse, Open func() }

func PackExport(data func() *PackExportData, actions PackExportActions) {
	open := dialogOpen(func() bool { return data().Open }, actions.Close)
	kit.Dialog(open, kit.DialogL, func(_, panel ui.Element) {
		formatSig, _ := bindReader(func() string { return data().Request.Format }, func(v string) { data().Request.Format = v }, nil)
		nameSig, _ := bindReader(func() string { return data().Request.Name }, func(v string) { data().Request.Name = v }, nil)
		verSig, _ := bindReader(func() string { return data().Request.Version }, func(v string) { data().Request.Version = v }, nil)
		descSig, _ := bindReader(func() string { return data().Request.Description }, func(v string) { data().Request.Description = v }, nil)
		fileSig, _ := bindReader(func() string { return data().Request.Filename }, func(v string) { data().Request.Filename = v }, nil)
		worldsSig, _ := bindReader(func() bool { return data().Request.Worlds }, func(v bool) { data().Request.Worlds = v }, nil)
		screensSig, _ := bindReader(func() bool { return data().Request.Screenshots }, func(v bool) { data().Request.Screenshots = v }, nil)
		logsSig, _ := bindReader(func() bool { return data().Request.Logs }, func(v bool) { data().Request.Logs = v }, nil)
		personalSig, _ := bindReader(func() bool { return data().Request.Personal }, func(v bool) { data().Request.Personal = v }, nil)
		refsSig, _ := bindReader(func() bool { return data().Request.References }, func(v bool) { data().Request.References = v }, nil)

		panel.Key("pack-export").Style(s.Height(600)).Children(func() {
			kit.DialogHeader(locales.ExportModpack(), actions.Close)
			ui.Show(func() bool { return data().Path != "" }, func() {
				ui.Column().Style(s.Grow(1), s.Width(s.Fill), s.Gap(16), s.Justify(s.Center)).Children(func() {
					kit.Label(locales.ExportComplete(), kit.Body)
					kit.Label(func() string { return data().Path }, kit.Body).Style(s.TextColor(kit.Muted), s.Wrap(true), s.MaxLines(4), s.Ellipsis("…"))
				})
				kit.DialogFooter(func() { kit.Primary(locales.OpenExportFolder(), actions.Open) })
			}, func() {
				ui.ScrollView().Scrollbars(false).Style(s.Grow(1), s.Width(s.Fill), s.MinHeight(0)).Children(func() {
					ui.Column().Style(s.Width(s.Fill), s.Gap(12), s.Padding(0, kit.ScrollbarGutter, 0, 0)).Children(func() {
						kit.Label(func() string { return data().Source }, kit.Body).Style(s.TextColor(kit.Muted), s.MaxLines(1), s.Ellipsis("…"))
						ui.Row().Style(s.Width(s.Fill), s.Gap(12), s.Align(s.Center)).Children(func() {
							kit.Label(locales.Format(), kit.Body).Style(s.TextColor(kit.Muted))
							formatLabel := func() string {
								switch formatSig.Get() {
								case "prism":
									return "Prism / MultiMC · ZIP"
								case "curseforge":
									return "CurseForge · ZIP"
								case "mcbbs":
									return "MCBBS · ZIP"
								default:
									return "Modrinth · MRPACK"
								}
							}
							kit.Select(formatSig, formatLabel, []kit.SelectOption[string]{{Value: "mrpack", Label: "Modrinth · MRPACK"}, {Value: "curseforge", Label: "CurseForge · ZIP"}, {Value: "mcbbs", Label: "MCBBS · ZIP"}, {Value: "prism", Label: "Prism / MultiMC · ZIP"}}, 260, 280, func() {
								data().Request.Format = formatSig.Peek()
							}).Style(s.Grow(1), s.MinWidth(0)).Disabled(func() bool { return data().Busy }).Label(locales.Format())
						})
						ui.Row().Style(s.Width(s.Fill), s.Gap(8)).Children(func() {
							kit.Input(nameSig).
								Placeholder(locales.ModpackName()).
								OnChange(func() { data().Request.Name = nameSig.Peek() }).
								Style(s.Grow(1), s.MinWidth(0)).
								Label(locales.ModpackName()).
								Disabled(func() bool { return data().Busy })
							kit.Input(verSig).
								Placeholder(locales.Version()).
								OnChange(func() { data().Request.Version = verSig.Peek() }).
								Style(s.Width(kit.W(110))).
								Label(locales.Version()).
								Disabled(func() bool { return data().Busy })
						})
						ui.Show(func() bool { return formatSig.Get() != "curseforge" }, func() {
							ui.TextInput(descSig).
								Placeholder(locales.DescriptionOptional()).
								OnChange(func() { data().Request.Description = descSig.Peek() }).
								Key("description").
								Style(s.Width(s.Fill)).
								Label(locales.ModpackDescription()).
								Disabled(func() bool { return data().Busy })
						})
						ui.Row().Key("destination").Style(s.Width(s.Fill), s.Gap(8), s.Align(s.Center)).Children(func() {
							kit.Label(locales.SaveTo(), kit.Body).Style(s.TextColor(kit.Muted), s.NoShrink(true))
							kit.Label(func() string { return data().Request.Directory }, kit.Body).Style(s.TextColor(kit.Muted), s.Grow(1), s.MinWidth(0), s.MaxLines(1), s.Ellipsis("…"))
							kit.Button(locales.Browse(), actions.Browse).Disabled(func() bool { return data().Busy })
						})
						ui.Row().Key("filename").Style(s.Width(s.Fill), s.Gap(8), s.Align(s.Center)).Children(func() {
							kit.Input(fileSig).
								Placeholder(locales.Filename()).
								OnChange(func() { data().Request.Filename = fileSig.Peek() }).
								Style(s.Grow(1), s.MinWidth(0)).
								Label(locales.Filename()).
								Disabled(func() bool { return data().Busy })
							kit.Label(func() string {
								req := data().Request
								req.Format = formatSig.Get()
								return req.Extension()
							}, kit.Body).Style(s.TextColor(kit.Muted), s.NoShrink(true))
						})
						kit.Card(ui.Column().Key("contents").Style(s.Padding(12), s.Gap(12))).Children(func() {
							kit.Label(locales.Include(), kit.Body)
							for _, option := range []struct {
								label string
								sig   *ui.Signal[bool]
								set   func(bool)
							}{
								{locales.WorldsAndBackups(), worldsSig, func(v bool) { data().Request.Worlds = v }},
								{locales.Screenshots(), screensSig, func(v bool) { data().Request.Screenshots = v }},
								{locales.LogsAndCrashReports(), logsSig, func(v bool) { data().Request.Logs = v }},
								{locales.OtherPersonalData(), personalSig, func(v bool) { data().Request.Personal = v }},
							} {
								opt := option
								ui.Checkbox(opt.sig, opt.label).
									Key(opt.label).
									Disabled(func() bool { return data().Busy }).
									OnChange(func() { opt.set(opt.sig.Peek()) })
							}
						})
						ui.Show(func() bool { f := formatSig.Get(); return f == "mrpack" || f == "curseforge" }, func() {
							ui.Checkbox(refsSig, locales.PreferOnlineDownloadReferencesSmallerArchive()).
								Key("references").
								Disabled(func() bool { return data().Busy }).
								OnChange(func() { data().Request.References = refsSig.Peek() })
						})
					})
				})
				ui.Show(func() bool { return data().Error != "" }, func() {
					kit.ErrorText(func() string { return data().Error }).Style(s.MaxLines(3), s.Ellipsis("…"))
				})
				ui.Show(func() bool { return data().Busy }, func() {
					ui.Row().Style(s.Width(s.Fill), s.Gap(8), s.Align(s.Center)).Children(func() {
						ui.Spinner().Style(s.Width(16), s.Height(16))
						status := func() string {
							d := data()
							if d.Identifying {
								return locales.IdentifyingOnlineResources()
							}
							return fmt.Sprintf(locales.ProcessedFilesMiB(), d.Files, float64(d.Bytes)/(1<<20))
						}
						kit.Label(status, kit.Body).Style(s.TextColor(kit.Muted), s.Grow(1), s.MaxLines(1), s.Ellipsis("…"))
					})
				})
				kit.DialogFooter(func() {
					kit.Primary(locales.Export(), actions.Save).Disabled(func() bool {
						d := data()
						return d.Busy || strings.TrimSpace(nameSig.Get()) == "" || strings.TrimSpace(verSig.Get()) == "" || strings.TrimSpace(fileSig.Get()) == "" || d.Request.Directory == ""
					})
				})
			})
		})
	})
}
