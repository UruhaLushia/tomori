package page

import (
	"fmt"
	"slices"
	"strings"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/UruhaLushia/tomori/internal/kit"
	"github.com/UruhaLushia/tomori/internal/minecraft"
	"github.com/UruhaLushia/tomori/internal/resource"
	"github.com/UruhaLushia/tomori/internal/resourcecatalog"
	"github.com/UruhaLushia/tomori/locales"
)

type ResourcesData struct {
	ID                                                              uint64
	Open, Online, Loading, EntriesLoading, Busy, Embedded, FullPage bool
	Instance, Root, GameVersion, Loader, Category                   string
	World                                                           string
	Kind                                                            resource.Kind
	CanInstallMods                                                  bool
	Entries                                                         []resource.Entry
	Error, Status, Query                                            string
	Source                                                          resourcecatalog.Source
	Compatibility                                                   resourcecatalog.CompatibilityFilter
	GameVersions                                                    []minecraft.VersionSummary
	Search                                                          resourcecatalog.SearchResult
	SearchOffset                                                    int
	SearchRevision                                                  uint64
	Icons                                                           map[string]*ui.Bitmap
	Animations                                                      map[string][]byte
	Videos                                                          map[string]*ui.VideoPlayer
	Project                                                         *resourcecatalog.Project
	Versions                                                        []resourcecatalog.Version
	Missing                                                         []resourcecatalog.MissingFile
	MissingOpen                                                     bool
	MissingBusy                                                     bool
	MissingError, MissingStatus                                     string
	UpdatesOpen, UpdatesLoading                                     bool
	UpdateSource                                                    resourcecatalog.Source
	UpdateCheck                                                     *resourcecatalog.UpdateCheck
	UpdateError                                                     string
	UpdateDetail                                                    *resourcecatalog.ResourceUpdate
	UpdateDetails                                                   resourcecatalog.VersionDetails
	Targets                                                         []minecraft.Instance
}

type ResourcesActions struct {
	AssessUpdates                                        func(string, []resourcecatalog.ResourceUpdate) SpaceData
	Close, Refresh, Import, OpenDirectory                func()
	ImportDirectory                                      func()
	Change                                               func(resource.Kind, bool)
	Search                                               func(string, int)
	Versions                                             func(resourcecatalog.Project)
	Back                                                 func()
	Install                                              func(resourcecatalog.Version, resource.InstallPolicy, string)
	SourceChanged, CategoryChanged                       func(string)
	Toggle                                               func([]resource.Entry, bool)
	Remove                                               func([]resource.Entry)
	Origin                                               func(resource.Entry, resource.Origin)
	EnsureVideo                                          func(string)
	ReleaseVideos                                        func(map[string]struct{})
	OpenUpdates, CloseUpdates, CheckUpdates, BackUpdates func()
	Update                                               func([]resourcecatalog.ResourceUpdate)
	UpdateDetails                                        func(resourcecatalog.ResourceUpdate)
	Supplement, RetryMissing, CloseMissing               func()
}

type Resources struct {
	initialized         bool
	identity            resourceIdentity
	query               *ui.Signal[string]
	localStatus         *ui.Signal[string]
	localSort           *ui.Signal[string]
	nameChoice          *ui.Signal[string]
	choiceQuery         string
	list                *ui.ListElement[resource.Entry, string]
	selected            *ui.Set[string]
	selectionAnchor     string
	pending             []resource.Entry
	confirm             *ui.Signal[bool]
	filterSource        *resource.Entry
	filterCount         int
	filterQuery         string
	filtered            []resource.Entry
	updateCheck         *resourcecatalog.UpdateCheck
	updateSelected      *ui.Set[string]
	updateSpaceDirty    *ui.Signal[uint64]
	updateSpaceVersion  uint64
	updateSpaceItems    []resourcecatalog.ResourceUpdate
	updateSpaceKey      string
	conflict            *ui.Signal[bool]
	pendingInstall      *resourcecatalog.Version
	conflictEntries     []resource.Entry
	conflictChoice      *ui.Signal[int]
	targetOpen          *ui.Signal[bool]
	pendingTarget       *resourcecatalog.Version
	pendingTargetPolicy resource.InstallPolicy
	versionGame         *ui.Signal[string]
	versionLoader       *ui.Signal[string]
	versionChannel      *ui.Signal[string]
	projectID           string
}

type resourceIdentity struct {
	id     uint64
	root   string
	kind   resource.Kind
	online bool
	source resourcecatalog.Source
}

func (p *Resources) init() {
	if p.initialized {
		return
	}
	p.initialized = true
	p.query = ui.NewSignal("")
	p.localStatus = ui.NewSignal("")
	p.localSort = ui.NewSignal("")
	p.nameChoice = ui.NewSignal("")
	p.selected = ui.NewSet[string]()
	p.confirm = ui.NewSignal(false)
	p.updateSelected = ui.NewSet[string]()
	p.updateSpaceDirty = ui.NewSignal[uint64](0)
	p.conflict = ui.NewSignal(false)
	p.conflictChoice = ui.NewSignal(0)
	p.targetOpen = ui.NewSignal(false)
	p.versionGame = ui.NewSignal("")
	p.versionLoader = ui.NewSignal("")
	p.versionChannel = ui.NewSignal("")
}

func (p *Resources) Reset() {
	p.identity = resourceIdentity{}
	p.choiceQuery = ""
	p.selectionAnchor = ""
	p.pending = nil
	p.filterSource, p.filterCount, p.filterQuery, p.filtered = nil, 0, "", nil
	p.updateCheck = nil
	p.updateSpaceVersion, p.updateSpaceItems, p.updateSpaceKey = 0, nil, ""
	p.pendingInstall, p.conflictEntries = nil, nil
	p.pendingTarget, p.pendingTargetPolicy = nil, resource.InstallDefault
	p.projectID = ""
	if !p.initialized {
		return
	}
	p.query.Set("")
	p.localStatus.Set("")
	p.localSort.Set("")
	p.nameChoice.Set("")
	p.selected.Clear()
	p.confirm.Set(false)
	p.updateSelected.Clear()
	p.updateSpaceDirty.Set(0)
	p.conflict.Set(false)
	p.conflictChoice.Set(0)
	p.targetOpen.Set(false)
	p.versionGame.Set("")
	p.versionLoader.Set("")
	p.versionChannel.Set("")
}

func (p *Resources) sync(d *ResourcesData) {
	if d == nil {
		return
	}
	identity := resourceIdentity{id: d.ID, root: d.Root, kind: d.Kind, online: d.Online, source: d.Source}
	if identity != p.identity {
		p.identity = identity
		p.query.Set(d.Query)
		p.nameChoice.Set("")
		p.selected.Clear()
		p.pending = nil
		p.confirm.Set(false)
		p.conflict.Set(false)
		p.pendingInstall = nil
		p.conflictEntries = nil
		p.targetOpen.Set(false)
		p.pendingTarget = nil
		p.versionGame.Set(d.Compatibility.GameVersion)
		p.versionLoader.Set(d.Compatibility.Loader)
		p.versionChannel.Set("")
		p.filterSource, p.filtered, p.filterCount = nil, nil, 0
		p.selectionAnchor = ""
	}
	if p.choiceQuery != d.Query {
		p.choiceQuery = d.Query
		p.nameChoice.Set("")
	}
	if d.Project == nil {
		p.projectID = ""
	} else if p.projectID != d.Project.ID {
		p.projectID = d.Project.ID
		p.versionGame.Set(d.Compatibility.GameVersion)
		p.versionLoader.Set(d.Compatibility.Loader)
		p.versionChannel.Set("")
		p.conflictChoice.Set(0)
	}
	if !d.UpdatesOpen {
		p.updateSpaceItems, p.updateSpaceKey = nil, ""
		p.updateCheck = nil
		p.updateSelected.Clear()
	} else if p.updateCheck != d.UpdateCheck {
		p.updateCheck = d.UpdateCheck
		p.updateSelected.Clear()
		if d.UpdateCheck != nil {
			for _, item := range d.UpdateCheck.Updates {
				if item.Version.Downloadable {
					p.updateSelected.Add(item.Entry.Relative)
				}
			}
		}
		p.updateSpaceDirty.Set(p.updateSpaceDirty.Peek() + 1)
	}
}

func (p *Resources) View(data func() *ResourcesData, actions ResourcesActions) {
	p.init()
	type syncKey struct {
		id          resourceIdentity
		query       string
		projectID   string
		compat      resourcecatalog.CompatibilityFilter
		updatesOpen bool
		updateCheck *resourcecatalog.UpdateCheck
	}
	ui.Watch(func() syncKey {
		d := data()
		if d == nil {
			return syncKey{}
		}
		pid := ""
		if d.Project != nil {
			pid = d.Project.ID
		}
		return syncKey{
			id:          resourceIdentity{id: d.ID, root: d.Root, kind: d.Kind, online: d.Online, source: d.Source},
			query:       d.Query,
			projectID:   pid,
			compat:      d.Compatibility,
			updatesOpen: d.UpdatesOpen,
			updateCheck: d.UpdateCheck,
		}
	}, func(_, _ syncKey) {
		p.sync(data())
	})
	body := func() {
		ui.Show(func() bool { d := data(); return !d.Embedded && !d.FullPage }, func() {
			ui.Row().Style(s.Gap(12), s.Align(s.Center)).Children(func() {
				kit.Label(func() string { return data().Instance }, kit.Body).Style(s.Grow(1), s.MinWidth(0), s.MaxLines(1), s.Ellipsis("…"))
				kit.Label(func() string { return locales.Minecraft() + data().GameVersion }, kit.Caption)
				ui.Show(func() bool { return data().Loader != "" }, func() {
					kit.Pill(func() string { return data().Loader }, kit.Dim)
				})
				kit.IconButton(kit.Close, false, actions.Close).Label(locales.CloseResourceManager())
			})
		})
		ui.Show(func() bool { d := data(); return (d.Embedded && !d.Online) || !d.FullPage }, func() {
			ui.Show(func() bool { d := data(); return d.Embedded && !d.Online }, func() {
				p.localToolbar(data, actions, true)
			}, func() {
				ui.Row().Style(s.Gap(8), s.Align(s.Center)).Children(func() {
					ui.Show(func() bool { d := data(); return d.World == "" && !d.Embedded && !d.FullPage }, func() {
						for _, kind := range []resource.Kind{resource.Mod, resource.ResourcePack, resource.ShaderPack} {
							k := kind
							kit.NavPill(nil, k.Label(), func() bool { return data().Kind == k }, func() { actions.Change(k, data().Online) }).Key(k)
						}
					}, func() {
						kit.Label(func() string { return data().Kind.Label() }, kit.Body)
					})
					ui.Spacer()
					kit.NavPill(nil, locales.Local(), func() bool { return !data().Online }, func() { actions.Change(data().Kind, false) })
					kit.NavPill(nil, locales.Online(), func() bool { return data().Online }, func() { actions.Change(data().Kind, true) })
				})
			})
		})
		ui.Show(func() bool { d := data(); return d.Error != "" && !d.Online }, func() {
			kit.ErrorText(func() string { return data().Error }).Style(s.MaxLines(3), s.Ellipsis("…"))
		})
		ui.Show(func() bool { return data().Project != nil }, func() {
			ui.Shortcut(0, ui.KeyEscape, actions.Back)
		})
		type contentKey struct {
			online  bool
			project string
		}
		ui.DynamicOn(func() contentKey {
			d := data()
			project := ""
			if d.Project != nil {
				project = d.Project.ID
			}
			return contentKey{online: d.Online, project: project}
		}, func(k contentKey) {
			kit.SlideMotion(ui.Column().Key("resource-content:"+k.project).Style(s.Grow(1), s.Width(s.Fill), s.MinHeight(0), s.Gap(8)), k.project != "").Children(func() {
				if k.online {
					p.online(data, actions)
				} else {
					p.local(data, actions)
				}
			})
		})
		ui.Show(func() bool { return data().Status != "" }, func() {
			kit.Label(func() string { return data().Status }, kit.Body).Style(s.TextColor(kit.Muted), s.MaxLines(1), s.Ellipsis("…"))
		})
	}
	ui.Show(func() bool { d := data(); return d != nil && d.Open && (d.Embedded || d.FullPage) }, func() {
		id := ui.Untrack(func() resourceIdentity {
			d := data()
			return resourceIdentity{id: d.ID, root: d.Root, kind: d.Kind, online: d.Online, source: d.Source}
		})
		kit.ContentMotion(ui.Column().Key(id).Style(s.Grow(1), s.Width(s.Fill), s.MinHeight(0), s.Gap(8))).Children(body)
	})
	dialogIsOpen := dialogOpen(func() bool { d := data(); return d != nil && d.Open && !d.Embedded && !d.FullPage }, actions.Close)
	kit.Dialog(dialogIsOpen, kit.DialogL, func(_, panel ui.Element) {
		panel.Style(s.Height(560)).Children(body)
	})
	kit.Dialog(p.confirm, kit.DialogS, func(_, panel ui.Element) {
		panel.Children(func() {
			kit.DialogHeader(fmt.Sprintf(locales.DeleteSelectedItems(), len(p.pending)), func() { p.confirm.Set(false) })
			if len(p.pending) == 1 {
				kit.Label(p.pending[0].File, kit.Body).Style(s.TextColor(kit.Muted), s.Wrap(true))
			}
			kit.DialogFooter(func() {
				kit.Danger(locales.Delete(), func() {
					pending := p.pending
					p.confirm.Set(false)
					actions.Remove(pending)
				}).Label(locales.ConfirmResourceDeletion()).Disabled(func() bool { return data().Busy })
			})
		})
	})
	p.conflictDialog(data, actions)
	p.targetDialog(data, actions)
	p.missing(data, actions)
	p.updates(data, actions)
}

func (p *Resources) local(data func() *ResourcesData, actions ResourcesActions) {
	ui.Show(func() bool { return !data().Embedded }, func() {
		p.localToolbar(data, actions, false)
	})
	visible := ui.NewMemoFunc(func() []resource.Entry { return p.filterEntries(data().Entries) }, func(x, y []resource.Entry) bool {
		return slices.EqualFunc(x, y, func(a, b resource.Entry) bool {
			return a.Relative == b.Relative && a.Enabled == b.Enabled && a.Size == b.Size &&
				a.Version == b.Version && a.Problem == b.Problem &&
				a.Name == b.Name && a.TranslatedName == b.TranslatedName && slices.Equal(a.Origins, b.Origins)
		})
	})
	selectedCount := ui.NewMemo(func() int {
		vis := visible.Get()
		if p.selected.Len() == 0 {
			return 0
		}
		n := 0
		for _, entry := range vis {
			if p.selected.Has(entry.Relative) {
				n++
			}
		}
		return n
	})
	selectionBar := func() {
		ui.Row().Style(s.Width(s.Fill), s.Gap(8), s.MinHeight(32), s.Padding(8, 16), s.Align(s.Center), s.Radius(kit.RadiusS), s.Background(kit.InsetColor)).Children(func() {
			allSelected := func() bool {
				n := len(visible.Get())
				return n > 0 && selectedCount.Get() == n
			}
			mixed := func() bool {
				c, n := selectedCount.Get(), len(visible.Get())
				return c > 0 && c < n
			}
			kit.SelectionBox(allSelected, mixed, locales.SelectAllResources(), func() {
				vis := visible.Peek()
				unselect := len(vis) > 0 && selectedCount.Peek() == len(vis)
				for _, entry := range vis {
					if unselect {
						p.selected.Delete(entry.Relative)
					} else {
						p.selected.Add(entry.Relative)
					}
				}
				if p.list != nil {
					p.list.Focus()
				}
			}).Disabled(func() bool { return data().Loading || len(visible.Get()) == 0 })
			label := func() string {
				if c := selectedCount.Get(); c > 0 {
					return fmt.Sprintf(locales.Selected3(), c)
				}
				return fmt.Sprintf(locales.Items2(), len(visible.Get()))
			}
			kit.Line(label, kit.Caption).Style(s.Grow(1)).ContentTransition(kit.NumberMotion)
			ui.Show(func() bool { return selectedCount.Get() > 0 }, func() {
				kit.FoldMotion(ui.Row().Key("selection-actions").Style(s.Gap(8))).Children(func() {
					kit.Button(locales.Enable(), func() { actions.Toggle(p.selectedEntries(visible.Peek()), true) }).Disabled(func() bool { return data().Busy })
					kit.Button(locales.Disable(), func() { actions.Toggle(p.selectedEntries(visible.Peek()), false) }).Disabled(func() bool { return data().Busy })
					kit.Button(locales.Delete(), func() { p.pending = p.selectedEntries(visible.Peek()); p.confirm.Set(true) }).Disabled(func() bool { return data().Busy })
				})
			}, func() {
				if actions.OpenUpdates != nil {
					kit.Button(locales.CheckForUpdates(), actions.OpenUpdates).Disabled(func() bool { d := data(); return d.Busy || d.Loading })
				}
				sortLabel := func() string {
					order := map[string]string{"": locales.Name(), "file": locales.Filename(), "size": locales.Size()}[p.localSort.Get()]
					return locales.Sort() + " · " + order
				}
				kit.FilterSelect(p.localSort, sortLabel, []kit.SelectOption[string]{{Value: "", Label: locales.Name()}, {Value: "file", Label: locales.Filename()}, {Value: "size", Label: locales.Size()}}, 160, nil)
			})
		})
	}
	area := ui.Column().Style(s.Grow(1), s.Width(s.Fill), s.MinHeight(0), s.Overflow(s.Clip))
	area.OnShortcut(0, ui.KeyEscape, func() { p.selected.Clear() })
	area.Children(func() {
		selectionBar()
		type listStage int
		const (
			stageList listStage = iota
			stageLoading
			stageEmpty
		)
		ui.DynamicOn(func() listStage {
			if data().Loading {
				return stageLoading
			}
			if len(visible.Get()) == 0 {
				return stageEmpty
			}
			return stageList
		}, func(st listStage) {
			switch st {
			case stageLoading:
				kit.Loading()
			case stageEmpty:
				kit.EmptyState(nil, locales.No()+ui.Untrack(func() string { return data().Kind.Label() }), "", nil)
			default:
				listEl := ui.List(visible, func(e resource.Entry) string { return e.Relative }, func(entry resource.Entry, r ui.ListRow) {
					content := ui.Row().Group().Style(
						s.Width(s.Fill), s.Height(kit.RowDoubleH()), s.Padding(0, 8), s.Gap(12), s.Radius(kit.RadiusM), s.Align(s.Center),
					)
					kit.ListRowBackground(content, func() bool { return p.selected.Has(entry.Relative) })
					hovered := ui.NewSignal(false)
					content.OnHover(hovered.Set)
					content.Children(func() {
						ui.Box().Style(s.Width(32), s.Height(32), s.NoShrink(true), s.Align(s.Center), s.Justify(s.Center)).Children(func() {
							ui.Show(func() bool { return hovered.Get() || p.selected.Has(entry.Relative) }, func() {
								kit.SelectionBox(func() bool { return p.selected.Has(entry.Relative) }, false, locales.SelectResource()+entry.File, func() {
									p.selectResource(visible.Peek(), r.Index(), ui.Current().Modifiers(), true)
								})
							}, func() {
								kit.IconBadge(kit.Cube, 32)
							})
						})
						ui.Column().Style(s.Grow(1), s.MinWidth(0)).Children(func() {
							ui.Row().Style(s.Width(s.Fill), s.Gap(8), s.Align(s.Center)).Children(func() {
								color := kit.Text
								if !entry.Enabled {
									color = kit.Muted
								}
								kit.Line(entry.DisplayName(), kit.Strong).Style(s.TextColor(color))
								if !entry.Enabled {
									kit.Badge(locales.Disabled2(), kit.Dim)
								}
								if entry.Version != "" {
									kit.Line(entry.Version, kit.Caption).Style(s.MaxWidth(96))
								}
							})
							line := kit.Line(entry.File, kit.Caption)
							if entry.Problem != "" {
								line.Style(s.TextColor(kit.Red)).Tooltip(entry.Problem)
							}
						})
						ui.Row().Style(s.Width(kit.W(80)), s.NoShrink(true), s.Gap(8), s.Align(s.Center), s.Justify(s.End)).Children(func() {
							ui.Show(func() bool { return hovered.Get() || content.FocusVisible() }, func() {
								kit.ContextMenuButton(content, locales.MoreResourceActions())
							}, func() {
								ui.Box().Style(s.Width(28), s.Height(28))
							})
							enabledSig := ui.NewSignal(entry.Enabled)
							kit.Switch(enabledSig).
								Label(locales.Enable2() + entry.File).
								Disabled(func() bool { return data().Busy }).
								OnChange(func() { actions.Toggle([]resource.Entry{entry}, enabledSig.Peek()) })
						})
					})
					kit.ContextMenu(content, func(menu *kit.ContextActions) {
						entries := func() []resource.Entry {
							if p.selected.PeekHas(entry.Relative) {
								return p.selectedEntries(visible.Peek())
							}
							return []resource.Entry{entry}
						}
						busy := data().Busy
						menu.Item("enable", locales.Enable(), busy, func() { actions.Toggle(entries(), true) })
						menu.Item("disable", locales.Disable(), busy, func() { actions.Toggle(entries(), false) })
						for _, origin := range entry.Origins {
							o := origin
							menu.Item("origin:"+o.Source, locales.ViewResourceOrigin()+resourcecatalog.Source(o.Source).Label(), false, func() { actions.Origin(entry, o) })
						}
						menu.Separator()
						menu.Item("delete", locales.Delete(), busy, func() { p.pending = entries(); p.confirm.Set(true) })
					})
				}).SelectMany(p.selected).DragSelect().MenuKeepsSelection().
					SelectionColor(s.Transparent).SelectionTextColor(kit.Text).
					RowLabel(func(e resource.Entry) string { return e.Name })
				p.list = listEl
				kit.PresenceMotion(listEl.Scrollbars(false).Key("resource-results").Style(s.Grow(1), s.Width(s.Fill), s.Padding(0, kit.ScrollbarGutter, 0, 0)))
			}
		})
	})
}

func (p *Resources) localToolbar(data func() *ResourcesData, actions ResourcesActions, compact bool) {
	if compact && ui.Untrack(func() string { return data().World }) == "" {
		p.libraryToolbar(data, actions)
		return
	}
	ui.Row().Style(s.Width(s.Fill), s.Gap(8), s.Align(s.Center)).Children(func() {
		kit.SearchInput(p.query, locales.SearchLocalResources()).Style(s.Grow(1), s.MinWidth(0))
		ui.Show(func() bool { return data().Kind == resource.DataPack }, func() {
			choice := ui.NewSignal("")
			ui.Row().Key("data-pack-import").Style(s.NoShrink(true)).Children(func() {
				menu := kit.SelectBase(choice)
				kit.MenuButton(menu.Trigger, locales.Import(), menu.Open).
					Disabled(func() bool { return data().Busy }).
					OnChange(func() {
						mode := choice.Peek()
						choice.Set("")
						if mode == "directory" {
							actions.ImportDirectory()
						} else {
							actions.Import()
						}
					})
				menu.Popup(func(panel ui.Element) {
					kit.PopupPanel(panel, 144, menu.Trigger).Role(ui.RoleMenu)
					kit.MenuItem(menu.Item("file"), locales.Archive())
					kit.MenuItem(menu.Item("directory"), locales.Folder())
				})
			})
		}, func() {
			kit.Button(locales.Import(), actions.Import).Disabled(func() bool { return data().Busy })
		})
		if compact {
			kit.IconButton(kit.Folder, false, actions.OpenDirectory).Label(locales.OpenFolder()).Tooltip(locales.OpenFolder())
			kit.IconButton(kit.Refresh, false, actions.Refresh).Label(locales.Refresh()).Tooltip(locales.Refresh()).Disabled(func() bool { return data().Loading })
			kit.NavPill(nil, locales.Local(), true, func() { actions.Change(data().Kind, false) })
			kit.NavPill(nil, locales.Online(), false, func() { actions.Change(data().Kind, true) })
		} else {
			kit.Button(locales.OpenFolder(), actions.OpenDirectory)
			kit.Button(locales.Refresh(), actions.Refresh).Disabled(func() bool { return data().Loading })
		}
	})
}

func (p *Resources) libraryToolbar(data func() *ResourcesData, actions ResourcesActions) {
	kit.Toolbar(func() {
		kit.SearchInput(p.query, locales.SearchLocalResources()).Style(s.Grow(1), s.Basis(160), s.MinWidth(0))
		statusLabel := func() string {
			status := map[string]string{"": locales.All(), "enabled": locales.Enabled2(), "disabled": locales.Disabled2()}[p.localStatus.Get()]
			return locales.Status() + " · " + status
		}
		kit.FilterSelect(p.localStatus, statusLabel, []kit.SelectOption[string]{{Value: "", Label: locales.All()}, {Value: "enabled", Label: locales.Enabled2()}, {Value: "disabled", Label: locales.Disabled2()}}, 160, nil)
		kit.Button(func() string { return locales.DownloadsPage() + data().Kind.Label() }, func() { actions.Change(data().Kind, true) }).Disabled(func() bool { return data().Busy })

		toolbarAction := ui.NewSignal("")
		menu := kit.SelectBase(toolbarAction)
		trigger := menu.Trigger.Style(
			s.Size(28, 28), s.NoShrink(true), s.Radius(kit.RadiusS), s.Align(s.Center), s.Justify(s.Center),
			s.Background(s.Transparent), s.Hover(s.Background(kit.Hover)),
		).Label(locales.MoreResourceActions())
		trigger.Children(func() { ui.Icon(kit.More).Style(s.FontSize(16), s.TextColor(kit.Muted)) })
		trigger.OnChange(func() {
			action := toolbarAction.Peek()
			toolbarAction.Set("")
			switch action {
			case "import":
				if actions.Import != nil {
					actions.Import()
				}
			case "open":
				if actions.OpenDirectory != nil {
					actions.OpenDirectory()
				}
			case "refresh":
				if actions.Refresh != nil {
					actions.Refresh()
				}
			}
		})
		menu.Popup(func(panel ui.Element) {
			kit.PopupPanel(panel, 144, menu.Trigger)
			kit.MenuItem(menu.Item("import").Disabled(func() bool { return data().Busy }), locales.Import())
			kit.MenuItem(menu.Item("open"), locales.OpenFolder())
			kit.MenuItem(menu.Item("refresh").Disabled(func() bool { return data().Loading }), locales.Refresh())
		})
	})
}

func (p *Resources) selectedEntries(entries []resource.Entry) []resource.Entry {
	chosen := make([]resource.Entry, 0, min(p.selected.PeekLen(), len(entries)))
	for _, entry := range entries {
		if p.selected.PeekHas(entry.Relative) {
			chosen = append(chosen, entry)
		}
	}
	return chosen
}

func (p *Resources) filterEntries(entries []resource.Entry) []resource.Entry {
	query := strings.ToLower(strings.TrimSpace(p.query.Get()))
	status := p.localStatus.Get()
	sortBy := p.localSort.Get()
	if query == "" && status == "" && sortBy == "" {
		return entries
	}
	var source *resource.Entry
	if len(entries) > 0 {
		source = &entries[0]
	}
	cacheKey := query + "\x00" + status + "\x00" + sortBy
	if source != p.filterSource || len(entries) != p.filterCount || cacheKey != p.filterQuery {
		p.filterSource, p.filterCount, p.filterQuery = source, len(entries), cacheKey
		filtered := make([]resource.Entry, 0, len(entries))
		for _, entry := range entries {
			if status == "enabled" && !entry.Enabled || status == "disabled" && entry.Enabled {
				continue
			}
			if strings.Contains(strings.ToLower(entry.Name+" "+entry.File+" "+entry.ID+" "+entry.TranslatedName+" "+entry.SearchAliases), query) {
				filtered = append(filtered, entry)
			}
		}
		slices.SortStableFunc(filtered, func(a, b resource.Entry) int {
			switch sortBy {
			case "file":
				return strings.Compare(a.File, b.File)
			case "size":
				if a.Size > b.Size {
					return -1
				}
				if a.Size < b.Size {
					return 1
				}
				return 0
			}
			return strings.Compare(strings.ToLower(a.DisplayName()), strings.ToLower(b.DisplayName()))
		})
		p.filtered = filtered
	}
	return p.filtered
}
