package app

import (
	"time"

	"github.com/egoist/mygo"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/UruhaLushia/tomori/internal/account"
	"github.com/UruhaLushia/tomori/internal/app/page"
	"github.com/UruhaLushia/tomori/internal/config"
	"github.com/UruhaLushia/tomori/internal/java"
	"github.com/UruhaLushia/tomori/internal/kit"
	"github.com/UruhaLushia/tomori/internal/launchrequest"
	"github.com/UruhaLushia/tomori/internal/minecraft"
	"github.com/UruhaLushia/tomori/internal/resource"
	"github.com/UruhaLushia/tomori/internal/resourcecatalog"
	"github.com/UruhaLushia/tomori/internal/systeminfo"
	"github.com/UruhaLushia/tomori/locales"
)

type pageState struct {
	home             page.HomeState
	instances        page.Instances
	components       page.Components
	instanceSettings page.InstanceSettings
	game             page.Game
	download         page.Download
	logs             page.Logs
	statistics       page.Statistics
	appearance       page.Appearance
	downloadTasks    page.DownloadTasks
	directoryPicker  page.DirectoryPicker
	packBrowser      page.PackBrowser
	packUpdate       page.PackUpdate
	resources        page.Resources
}

func (a *app) homePage() {
	c := ui.Current()
	a.refreshHome()
	loadRecentIcons := func() {
		for _, r := range a.homeRecent() {
			a.loadInstanceIcon(r.Instance)
		}
	}
	loadRecentIcons()
	ui.Watch(func() int {
		a.homeRev.Get()
		a.instancesRev.Get()
		return len(a.homeRecent())
	}, func(_, _ int) {
		loadRecentIcons()
	})
	homeMemo := ui.NewMemoFunc(a.homeData, nil)
	var stopTimer func()
	var tick func()
	tick = func() {
		stopTimer = c.After(time.Second, func() {
			if a.ctx.Err() != nil || a.page.Peek() != pageHome {
				return
			}
			a.refreshHome()
			if len(a.games) > 0 {
				a.bump(a.homeRev)
			}
			tick()
		})
	}
	tick()
	ui.OnCleanup(func() {
		if stopTimer != nil {
			stopTimer()
			stopTimer = nil
		}
	})

	a.pages.home.View(homeMemo.Get, page.HomeActions{
		OpenLibrary:   func() { a.goPage(pageInstances) }, // nav:link
		OpenDirectory: func() { instance, _ := a.instanceByKey(a.currentVersion()); a.openDirectory(instance.InstanceDir) },
		Select:        a.selectVersion,
		OpenDetails: func() {
			instance, _ := a.instanceByKey(a.currentVersion())
			a.goPage(pageInstances) // nav:link
			a.pages.instances.Open(instance.Key())
		},
		OpenRecent:     a.openHomeRecent,
		LaunchRecent:   a.launchHomeRecent,
		LoadIcon:       a.loadInstanceIcon,
		SelectAccount:  a.selectAccount,
		AddAccount:     a.dialogs.accounts.ShowAdd,
		ManageAccounts: func() { a.goPage(pageAccount) }, // nav:link
		Launch:         a.launch,
		Stop:           func() { instance, _ := a.instanceByKey(a.currentVersion()); a.stopInstance(instance.Key()) },
		New:            func() { a.openInstall("") },
		LaunchInstance: a.launchVersion,
		Menu: func(trigger ui.Element) {
			instance, _ := a.instanceByKey(a.currentVersion())
			page.InstanceContextMenu(trigger, instance, func() page.InstancesData {
				a.downloadsRev.Get()
				a.instancesRev.Get()
				return page.InstancesData{Busy: a.tasksFull() || a.pathBusy, InUse: a.instanceInUse, Activity: a.instanceActivity}
			}, page.InstancesActions{
				Settings: a.openInstanceSettings, RefreshContent: a.refreshHome,
				Open: a.openDirectory, Repair: a.repair, Edit: a.openInstanceEdit, Copy: a.openInstanceCopy, Shortcut: a.openInstanceShortcut,
				CopyLink: func(key string) { c.WriteClipboard(launchrequest.Link(key)) }, Export: a.openPackExport, UpdatePack: a.openPackUpdate, AssociatePack: a.openPackAssociate, RestorePack: a.openPackRestore, Components: a.openComponents,
			}, func() { a.goPage(pageInstances); a.pages.instances.Open(instance.Key()) }) // nav:link
		},
		Recover: func() {
			if a.home.failureAction == "login" {
				identity, _ := a.cfg.SelectedAccount()
				a.dialogs.accounts.Reauthenticate(identity, a.accountActions())
			} else {
				instance, _ := a.instanceByKey(a.currentVersion())
				a.repair(instance.Key())
			}
		},
		ViewLog: func() {
			a.goPage(pageLogs) // nav:link
			if a.home.failureLog != "" {
				a.chooseLogHistory(a.home.failureLog)
			}
		},
	})
}

func (a *app) homeData() page.HomeData {
	a.homeRev.Get()
	a.instancesRev.Get()
	a.cfgRev.Get()
	a.accountsRev.Get()
	a.downloadsRev.Get()
	a.memoryRev.Get()
	identity, _ := a.cfg.SelectedAccount()
	instance, _ := a.instanceByKey(a.currentVersion())
	recent := a.homeRecent()
	activity := a.instanceActivity(instance.Key())
	progress := float64(-1)
	since, otherSince := time.Time{}, time.Time{}
	otherRunning, busyStatus := "", ""
	if session := a.games[instance.Key()]; session != nil {
		since = session.playedAt
		if op := a.operations[session.token]; op != nil && (op.job.data.Total > 0 || len(op.job.data.Files) > 0) {
			progress = op.job.data.Fraction()
		}
	}
	for key, session := range a.games {
		if key != instance.Key() && session.activity.Running {
			otherRunning, otherSince = session.name, session.playedAt
			break
		}
	}
	for _, op := range a.operations {
		if op.job.data.Active {
			busyStatus = op.job.data.Status
			break
		}
	}
	if a.authBusy {
		busyStatus = locales.SigningIn() + " " + identity.Name + "…"
	}
	failure := ""
	if a.home.failureKey == instance.Key() {
		failure = a.home.failure
	}
	accounts := make([]kit.AccountItem, 0, len(a.cfg.Accounts.Entries))
	for _, entry := range a.cfg.Accounts.Entries {
		kind := entry.Label()
		if entry.Kind == account.Yggdrasil {
			kind = kit.MetaLine(entry.ServerName, entry.ServerURL)
		}
		accounts = append(accounts, kit.AccountItem{ID: entry.ID, Name: entry.Name, Kind: kind, Avatar: a.avatars[entry.ID].bitmap, Initial: entry.Initial(), Current: entry.ID == identity.ID})
	}
	return page.HomeData{
		Current:    instance,
		Instances:  a.installedList,
		Icons:      a.icons.bitmaps,
		Recent:     recent,
		Statistics: a.homeStatistics(instance.Key()),
		Usage:      page.HomeUsage{CPUTotal: a.home.cpu, CPUGame: a.home.gameCPU, CPULauncher: a.home.launcherCPU, MemUsedMiB: a.memory.UsedMiB, MemGameMiB: a.home.gameMiB, MemTotalMiB: a.memory.TotalMiB, LauncherMiB: a.home.launcherMiB, Ready: a.home.cpuReady},
		Loading:    a.home.cancel != nil,
		Account:    identity,
		Avatar:     a.avatars[identity.ID].bitmap,
		Accounts:   accounts,
		Busy:       a.tasksFull() || a.pathBusy || a.authBusy || a.instanceInUse(instance.Key()),
		Launching:  activity.Active,
		Running:    activity.Running,
		Finishing:  activity.Finishing,
		Canceling:  activity.Canceling,
		Status:     activity.Status,
		Progress:   progress, Since: since, OtherRunning: otherRunning, OtherSince: otherSince,
		BusyStatus: busyStatus, Failure: failure, FailureAction: a.home.failureAction, Activity: a.instanceActivity,
	}
}

func (a *app) statisticsPage() {
	a.refreshHome()
	loadIcons := func() {
		for _, instance := range a.installedList {
			a.loadInstanceIcon(instance)
		}
	}
	loadIcons()
	ui.Watch(func() int {
		a.instancesRev.Get()
		return len(a.installedList)
	}, func(_, _ int) {
		loadIcons()
	})
	a.pages.statistics.View(a.statisticsData)
}

func (a *app) statisticsData() page.StatisticsData {
	a.homeRev.Get()
	a.instancesRev.Get()
	a.cfgRev.Get()
	instance, _ := a.instanceByKey(a.currentVersion())
	return page.StatisticsData{
		Statistics: a.homeStatistics(instance.Key()),
		Icons:      a.icons.bitmaps,
	}
}

func (a *app) instancesPage() {
	c := ui.Current()
	syncInstances := func() {
		if a.cfg.Appearance.LibraryView == 1 {
			a.refreshHome()
		}
		a.pages.instances.SetViewMode(a.cfg.Appearance.LibraryView, len(a.installedList) > 0)
		wasDetail := a.pages.instances.DetailOpen()
		instance, ok := a.pages.instances.Selected(a.installedList)
		if wasDetail && !a.pages.instances.DetailOpen() {
			a.resetInstanceContent()
			a.closeResources()
		}
		if ok && a.pages.instances.DetailOpen() {
			a.inspectInstance(instance, false)
			kind := a.pages.instances.ResourceKind()
			if kind.Valid() && (!a.resources.data.Open || !a.resources.data.Embedded || a.resources.instance.Key() != instance.Key() || a.resources.instance.GameVersion != instance.GameVersion || a.resources.instance.Loader != instance.Loader || a.resources.data.Kind != kind) {
				a.openInstanceResources(instance.Key(), kind, true)
			}
		}
		if ok && a.pages.instances.DetailOpen() {
			a.inspectServers(instance, false)
		} else {
			a.releaseServers()
		}
	}
	ui.Watch(func() [2]uint64 {
		return [2]uint64{a.instancesRev.Get(), a.cfgRev.Get()}
	}, func(_, _ [2]uint64) {
		syncInstances()
	})
	a.pages.instances.View(a.instancesData, page.InstancesActions{
		New:           func() { a.openInstall("") },
		ViewChanged:   a.saveConfig,
		AssessInstall: a.assessInstall,
		Reorder:       a.reorderInstance,
		Install:       a.install,
		Loaders:       a.loadLoaderVersions,
		Repair:        a.repair,
		Launch:        a.launchVersion,
		Stop:          a.stopInstance,
		Refresh: func() {
			a.scanInstalled()
			if instance, ok := a.pages.instances.Selected(a.installedList); ok && a.pages.instances.DetailOpen() {
				a.inspectInstance(instance, true)
			}
		},
		Open:       a.openDirectory,
		OpenFile:   a.openFile,
		Settings:   a.openInstanceSettings,
		Edit:       a.openInstanceEdit,
		Components: a.openComponents,
		Copy:       a.openInstanceCopy,
		Shortcut:   a.openInstanceShortcut,
		CopyLink: func(key string) {
			c.WriteClipboard(launchrequest.Link(key))
			a.notify(locales.LinkCopied(), "", false)
		},
		Export:        a.openPackExport,
		UpdatePack:    a.openPackUpdate,
		AssociatePack: a.openPackAssociate,
		RestorePack:   a.openPackRestore,
		Import:        a.openPackImport,
		BrowsePacks:   a.openPackBrowser,
		RefreshContent: func() {
			if a.pages.instances.ServersOpen() {
				a.refreshServers()
				return
			}
			if a.resources.data.Embedded && !a.pages.instances.ResourceKind().Valid() {
				a.closeResources()
			}
			if instance, ok := a.pages.instances.Selected(a.installedList); ok {
				a.inspectInstance(instance, true)
			}
		},
		Content: func(kind resource.Kind) {
			if instance, ok := a.pages.instances.Selected(a.installedList); ok {
				a.openInstanceResources(instance.Key(), kind, true)
			}
		},
		ResourceActions: a.resourceActions(),
		LoadThumbnail:   a.loadContentThumbnail,
		LoadIcon: func(v minecraft.Instance) {
			a.loadInstanceIcon(v)
			if cur, ok := a.pages.instances.Selected(a.installedList); ok && cur.Key() == v.Key() && a.pages.instances.DetailOpen() {
				syncInstances()
			}
		},
		LoadWorld:      a.loadWorldMetadata,
		EditWorld:      a.openWorldEdit,
		WorldArchive:   a.openWorldArchive,
		WorldPacks:     a.openWorldPacks,
		Preview:        a.previewScreenshot,
		ClosePreview:   a.closeScreenshotPreview,
		EditScreenshot: a.openScreenshotEdit,
		Leave: func() {
			a.resetInstanceContent()
			a.closeResources()
			a.releaseServers()
		},
		ServerActions: a.serverActions(),
	})
}

func (a *app) instancesData() page.InstancesData {
	a.instancesRev.Get()
	a.cfgRev.Get()
	a.downloadsRev.Get()
	a.dialogsRev.Get()
	instance, ok := a.instanceByKey(a.instanceContent.data.Key)
	if !ok && len(a.installedList) > 0 {
		instance = a.installedList[0]
	}
	a.servers.data.Locked = a.serversBusy()
	a.resources.data.Busy = a.tasksFull() || a.pathBusy || a.instanceInUse(a.resources.instance.Key())
	activity := a.instanceActivity(instance.Key())
	active := ""
	if activity.Active {
		active = instance.Key()
	}
	return page.InstancesData{
		ViewMode:           &a.cfg.Appearance.LibraryView,
		Statistics:         a.libraryStatistics(),
		Space:              a.installSpace.data,
		Loaders:            a.loaderCatalog.data,
		Installed:          a.installedList,
		Versions:           a.versions,
		ManifestLoading:    a.manifestLoading,
		ManifestError:      a.manifestError,
		InstallDirectories: a.installDirectories(),
		Busy:               a.tasksFull() || a.pathBusy,
		InstanceBusy:       a.instanceInUse(instance.Key()),
		Activity:           a.instanceActivity,
		InUse:              a.instanceInUse,
		ContentRoot:        func(v minecraft.Instance) string { return v.ContentDirectory(a.cfg.GameForInstance(v.Key()).Isolate) },
		ActiveInstance:     active,
		Status:             activity.Status,
		Icons:              a.icons.bitmaps,
		Settings:           a.cfg.Instances,
		Content:            a.instanceContent.data,
		Resources:          a.resourceViewData(),
		Servers:            &a.servers.data,
	}
}

func (a *app) accountPage() {
	a.dialogs.accounts.View(a.accountData, a.accountActions())
}

func (a *app) accountData() page.AccountData {
	a.accountsRev.Get()
	a.cfgRev.Get()
	return page.AccountData{
		Accounts: a.cfg.Accounts, TopNavigation: true,
		Locked: a.preparingGames() || a.pathBusy, Busy: a.authBusy,
		Avatar: func(id string) *ui.Bitmap { return a.avatars[id].bitmap },
		Code:   a.authCode, URL: a.authURL, Status: a.authStatus, Error: a.accountError,
		ExternalServer: a.externalAuth.server, ExternalProfiles: a.externalAuth.session.Profiles,
	}
}

func (a *app) accountActions() page.AccountActions {
	return page.AccountActions{
		AddOffline: a.addOffline, Login: a.loginMicrosoft, Select: a.selectAccount,
		Remove: a.removeAccount, Cancel: a.cancelAuth,
		Appearance:    a.openAppearance,
		ExternalBegin: a.beginExternalAuth, ExternalInspect: a.inspectExternalServer, ExternalLogin: a.loginExternal,
		ExternalSelect: a.selectExternalProfile, ExternalClose: a.closeExternalAuth,
		ExternalBack: a.backExternalAuth,
		SaveServer:   a.saveAuthServer, RemoveServer: a.removeAuthServer,
		ClearError: func() { a.accountError = ""; a.bump(a.accountsRev) },
	}
}

func (a *app) gamePage() {
	a.pages.game.View(a.cfg, a.cfgRev, a.memoryData, a.saveConfig)
}

func (a *app) memoryData() (systeminfo.Memory, string) {
	a.memoryRev.Get()
	return a.memory, a.memoryError
}

func (a *app) javaPage() {
	page.Java(a.cfg, a.cfgRev, a.javaData, a.saveConfig)
}

func (a *app) javaData() page.JavaData {
	a.javaRev.Get()
	a.dialogsRev.Get()
	return page.JavaData{
		Java:             a.java,
		JavaLoading:      a.javaLoading,
		JavaDownloading:  a.javaDownloading,
		JavaDownloadOpen: a.javaDownloadOpen,
		DownloadRequest:  &a.javaDownloadRequest,
		RescanJava:       a.rescanJava,
		BrowseJava:       func() { a.browseJava(false) },
		AddJava:          a.addJava,
		CanDeleteJava:    func(runtime java.Runtime) bool { return java.ManagedRoot(a.store.RuntimeDir(), runtime.Path) != "" },
		DeleteJava:       a.deleteJava,
		DownloadJava:     a.downloadJava,
	}
}

func (a *app) generalPage() {
	page.General(a.generalData, page.GeneralActions{
		LanguageChanged: func() { mygo.App.SetLocale(a.cfg.Appearance.Language); a.saveConfig() },
		Migrate:         a.changeStorage,
		LogLimitChanged: a.logLimitChanged,
		LauncherChanged: a.saveConfig,
		Directories: page.DirectoryActions{
			Add: a.addDirectories, Edit: a.editDirectory, Remove: a.removeDirectory, Open: a.openDirectory,
		},
	})
}

func (a *app) generalData() page.GeneralData {
	a.cfgRev.Get()
	a.instancesRev.Get()
	a.logsRev.Get()
	a.dialogsRev.Get()
	counts := make(map[string]int)
	for _, v := range a.installedList {
		counts[v.SourceDir]++
	}
	return page.GeneralData{
		Rev:             a.cfgRev,
		Language:        &a.cfg.Appearance.Language,
		Directories:     a.cfg.Directories,
		DirectoryCounts: counts,
		DirectoryLocked: a.hasTasks() || a.pathBusy || len(a.games) > 0,
		Storage:         a.store.Format(),
		ConfigPath:      a.store.Path(),
		StorageChanging: a.storageChanging,
		StorageError:    a.storageError,
		Logging:         &a.cfg.Logging,
		LogError:        a.logLimitError,
		Launcher:        &a.cfg.Launcher,
	}
}

func (a *app) downloadPage() {
	syncCategory := func(cat string) {
		if cat == downloadCategoryPack && !a.packBrowser.data.Open && !a.dialogs.pack.data.Open {
			a.openDownloadPackBrowser()
		}
		if kind, ok := downloadResourceKind(cat); ok {
			a.ensureDownloadResources()
			a.resources.data.Kind = kind
		}
	}
	ui.Watch(a.downloadCategory.Get, func(cat, _ string) {
		syncCategory(cat)
	})

	ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.MinHeight(0), s.Gap(kit.S12)).Children(func() {
		ui.Show(func() bool {
			a.downloadsRev.Get()
			a.instancesRev.Get()
			a.dialogsRev.Get()
			cat := a.downloadCategory.Get()
			resourceDetail := a.resources.data.Project != nil && cat != downloadCategoryPack && cat != downloadCategoryGame
			packDetail := cat == downloadCategoryPack && a.packBrowser.data.Project != nil
			return !resourceDetail && !packDetail
		}, a.downloadHeader)
		ui.DynamicOn(a.downloadCategory.Get, func(cat string) {
			kit.ContentMotion(ui.Column().Key("download-content-"+cat).Style(s.Grow(1), s.MinHeight(0))).Children(func() {
				switch cat {
				case downloadCategoryGame:
					a.downloadVersions()
				case downloadCategoryPack:
					a.downloadPacks()
				default:
					ui.Show(func() bool {
						a.instancesRev.Get()
						return len(a.installedList) == 0
					}, a.downloadNoTarget, func() {
						a.pages.resources.View(a.resourceViewData, a.resourceActions())
					})
				}
			})
		})
	})
}

func (a *app) networkPage() {
	c := ui.Current()
	a.refreshCacheUsage(false)
	var stopTimer func()
	var tick func()
	tick = func() {
		stopTimer = c.After(cacheUsageInterval, func() {
			if a.ctx.Err() != nil || a.page.Peek() != pageNetwork {
				return
			}
			a.refreshCacheUsage(false)
			a.bump(a.downloadsRev)
			tick()
		})
	}
	tick()
	ui.OnCleanup(func() {
		if stopTimer != nil {
			stopTimer()
			stopTimer = nil
		}
	})
	a.pages.download.View(a.cfg, a.cfgRev, a.downloadData, page.DownloadActions{
		SourceChanged: a.sourceChanged,
		Reload:        a.loadManifest,
		Save:          a.saveConfig,
		ChangeCache:   a.changeCacheDirectory,
		ClearCache:    a.clearCache,
		OpenCache:     func() { a.openDirectory(a.cfg.CacheDirectory()) },
	})
}

func (a *app) downloadData() page.DownloadData {
	a.downloadsRev.Get()
	a.instancesRev.Get()
	a.dialogsRev.Get()
	cacheError := a.cacheError
	if cacheError == "" && a.cacheUsage.err != nil {
		cacheError = a.cacheUsage.err.Error()
	}
	return page.DownloadData{
		VersionCount:   len(a.versions),
		InstalledCount: len(a.installed),
		CacheBusy:      a.hasTasks() || a.pathBusy || a.manifestLoading,
		CacheError:     cacheError,
		CacheStatus:    a.cacheStatus,
		CacheSize:      a.cacheUsage.bytes,
		CacheSizeKnown: a.cacheUsage.known,
	}
}

func (a *app) ensureDownloadResources() {
	r := &a.resources
	kind, ok := downloadResourceKind(a.downloadCategory.Peek())
	if !ok || r.data.FullPage && r.data.Open {
		return
	}
	// The downloads page has no target instance until one is chosen at install
	// time, so browsing starts unconstrained.
	r.request++
	r.instance = minecraft.Instance{}
	r.data = page.ResourcesData{ID: r.request, Open: true, FullPage: true, Kind: kind, Online: true, Source: resourcecatalog.CurseForge, Compatibility: resourcecatalog.CompatibilityFilter{GameVersion: resourcecatalog.AnyCompatibility, Loader: resourcecatalog.AnyCompatibility}}
	a.searchResources("", 0)
}

func (a *app) resourceViewData() *page.ResourcesData {
	a.downloadsRev.Get()
	a.instancesRev.Get()
	a.dialogsRev.Get()
	a.resources.data.Busy = a.tasksFull() || a.pathBusy
	a.resources.data.Targets = a.installedList
	a.resources.data.GameVersions = a.versions
	return &a.resources.data
}

func (a *app) logsPage() {
	if !a.logHistory.initialized {
		ui.Current().Post(func() {
			if a.ctx.Err() == nil && !a.logHistory.initialized {
				a.refreshLogHistory()
			}
		})
	}
	ui.DynamicOn(func() bool { return a.navMode.Get() != config.NavSidebar }, func(showTabs bool) {
		var tabs func()
		if showTabs {
			tabs = func() {
				ui.Row().Style(s.Gap(4)).Children(func() {
					sec := a.section.Peek()
					if sec < 0 || sec >= len(sections) {
						return
					}
					for _, item := range sections[sec].items {
						it := item
						kit.NavTab(it.name(), func() bool { return a.page.Get() == it.page }, func() { a.goPage(it.page) }).Key(it.page) // nav:shell
					}
				})
			}
		}
		a.pages.logs.View(a.logsData, page.LogsActions{
			Tabs:  tabs,
			Clear: a.clearLogs, Refresh: a.refreshLogHistory, Choose: a.chooseLogHistory,
			Analyze:       a.openLogDiagnostic,
			OpenDirectory: func() { a.openDirectory(a.store.LogDir()) },
		})
	})
}

func (a *app) logsData() page.LogsData {
	a.logsRev.Get()
	return page.LogsData{Lines: a.logs, Start: a.logStart, Revision: a.logRevision, History: a.logHistory.data}
}

func (a *app) appearancePage() {
	a.pages.appearance.View(
		&a.cfg.Appearance,
		a.cfgRev,
		func() []string { a.fontsRev.Get(); return a.fonts },
		func() (int, int) { a.zoomRev.Get(); a.cfgRev.Get(); return a.zoomPercent(), a.maxZoom() },
		a.previewZoom,
		a.changeZoom,
		a.appearanceChanged,
		a.gpuChanged,
		a.fpsChanged,
	)
}

func (a *app) aboutPage() {
	page.About(a.store.Path())
}
