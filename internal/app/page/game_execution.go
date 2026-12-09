package page

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/UruhaLushia/tomori/internal/config"
	"github.com/UruhaLushia/tomori/internal/kit"
	"github.com/UruhaLushia/tomori/locales"
)

func (p *Game) executionSettings(cfg func() *config.Config, rev *ui.Signal[uint64], save func()) {
	enabled, commitEnabled := bindReader(func() bool {
		readRev(rev)
		return cfg().Game.Execution.Enabled
	}, func(v bool) { cfg().Game.Execution.Enabled = v }, save)
	before, commitBefore := bindReader(func() string {
		readRev(rev)
		return cfg().Game.Execution.Before
	}, func(v string) { cfg().Game.Execution.Before = v }, save)
	after, commitAfter := bindReader(func() string {
		readRev(rev)
		return cfg().Game.Execution.After
	}, func(v string) { cfg().Game.Execution.After = v }, save)
	env, commitEnv := bindReader(func() string {
		readRev(rev)
		return cfg().Game.Execution.Environment
	}, func(v string) { cfg().Game.Execution.Environment = v }, save)
	timeout, commitTimeout := bindReader(func() int {
		readRev(rev)
		return cfg().Game.Execution.TimeoutSeconds
	}, func(v int) { cfg().Game.Execution.TimeoutSeconds = v }, save)

	execError := ui.NewMemo(func() string {
		readRev(rev)
		ex := config.Execution{
			Enabled:        enabled.Get(),
			Before:         before.Get(),
			After:          after.Get(),
			Environment:    env.Get(),
			TimeoutSeconds: timeout.Get(),
		}
		if err := ex.Validate(); err != nil {
			return err.Error()
		}
		return ""
	})

	kit.Group(locales.AdvancedLaunch(), func() {
		kit.SettingRow(locales.CustomLaunch(), locales.PreLaunchPostExitCommandsAndEnvironmentVariables(), func() {
			kit.Switch(enabled).Label(locales.EnableCustomLaunch()).OnChange(commitEnabled)
		})
		ui.Show(enabled, func() {
			kit.FoldMotion(ui.Column().Key("execution-fields").Style(s.Width(s.Fill))).Children(func() {
				kit.Divider()
				ui.Column().Style(s.Width(s.Fill), s.Padding(12, 4), s.Gap(12)).Children(func() {
					for _, field := range []struct {
						key    string
						name   string
						sig    *ui.Signal[string]
						commit func()
						isEnv  bool
					}{
						{"before", locales.PreLaunchCommand(), before, commitBefore, false},
						{"after", locales.PostExitCommand(), after, commitAfter, false},
						{"env", locales.EnvironmentVariables(), env, commitEnv, true},
					} {
						ui.Column().Key(field.key).Style(s.Width(s.Fill), s.Gap(8)).Children(func() {
							kit.Label(field.name, kit.Body)
							input := kit.TextArea(field.sig, kit.Mono).Lines(1, 3).OnChange(field.commit)
							if field.isEnv {
								input.Placeholder("NAME=value").Lines(2, 5)
							}
							input.Style(s.Width(s.Fill)).Label(field.name)
						})
					}
					ui.Show(func() bool { return execError.Get() != "" }, func() {
						kit.ErrorText(execError)
					})
				})
				kit.Divider()
				kit.SettingRow(locales.CommandTimeout(), "", func() {
					ui.Row().Style(s.Gap(8), s.Align(s.Center)).Children(func() {
						p.commandTimeout.input(timeout, 1, 3600, 82, locales.CommandTimeoutInSeconds(), commitTimeout)
						kit.Label(locales.S(), kit.Body).Style(s.TextColor(kit.Muted))
					})
				})
			})
		})
	}).Key("execution-settings")
}
