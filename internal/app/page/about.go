package page

import (
	"path/filepath"
	"runtime"

	"github.com/UruhaLushia/tomori/internal/kit"
	"github.com/UruhaLushia/tomori/locales"
	"github.com/egoist/mygo"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func About(configPath string) {
	ui.Column().Style(s.Width(s.Fill), s.NoShrink(true), s.Gap(24)).Children(func() {
		kit.Group(locales.Apply(), func() {
			ui.Row().Style(s.Width(s.Fill), s.Padding(16, 0), s.Gap(12), s.Align(s.Center)).Children(func() {
				kit.InstanceIcon(nil, 48)
				ui.Column().Style(s.Grow(1), s.MinWidth(0)).Children(func() {
					kit.Label("Tomori", kit.Strong)
					kit.Label(locales.EvenWhenLostTheLightRemains(), kit.Caption)
				})
			})
		})
		kit.Group(locales.Information(), func() {
			kit.FormValueRow(locales.Version(), "0.1.0", nil)
			kit.Divider()
			kit.FormValueRow(locales.Environment(), runtime.GOOS+" · "+runtime.GOARCH, nil)
			kit.Divider()
			kit.FormValueRow(locales.SettingsFile(), configPath, func() {
				kit.Ghost(locales.OpenFolder(), func() { _ = mygo.Shell.OpenPath(filepath.Dir(configPath)) }).Style(s.Height(kit.TabH()))
			})
		})
		kit.Group(locales.Credits(), func() {
			creditRow("mygo", locales.NativeUiFramework(), "https://github.com/egoist/mygo")
			kit.Divider()
			creditRow("piko", locales.ParallelRangesForLargeFiles(), "https://github.com/UruhaLushia/piko")
			kit.Divider()
			creditRow("Modrinth", locales.ModAndResourcePlatform(), "https://modrinth.com")
			kit.Divider()
			creditRow("CurseForge", locales.ModAndResourcePlatform(), "https://www.curseforge.com/minecraft")
			kit.Divider()
			creditRow("MC 百科 / HMCL", locales.ChineseModNameCatalog(), "https://www.mcmod.cn")
			kit.Divider()
			creditRow("BMCLAPI", locales.DownloadMirrorBangbang93(), "https://bmclapi2.bangbang93.com")
			kit.Divider()
			creditRow("Mojang", locales.VersionManifestAndGameFiles(), "https://www.minecraft.net")
		})
		kit.Group(locales.Legal(), func() {
			kit.FormValueRow(locales.License(), "GPL-3.0", nil)
			kit.Divider()
			kit.FormValueRow(locales.Copyright(), "© 2026 Tomori", nil)
		})
	})
}

func creditRow(name, desc, url string) {
	kit.FormRow(name, desc, func() {
		kit.IconButton(kit.External, false, func() { _ = mygo.Shell.OpenExternal(url) }).Style(s.Size(28, 28)).Label(locales.OpenWebsite()).Tooltip(locales.OpenWebsite())
	})
}
