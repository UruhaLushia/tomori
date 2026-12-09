package page

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/UruhaLushia/tomori/internal/config"
	"github.com/UruhaLushia/tomori/internal/kit"
	"github.com/UruhaLushia/tomori/internal/systeminfo"
	"github.com/UruhaLushia/tomori/locales"
)

type Game struct {
	memoryInput    integerSetting
	width, height  integerSetting
	commandTimeout integerSetting
}

func readRev(rev *ui.Signal[uint64]) {
	if rev != nil {
		rev.Get()
	}
}

func (p *Game) View(cfg *config.Config, rev *ui.Signal[uint64], memory func() (systeminfo.Memory, string), save func()) {
	ui.Column().Style(s.Width(s.Fill), s.NoShrink(true), s.Gap(kit.S24)).Children(func() {
		p.settings(func() *config.Config { return cfg }, rev, memory, func() bool { return true }, save)
	})
}

func (p *Game) settings(cfg func() *config.Config, rev *ui.Signal[uint64], memory func() (systeminfo.Memory, string), isolation func() bool, save func()) {
	p.performanceSettings(cfg, rev, memory, save)
	p.windowSettings(cfg, rev, save)
	kit.Group(locales.MoreOptions(), func() {
		ui.Show(isolation, func() {
			isolate, commitIsolate := bindReader(func() bool {
				readRev(rev)
				return cfg().Game.Isolate
			}, func(v bool) { cfg().Game.Isolate = v }, save)
			kit.SettingRow(locales.VersionIsolation(), locales.KeepSavesAndSettingsSeparatePerVersion(), func() {
				kit.Switch(isolate).OnChange(commitIsolate)
			})
			kit.Divider()
		})
		extraJVM, commitJVM := bindReader(func() string {
			readRev(rev)
			return cfg().Game.ExtraJVM
		}, func(v string) { cfg().Game.ExtraJVM = v }, save)
		kit.SettingRow(locales.ExtraJvmArguments(), "", func() {
			kit.Input(extraJVM).Placeholder("-XX:+UseG1GC").OnChange(commitJVM).Style(s.Width(kit.W(260)))
		})
	})
	p.executionSettings(cfg, rev, save)
}
