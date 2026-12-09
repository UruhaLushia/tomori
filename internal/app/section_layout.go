package app

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/UruhaLushia/tomori/internal/config"
	"github.com/UruhaLushia/tomori/internal/kit"
)

// topSectionLayout keeps secondary pages in the page header when the primary
// navigation is in the top bar. The content below it remains a single scroll
// region so changing a tab never moves the shell or the window controls.
func (a *app) topSectionLayout() {
	pad := kit.Pad()
	ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.MinWidth(0), s.MinHeight(0)).Children(func() {
		ui.Box().Style(s.Width(s.Fill), s.Margin(pad, pad, 0, pad), s.NoShrink(true)).Children(func() {
			kit.FormColumn(func() {
				ui.DynamicOn(func() struct {
					page int
					top  bool
				} {
					return struct {
						page int
						top  bool
					}{a.page.Get(), a.navMode.Get() != config.NavSidebar}
				}, func(st struct {
					page int
					top  bool
				}) {
					sec := sectionOf(st.page)
					title := pageName(st.page)
					var tabs func()
					if st.top {
						title = sections[sec].name()
						tabs = func() {
							ui.Row().Style(s.Wrap(true), s.Gap(4), s.Align(s.Center)).Children(func() {
								for _, item := range sections[sec].items {
									it := item
									kit.NavTab(it.name(), func() bool { return a.page.Get() == it.page }, func() { a.goPage(it.page) }).Key(it.page) // nav:shell
								}
							})
						}
					}
					kit.PageHeader(title, "", tabs, nil)
				})
			})
		})
		ui.Box().Style(s.Grow(1), s.Width(s.Fill), s.MinHeight(0)).Children(func() {
			ui.ScrollView().Scrollbars(false).Style(s.Width(s.Fill), s.Height(s.Fill)).TrackScroll(a.sectionScroll).Children(func() {
				ui.Column().Style(s.Width(s.Fill), s.NoShrink(true), s.Padding(12, pad, pad, pad)).Children(func() {
					kit.FormColumn(func() {
						ui.DynamicOn(a.page.Get, func(p int) {
							ui.Box().Key(p).Style(s.Width(s.Fill)).Children(func() {
								a.pageContent(p)
							})
						})
					})
				})
			})
			ui.Show(func() bool { return a.sectionScroll.Y() > 0 }, func() {
				ui.Box().Style(s.Position(s.Absolute), s.Top(0), s.Left(0), s.Right(0), s.Height(1), s.Background(kit.LineSoft)).PassThrough(true)
			})
		})
	})
}
