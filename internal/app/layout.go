package app

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/UruhaLushia/tomori/internal/config"
	"github.com/UruhaLushia/tomori/internal/kit"
)

func (a *app) view() {
	c := ui.Current()
	a.toastCtx = c
	c.Post(a.flushNotices)
	ui.Effect(func() {
		a.zoomRev.Get()
		a.applyZoom()
	})
	root := ui.Box().Style(kit.Body.Attr(), s.Width(s.Fill), s.Height(s.Fill), s.Background(kit.Window))
	root.Children(func() {
		ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill)).Children(func() {
			a.topBar()
			pad := float32(12)
			ui.Row().Style(s.Grow(1), s.MinWidth(0), s.MinHeight(0), s.Padding(0, pad, pad, pad), s.Gap(8)).Children(func() {
				a.sidebar()
				a.content()
			})
		})
		a.fpsMeter()
	})
	a.dialogsView()
	a.resourcesView()
	a.resourceImportView()
	a.directoryEditorView()
	a.packImportView()
	a.instanceSettingsView()
	a.instanceEditView()
	a.instanceCopyView()
	a.worldEditView()
	a.worldArchiveView()
	a.worldBackupsView()
	a.screenshotEditView()
	a.serverEditView()
	a.appearanceView()
	a.logDiagnosticView()
	a.packExportView()
	a.packUpdateView()
	a.packAssociateView()
	a.packRestoreView()
	a.packRecoveryView()
	a.componentsView()
	a.notificationsView()
}

func (a *app) content() {
	ui.Column().Key("page-content").Style(s.Grow(1), s.MinWidth(0), s.MinHeight(0), s.Height(s.Fill), s.Gap(0), s.Overflow(s.Clip)).Children(func() {
		page := ui.Box().Style(s.Grow(1), s.Width(s.Fill))
		page.Children(func() {
			a.pagePanel()
		})
	})
}

func (a *app) pagePanel() {
	frame := ui.Box().Style(s.Width(s.Fill), s.Height(s.Fill))
	frame.Children(func() {
		panel := ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.MinWidth(0), s.MinHeight(0), s.Background(kit.Surface), s.BorderWidth(1), s.BorderColor(kit.LineSoft), s.Radius(kit.RadiusL), s.Overflow(s.Clip))
		panel.Children(func() {
			ui.DynamicOn(a.page.Get, func(p int) {
				page := ui.Column().Key(p).Style(s.Width(s.Fill), s.Height(s.Fill), s.MinWidth(0), s.MinHeight(0))
				kit.NavigationPageMotion(page, a.navMode.Peek() == config.NavTop, a.pageDirection).Children(func() { a.sectionPanel(p) })
			})
		})
	})
}

func (a *app) sectionPanel(p int) {
	if p == pageHome {
		a.homePage()
		return
	}
	if p == pageInstances {
		a.instancesPage()
		return
	}
	if len(sections[sectionOf(p)].items) > 0 && p != pageLogs {
		a.topSectionLayout()
		return
	}
	kit.Page(func() {
		a.pageContent(p)
	})
}

func (a *app) pageContent(p int) {
	switch p {
	case pageInstances:
		a.instancesPage()
	case pageAccount:
		a.accountPage()
	case pageGame:
		a.gamePage()
	case pageJava:
		a.javaPage()
	case pageGeneral:
		a.generalPage()
	case pageDownload:
		a.downloadPage()
	case pageNetwork:
		a.networkPage()
	case pageAppearance:
		a.appearancePage()
	case pageLogs:
		a.logsPage()
	case pageStatistics:
		a.statisticsPage()
	case pageAbout:
		a.aboutPage()
	}
}
