package page

import (
	"fmt"
	"slices"
	"strings"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/UruhaLushia/tomori/internal/config"
	"github.com/UruhaLushia/tomori/internal/instancecontent"
	"github.com/UruhaLushia/tomori/internal/kit"
	"github.com/UruhaLushia/tomori/internal/minecraft"
	"github.com/UruhaLushia/tomori/internal/modpack"
	"github.com/UruhaLushia/tomori/internal/resource"
	"github.com/UruhaLushia/tomori/locales"
)

type InstancesData struct {
	Statistics         map[string]LibraryStatistics
	ViewMode           *int
	Space              SpaceData
	Loaders            LoaderCatalogData
	Installed          []minecraft.Instance
	Versions           []minecraft.VersionSummary
	ManifestLoading    bool
	ManifestError      string
	InstallDirectories []config.GameDirectory
	Busy               bool
	InstanceBusy       bool
	Activity           func(string) InstanceActivity
	InUse              func(string) bool
	ContentRoot        func(minecraft.Instance) string
	ActiveInstance     string
	Status             string
	Icons              map[string]*ui.Bitmap
	Settings           map[string]config.InstanceSettings
	Content            InstanceContentData
	Resources          *ResourcesData
	Servers            *ServersData
}

type InstanceActivity struct {
	Active, Running, Canceling, Finishing bool
	Status                                string
}

type InstancesActions struct {
	New             func()
	ViewChanged     func()
	AssessInstall   func(string, string, modpack.Loader) SpaceData
	Reorder         func(key, before string)
	Install         func(string, string, modpack.Loader, string)
	Loaders         func(string, string)
	Repair          func(string)
	Launch          func(string)
	Stop            func(string)
	Refresh         func()
	Open            func(string)
	OpenFile        func(string)
	Settings        func(string)
	Edit            func(string, string)
	Components      func(string)
	Copy            func(string)
	Shortcut        func(string)
	CopyLink        func(string)
	Export          func(string)
	UpdatePack      func(string)
	AssociatePack   func(string)
	RestorePack     func(string)
	Import          func()
	BrowsePacks     func()
	RefreshContent  func()
	Content         func(resource.Kind)
	ResourceActions ResourcesActions
	LoadThumbnail   func(instancecontent.File)
	LoadIcon        func(minecraft.Instance)
	LoadWorld       func(instancecontent.File)
	EditWorld       func(instancecontent.File, string)
	WorldArchive    func(string, instancecontent.File)
	WorldPacks      func(instancecontent.File)
	Preview         func(string)
	ClosePreview    func()
	EditScreenshot  func(instancecontent.File, string)
	Leave           func()
	ServerActions   ServersActions
}

type Instances struct {
	selected          *ui.Signal[string]
	installAction     *ui.Signal[string]
	reorder           instanceReorder
	tab               *ui.Signal[string]
	tabIndex          *ui.Signal[int]
	tabForward        *ui.Signal[bool]
	tabStrip          kit.ScrollTabsState
	serverMembers     *ui.Signal[int]
	serverMembersOpen *ui.Signal[bool]
	worldPath         *ui.Signal[string]
	detail            *ui.Signal[bool]
	inline            *ui.Signal[bool]
	viewMode          *ui.Signal[int]
	resources         Resources
	query             *ui.Signal[string]
	filterQuery       string
	filterSource      *minecraft.Instance
	filterCount       int
	filtered          []minecraft.Instance
	revealKey         *ui.Signal[string]
	gridEl            ui.Element
}

func (p *Instances) init() {
	if p.selected != nil {
		return
	}
	p.selected = ui.NewSignal("")
	p.installAction = ui.NewSignal("")
	p.tab = ui.NewSignal("")
	p.tabIndex = ui.NewSignal(0)
	p.tabForward = ui.NewSignal(false)
	p.serverMembers = ui.NewSignal(0)
	p.serverMembersOpen = ui.NewSignal(false)
	p.worldPath = ui.NewSignal("")
	p.detail = ui.NewSignal(false)
	p.inline = ui.NewSignal(false)
	p.viewMode = ui.NewSignal(0)
	p.query = ui.NewSignal("")
	p.revealKey = ui.NewSignal("")
	p.reorder.init()
}

func (p *Instances) Selected(installed []minecraft.Instance) (minecraft.Instance, bool) {
	p.init()
	sel := p.selected.Peek()
	for _, v := range installed {
		if v.Key() == sel {
			return v, true
		}
	}
	if len(installed) == 0 {
		p.detail.Set(false)
		return minecraft.Instance{}, false
	}
	p.selectInstance(installed[0].Key())
	return installed[0], true
}

func (p *Instances) DetailOpen() bool {
	p.init()
	return p.detail.Peek()
}

func (p *Instances) SetViewMode(mode int, hasInstances bool) {
	p.init()
	if p.viewMode.Peek() != mode {
		p.reorder.cancel()
		p.viewMode.Set(mode)
	}
	inline := mode == 0
	p.inline.Set(inline)
	if inline && hasInstances {
		p.detail.Set(true)
	}
}

func (p *Instances) CanGoBack() bool {
	p.init()
	return p.detail.Peek() && !p.inline.Peek()
}

func (p *Instances) Reveal(key string) {
	p.init()
	p.revealKey.Set(key)
}

func (p *Instances) CloseDetail() {
	p.init()
	p.detail.Set(false)
	p.worldPath.Set("")
	p.serverMembersOpen.Set(false)
}

func (p *Instances) CancelInteractions() {
	p.init()
	p.reorder.cancel()
}

func (p *Instances) leaveDetail(actions InstancesActions) {
	p.CloseDetail()
	if actions.Leave != nil {
		actions.Leave()
	}
}

func (p *Instances) Open(key string) {
	p.init()
	p.reorder.cancel()
	p.detail.Set(true)
	p.selectInstance(key)
}

func (p *Instances) selectInstance(key string) {
	p.init()
	if p.selected.Peek() != key {
		p.reorder.cancel()
		p.worldPath.Set("")
		p.selected.Set(key)
		p.tab.Set("")
		p.tabIndex.Set(0)
		p.tabStrip = kit.ScrollTabsState{}
		p.tabStrip.Reveal(0)
		p.serverMembersOpen.Set(false)
	}
}

func (p *Instances) OpenRecent(key, path string, server bool) {
	p.Open(key)
	tab, idx := "worlds", 1
	if server {
		tab, idx = "servers", 6
	}
	p.tab.Set(tab)
	p.tabIndex.Set(idx)
	p.tabStrip.Reveal(idx)
	p.worldPath.Set(path)
}

func (p *Instances) ServersOpen() bool {
	p.init()
	return p.detail.Peek() && p.tab.Peek() == "servers"
}

func (p *Instances) ShowServerMembers(index int) {
	p.init()
	p.serverMembers.Set(index)
	p.serverMembersOpen.Set(true)
}

func (p *Instances) ResourceKind() resource.Kind {
	p.init()
	if !p.detail.Peek() {
		return ""
	}
	return resource.Kind(p.tab.Peek())
}

func (p *Instances) ReleaseResources() { p.resources.Reset() }

func (p *Instances) ReleaseMedia() {
	p.init()
	p.worldPath.Set("")
}

func (p *Instances) View(data func() InstancesData, actions InstancesActions) {
	p.init()
	pad := kit.Pad()
	ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.MinWidth(0), s.MinHeight(0), s.Padding(pad, pad, 0, pad), s.Gap(kit.Gap())).Children(func() {
		p.view(data, actions)
	})
	ui.Show(func() bool {
		return p.tab.Get() == "servers" && data().Servers != nil
	}, func() {
		p.serverMembersDialog(func() *ServersData { return data().Servers })
	})
}

func (p *Instances) view(data func() InstancesData, actions InstancesActions) {
	ui.Watch(func() bool { return len(data().Installed) == 0 }, func(empty, _ bool) {
		if empty && p.detail.Peek() {
			p.detail.Set(false)
		}
	})

	type viewKey struct {
		detail   bool
		viewMode int
		inline   bool
	}
	ui.DynamicOn(func() viewKey {
		d := data()
		return viewKey{
			detail:   p.detail.Get() && !p.inline.Get() && len(d.Installed) > 0,
			viewMode: p.viewMode.Get(),
			inline:   p.inline.Get(),
		}
	}, func(vk viewKey) {
		if vk.detail {
			ui.Shortcut(0, ui.KeyEscape, func() { p.leaveDetail(actions) })
			kit.SlideMotion(ui.Column().Key("instance-detail").Style(s.Width(s.Fill), s.Height(s.Fill), s.MinWidth(0), s.MinHeight(0)), true).Children(func() {
				p.instanceDetail(func() []minecraft.Instance { return data().Installed }, data, actions)
			})
			return
		}
		kit.SlideMotion(ui.Column().Key("instance-list:"+fmt.Sprint(vk.viewMode)).Style(s.Width(s.Fill), s.Height(s.Fill), s.MinWidth(0), s.MinHeight(0), s.Gap(kit.Gap())), false).Children(func() {
			if vk.inline {
				ui.Show(func() bool { return len(data().Installed) == 0 }, func() {
					kit.EmptyState(kit.Cube, locales.NoGameInstances(), locales.CreateAnInstanceOrImportAModpackToGetStarted(), func() {
						kit.Primary(locales.NewInstance(), actions.New)
					})
				}, func() {
					p.inlineLibrary(data, actions)
				})
				return
			}
			kit.PageHeader(locales.Library(), func() string { return fmt.Sprintf(locales.Instances(), len(data().Installed)) }, nil, func() {
				kit.SearchInput(p.query, locales.SearchInstances()).Style(s.Width(func() s.Length {
					if kit.Compact() {
						return s.Px(160)
					}
					return s.Px(220)
				}))
				p.viewSwitcher(data, actions)
				kit.IconButton(kit.Refresh, false, actions.Refresh).Label(locales.RefreshInstances())
				p.installMenu(func() bool { return data().Busy }, actions.New, actions.Import, actions.BrowsePacks)
			})
			ui.DynamicOn(func() int {
				installed := data().Installed
				if len(installed) == 0 {
					return 0
				}
				if len(p.filterInstances(installed)) == 0 {
					return 1
				}
				return 2
			}, func(state int) {
				switch state {
				case 0:
					kit.EmptyState(kit.Cube, locales.NoGameInstances(), locales.CreateAnInstanceOrImportAModpackToGetStarted(), func() {
						kit.Primary(locales.NewInstance(), actions.New)
					})
				case 1:
					kit.EmptyState(nil, locales.NoMatchingInstances(), "", nil)
				case 2:
					p.instanceList(func() []minecraft.Instance { return p.filterInstances(data().Installed) }, data, actions)
				}
			})
		})
	})
	p.screenshotPreview(data, actions)
	p.worldPreview(data, actions)
}

type instanceCardMotionKey struct {
	page       *Instances
	key        string
	generation uint64
}

type instanceListRow struct {
	index int
	cols  int
	last  bool
	items []minecraft.Instance
}

func instanceRowEqual(m, n minecraft.Instance) bool {
	return m.VersionSummary == n.VersionSummary &&
		m.Name == n.Name && m.GameVersion == n.GameVersion && m.Loader == n.Loader &&
		m.GameDir == n.GameDir && m.InstanceDir == n.InstanceDir &&
		m.SourceDir == n.SourceDir && m.SourceName == n.SourceName &&
		m.Format == n.Format && m.Description == n.Description &&
		m.PackFormat == n.PackFormat && m.PackVersion == n.PackVersion &&
		m.IconKey == n.IconKey && m.PackSource == n.PackSource &&
		slices.Equal(m.Loaders, n.Loaders)
}

func (p *Instances) inlineLibrary(data func() InstancesData, actions InstancesActions) {
	visibleFn := func() []minecraft.Instance { return p.filterInstances(data().Installed) }
	ui.Watch(func() string {
		visible := visibleFn()
		if len(visible) == 0 {
			return p.selected.Get()
		}
		sel := p.selected.Get()
		for _, v := range visible {
			if v.Key() == sel {
				return sel
			}
		}
		return visible[0].Key()
	}, func(want, _ string) {
		if want != "" && p.selected.Peek() != want {
			p.selectInstance(want)
		}
	})

	ui.Row().Style(s.Grow(1), s.Width(s.Fill), s.MinHeight(0), s.Gap(kit.ColGap()), s.Align(s.Stretch)).Children(func() {
		ui.Column().Style(
			s.Width(func() s.Length {
				if kit.Compact() {
					return s.Px(200)
				}
				return s.Px(248)
			}),
			s.NoShrink(true), s.Height(s.Fill), s.MinHeight(0), s.Gap(kit.S12),
		).Children(func() {
			ui.Row().Style(s.Width(s.Fill), s.Height(kit.ControlH()), s.Gap(8), s.Align(s.Center), s.NoShrink(true)).Children(func() {
				kit.SearchInput(p.query, locales.SearchInstances()).Style(s.Grow(1), s.MinWidth(0))
				kit.IconButton(kit.Grid, false, func() {
					p.reorder.cancel()
					p.viewMode.Set(1)
					p.inline.Set(false)
					p.detail.Set(false)
					if d := ui.Untrack(data); d.ViewMode != nil {
						*d.ViewMode = 1
					}
					if actions.ViewChanged != nil {
						actions.ViewChanged()
					}
				}).Style(s.BorderWidth(1), s.BorderColor(kit.LineColor)).Label(locales.GridView())
				p.installMenu(func() bool { return data().Busy }, actions.New, actions.Import, actions.BrowsePacks)
			})
			ui.Row().Style(s.Width(s.Fill), s.Height(kit.H(24, kit.Caption)), s.Align(s.Center), s.NoShrink(true)).Children(func() {
				kit.Line(locales.AllInstances(), kit.Strong).Style(s.Grow(1))
				kit.Line(func() string { return fmt.Sprintf("%d", len(data().Installed)) }, kit.Caption).Style(s.TextColor(kit.Muted))
			})
			ui.Column().Style(s.Grow(1), s.Width(s.Fill), s.MinHeight(0)).Children(func() {
				p.instanceList(visibleFn, data, actions)
			})
		})
		ui.Box().Style(s.Width(1), s.NoShrink(true), s.Height(s.Fill), s.Background(kit.LineSoft))
		ui.Show(func() bool { return len(visibleFn()) > 0 }, func() {
			p.instanceDetail(visibleFn, data, actions)
		}, func() {
			kit.EmptyState(nil, locales.NoMatchingInstances(), "", nil).Style(s.Grow(1))
		})
	})
}

func (p *Instances) instanceList(installedFn func() []minecraft.Instance, data func() InstancesData, actions InstancesActions) {
	inline := p.inline.Peek()
	gridWidth := ui.NewSignal[float32](0)
	colsMemo := ui.NewMemo(func() int {
		if inline {
			return 1
		}
		w := gridWidth.Get()
		if w <= 0 {
			return 1
		}
		return max(1, int((w+8)/(kit.W(kit.CellMinWidth)+8)))
	})
	rowsMemo := ui.NewMemoFunc(func() []instanceListRow {
		installed := installedFn()
		cols := max(1, colsMemo.Get())
		n := (len(installed) + cols - 1) / cols
		rows := make([]instanceListRow, 0, n)
		for i := range n {
			start, end := i*cols, min((i+1)*cols, len(installed))
			rows = append(rows, instanceListRow{
				index: i,
				cols:  cols,
				last:  i+1 == n,
				items: installed[start:end],
			})
		}
		return rows
	}, func(a, b []instanceListRow) bool {
		return slices.EqualFunc(a, b, func(x, y instanceListRow) bool {
			return x.index == y.index && x.cols == y.cols && x.last == y.last && slices.EqualFunc(x.items, y.items, instanceRowEqual)
		})
	})

	ui.Box().Style(s.Grow(1), s.Width(s.Fill), s.MinHeight(0), s.Overflow(s.Clip)).Children(func() {
		list := ui.List(rowsMemo, func(row instanceListRow) string {
			return row.items[0].Key()
		}, func(row instanceListRow, _ ui.ListRow) {
			gap, height, bottom := float32(8), kit.CellH(), float32(8)
			if row.last {
				bottom = 0
			}
			if inline {
				gap, height, bottom = 0, kit.RowDoubleH(), 0
			}
			ui.Row().Style(s.Width(s.Fill), s.Height(height), s.Margin(0, 0, bottom, 0), s.Gap(gap)).Children(func() {
				for offsetIdx, v := range row.items {
					i := row.index*row.cols + offsetIdx
					v := v
					if actions.LoadIcon != nil {
						actions.LoadIcon(v)
					}
					var slotEl ui.Element
					slotBox := ui.Box().Key(v.Key()).Ref(&slotEl).Style(
						s.Grow(1), s.Basis(0), s.MinWidth(0), s.Height(height),
						s.X(func() float32 {
							pr := p.reorder.preview.Get()
							if pr.key == "" {
								return 0
							}
							dest := pr.destination(i)
							if dest == i {
								return 0
							}
							return p.reorderSlotOffset(i, dest, height, installedFn).X
						}),
						s.Y(func() float32 {
							pr := p.reorder.preview.Get()
							if pr.key == "" {
								return 0
							}
							dest := pr.destination(i)
							if dest == i {
								return 0
							}
							return p.reorderSlotOffset(i, dest, height, installedFn).Y
						}),
						s.Opacity(func() float32 {
							if p.reorder.dragging.Get() && p.reorder.key == v.Key() {
								return 0
							}
							return 1
						}),
						s.Dynamic(func() s.Attr {
							return ui.Animate(&ui.Transition{
								Animation: kit.LayoutAnimation(kit.MotionMove),
								Position:  true,
								Pose:      true,
								Opacity:   true,
								Match:     instanceCardMotionKey{p, v.Key(), p.reorder.generation.Get()},
							})
						}),
					)
					p.reorder.slots[v.Key()] = instanceSlot{index: i, key: v.Key(), el: slotEl}
					ui.OnCleanup(func() { delete(p.reorder.slots, v.Key()) })

					slotBox.Children(func() {
						onSlotClick := func() {
							if p.reorder.suppressClick {
								p.reorder.suppressClick = false
								return
							}
							p.Open(v.Key())
						}
						if inline {
							hovered := ui.NewSignal(false)
							btn := kit.RowButton(v.Name, func() bool { return v.Key() == p.selected.Get() }, onSlotClick).
								Style(s.Width(s.Fill), s.Height(s.Fill), s.MinWidth(0), s.Padding(0, 8), s.Gap(12), s.Radius(kit.RadiusM)).
								OnHover(hovered.Set)
							btn.Children(func() {
								p.libraryListBody(v, data, &actions, func() bool { return hovered.Get() || btn.FocusVisible() })
							})
							p.attachSlotReorder(btn, slotEl, v, installedFn, actions)
							p.instanceContextMenu(btn, v, data, actions)
						} else {
							hovered := ui.NewSignal(false)
							btn := kit.InstanceCell(func() kit.CellData { return libraryCellData(v, data()) }, onSlotClick).Style(s.MinWidth(0)).OnHover(hovered.Set)
							btn.Children(func() {
								ui.Show(func() bool { return !p.reorder.dragging.Get() && (hovered.Get() || btn.FocusVisible()) }, func() {
									ui.Box().Style(s.Position(s.Absolute), s.Top(8), s.Right(8)).Children(func() {
										p.quickLaunch(v, data, actions)
									})
								})
							})
							p.attachSlotReorder(btn, slotEl, v, installedFn, actions)
							p.instanceContextMenu(btn, v, data, actions)
						}
					})
				}
				for n := len(row.items); n < row.cols; n++ {
					ui.Box().Style(s.Grow(1), s.Basis(0), s.MinWidth(0))
				}
			})
		}).Keep(func() []int {
			if p.reorder.key == "" {
				return nil
			}
			cols := max(1, colsMemo.Peek())
			for idx, v := range ui.Untrack(installedFn) {
				if v.Key() == p.reorder.key {
					return []int{idx / cols}
				}
			}
			return nil
		}).Style(s.Width(s.Fill), s.Height(s.Fill))

		p.gridEl = list.Scrollbars(false).TrackScroll(p.reorder.scroll).Key("instance-grid")
		elSize := p.gridEl.Size()
		ui.Watch(func() float32 { return elSize.Get().Width }, func(w, _ float32) {
			gridWidth.Set(w)
		})

		type revealCheck struct {
			key  string
			n    int
			cols int
		}
		ui.Watch(func() revealCheck {
			return revealCheck{key: p.revealKey.Get(), n: len(installedFn()), cols: colsMemo.Get()}
		}, func(rc revealCheck, _ revealCheck) {
			if rc.key == "" || rc.n == 0 {
				return
			}
			for index, instance := range ui.Untrack(installedFn) {
				if instance.Key() == rc.key {
					list.ScrollTo(index/max(1, rc.cols), s.Center)
					p.revealKey.Set("")
					break
				}
			}
		})

		if inline {
			list.Focusable()
			move := func(delta int) {
				installed := ui.Untrack(installedFn)
				if len(installed) == 0 {
					return
				}
				index := 0
				sel := p.selected.Peek()
				for i, v := range installed {
					if v.Key() == sel {
						index = i
						break
					}
				}
				index = max(0, min(len(installed)-1, index+delta))
				p.Open(installed[index].Key())
				list.Focus()
				list.ScrollTo(index, s.Center)
			}
			list.OnShortcut(0, ui.KeyUp, func() { move(-1) }).
				OnShortcut(0, ui.KeyDown, func() { move(1) }).
				OnShortcut(0, ui.KeyEnter, func() {})
		}

		ui.Show(func() bool {
			pr := p.reorder.preview.Get()
			return p.reorder.dragging.Get() && pr.key != "" && p.gridEl.Valid()
		}, func() {
			ui.DynamicOn(func() int { return p.reorder.preview.Get().to }, func(to int) {
				installed := ui.Untrack(installedFn)
				if to < 0 || to >= len(installed) {
					return
				}
				slot, ok := p.reorder.slots[installed[to].Key()]
				if !ok || !slot.el.Valid() {
					return
				}
				gridBounds := p.gridEl.Bounds()
				toBounds := slot.el.LayoutBounds()
				if toBounds.W <= 0 || toBounds.H <= 0 {
					return
				}
				kit.InsertionPlaceholder(slot.el, toBounds.W, toBounds.H).Key("insertion-preview").Style(
					s.Position(s.Absolute),
					s.Left(toBounds.X-gridBounds.X),
					s.Top(toBounds.Y-gridBounds.Y),
				)
			})
		})
	})

	p.instanceDragPreview(installedFn, data)
}

func (p *Instances) reorderSlotOffset(from, to int, rowHeight float32, installedFn func() []minecraft.Instance) ui.Point {
	installed := ui.Untrack(installedFn)
	off := p.reorder.geometry(rowHeight).offset(from, to)
	if from < 0 || from >= len(installed) || to < 0 || to >= len(installed) {
		return off
	}
	var fromRect, toRect ui.Rect
	if s1, ok := p.reorder.slots[installed[from].Key()]; ok && s1.el.Valid() {
		fromRect = s1.el.LayoutBounds()
	}
	if s2, ok := p.reorder.slots[installed[to].Key()]; ok && s2.el.Valid() {
		toRect = s2.el.LayoutBounds()
	}
	if fromRect.W > 0 && toRect.W > 0 {
		return ui.Point{X: toRect.X - fromRect.X, Y: toRect.Y - fromRect.Y}
	}
	return off
}

func libraryCellData(v minecraft.Instance, data InstancesData) kit.CellData {
	activity := InstanceActivity{}
	if data.Activity != nil {
		activity = data.Activity(v.Key())
	}
	stat := data.Statistics[v.Key()]
	stats := locales.NotPlayedYet()
	if stat.Seconds > 0 {
		stats = playDuration(float64(stat.Seconds))
		if stat.Known && stat.Mods > 0 {
			stats = fmt.Sprintf("%s · %s", fmt.Sprintf(locales.Mods2(), stat.Mods), stats)
		}
	}
	return kit.CellData{Icon: data.Icons[v.Key()], Title: v.Name, Subtitle: kit.MetaLine(v.GameVersion, v.Loader), Stats: stats, Running: activity.Running}
}

func (p *Instances) filterInstances(installed []minecraft.Instance) []minecraft.Instance {
	query := strings.ToLower(strings.TrimSpace(p.query.Get()))
	if query == "" {
		return installed
	}
	source := &installed[0]
	if source != p.filterSource || len(installed) != p.filterCount || query != p.filterQuery {
		p.filterSource, p.filterCount, p.filterQuery = source, len(installed), query
		filtered := make([]minecraft.Instance, 0, len(installed))
		for _, instance := range installed {
			if strings.Contains(strings.ToLower(instance.Name+" "+instance.GameVersion+" "+instance.Loader+" "+instance.SourceName), query) {
				filtered = append(filtered, instance)
			}
		}
		p.filtered = filtered
	}
	return p.filtered
}

func (p *Instances) instanceDetail(installedFn func() []minecraft.Instance, data func() InstancesData, actions InstancesActions) {
	vFn := func() minecraft.Instance {
		installed := installedFn()
		if len(installed) == 0 {
			return minecraft.Instance{}
		}
		sel := p.selected.Get()
		for _, candidate := range installed {
			if candidate.Key() == sel {
				return candidate
			}
		}
		return installed[0]
	}

	ui.Column().Style(s.Grow(1), s.Basis(0), s.MinWidth(0), s.MinHeight(0), s.AlignSelf(s.Stretch), s.Gap(kit.Gap())).Children(func() {
		ui.Column().Style(s.Grow(1), s.Width(s.Fill), s.MinHeight(0), s.AlignSelf(s.Center), s.Gap(kit.Gap())).Children(func() {
			p.instanceHeader(vFn, data, actions)
			ui.Column().Style(s.Grow(1), s.Width(s.Fill), s.MinHeight(0), s.Overflow(s.Clip)).Children(func() {
				ui.DynamicOn(func() struct{ key, tab string } {
					return struct{ key, tab string }{vFn().Key(), p.tab.Get()}
				}, func(kt struct{ key, tab string }) {
					kit.SlideMotion(ui.Column().Key(kt.key+":"+kt.tab).Style(s.Grow(1), s.Width(s.Fill), s.MinHeight(0)), p.tabForward.Peek()).Children(func() {
						switch kt.tab {
						case "servers":
							ui.Show(func() bool { return data().Servers != nil }, func() {
								p.servers(func() *ServersData { return data().Servers }, actions.ServerActions)
							})
						case "worlds", "screenshots":
							p.contentFiles(data, actions)
						case string(resource.Mod), string(resource.ResourcePack), string(resource.ShaderPack):
							ui.Show(func() bool {
								r := data().Resources
								return r != nil && r.Open && r.Embedded && string(r.Kind) == kt.tab
							}, func() {
								p.resources.View(func() *ResourcesData { return data().Resources }, actions.ResourceActions)
							})
						default:
							p.overview(vFn, data, actions)
						}
					})
				})
			})
		})
	})
}
