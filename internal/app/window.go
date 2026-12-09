package app

import (
	"strconv"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/UruhaLushia/tomori/internal/config"
	"github.com/UruhaLushia/tomori/internal/kit"
	"github.com/UruhaLushia/tomori/locales"
)

func (a *app) topBar() {
	c := ui.Current()
	pad := float32(12)
	size := c.Size()
	iconsOnly := ui.NewMemo(func() bool {
		kit.ScaleVersion.Get()
		needed := float32(260)
		for _, sec := range sections {
			needed += kit.TextWidth(sec.name(), kit.Strong) + 48
		}
		return needed > size.Get().Width
	})
	bar := ui.Row().Key("window-topbar").Style(
		style.Height(func() style.Length {
			kit.ScaleVersion.Get()
			return style.Px(kit.H(42, kit.Body))
		}),
		style.NoShrink(true), style.Width(style.Fill),
		style.Padding(0, pad, 0, 16), style.Gap(8),
		style.Background(kit.Window), style.Align(style.Center),
	)
	bar.DragWindow()
	bar.Children(func() {
		kit.Label(locales.Tomori(), kit.Strong).Key("window-title")

		ui.Show(func() bool { return a.navMode.Get() == config.NavTop }, func() {
			ui.Box().Key("top-navigation-gap").Style(style.Width(4))
			ui.Row().Key("top-navigation").Style(style.Gap(4), style.Align(style.Center)).Children(func() {
				ui.Show(iconsOnly, func() {
					for i := range sections {
						sec := sections[i]
						idx := i
						kit.IconButton(sectionIcon(idx), func() bool { return a.section.Get() == idx }, func() { a.goPage(sec.page) }).
							Key("top-nav-" + strconv.Itoa(idx)).Style(style.Size(32, 32)).Label(sec.name()).Tooltip(sec.name()) // nav:shell
					}
				}, func() {
					for i := range sections {
						sec := sections[i]
						idx := i
						kit.NavPill(sectionIcon(idx), sec.name(), func() bool { return a.section.Get() == idx }, func() {
							a.goPage(sec.page) // nav:shell
						}).Key("top-nav-"+strconv.Itoa(idx)).Style(style.NoShrink(true), style.Height(kit.TabH()), style.Padding(0, 8), style.Gap(8))
					}
				})
			})
		})

		ui.Spacer().Key("topbar-spacer")
		a.titleBarActions()
	})
}

func (a *app) titleBarActions() {
	ui.Row().Key("topbar-actions").Style(style.NoShrink(true), style.Gap(4), style.Align(style.Center)).Children(func() {
		a.packRecoveryButton()
		ui.Box().Key("download-slot").Style(style.Width(28), style.Height(28), style.NoShrink(true)).Children(func() { a.downloadButton() })
		ui.DynamicOn(kit.DarkSig.Get, func(dark bool) {
			themeIcon, themeLabel := kit.Moon, locales.SwitchToDarkMode()
			if dark {
				themeIcon, themeLabel = kit.Sun, locales.SwitchToLightMode()
			}
			kit.IconButton(themeIcon, false, a.toggleTheme).Key("theme-toggle").Style(style.Size(28, 28)).Label(themeLabel)
		})
		ui.Row().Key("window-controls").Style(style.NoShrink(true), style.Gap(4), style.Align(style.Center)).Children(func() {
			kit.WindowButton(kit.Minus, false, a.minimize).Style(style.Size(28, 28)).Label(locales.Minimize())
			kit.WindowButton(kit.Square, false, a.maximize).Style(style.Size(28, 28)).Label(locales.MaximizeRestore())
			kit.WindowButton(kit.Close, true, a.closeWindow).Style(style.Size(28, 28)).Label(locales.Close())
		})
	})
}

func (a *app) toggleTheme() {
	a.cfg.Appearance.ColorMode = config.ColorDark
	if kit.Dark() {
		a.cfg.Appearance.ColorMode = config.ColorLight
	}
	a.appearanceChanged()
}

func (a *app) minimize() {
	if a.win != nil {
		go a.win.Minimize()
	}
}

func (a *app) maximize() {
	if a.win != nil {
		go a.win.ToggleMaximize()
	}
}

func (a *app) closeWindow() {
	if a.win != nil {
		go a.win.Close()
	}
}
