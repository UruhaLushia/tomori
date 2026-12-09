package app

import (
	"context"
	"os"
	"slices"
	"sync"
	"time"

	"github.com/egoist/mygo"
	_ "github.com/egoist/mygo/locales/zh-Hans"
	"github.com/egoist/mygo/ui"

	"github.com/UruhaLushia/tomori/internal/app/page"
	"github.com/UruhaLushia/tomori/internal/config"
	"github.com/UruhaLushia/tomori/internal/java"
	"github.com/UruhaLushia/tomori/internal/kit"
	"github.com/UruhaLushia/tomori/internal/launchrequest"
	"github.com/UruhaLushia/tomori/internal/logstore"
	"github.com/UruhaLushia/tomori/internal/minecraft"
	"github.com/UruhaLushia/tomori/internal/network/download"
	"github.com/UruhaLushia/tomori/internal/resource"
	"github.com/UruhaLushia/tomori/internal/systeminfo"
	"github.com/UruhaLushia/tomori/locales"
)

const (
	minimumWindowWidth  = 760
	minimumWindowHeight = 540
)

type app struct {
	ctx                 context.Context
	shutdown            context.CancelFunc
	workers             sync.WaitGroup
	operationID         uint64
	manifestID          uint64
	scanID              uint64
	scanCancel          context.CancelFunc
	javaID              uint64
	operations          map[uint64]*operation
	operationOrder      []uint64
	activeOperations    int
	downloadRows        []page.DownloadJob
	downloadClosed      time.Time
	manifestCancel      context.CancelFunc
	games               map[string]*gameSession
	downloadBudget      *download.Budget
	logFile             *logstore.File
	logMu               sync.Mutex
	logQueueMu          sync.Mutex
	logWake             chan struct{}
	logPending          []page.LogLine
	logPendingStart     int
	logScheduled        bool
	logStore            *logstore.Store
	logLimitError       string
	logHistory          logHistoryState
	logRevision         uint64
	win                 *mygo.Window
	zoomWorkArea        mygo.Rectangle
	zoomApplied         int
	zoomPending         *zoomPreview
	zoomOutline         zoomOutlineState
	tray                *mygo.Tray
	trayFailed          bool
	launcherVisibility  config.LauncherVisibility
	waitingForGames     bool
	forceQuit           bool
	recreatingWindow    bool
	fpsWindow           *mygo.Window
	fpsWindowClosing    bool
	fpsRev              *ui.Signal[uint64]
	fpsCancel           func()
	fpsMu               sync.Mutex
	fpsFrameStart       time.Time
	fpsFrameCount       int
	fpsWarmup           bool
	fpsSamples          []fpsSample
	fpsAccelerated      bool
	cfg                 *config.Config
	store               *config.Store
	pages               pageState
	home                homeState
	settingsDirectories []config.GameDirectory
	storageChanging     bool
	storageError        string
	pathBusy            bool
	shortcutBusy        bool
	directoryPicker     directoryPicker
	directoryEditor     directoryEditor
	resources           resourceState
	resourceImport      resourceImportState
	instanceContent     instanceContentState
	servers             serverState
	appearance          appearanceState
	dialogs             dialogState
	packBrowser         packBrowserState
	instanceSettings    page.InstanceSettingsData
	instanceEdit        instanceEditState
	instanceCopy        instanceCopyState
	worldEdit           worldEditState
	worldArchive        worldArchiveState
	worldBackups        worldBackupsState
	screenshotEdit      screenshotEditState
	logDiagnostic       logDiagnosticState
	packExport          packExportState
	packUpdate          packUpdateState
	packAssociate       packAssociateState
	packRestore         packRestoreState
	packRecovery        packRecoveryState
	components          componentsState
	loaderCatalog       loaderCatalogState
	icons               instanceIconState
	cacheError          string
	cacheStatus         string
	cacheUsage          cacheUsageState
	authID              uint64
	authCancel          context.CancelFunc
	authBusy            bool
	authCode            string
	authURL             string
	authStatus          string
	accountError        string
	externalAuth        externalAuthState
	accountMu           sync.Mutex
	accountUpdates      []accountUpdate
	avatars             map[string]accountAvatar
	avatarID            uint64

	section       *ui.Signal[int]
	page          *ui.Signal[int]
	pageDirection int
	sectionScroll *ui.ScrollState
	navMode       *ui.Signal[int]

	downloadCategory      *ui.Signal[string]
	downloadCategoryStrip kit.ScrollTabsState
	downloadVersionQuery  *ui.Signal[string]
	downloadVersionFilter *ui.Signal[int]

	versions        []minecraft.VersionSummary
	manifestError   string
	manifestLoading bool

	openSection *ui.Signal[int]

	installed           map[string]bool
	installedList       []minecraft.Instance
	java                []java.Runtime
	javaLoading         bool
	javaDownloading     bool
	javaDownloadOpen    *ui.Signal[bool]
	javaDownloadRequest java.DownloadRequest
	instancesReady      bool
	launchRequests      []launchrequest.Request
	fonts               []string
	fontsLoading        bool
	memory              systeminfo.Memory
	memoryError         string

	logs     []page.LogLine
	logStart int

	downloadOpen    *ui.Signal[bool]
	notices         []ui.Toast
	toastCtx        *ui.Context
	zoomToastCancel func()
	installSpace    spaceAssessment
	packSpace       spaceAssessment
	resourceSpace   spaceAssessment
	packUpdateSpace spaceAssessment

	cfgRev       *ui.Signal[uint64]
	fontsRev     *ui.Signal[uint64]
	zoomRev      *ui.Signal[uint64]
	downloadsRev *ui.Signal[uint64]
	instancesRev *ui.Signal[uint64]
	homeRev      *ui.Signal[uint64]
	accountsRev  *ui.Signal[uint64]
	logsRev      *ui.Signal[uint64]
	javaRev      *ui.Signal[uint64]
	memoryRev    *ui.Signal[uint64]
	dialogsRev   *ui.Signal[uint64]
}

func (a *app) initSignals() {
	a.section = ui.NewSignal(0)
	a.page = ui.NewSignal(0)
	a.openSection = ui.NewSignal(-1)
	a.sectionScroll = ui.NewScrollState()
	a.navMode = ui.NewSignal(a.cfg.Appearance.Navigation)
	a.downloadCategory = ui.NewSignal(string(resource.Mod))
	a.downloadVersionQuery = ui.NewSignal("")
	a.downloadVersionFilter = ui.NewSignal(0)
	a.javaDownloadOpen = ui.NewSignal(false)
	a.downloadOpen = ui.NewSignal(false)
	a.cfgRev = ui.NewSignal[uint64](0)
	a.fontsRev = ui.NewSignal[uint64](0)
	a.zoomRev = ui.NewSignal[uint64](0)
	a.downloadsRev = ui.NewSignal[uint64](0)
	a.instancesRev = ui.NewSignal[uint64](0)
	a.homeRev = ui.NewSignal[uint64](0)
	a.accountsRev = ui.NewSignal[uint64](0)
	a.logsRev = ui.NewSignal[uint64](0)
	a.javaRev = ui.NewSignal[uint64](0)
	a.memoryRev = ui.NewSignal[uint64](0)
	a.dialogsRev = ui.NewSignal[uint64](0)
	a.fpsRev = ui.NewSignal[uint64](0)
	a.directoryPicker.rev = ui.NewSignal[uint64](0)
}

func (a *app) bump(sig *ui.Signal[uint64]) {
	if sig != nil {
		sig.Set(sig.Peek() + 1)
	}
}

func Run(request launchrequest.Request) error {
	mygo.App.SetName("tomori")
	if !mygo.App.RequestSingleInstanceLock() {
		return nil
	}
	store, err := config.Open()
	if err != nil {
		return err
	}
	configureGPU(store.Config.Appearance.GPU)
	if err := os.MkdirAll(store.LogDir(), 0o755); err != nil {
		return err
	}
	logs, err := store.LogStore()
	if err != nil {
		return err
	}
	logFile, err := logs.Open("launcher.log", true)
	if err != nil {
		return err
	}
	defer func() { _ = logFile.Close() }()
	mygo.App.SetPath(mygo.PathUserData, store.Dir())
	a := &app{
		cfg:            &store.Config,
		store:          store,
		installed:      map[string]bool{},
		downloadBudget: download.NewBudget(store.Config.Download.Workers, max(store.Config.Download.Workers, store.Config.Download.Connections)),
	}
	a.initSignals()
	a.ctx, a.shutdown = context.WithCancel(context.Background())
	a.logFile = logFile
	a.logStore = logs
	mygo.App.SetLanguages("zh-Hans", "en")
	mygo.App.OnLocaleChanged(func(string) { a.updateTray() })
	mygo.App.OnActivate(func(bool) { a.showLauncher() })
	mygo.App.OnSecondInstance(func(args []string, directory string) {
		if a.win != nil {
			a.win.Update(func() { a.receiveArguments(args, directory) })
			return
		}
		a.receiveArguments(args, directory)
	})
	mygo.App.OnOpenURL(func(raw string) {
		if a.win != nil {
			a.win.Update(func() { a.receiveURL(raw) })
			return
		}
		a.receiveURL(raw)
	})
	mygo.App.SetLocale(a.cfg.Appearance.Language)
	if !request.URL {
		a.receiveLaunchRequest(request)
	}
	if err := mygo.App.RegisterURLScheme("tomori"); err != nil {
		a.logf(locales.CouldNotRegisterUrlHandler(), err)
	}
	a.settingsDirectories = slices.Clone(a.cfg.Directories.Entries)
	mygo.App.SetWindowStateStore(windowStateStore{app: a})
	mygo.Theme.SetSource(a.appearanceSource())
	mygo.App.WhenReady(func() {
		a.applyAppearance(mygo.Theme.IsDark())
		a.warmup()
		a.createMainWindow()
		a.startLogUpdates()
		a.win.Update(a.bootstrap)
	})
	err = mygo.App.Run()
	a.shutdown()
	a.workers.Wait()
	a.applyAccountUpdates()
	a.flushPlayHistory()
	if saveErr := a.store.Save(a.cfg.Clone()); saveErr != nil {
		return saveErr
	}
	return err
}

func (a *app) bootstrap() {
	a.logf("%s", locales.TomoriStarted())
	for _, identity := range a.cfg.Accounts.Entries {
		a.loadAccountAvatar(identity)
	}
	a.scanInstalled()
	a.loadPackRecoveries(true)
	a.rescanJava()
	a.loadMemory()
	a.prepareCache()
	a.reclaimStartupMemory()
}
