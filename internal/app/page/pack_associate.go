package page

import (
	"path/filepath"
	"strings"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/UruhaLushia/tomori/internal/kit"
	"github.com/UruhaLushia/tomori/internal/modpack"
	"github.com/UruhaLushia/tomori/internal/packcatalog"
	"github.com/UruhaLushia/tomori/locales"
)

type PackAssociateData struct {
	Open, Loading, Busy, Confirmed, Optional      bool
	Key, Name, URL, Selected, Path, Error, Status string
	Versions                                      []packcatalog.Version
	Info                                          modpack.Info
}

type PackAssociateActions struct {
	Close, Read, Changed, Browse, Save func()
	Choose                             func(packcatalog.Version)
}

func PackAssociate(data func() *PackAssociateData, actions PackAssociateActions) {
	open := dialogOpen(func() bool { return data().Open }, actions.Close)
	kit.Dialog(open, kit.DialogM, func(_, panel ui.Element) {
		urlSig, commitURL := bindReader(func() string { return data().URL }, func(v string) { data().URL = v }, actions.Changed)
		optSig, commitOpt := bindReader(func() bool { return data().Optional }, func(v bool) { data().Optional = v }, nil)
		confSig, commitConf := bindReader(func() bool { return data().Confirmed }, func(v bool) { data().Confirmed = v }, nil)

		panel.Key("pack-associate:"+ui.Untrack(func() string { return data().Key })).
			Style(s.Height(560), s.Gap(8)).
			Children(func() {
				kit.DialogHeader(locales.LinkModpack(), actions.Close)
				kit.Label(func() string { return data().Name }, kit.Body).Style(s.TextColor(kit.Muted), s.MaxLines(1), s.Ellipsis("…"))
				ui.Show(func() bool { return data().Busy }, func() {
					ui.Column().Style(s.Grow(1), s.Width(s.Fill), s.Align(s.Center), s.Justify(s.Center), s.Gap(12)).Children(func() {
						ui.Spinner()
						kit.Label(func() string { return data().Status }, kit.Body).Style(s.TextColor(kit.Muted), s.MaxLines(2), s.Wrap(true))
					})
				}, func() {
					ui.Row().Style(s.Width(s.Fill), s.Gap(8)).Children(func() {
						kit.Input(urlSig).
							Placeholder(locales.ModpackProjectOrVersionPage()).
							OnChange(commitURL).
							OnSubmit(actions.Read).
							Key("url").
							Style(s.Grow(1), s.MinWidth(0)).
							Label(locales.ModpackUrl()).
							Disabled(func() bool { return data().Loading })
						kit.Button(locales.Read(), actions.Read).Disabled(func() bool {
							return data().Loading || strings.TrimSpace(urlSig.Get()) == ""
						})
					})
					ui.Show(func() bool { return data().Loading }, func() {
						ui.Spinner().Style(s.Width(16), s.Height(16))
					})
					ui.Show(func() bool { return data().Error != "" }, func() {
						kit.ErrorText(func() string { return data().Error }).Style(s.MaxLines(3), s.Ellipsis("…"))
					})
					ui.Show(func() bool { return len(data().Versions) == 0 }, func() {
						kit.Label(locales.LinkToAnOnlineModpackToEnableUpdateChecks(), kit.Body).Style(s.TextColor(kit.Muted))
						ui.Spacer()
					}, func() {
						kit.Label(locales.InstalledVersion(), kit.Body)
						ui.List(func() []packcatalog.Version { return data().Versions }, func(v packcatalog.Version) string { return v.ID }, func(v packcatalog.Version, _ ui.ListRow) {
							selected := func() bool { return data().Selected == v.ID }
							button := kit.RowButton("", selected, func() { actions.Choose(v) }).Style(
								s.Width(s.Fill), s.Padding(8, 12), s.Justify(s.Start),
							).Disabled(func() bool { return data().Loading })
							button.Children(func() {
								ui.Column().Style(s.Width(s.Fill), s.Gap(4)).Children(func() {
									kit.Label(v.Name, kit.Body).Style(s.MaxLines(1), s.Ellipsis("…"))
									kit.Label(v.Number, kit.Body).Style(s.TextColor(kit.Muted), s.MaxLines(1), s.Ellipsis("…"))
								})
							})
						}).Scrollbars(false).Style(s.Grow(1), s.MinHeight(40), s.Width(s.Fill), s.Padding(0, kit.ScrollbarGutter, 0, 0))
						ui.Show(func() bool { return data().Selected != "" }, func() {
							ui.Show(func() bool { return data().Info.Format != "" }, func() {
								kit.Label(func() string {
									info := data().Info
									label := "Minecraft " + packVersion(info.GameVersion)
									if loader := info.LoaderLabel(); loader != "" {
										label += " · " + loader
									}
									return label
								}, kit.Body).Style(s.TextColor(kit.Muted), s.MaxLines(2), s.Wrap(true))
							})
							ui.Row().Style(s.Width(s.Fill), s.Gap(8), s.Align(s.Center)).Children(func() {
								kit.Label(func() string {
									if p := data().Path; p != "" {
										return filepath.Base(p)
									}
									return locales.SelectTheArchiveForThisVersion()
								}, kit.Body).Style(s.Grow(1), s.MinWidth(0), s.TextColor(kit.Muted), s.MaxLines(1), s.Ellipsis("…"))
								kit.Button(locales.ChooseFiles(), actions.Browse).Disabled(func() bool { return data().Loading })
							})
							ui.Checkbox(optSig, locales.IncludeOptionalFiles()).
								Disabled(func() bool { return data().Loading }).
								OnChange(commitOpt)
							ui.Checkbox(confSig, locales.ThisIsTheCurrentlyInstalledVersion()).
								Disabled(func() bool { d := data(); return d.Loading || d.Info.Format == "" }).
								OnChange(commitConf)
						})
						kit.DialogFooter(func() {
							kit.Primary(locales.Link(), func() {
								commitOpt()
								commitConf()
								if actions.Save != nil {
									actions.Save()
								}
							}).Disabled(func() bool {
								d := data()
								return d.Loading || !confSig.Get() || d.Info.Format == ""
							})
						})
					})
				})
			})
	})
}
