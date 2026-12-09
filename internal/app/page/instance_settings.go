package page

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/UruhaLushia/tomori/internal/config"
	"github.com/UruhaLushia/tomori/internal/kit"
	"github.com/UruhaLushia/tomori/internal/systeminfo"
	"github.com/UruhaLushia/tomori/locales"
)

type InstanceSettingsData struct {
	Open, Enabled, Isolation bool
	Name, Key                string
	Config                   config.Config
	Inherited                config.Config
	Icon                     *ui.Bitmap
}

type InstanceSettings struct {
	game Game
	tab  *ui.Signal[int]
}

func (p *InstanceSettings) Reset() {
	if p.tab != nil {
		p.tab.Set(0)
	}
}

func (p *InstanceSettings) View(data func() *InstanceSettingsData, rev *ui.Signal[uint64], memory func() (systeminfo.Memory, string), java func() JavaData, save, close func()) {
	if p.tab == nil {
		p.tab = ui.NewSignal(0)
	}
	open := dialogOpen(func() bool { return data().Open }, close)
	enabledSig, commitEnabled := bindReader(func() bool { return data().Enabled }, func(v bool) { data().Enabled = v }, save)
	kit.Dialog(open, kit.DialogL, func(_, panel ui.Element) {
		panel.Key("instance-settings:" + ui.Untrack(data).Key).Style(s.Height(640))
		panel.Children(func() {
			ui.Row().Style(s.Width(s.Fill), s.Gap(12), s.Align(s.Center)).Children(func() {
				ui.DynamicOn(func() *ui.Bitmap { return data().Icon }, func(icon *ui.Bitmap) {
					kit.InstanceIcon(icon, 36)
				})
				ui.Column().Style(s.Grow(1), s.MinWidth(0), s.Gap(4)).Children(func() {
					kit.Label(locales.InstanceSettings(), kit.Body)
					kit.Line(func() string { return data().Name }, kit.Body).Style(s.TextColor(kit.Muted))
				})
				kit.IconButton(kit.Close, false, close).Label(locales.CloseInstanceSettings())
			})
			kit.Group(locales.InstanceSettings(), func() {
				hint := func() string {
					if data().Enabled {
						return ""
					}
					return locales.UseGlobalSettings()
				}
				kit.SettingRow(locales.CustomSettings(), hint, func() {
					kit.Switch(enabledSig).Label(locales.UseCustomSettings()).OnChange(commitEnabled)
				})
			})
			ui.Row().Style(s.Width(s.Fill)).Children(func() {
				kit.Segmented(p.tab, locales.Game(), "Java").Key("instance-settings-tabs")
			})
			cfgFn := func() *config.Config {
				d := data()
				if !d.Enabled {
					return &d.Inherited
				}
				return &d.Config
			}
			kit.PageMotion(kit.Scroll(func() {
				ui.DynamicOn(p.tab.Get, func(tab int) {
					ui.Column().Key(tab).Style(s.Width(s.Fill), s.NoShrink(true), s.Gap(kit.S24)).Children(func() {
						if tab == 1 {
							javaSettings(cfgFn, rev, java, save)
						} else {
							p.game.settings(cfgFn, rev, memory, func() bool { return data().Isolation }, save)
						}
					})
				})
			})).Disabled(func() bool { return !data().Enabled })
		})
	})
}
