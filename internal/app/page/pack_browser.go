package page

import (
	"fmt"
	"slices"
	"strings"

	"github.com/egoist/mygo"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/UruhaLushia/tomori/internal/kit"
	"github.com/UruhaLushia/tomori/internal/packcatalog"
	"github.com/UruhaLushia/tomori/locales"
)

type PackBrowserData struct {
	ID, Revision            uint64
	Open, Loading, FullPage bool
	Error                   string
	Filter                  packcatalog.Filter
	Categories              []packcatalog.Category
	Games                   []string
	Result                  packcatalog.Result
	Project                 *packcatalog.Project
	Versions                []packcatalog.Version
	Icons                   map[string]*ui.Bitmap
	Animations              map[string][]byte
	Videos                  map[string]*ui.VideoPlayer
	InstallStatus           func(string) kit.InstallProgress
}

type PackBrowserActions struct {
	Close, Search, SourceChanged, Back func()
	Import                             func()
	Page                               func(int)
	Versions                           func(packcatalog.Project)
	Choose                             func(packcatalog.Version)
	EnsureVideo                        func(string)
	ReleaseVideos                      func(map[string]struct{})
}

type PackBrowser struct {
	initialized bool
	project     string
	game        *ui.Signal[string]
	loader      *ui.Signal[string]
	filterRev   *ui.Signal[uint64]
}

func (p *PackBrowser) init() {
	if p.initialized {
		return
	}
	p.initialized = true
	p.game = ui.NewSignal("")
	p.loader = ui.NewSignal("")
	p.filterRev = ui.NewSignal[uint64](0)
}

func (p *PackBrowser) sync(d *PackBrowserData) {
	if d == nil {
		return
	}
	if d.Project == nil {
		p.project = ""
	} else if p.project != d.Project.ID {
		p.project = d.Project.ID
		p.game.Set(d.Filter.GameVersion)
		p.loader.Set("")
	}
}

func (p *PackBrowser) View(d func() *PackBrowserData, a PackBrowserActions) {
	p.init()
	ui.Watch(func() string {
		data := d()
		if data == nil || data.Project == nil {
			return ""
		}
		return data.Project.ID
	}, func(_, _ string) {
		p.sync(d())
	})
	content := func() {
		ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.MinWidth(0), s.MinHeight(0)).Children(func() {
			ui.Show(func() bool { return d().Project != nil }, func() {
				ui.Shortcut(0, ui.KeyEscape, a.Back)
			})
			ui.DynamicOn(func() string {
				if proj := d().Project; proj != nil {
					return proj.ID
				}
				return ""
			}, func(projectID string) {
				kit.SlideMotion(ui.Column().Key("pack-content:"+projectID).Style(s.Width(s.Fill), s.Height(s.Fill), s.MinWidth(0), s.MinHeight(0), s.Gap(12)), projectID != "").
					Children(func() {
						if projectID != "" {
							p.detail(d, a)
						} else {
							p.listBody(d, a)
						}
					})
			})
		})
	}
	ui.Show(func() bool { data := d(); return data != nil && data.Open && data.FullPage }, content)
	open := dialogOpen(func() bool { data := d(); return data != nil && data.Open && !data.FullPage }, a.Close)
	kit.Dialog(open, kit.DialogL, func(_, panel ui.Element) {
		panel.Style(s.Height(560)).Children(content)
	})
}

func (p *PackBrowser) listBody(d func() *PackBrowserData, a PackBrowserActions) {
	p.filters(d, a)
	type listStage int
	const (
		stageList listStage = iota
		stageLoading
		stageError
		stageEmpty
	)
	ui.DynamicOn(func() listStage {
		data := d()
		if len(data.Result.Projects) > 0 {
			return stageList
		}
		switch {
		case data.Loading:
			return stageLoading
		case data.Error != "":
			return stageError
		default:
			return stageEmpty
		}
	}, func(st listStage) {
		switch st {
		case stageLoading:
			kit.Loading()
		case stageError:
			kit.EmptyState(kit.Download, locales.CouldNotLoad(), ui.Untrack(func() string { return d().Error }), func() {
				kit.Ghost(locales.Retry(), a.Search)
			})
		case stageEmpty:
			kit.EmptyState(kit.Cube, locales.NoMatchingModpacks(), locales.TryAnotherSearchOrAdjustTheFilters(), nil)
		default:
			type packListItem struct {
				project packcatalog.Project
				end     bool
			}
			ui.DynamicOn(func() uint64 { return d().Revision }, func(uint64) {
				items := ui.NewMemoFunc(func() []packListItem {
					projects := d().Result.Projects
					out := make([]packListItem, len(projects)+1)
					for i, proj := range projects {
						out[i] = packListItem{project: proj}
					}
					out[len(projects)] = packListItem{end: true}
					return out
				}, func(x, y []packListItem) bool {
					return slices.EqualFunc(x, y, func(a, b packListItem) bool {
						return a.end == b.end && a.project.ID == b.project.ID
					})
				})
				visible := make(map[string]struct{})
				ui.List(items, func(it packListItem) string {
					if it.end {
						return "pack-end"
					}
					return it.project.ID
				}, func(it packListItem, _ ui.ListRow) {
					if it.end {
						type listEndState struct {
							count   int
							loading bool
							err     string
							more    bool
						}
						ui.DynamicOn(func() listEndState {
							data := d()
							count := len(data.Result.Projects)
							return listEndState{count: count, loading: data.Loading, err: data.Error, more: count < data.Result.Total}
						}, func(st listEndState) {
							kit.ListEnd(st.count, st.loading, st.err, st.more, func() { a.Page(ui.Untrack(d).Filter.Offset) })
						})
						return
					}
					project := it.project
					visible[project.ID] = struct{}{}
					ui.OnCleanup(func() {
						delete(visible, project.ID)
						if a.ReleaseVideos != nil {
							a.ReleaseVideos(visible)
						}
					})
					kit.ListRow(kit.Row{
						Title:    project.Name,
						Subtitle: project.Description,
						Tags:     strings.Join(project.Categories, " · "),
						Lead: func() {
							type mediaKey struct {
								bmp *ui.Bitmap
								vid *ui.VideoPlayer
							}
							ui.DynamicOn(func() mediaKey {
								data := d()
								if a.EnsureVideo != nil {
									a.EnsureVideo(project.ID)
								}
								return mediaKey{bmp: data.Icons[project.ID], vid: data.Videos[project.ID]}
							}, func(m mediaKey) {
								kit.ProjectIcon(m.bmp, 32, m.vid)
							})
						},
						OnClick: func() { a.Versions(project) },
					}, func(bool) {
						ui.Show(func() bool { return !kit.Compact() }, func() {
							ui.Column().Style(s.Width(kit.W(120)), s.NoShrink(true), s.Align(s.End)).Children(func() {
								kit.Line(downloadCount(project.Downloads)+" "+locales.Downloads6(), kit.Caption)
							})
						})
					})
				}).NearEnd(1).EndReached(func(int) {
					data := d()
					if !data.Loading && data.Error == "" && len(data.Result.Projects) < data.Result.Total {
						a.Page(data.Result.Offset + packcatalog.PageSize)
					}
				}).Scrollbars(false).Key("pack-results").
					Style(s.Grow(1), s.Width(s.Fill), s.MinHeight(0), s.Margin(0, -8))
			})
		}
	})
}

func (p *PackBrowser) filters(d func() *PackBrowserData, a PackBrowserActions) {
	sourceSig, commitSource := bindReader(func() string { return d().Filter.Source }, func(v string) { d().Filter.Source = v }, a.SourceChanged)
	catSig, commitCat := bindReader(func() string { return d().Filter.Category }, func(v string) { d().Filter.Category = v }, a.Search)
	gameSig, commitGame := bindReader(func() string { return d().Filter.GameVersion }, func(v string) { d().Filter.GameVersion = v }, a.Search)
	sortSig, commitSort := bindReader(func() string { return d().Filter.Sort }, func(v string) { d().Filter.Sort = v }, a.Search)
	querySig, commitQuery := bindReader(func() string { return d().Filter.Query }, func(v string) { d().Filter.Query = v }, a.Search)

	categories := ui.NewMemoFunc(func() []kit.SelectOption[string] {
		cats := d().Categories
		opts := make([]kit.SelectOption[string], 1, 1+len(cats))
		opts[0] = kit.SelectOption[string]{Value: "", Label: locales.All()}
		for _, v := range cats {
			opts = append(opts, kit.SelectOption[string]{Value: v.ID, Label: v.Name})
		}
		return opts
	}, slices.Equal)
	games := ui.NewMemoFunc(func() []kit.SelectOption[string] {
		gs := d().Games
		opts := make([]kit.SelectOption[string], 1, 1+len(gs))
		opts[0] = kit.SelectOption[string]{Value: "", Label: locales.All()}
		for _, v := range gs {
			opts = append(opts, kit.SelectOption[string]{Value: v, Label: v})
		}
		return opts
	}, slices.Equal)

	kit.Toolbar(func() {
		kit.FilterSelect(sourceSig, func() string {
			return locales.Source3() + " · " + map[string]string{packcatalog.Modrinth: "Modrinth", packcatalog.CurseForge: "CurseForge"}[sourceSig.Get()]
		}, []kit.SelectOption[string]{{Value: packcatalog.Modrinth, Label: "Modrinth"}, {Value: packcatalog.CurseForge, Label: "CurseForge"}}, 180, commitSource)
		kit.FilterSelect(catSig, func() string {
			label := locales.All()
			cur := catSig.Get()
			for _, v := range d().Categories {
				if v.ID == cur {
					label = v.Name
					break
				}
			}
			return locales.Category() + " · " + label
		}, categories, 240, commitCat)
		kit.FilterSelect(gameSig, func() string {
			g := gameSig.Get()
			if g == "" {
				g = locales.All()
			}
			return locales.GameVersion() + " · " + g
		}, games, 200, commitGame)
		kit.FilterSelect(sortSig, func() string {
			return locales.Sort() + " · " + map[string]string{"popular": locales.Popularity(), "downloads": locales.Downloads5(), "updated": locales.RecentlyUpdated(), "newest": locales.Newest()}[sortSig.Get()]
		}, []kit.SelectOption[string]{{Value: "popular", Label: locales.Popularity()}, {Value: "downloads", Label: locales.Downloads5()}, {Value: "updated", Label: locales.RecentlyUpdated()}, {Value: "newest", Label: locales.Newest()}}, 200, commitSort)
		ui.Spacer()
		kit.SearchField(querySig, locales.SearchModpacks(), func() bool { return d().Loading }).
			OnChange(func() { d().Filter.Query = querySig.Peek() }).
			OnSubmit(commitQuery)
	})
}

func (p *PackBrowser) detail(d func() *PackBrowserData, a PackBrowserActions) {
	project := ui.Untrack(func() *packcatalog.Project { return d().Project })
	if project == nil {
		return
	}
	ui.Column().Style(s.Width(s.Fill), s.NoShrink(true), s.Gap(12)).Children(func() {
		kit.BackBar(locales.Modpack(), a.Back, nil)
		ui.Dynamic(func() {
			data := d()
			proj := data.Project
			if proj == nil {
				return
			}
			kit.IdentityHeader(kit.Identity{
				Icon:  data.Icons[proj.ID],
				Video: data.Videos[proj.ID],
				Name:  proj.Name,
				Meta:  kit.MetaLine(proj.Author, downloadCount(proj.Downloads)+" "+locales.Downloads6()),
			}, nil, func() {
				if proj.Website != "" {
					kit.IconButton(kit.External, false, func() { _ = mygo.Shell.OpenExternal(proj.Website) }).Label(locales.OpenModpackWebsite())
				}
			})
		})
	})
	ui.Box().Style(s.Height(8), s.NoShrink(true))
	bump := func() { p.filterRev.Set(p.filterRev.Peek() + 1) }
	kit.Toolbar(func() {
		games := ui.NewMemoFunc(func() []kit.SelectOption[string] {
			opts := []kit.SelectOption[string]{{Value: "", Label: locales.All()}}
			for _, v := range d().Versions {
				for _, g := range v.GameVersions {
					if !slices.ContainsFunc(opts, func(o kit.SelectOption[string]) bool { return o.Value == g }) {
						opts = append(opts, kit.SelectOption[string]{Value: g, Label: g})
					}
				}
			}
			return opts
		}, slices.Equal)
		loaders := ui.NewMemoFunc(func() []kit.SelectOption[string] {
			opts := []kit.SelectOption[string]{{Value: "", Label: locales.All()}}
			for _, v := range d().Versions {
				for _, l := range v.Loaders {
					if !slices.ContainsFunc(opts, func(o kit.SelectOption[string]) bool { return o.Value == l }) {
						opts = append(opts, kit.SelectOption[string]{Value: l, Label: loaderLabel(l)})
					}
				}
			}
			return opts
		}, slices.Equal)
		kit.FilterSelect(p.game, func() string {
			g := p.game.Get()
			if g == "" {
				g = locales.All()
			}
			return locales.GameVersion() + " · " + g
		}, games, 200, bump)
		kit.FilterSelect(p.loader, func() string {
			l := p.loader.Get()
			if l == "" {
				l = locales.All()
			}
			return locales.Loader() + " · " + l
		}, loaders, 200, bump)
	})
	versions := ui.NewMemoFunc(func() []packcatalog.Version {
		g, l := p.game.Get(), p.loader.Get()
		var out []packcatalog.Version
		for _, v := range d().Versions {
			if g != "" && !slices.Contains(v.GameVersions, g) {
				continue
			}
			if l != "" && !slices.Contains(v.Loaders, l) {
				continue
			}
			out = append(out, v)
		}
		return out
	}, func(x, y []packcatalog.Version) bool {
		return slices.EqualFunc(x, y, func(a, b packcatalog.Version) bool { return a.ID == b.ID })
	})
	type detailStage int
	const (
		detailList detailStage = iota
		detailLoading
		detailEmpty
	)
	ui.DynamicOn(func() detailStage {
		if len(versions.Get()) > 0 {
			return detailList
		}
		if d().Loading {
			return detailLoading
		}
		return detailEmpty
	}, func(st detailStage) {
		switch st {
		case detailLoading:
			kit.Loading()
		case detailEmpty:
			kit.EmptyState(kit.Cube, locales.NoMatchingVersions(), ui.Untrack(func() string { return d().Error }), nil)
		default:
			type packVerItem struct {
				v   packcatalog.Version
				end bool
			}
			ui.DynamicOn(p.filterRev.Get, func(uint64) {
				listItems := ui.NewMemoFunc(func() []packVerItem {
					vs := versions.Get()
					out := make([]packVerItem, len(vs)+1)
					for i, v := range vs {
						out[i] = packVerItem{v: v}
					}
					out[len(vs)] = packVerItem{end: true}
					return out
				}, func(x, y []packVerItem) bool {
					return slices.EqualFunc(x, y, func(a, b packVerItem) bool {
						return a.end == b.end && a.v.ID == b.v.ID
					})
				})
				ui.List(listItems, func(it packVerItem) string {
					if it.end {
						return "pack-versions-end"
					}
					return it.v.ID
				}, func(it packVerItem, _ ui.ListRow) {
					if it.end {
						ui.DynamicOn(func() int { return len(versions.Get()) }, func(count int) {
							kit.ListEnd(count, false, "", false, nil)
						})
						return
					}
					v := it.v
					progressFn := func() kit.InstallProgress {
						data := d()
						if data.InstallStatus == nil {
							return kit.InstallProgress{}
						}
						return data.InstallStatus(v.OperationKey())
					}
					label := locales.Install()
					if v.URL == "" {
						label = locales.DownloadInBrowser()
					}
					title := v.Filename
					if title == "" {
						title = v.Number
					}
					if title == "" {
						title = v.Name
					}
					website := func() string {
						if data := d(); data.Project != nil {
							return data.Project.Website
						}
						return ""
					}
					kit.VersionRow(kit.VersionRowData{
						Title:         title,
						Subtitle:      v.Name,
						Channel:       locales.Release(),
						Tone:          kit.SuccessTone,
						Compatibility: kit.MetaLine(strings.Join(v.GameVersions, " / "), strings.Join(v.Loaders, " / ")),
						Detail:        kit.MetaLine(v.Published.Format("2006-01-02"), fmt.Sprintf("%.1f MiB", float64(v.Size)/(1<<20))),
						Action:        label,
						Installing:    progressFn,
						Disabled: func() bool {
							return progressFn().Active || v.URL == "" && website() == ""
						},
					}, func() {
						if ui.Untrack(progressFn).Active {
							return
						}
						if v.URL == "" {
							_ = mygo.Shell.OpenExternal(strings.TrimRight(ui.Untrack(website), "/") + "/files/" + v.ID)
							return
						}
						a.Choose(v)
					})
				}).Scrollbars(false).Key("pack-versions").
					Style(s.Grow(1), s.Width(s.Fill), s.MinHeight(0), s.Margin(0, -8))
			})
		}
	})
}
