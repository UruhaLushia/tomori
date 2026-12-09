package app

import (
	"strings"
	"time"

	"github.com/egoist/mygo/i18n"
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/UruhaLushia/tomori/internal/config"
	"github.com/UruhaLushia/tomori/internal/kit"
	"github.com/UruhaLushia/tomori/locales"
)

const (
	pageHome = iota
	pageInstances
	pageAccount
	pageGame
	pageJava
	pageGeneral
	pageDownload
	pageNetwork
	pageAppearance
	pageLogs
	pageStatistics
	pageAbout
)

const sidebarWidth = 144

type navigationItem struct {
	page int
	name func() string
}

var sections = []struct {
	name  func() string
	page  int
	items []navigationItem
}{
	{locales.HomePage, pageHome, nil},
	{locales.Library, pageInstances, nil},
	{locales.DownloadsPage, pageDownload, nil},
	{locales.Settings, pageGame, []navigationItem{
		{pageGame, locales.Game},
		{pageJava, locales.Java},
		{pageAccount, locales.AccountsPage},
		{pageNetwork, locales.Network},
		{pageGeneral, locales.General},
		{pageAppearance, locales.Appearance},
	}},
	{locales.More, pageLogs, []navigationItem{{pageLogs, locales.Logs}, {pageStatistics, locales.Statistics}, {pageAbout, locales.About}}},
}

var sidebarAnimation = kit.MotionNavRail
var sidebarCloseAnimation = kit.MotionNavRail
var sidebarFadeAnimation = kit.MotionFast

func sectionOf(page int) int {
	for index, section := range sections {
		if section.page == page {
			return index
		}
		for _, item := range section.items {
			if item.page == page {
				return index
			}
		}
	}
	return 0
}

func pageName(page int) string {
	for _, section := range sections {
		if section.page == page {
			return section.name()
		}
		for _, item := range section.items {
			if item.page == page {
				return item.name()
			}
		}
	}
	return ""
}

func pageOrder(page int) int {
	order := 0
	for _, section := range sections {
		if section.page == page {
			return order
		}
		order++
		for _, item := range section.items {
			if item.page == page {
				return order
			}
			order++
		}
	}
	return order
}

func sectionIcon(section int) *ui.SVG {
	switch section {
	case 0:
		return kit.Home
	case 1:
		return kit.Cube
	case 2:
		return kit.Download
	case 3:
		return kit.Sliders
	}
	return kit.Grid
}

func (a *app) sidebar() {
	ui.DynamicOn(a.navMode.Get, func(mode int) {
		switch mode {
		case config.NavIconSidebar:
			a.iconSidebar()
		case config.NavSidebar:
			a.fullSidebar()
		}
	})
}

func (a *app) iconSidebar() {
	ui.Column().Key("navigation-rail").Style(style.Width(48), style.NoShrink(true), style.Height(style.Fill), style.Padding(8), style.Gap(4), style.Radius(kit.RadiusL), style.BorderWidth(1), style.BorderColor(kit.LineSoft), style.Background(kit.Surface)).Children(func() {
		for i, section := range sections {
			sec := section
			idx := i
			kit.SideNavIconButton(sectionIcon(idx), func() bool { return a.section.Get() == idx }, func() { a.goPage(sec.page) }).
				Key(idx).Style(style.Size(32, 32)).Label(sec.name()).Tooltip(sec.name()) // nav:shell
		}
	})
}

func (a *app) fullSidebar() {
	animOpen := ui.Animate(&ui.Transition{Animation: kit.LayoutAnimation(sidebarAnimation), Pose: true})
	animClose := ui.Animate(&ui.Transition{Animation: kit.LayoutAnimation(sidebarCloseAnimation), Pose: true})
	el := ui.Column().Key("navigation-sidebar").Style(
		style.Width(func() style.Length {
			kit.ScaleVersion.Get()
			width := float32(sidebarWidth)
			if strings.HasPrefix(strings.ToLower(i18n.Locale()), "en") {
				width = 184
			}
			st := style.Of(style.FontSize(kit.FontPx(kit.Strong)), style.FontWeight(600))
			for _, sec := range sections {
				width = max(width, ui.ShapeText(sec.name(), st, 1<<20).Width+56)
				for _, item := range sec.items {
					width = max(width, ui.ShapeText(item.name(), st, 1<<20).Width+56)
				}
			}
			return style.Px(width)
		}),
		style.NoShrink(true), style.Height(style.Fill), style.Radius(kit.RadiusL),
		style.BorderWidth(1), style.BorderColor(kit.LineSoft), style.Overflow(style.Clip), style.Background(kit.Surface),
	)
	el.Children(func() {
		ui.ScrollView().Scrollbars(false).Style(style.Width(style.Fill), style.Height(style.Fill)).Children(func() {
			ui.Box().Style(
				style.Width(style.Fill),
				style.Height(func() style.Length {
					kit.ScaleVersion.Get()
					rowHeight := kit.ControlH()
					height := 16 + float32(len(sections))*(rowHeight+4) - 4
					if open := a.openSection.Get(); open >= 0 && open < len(sections) {
						height += sidebarMenuHeight(open)
					}
					return style.Px(height)
				}),
				style.NoShrink(true), style.Padding(8),
			).Children(func() {
				for si := range sections {
					idx := si
					ui.Column().Key(idx).Style(
						style.Position(style.Absolute), style.Top(8), style.Left(8), style.Right(8),
						style.Height(func() style.Length {
							kit.ScaleVersion.Get()
							return style.Px(kit.ControlH())
						}),
						style.Y(func() float32 {
							kit.ScaleVersion.Get()
							rowHeight := kit.ControlH()
							y := float32(idx) * (rowHeight + 4)
							if open := a.openSection.Get(); open >= 0 && open < idx {
								y += sidebarMenuHeight(open)
							}
							return y
						}),
						style.Dynamic(func() style.Attr {
							if open := a.openSection.Get(); open >= 0 && open < idx {
								return animOpen
							}
							return animClose
						}),
					).Children(func() { a.sectionRow(idx) })
				}
			})
		})
	})
}

func sidebarMenuHeight(si int) float32 {
	return float32(len(sections[si].items)) * (kit.TabH() + 4)
}

func (a *app) sectionRow(si int) {
	sec := sections[si]
	open := func() bool { return a.openSection.Get() == si }
	active := func() bool { return a.section.Get() == si && len(sec.items) == 0 }
	row := kit.NavRow(sectionIcon(si), sec.name(), active, func() {
		if a.section.Peek() != si || len(sec.items) == 0 {
			a.goPage(sec.page) // nav:shell
		}
	}).Style(
		style.Height(func() style.Length {
			kit.ScaleVersion.Get()
			return style.Px(kit.ControlH())
		}),
		style.NoShrink(true),
	)
	if len(sec.items) > 0 {
		row.Expanded(open)
		height := func() float32 {
			kit.ScaleVersion.Get()
			return sidebarMenuHeight(si)
		}
		y := func() float32 {
			if open() {
				return 0
			}
			return -height()
		}
		boxAnim := ui.Animate(&ui.Transition{Animation: kit.LayoutAnimation(sidebarAnimation), Pose: true})
		ui.Box().Style(
			style.Position(style.Absolute),
			style.Top(func() style.Length {
				kit.ScaleVersion.Get()
				return style.Px(kit.ControlH())
			}),
			style.Left(0), style.Right(0),
			style.Height(func() style.Length { return style.Px(height()) }),
			style.Overflow(style.ClipY),
			style.Y(y),
			boxAnim,
		).PassThrough(true).Children(func() {
			ui.Column().Style(
				style.Width(style.Fill),
				style.Height(func() style.Length { return style.Px(height()) }),
				style.Y(func() float32 { return -y() }),
				boxAnim,
			).Children(func() {
				selected := func() int {
					p := a.page.Get()
					for index, item := range sec.items {
						if p == item.page {
							return index
						}
					}
					return -1
				}
				kit.NavSubGroup(selected, func() {
					for index, item := range sec.items {
						it := item
						openAnim := sidebarAnimation
						openAnim.Delay = time.Duration(index) * 16 * time.Millisecond
						openTrans := ui.Animate(&ui.Transition{Animation: kit.LayoutAnimation(openAnim), Colors: true, Position: true, Pose: true})
						closeTrans := ui.Animate(&ui.Transition{Animation: kit.LayoutAnimation(sidebarCloseAnimation), Colors: true, Position: true, Pose: true})
						kit.NavSubRow(it.name(), func() bool { return a.page.Get() == it.page }, func() {
							if a.openSection.Peek() == si {
								a.goPage(it.page) // nav:shell
							}
						}).Key(it.page).Style(
							style.NoShrink(true),
							style.Y(func() float32 {
								if open() {
									return 0
								}
								return -4
							}),
							style.Dynamic(func() style.Attr {
								if open() {
									return openTrans
								}
								return closeTrans
							}),
						)
					}
				}).Style(
					style.Margin(4, 0, 0, 0),
					style.Opacity(func() float32 { return boolFloat(open()) }),
					ui.Animate(&ui.Transition{Animation: kit.LayoutAnimation(sidebarFadeAnimation), Opacity: true}),
				)
			})
		})
	}
}

func (a *app) goPage(page int) {
	if page == pageInstances {
		a.closeInstanceDetail()
	}
	cur := a.page.Peek()
	if cur == page {
		return
	}
	a.pageDirection = 1
	if pageOrder(page) < pageOrder(cur) {
		a.pageDirection = -1
	}
	if cur == pageHome {
		a.pages.home.CloseSwitcher()
		a.cancelHomeScan()
		a.home.loadedAt = time.Time{}
	}
	if cur == pageInstances {
		a.pages.instances.CancelInteractions()
		a.cancelHomeScan()
		a.icons.invalidate()
		a.closePackAssociate()
		a.releaseServers()
		a.closeWorldBackups()
		a.closeScreenshotEdit()
		a.releaseInstanceMedia()
	}
	if cur == pageLogs {
		a.releaseLogHistory()
	}
	if cur == pageAppearance {
		a.cancelZoomOutline()
	}
	if cur == pageAccount {
		a.closeAppearance()
		a.closeExternalAuth()
	}
	if a.resources.data.Open && (a.resources.data.Embedded || a.resources.data.FullPage && page != pageDownload) {
		a.closeResources()
	}
	if page == pageAppearance {
		a.loadFonts()
	}
	a.page.Set(page)
	a.sectionScroll.ScrollTo(0, 0)
	sec := sectionOf(page)
	a.section.Set(sec)
	if len(sections[sec].items) > 0 {
		a.openSection.Set(sec)
	} else {
		a.openSection.Set(-1)
	}
}

func (a *app) closeInstanceDetail() {
	if !a.pages.instances.CanGoBack() {
		return
	}
	a.pages.instances.CloseDetail()
	a.resetInstanceContent()
	a.closeResources()
	a.releaseServers()
}

func boolFloat(on bool) float32 {
	if on {
		return 1
	}
	return 0
}
