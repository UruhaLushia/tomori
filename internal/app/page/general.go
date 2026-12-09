package page

import (
	"path/filepath"
	"strconv"
	"strings"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/i18n"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/UruhaLushia/tomori/internal/config"
	"github.com/UruhaLushia/tomori/internal/kit"
	"github.com/UruhaLushia/tomori/locales"
)

type GeneralData struct {
	Rev             *ui.Signal[uint64]
	Language        *string
	Directories     config.Directories
	DirectoryCounts map[string]int
	DirectoryLocked bool
	Storage         config.Format
	ConfigPath      string
	StorageChanging bool
	StorageError    string
	Logging         *config.Logging
	LogError        string
	Launcher        *config.Launcher
}

type GeneralActions struct {
	LanguageChanged func()
	Migrate         func(config.Format)
	Directories     DirectoryActions
	LogLimitChanged func()
	LauncherChanged func()
}

var logLimitOptions = []kit.SelectOption[int]{
	{Value: 16, Label: "16 MiB"}, {Value: 32, Label: "32 MiB"}, {Value: 64, Label: "64 MiB"},
	{Value: 128, Label: "128 MiB"}, {Value: 256, Label: "256 MiB"}, {Value: 512, Label: "512 MiB"},
	{Value: 1024, Label: "1024 MiB"}, {Value: 2048, Label: "2048 MiB"}, {Value: 4096, Label: "4096 MiB"},
}

func General(data func() GeneralData, actions GeneralActions) {
	ui.Column().Style(s.Width(s.Fill), s.NoShrink(true), s.Gap(kit.S24)).Children(func() {
		ui.Show(func() bool { return data().Language != nil }, func() {
			lang, commitLang := bindReader(func() string {
				d := data()
				readRev(d.Rev)
				if d.Language == nil {
					return ""
				}
				return *d.Language
			}, func(v string) {
				if ptr := data().Language; ptr != nil {
					*ptr = v
				}
			}, actions.LanguageChanged)

			options := []kit.SelectOption[string]{
				{Value: "", Label: locales.System()},
				{Value: "zh-Hans", Label: "简体中文"},
				{Value: "en", Label: "English"},
			}
			kit.Group(locales.GeneralSettings(), func() {
				kit.SettingRow(locales.Language(), "", func() {
					label := func() string {
						cur := lang.Get()
						for _, option := range options {
							if option.Value == cur {
								return option.Label
							}
						}
						return locales.System()
					}
					kit.Select(lang, label, options, 150, 180, commitLang)
				})
			})
		})

		ui.Show(func() bool { return data().Launcher != nil }, func() {
			vis, commitVis := bindReader(func() config.LauncherVisibility {
				d := data()
				readRev(d.Rev)
				if d.Launcher == nil {
					return config.LauncherKeepVisible
				}
				return d.Launcher.Visibility
			}, func(v config.LauncherVisibility) {
				if l := data().Launcher; l != nil {
					l.Visibility = v
				}
			}, actions.LauncherChanged)

			closeMode, commitClose := bindReader(func() config.LauncherClose {
				d := data()
				readRev(d.Rev)
				if d.Launcher == nil {
					return config.LauncherStopGames
				}
				return d.Launcher.Close
			}, func(v config.LauncherClose) {
				if l := data().Launcher; l != nil {
					l.Close = v
				}
			}, actions.LauncherChanged)

			kit.Group(locales.Launcher(), func() {
				width := float32(160)
				if strings.HasPrefix(strings.ToLower(i18n.Locale()), "en") {
					width = 192
				}
				visibility := []kit.SelectOption[config.LauncherVisibility]{
					{Value: config.LauncherKeepVisible, Label: locales.KeepVisible()},
					{Value: config.LauncherMinimize, Label: locales.Minimize()},
					{Value: config.LauncherHide, Label: locales.Hide()},
				}
				visLabel := func() string {
					cur := vis.Get()
					for _, option := range visibility {
						if option.Value == cur {
							return option.Label
						}
					}
					return visibility[0].Label
				}
				hint := func() string {
					if vis.Get() == config.LauncherHide {
						return locales.RestoreFromTheSystemTrayOrByReopeningTomori()
					}
					return ""
				}
				kit.SettingRow(locales.AfterGameStarts(), hint, func() {
					kit.Select(vis, visLabel, visibility, width, 180, commitVis).Label(locales.LauncherVisibility())
				})
				kit.Divider()
				closeOpts := []kit.SelectOption[config.LauncherClose]{
					{Value: config.LauncherStopGames, Label: locales.StopGamesAndQuit()},
					{Value: config.LauncherWaitForGames, Label: locales.QuitAfterGamesExit()},
				}
				closeLabel := func() string {
					if closeMode.Get() == config.LauncherWaitForGames {
						return closeOpts[1].Label
					}
					return closeOpts[0].Label
				}
				kit.SettingRow(locales.WhenClosingTomori(), "", func() {
					kit.Select(closeMode, closeLabel, closeOpts, width, 220, commitClose).Label(locales.LauncherExitBehavior())
				})
			})
		})

		directorySettings(
			func() config.Directories { return data().Directories },
			func() map[string]int { return data().DirectoryCounts },
			func() bool { return data().DirectoryLocked },
			actions.Directories,
		)

		ui.Show(func() bool { return data().Logging != nil }, func() {
			maxMiB, commitMaxMiB := bindReader(func() int {
				d := data()
				readRev(d.Rev)
				if d.Logging == nil {
					return 256
				}
				return d.Logging.MaxMiB
			}, func(v int) {
				if l := data().Logging; l != nil {
					l.MaxMiB = v
				}
			}, actions.LogLimitChanged)

			kit.Group(locales.Logs(), func() {
				kit.SettingRow(locales.StorageLimit(), "", func() {
					kit.Select(maxMiB, func() string { return strconv.Itoa(maxMiB.Get()) + " MiB" }, logLimitOptions, 128, 144, commitMaxMiB).Label(locales.LogStorageLimit())
				})
				ui.Show(func() bool { return data().LogError != "" }, func() {
					kit.ErrorText(func() string { return data().LogError })
				})
			})
		})

		kit.Group(locales.SettingsStorage(), func() {
			ui.Show(func() bool { return data().StorageError != "" }, func() {
				kit.ErrorText(func() string { return data().StorageError })
			})
			kit.SettingRow(locales.StorageFormat(), "", func() {
				kit.Label(func() string { return data().Storage.String() }, kit.Body).Style(s.TextColor(kit.Muted))
				btnLabel := func() string {
					d := data()
					if d.StorageChanging {
						return locales.Migrating()
					}
					if d.Storage == config.JSON {
						return locales.SwitchToSqLite()
					}
					return locales.SwitchToJson()
				}
				kit.Button(btnLabel, func() {
					target := config.JSON
					if data().Storage == config.JSON {
						target = config.SQLite
					}
					actions.Migrate(target)
				}).Disabled(func() bool { return data().StorageChanging })
			})
			kit.Divider()
			ui.DynamicOn(func() string { return data().ConfigPath }, func(cfgPath string) {
				kit.FormValueRow(locales.SettingsFile(), cfgPath, func() {
					kit.Ghost(locales.OpenFolder(), func() {
						_ = mygo.Shell.OpenPath(filepath.Dir(cfgPath))
					}).Style(s.Height(kit.TabH()))
				})
			})
		})
	})
}
