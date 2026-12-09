package page

import (
	"fmt"
	"slices"
	"strings"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/i18n"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/UruhaLushia/tomori/internal/kit"
	"github.com/UruhaLushia/tomori/internal/resource"
	"github.com/UruhaLushia/tomori/internal/resourcecatalog"
	"github.com/UruhaLushia/tomori/locales"
)

func (p *Resources) online(data func() *ResourcesData, actions ResourcesActions) {
	ui.Show(func() bool { return data().Project != nil }, func() {
		p.versionsFullPage(data, actions)
	}, func() {
		p.onlineFullPage(data, actions)
	})
}

func (p *Resources) onlineFullPage(data func() *ResourcesData, actions ResourcesActions) {
	sourceSig, commitSource := bindReader(func() resourcecatalog.Source {
		d := data()
		if d.Source != resourcecatalog.CurseForge && d.Kind == resource.World {
			return resourcecatalog.CurseForge
		}
		return d.Source
	}, func(v resourcecatalog.Source) { data().Source = v }, func() {
		if actions.SourceChanged != nil {
			actions.SourceChanged(p.query.Peek())
		}
	})
	kit.Toolbar(func() {
		sources := func() []kit.SelectOption[resourcecatalog.Source] {
			opts := []kit.SelectOption[resourcecatalog.Source]{{Value: resourcecatalog.CurseForge, Label: "CurseForge"}}
			if data().Kind != resource.World {
				opts = append(opts, kit.SelectOption[resourcecatalog.Source]{Value: resourcecatalog.Modrinth, Label: "Modrinth"})
			}
			return opts
		}
		sourceLabel := func() string { return locales.Source3() + " · " + sourceSig.Get().Label() }
		kit.FilterSelect(sourceSig, sourceLabel, sources, 170, commitSource).Label(locales.Source())
		p.categoryFilter(data, actions)
		p.compatibilityFilter(data, actions)
		ui.Spacer()
		kit.SearchField(p.query, locales.SearchResources(), func() bool { return data().Loading }).
			OnSubmit(func() { actions.Search(p.query.Peek(), 0) })
	})
	ui.Show(func() bool { return data().Search.ResolvedQuery != "" }, func() {
		kit.Line(func() string { return fmt.Sprintf(locales.SearchingByOriginalName(), data().Search.ResolvedQuery) }, kit.Caption)
	}, func() {
		ui.Show(func() bool { return data().Search.NameWarning }, func() {
			kit.Line(locales.ChineseNameTranslationsUnavailable(), kit.Caption)
		})
	})
	ui.Show(func() bool { return len(data().Search.Suggestions) > 0 }, func() {
		suggestions := func() []kit.SelectOption[string] {
			sugs := data().Search.Suggestions
			options := make([]kit.SelectOption[string], 0, len(sugs))
			for _, suggestion := range sugs {
				options = append(options, kit.SelectOption[string]{Value: suggestion.Query, Label: suggestion.Name + " · " + suggestion.Query})
			}
			return options
		}
		kit.FilterSelect(p.nameChoice, locales.ChooseAMatchingName(), suggestions, 320, func() {
			p.query.Set(p.nameChoice.Peek())
			actions.Search(p.query.Peek(), 0)
		})
	})
	ui.Box().Style(s.Height(4), s.NoShrink(true))
	type resultStage int
	const (
		stageHits resultStage = iota
		stageLoading
		stageError
		stageEmpty
	)
	ui.DynamicOn(func() resultStage {
		d := data()
		if len(d.Search.Hits) > 0 {
			return stageHits
		}
		switch {
		case d.Loading:
			return stageLoading
		case d.Error != "":
			return stageError
		default:
			return stageEmpty
		}
	}, func(st resultStage) {
		switch st {
		case stageLoading:
			kit.Loading()
		case stageError:
			kit.EmptyState(kit.Download, locales.CouldNotLoad(), ui.Untrack(func() string { return data().Error }), func() {
				kit.Ghost(locales.Retry(), func() { actions.Search(p.query.Peek(), 0) })
			})
		case stageEmpty:
			kit.EmptyState(kit.Cube, locales.NoMatchingResources(), locales.TryAnotherSearchOrAdjustTheFilters(), nil)
		default:
			type onlineHitItem struct {
				project resourcecatalog.Project
				end     bool
			}
			ui.DynamicOn(func() uint64 { return data().SearchRevision }, func(uint64) {
				items := ui.NewMemoFunc(func() []onlineHitItem {
					hits := data().Search.Hits
					out := make([]onlineHitItem, len(hits)+1)
					for i, h := range hits {
						out[i] = onlineHitItem{project: h}
					}
					out[len(hits)] = onlineHitItem{end: true}
					return out
				}, func(x, y []onlineHitItem) bool {
					return slices.EqualFunc(x, y, func(a, b onlineHitItem) bool {
						return a.end == b.end && a.project.ID == b.project.ID
					})
				})
				visible := make(map[string]struct{})
				ui.List(items, func(it onlineHitItem) string {
					if it.end {
						return "online-end"
					}
					return it.project.ID
				}, func(it onlineHitItem, _ ui.ListRow) {
					if it.end {
						type listEndState struct {
							count   int
							loading bool
							err     string
							more    bool
						}
						ui.DynamicOn(func() listEndState {
							d := data()
							count := len(d.Search.Hits)
							return listEndState{count: count, loading: d.Loading, err: d.Error, more: count < d.Search.Total}
						}, func(st listEndState) {
							kit.ListEnd(st.count, st.loading, st.err, st.more, func() {
								d := ui.Untrack(data)
								actions.Search(d.Query, d.SearchOffset)
							})
						})
						return
					}
					project := it.project
					visible[project.ID] = struct{}{}
					ui.OnCleanup(func() {
						delete(visible, project.ID)
						if actions.ReleaseVideos != nil {
							actions.ReleaseVideos(visible)
						}
					})
					kit.ListRow(kit.Row{
						Title:    project.DisplayName(),
						Subtitle: project.DisplayDescription(),
						Lead: func() {
							type mediaKey struct {
								bmp *ui.Bitmap
								vid *ui.VideoPlayer
							}
							ui.DynamicOn(func() mediaKey {
								d := data()
								if actions.EnsureVideo != nil {
									actions.EnsureVideo(project.ID)
								}
								return mediaKey{bmp: d.Icons[project.ID], vid: d.Videos[project.ID]}
							}, func(m mediaKey) {
								kit.ProjectIcon(m.bmp, 32, m.vid)
							})
						},
						Badge: func() {
							if project.Author != "" {
								kit.Line(project.Author, kit.Caption).Style(s.MinWidth(0), s.Shrink(100))
							}
							resourceProjectBadges(project)
							type installedKey struct {
								installed bool
								number    string
							}
							ui.DynamicOn(func() installedKey {
								installed, number := installedProject(data().Entries, project)
								return installedKey{installed: installed, number: number}
							}, func(st installedKey) {
								if !st.installed {
									return
								}
								label := locales.Installed3()
								if st.number != "" {
									label = locales.Installed4() + st.number
								}
								kit.Badge(label, kit.AccentTone)
							})
						},
						OnClick: func() { actions.Versions(project) },
					}, func(bool) {
						ui.Show(func() bool { return !kit.Compact() }, func() {
							ui.Column().Style(s.Width(kit.W(120)), s.NoShrink(true), s.Align(s.End)).Children(func() {
								kit.Line(downloadCount(project.Downloads)+" "+locales.Downloads6(), kit.Caption)
							})
						})
					})
				}).NearEnd(1).EndReached(func(int) {
					d := data()
					if !d.Loading && d.Error == "" && len(d.Search.Hits) < d.Search.Total {
						actions.Search(d.Query, d.Search.Offset+resourcecatalog.PageSize)
					}
				}).Scrollbars(false).Key("online-results").
					Style(s.Grow(1), s.Width(s.Fill), s.MinHeight(0), s.Margin(0, -8))
			})
		}
	})
}

func resourceProjectBadges(project resourcecatalog.Project) {
	nameLength := len([]rune(project.DisplayName()))
	visible := 1
	if nameLength > 24 {
		visible = 0
	}
	visible = min(visible, len(project.Categories))
	for _, category := range project.Categories[:visible] {
		kit.Badge(category, kit.Dim)
	}
	kit.Badge(project.Source.Label(), kit.Dim)
	if remaining := len(project.Categories) - visible; remaining > 0 {
		kit.Badge(fmt.Sprintf("+%d", remaining), kit.Dim)
	}
}

func (p *Resources) categoryFilter(data func() *ResourcesData, actions ResourcesActions) ui.Element {
	catSig, commitCat := bindReader(func() string { return data().Category }, func(v string) { data().Category = v }, func() {
		if actions.CategoryChanged != nil {
			actions.CategoryChanged(data().Category)
		}
	})
	options := ui.NewMemoFunc(func() []kit.SelectOption[string] {
		d := data()
		return resourceCategoryOptions(d.Kind, d.Source)
	}, slices.Equal)
	return kit.FilterSelect(catSig, func() string {
		return resourceCategoryLabel(catSig.Get(), options.Get())
	}, options, 230, commitCat).
		Disabled(func() bool { return len(options.Get()) == 1 || actions.CategoryChanged == nil }).
		Label(locales.ResourceCategory())
}

func resourceCategoryLabel(selected string, options []kit.SelectOption[string]) string {
	label := locales.All()
	for _, option := range options {
		if option.Value == selected {
			label = option.Label
			break
		}
	}
	return locales.Category() + " · " + label
}

func resourceCategoryOptions(kind resource.Kind, source resourcecatalog.Source) []kit.SelectOption[string] {
	options := []kit.SelectOption[string]{{Value: "", Label: locales.All()}}
	if source == resourcecatalog.CurseForge {
		return append(options, curseForgeCategoryOptions(kind)...)
	}
	var categories []kit.SelectOption[string]
	switch kind {
	case resource.Mod:
		categories = []kit.SelectOption[string]{{Value: "optimization", Label: locales.Optimization()}, {Value: "utility", Label: locales.Utility()}, {Value: "technology", Label: locales.Technology()}, {Value: "magic", Label: locales.Magic()}, {Value: "adventure", Label: locales.Adventure2()}, {Value: "decoration", Label: locales.Decoration()}}
	case resource.ResourcePack:
		categories = []kit.SelectOption[string]{{Value: "realistic", Label: locales.Realistic()}, {Value: "themed", Label: locales.Theme()}, {Value: "simplistic", Label: locales.Minimal()}, {Value: "vanilla-like", Label: locales.VanillaLike()}, {Value: "pvp", Label: "PvP"}}
	case resource.ShaderPack:
		categories = []kit.SelectOption[string]{{Value: "realistic", Label: locales.Realistic()}, {Value: "semi-realistic", Label: locales.SemiRealistic()}, {Value: "cartoon", Label: locales.Cartoon()}, {Value: "fantasy", Label: locales.Fantasy()}, {Value: "vanilla-like", Label: locales.VanillaLike()}}
	}
	return append(options, categories...)
}

func curseForgeCategoryOptions(kind resource.Kind) []kit.SelectOption[string] {
	category := func(id int, label string) kit.SelectOption[string] {
		return kit.SelectOption[string]{Value: fmt.Sprintf("cf:%d", id), Label: label}
	}
	switch kind {
	case resource.Mod:
		return []kit.SelectOption[string]{
			category(422, locales.Adventure2()), category(416, locales.Farming()), category(412, locales.Technology()),
			category(419, locales.Magic()), category(406, locales.Worlds()), category(435, locales.Utility()),
			category(421, locales.ApiAndLibrary()), category(6814, locales.Performance()),
		}
	case resource.ResourcePack:
		return []kit.SelectOption[string]{
			category(393, "16x"), category(394, "32x"), category(395, "64x"), category(396, "128x"),
			category(397, "256x"), category(398, "512x+"), category(400, locales.Realistic()), category(401, locales.Modern()),
		}
	case resource.ShaderPack:
		return []kit.SelectOption[string]{category(6553, locales.Realistic()), category(6554, locales.Fantasy()), category(6555, locales.VanillaLike())}
	case resource.World:
		return []kit.SelectOption[string]{
			category(248, locales.Adventure()), category(249, locales.Creative()), category(250, locales.GameMap()),
			category(4464, locales.ModdedWorld()), category(251, locales.Parkour()), category(252, locales.Puzzle()), category(253, locales.Survival()),
		}
	case resource.DataPack:
		return []kit.SelectOption[string]{
			category(6948, locales.Adventure()), category(6952, locales.Magic()), category(6949, locales.Fantasy()),
			category(6951, locales.Technology()), category(6953, locales.Utility()), category(6947, locales.Other()),
		}
	}
	return nil
}

func (p *Resources) versionsFullPage(data func() *ResourcesData, actions ResourcesActions) {
	project := ui.Untrack(func() *resourcecatalog.Project { return data().Project })
	if project == nil {
		return
	}
	ui.Column().Style(s.Width(s.Fill), s.NoShrink(true), s.Gap(12)).Children(func() {
		kit.BackBar(ui.Untrack(func() string { return data().Kind.Label() }), actions.Back, nil)
		ui.Dynamic(func() {
			d := data()
			proj := d.Project
			if proj == nil {
				return
			}
			kit.IdentityHeader(kit.Identity{
				Icon:  d.Icons[proj.ID],
				Video: d.Videos[proj.ID],
				Name:  proj.DisplayName(),
				Meta:  kit.MetaLine(proj.Author, downloadCount(proj.Downloads)+" "+locales.Downloads6()),
			}, nil, func() {
				if proj.Website != "" {
					kit.IconButton(kit.External, false, func() { _ = mygo.Shell.OpenExternal(proj.Website) }).Label(locales.OpenProjectWebsite())
				}
			})
		})
	})
	ui.Box().Style(s.Height(8), s.NoShrink(true))
	filterRev := ui.NewSignal[uint64](0)
	bump := func() { filterRev.Set(filterRev.Peek() + 1) }
	kit.Toolbar(func() {
		games := ui.NewMemoFunc(func() []kit.SelectOption[string] {
			opts := []kit.SelectOption[string]{{Value: resourcecatalog.AnyCompatibility, Label: locales.All()}}
			for _, v := range data().Versions {
				for _, g := range v.GameVersions {
					if !slices.ContainsFunc(opts, func(o kit.SelectOption[string]) bool { return o.Value == g }) {
						opts = append(opts, kit.SelectOption[string]{Value: g, Label: g})
					}
				}
			}
			return opts
		}, slices.Equal)
		loaders := ui.NewMemoFunc(func() []kit.SelectOption[string] {
			opts := []kit.SelectOption[string]{{Value: resourcecatalog.AnyCompatibility, Label: locales.All()}}
			for _, v := range data().Versions {
				for _, l := range v.Loaders {
					if !slices.ContainsFunc(opts, func(o kit.SelectOption[string]) bool { return o.Value == l }) {
						opts = append(opts, kit.SelectOption[string]{Value: l, Label: loaderLabel(l)})
					}
				}
			}
			return opts
		}, slices.Equal)
		kit.FilterSelect(p.versionGame, func() string { return p.versionGameLabel() }, games, 200, bump).Label(locales.GameVersion())
		kit.FilterSelect(p.versionLoader, func() string { return p.versionLoaderLabel() }, loaders, 200, bump).Label(locales.Loader())
		kit.FilterSelect(p.versionChannel, func() string { return p.versionChannelLabel() }, []kit.SelectOption[string]{{Value: "", Label: locales.All()}, {Value: "release", Label: locales.Release()}, {Value: "beta", Label: "Beta"}, {Value: "alpha", Label: "Alpha"}}, 180, bump).Label(locales.Channel())
		ui.Spacer()
		ui.Show(func() bool {
			d := data()
			if d.Project == nil {
				return false
			}
			installed, _ := installedProject(d.Entries, *d.Project)
			return installed
		}, func() {
			ui.Show(func() bool { return !kit.Compact() }, func() {
				ui.Row().Style(s.Gap(4), s.Align(s.Center)).Children(func() {
					kit.StatusDot(kit.Warning)
					kit.Line(func() string {
						d := data()
						if d.Project == nil {
							return ""
						}
						_, number := installedProject(d.Entries, *d.Project)
						return locales.Installed4() + number
					}, kit.Caption)
				})
			})
			kit.Segmented(p.conflictChoice, locales.ReplaceExisting(), locales.KeepDisabled2())
		})
	})
	versions := ui.NewMemoFunc(func() []resourcecatalog.Version { return p.filteredVersions(data()) }, func(x, y []resourcecatalog.Version) bool {
		return slices.EqualFunc(x, y, func(a, b resourcecatalog.Version) bool { return a.ID == b.ID })
	})
	type verStage int
	const (
		verList verStage = iota
		verLoading
		verError
		verEmpty
	)
	ui.DynamicOn(func() verStage {
		d := data()
		vs := versions.Get()
		if d.Loading && len(vs) == 0 {
			return verLoading
		}
		if len(vs) == 0 {
			if d.Error != "" {
				return verError
			}
			return verEmpty
		}
		return verList
	}, func(st verStage) {
		switch st {
		case verLoading:
			kit.Loading()
		case verError:
			kit.EmptyState(kit.Download, locales.CouldNotLoad(), ui.Untrack(func() string { return data().Error }), func() {
				kit.Button(locales.Retry(), func() { actions.Versions(*project) })
			})
		case verEmpty:
			kit.EmptyState(kit.Cube, locales.NoCompatibleVersions(), locales.AdjustTheGameVersionLoaderOrChannelFilters(), nil)
		default:
			ui.Box().Style(s.Height(4), s.NoShrink(true))
			type verItem struct {
				v   resourcecatalog.Version
				end bool
			}
			ui.DynamicOn(filterRev.Get, func(uint64) {
				listItems := ui.NewMemoFunc(func() []verItem {
					vs := versions.Get()
					out := make([]verItem, len(vs)+1)
					for i, v := range vs {
						out[i] = verItem{v: v}
					}
					out[len(vs)] = verItem{end: true}
					return out
				}, func(x, y []verItem) bool {
					return slices.EqualFunc(x, y, func(a, b verItem) bool {
						return a.end == b.end && a.v.ID == b.v.ID
					})
				})
				ui.List(listItems, func(it verItem) string {
					if it.end {
						return "versions-end"
					}
					return it.v.ID
				}, func(it verItem, _ ui.ListRow) {
					if it.end {
						ui.DynamicOn(func() int { return len(versions.Get()) }, func(count int) {
							kit.ListEnd(count, false, "", false, nil)
						})
						return
					}
					v := it.v
					stateFn := func() (installed, current bool) {
						installed, _, current = installedVersion(data().Entries, v)
						return installed, current
					}
					action := func() {
						if !v.Downloadable && v.Website != "" {
							_ = mygo.Shell.OpenExternal(v.Website)
						} else {
							p.requestInstall(v, ui.Untrack(data), actions)
						}
					}
					title := v.Number
					if title == "" {
						title = v.Name
					}
					deps := locales.NoDependencies()
					if len(v.Dependencies) > 0 {
						deps = fmt.Sprintf(locales.Dependencies(), len(v.Dependencies))
					}
					kit.VersionRow(kit.VersionRowData{
						Title:    title,
						Subtitle: kit.MetaLine(v.Name, deps),
						Channel:  typeChannel(v.Channel),
						Tone:     channelTone(v.Channel),
						Badge: func() string {
							if _, current := stateFn(); current {
								return locales.CurrentVersion()
							}
							return ""
						},
						Compatibility: kit.MetaLine(strings.Join(v.GameVersions, " / "), strings.Join(v.Loaders, " / ")),
						Detail:        kit.MetaLine(v.Published.Format("2006-01-02"), formatVersionSize(v.Size)),
						Action: func() string {
							if !v.Downloadable && v.Website != "" {
								return locales.DownloadInBrowser()
							}
							installed, current := stateFn()
							switch {
							case !installed:
								return locales.Install()
							case current:
								return locales.Reinstall()
							case p.conflictChoice.Get() == 0:
								return locales.Replace()
							default:
								return locales.InstallAlongside()
							}
						},
						Disabled: func() bool {
							d := data()
							return d.Busy || d.EntriesLoading
						},
					}, action)
				}).Scrollbars(false).Key("resource-versions").
					Style(s.Grow(1), s.Width(s.Fill), s.MinHeight(0), s.Margin(0, -8))
			})
		}
	})
}

func (p *Resources) versionGameLabel() string {
	value := p.versionGame.Get()
	if value == "" || value == resourcecatalog.AnyCompatibility {
		value = locales.All()
	}
	return locales.GameVersion() + " · " + value
}

func (p *Resources) versionLoaderLabel() string {
	value := p.versionLoader.Get()
	if value == "" || value == resourcecatalog.AnyCompatibility {
		value = locales.All()
	}
	return locales.Loader() + " · " + loaderLabel(value)
}

func (p *Resources) versionChannelLabel() string {
	ch := p.versionChannel.Get()
	if ch == "" {
		return locales.Channel() + " · " + locales.All()
	}
	return locales.Channel() + " · " + typeChannel(ch)
}

func (p *Resources) filteredVersions(data *ResourcesData) []resourcecatalog.Version {
	compat := resourcecatalog.CompatibilityFilter{
		GameVersion: p.versionGame.Get(),
		Loader:      p.versionLoader.Get(),
	}
	filter := compat.Apply(resourcecatalog.Filter{GameVersion: data.GameVersion, Loaders: []string{loaderID(data.Loader)}})
	game, loader := filter.GameVersion, strings.Join(filter.Loaders, " / ")
	if data.Kind != resource.Mod {
		loader = ""
	}
	ch := p.versionChannel.Get()
	if game == "" && loader == "" && ch == "" {
		return data.Versions
	}
	filtered := make([]resourcecatalog.Version, 0, len(data.Versions))
	for _, version := range data.Versions {
		if ch != "" && version.Channel != ch {
			continue
		}
		if game != "" && len(version.GameVersions) > 0 && !slices.Contains(version.GameVersions, game) {
			continue
		}
		if loader != "" && len(version.Loaders) > 0 && !slices.ContainsFunc(version.Loaders, func(value string) bool { return strings.EqualFold(value, loader) }) {
			continue
		}
		filtered = append(filtered, version)
	}
	return filtered
}

func loaderID(value string) string {
	fields := strings.Fields(strings.TrimSpace(value))
	if len(fields) == 0 {
		return ""
	}
	return strings.ToLower(fields[0])
}

func loaderLabel(value string) string {
	fields := strings.Fields(strings.TrimSpace(value))
	if len(fields) == 0 {
		return value
	}
	switch strings.ToLower(fields[0]) {
	case "forge":
		return "Forge"
	case "neoforge":
		return "NeoForge"
	case "fabric":
		return "Fabric"
	case "quilt":
		return "Quilt"
	case "liteloader":
		return "LiteLoader"
	default:
		return fields[0]
	}
}

func installedProject(entries []resource.Entry, project resourcecatalog.Project) (bool, string) {
	for _, entry := range entries {
		for _, origin := range entry.Origins {
			if origin.Source == string(project.Source) && origin.ProjectID == project.ID {
				return true, origin.Number
			}
		}
	}
	return false, ""
}

func channelTone(channel string) kit.Tone {
	switch channel {
	case "release":
		return kit.SuccessTone
	case "beta":
		return kit.WarningTone
	case "alpha":
		return kit.Dim
	default:
		return kit.Dim
	}
}

func formatVersionSize(size int64) string {
	if size <= 0 {
		return ""
	}
	if size >= 1<<20 {
		return fmt.Sprintf("%.1f MiB", float64(size)/(1<<20))
	}
	return fmt.Sprintf("%.0f KiB", float64(size)/(1<<10))
}

func installedVersion(entries []resource.Entry, version resourcecatalog.Version) (bool, string, bool) {
	for _, entry := range entries {
		for _, origin := range entry.Origins {
			if origin.Source != string(version.Source) || origin.ProjectID != version.ProjectID {
				continue
			}
			return true, origin.Number, origin.VersionID == version.ID
		}
	}
	return false, "", false
}

func (p *Resources) compatibilityFilter(data func() *ResourcesData, actions ResourcesActions) {
	changed := func() { actions.Search(p.query.Peek(), 0) }
	gameSig, commitGame := bindReader(func() string { return data().Compatibility.GameVersion }, func(v string) { data().Compatibility.GameVersion = v }, changed)
	loaderSig, commitLoader := bindReader(func() string { return data().Compatibility.Loader }, func(v string) { data().Compatibility.Loader = v }, changed)

	gameOptions := ui.NewMemoFunc(func() []kit.SelectOption[string] {
		d := data()
		opts := []kit.SelectOption[string]{{Value: resourcecatalog.AnyCompatibility, Label: locales.All()}}
		seen := make(map[string]bool)
		addGame := func(game string) {
			if game != "" && game != resourcecatalog.AnyCompatibility && !seen[game] {
				opts = append(opts, kit.SelectOption[string]{Value: game, Label: game})
				seen[game] = true
			}
		}
		addGame(d.GameVersion)
		addGame(d.Compatibility.GameVersion)
		for _, version := range d.GameVersions {
			if version.Type == "release" {
				addGame(version.ID)
			}
		}
		return opts
	}, slices.Equal)
	kit.FilterSelect(gameSig, func() string { return compatibilityGameLabel(gameSig.Get()) }, gameOptions, 180, commitGame).Label(locales.GameVersion())
	ui.Show(func() bool { return data().Kind == resource.Mod }, func() {
		loaderOptions := ui.NewMemoFunc(func() []kit.SelectOption[string] {
			d := data()
			opts := []kit.SelectOption[string]{{Value: resourcecatalog.AnyCompatibility, Label: locales.All()}}
			for _, loader := range []string{loaderID(d.Loader), "forge", "neoforge", "fabric", "quilt", "liteloader"} {
				if loader != "" && !slices.ContainsFunc(opts, func(option kit.SelectOption[string]) bool { return option.Value == loader }) {
					opts = append(opts, kit.SelectOption[string]{Value: loader, Label: loaderLabel(loader)})
				}
			}
			return opts
		}, slices.Equal)
		kit.FilterSelect(loaderSig, func() string { return compatibilityLabel(loaderSig.Get()) }, loaderOptions, 180, commitLoader).Label(locales.Loader())
	})
}

func compatibilityGameLabel(value string) string {
	if value == "" || value == resourcecatalog.AnyCompatibility {
		value = locales.AllVersions()
	}
	return locales.GameVersion() + " · " + value
}

func compatibilityLabel(value string) string {
	switch value {
	case "":
		return locales.FollowTargetInstance()
	case resourcecatalog.AnyCompatibility:
		return locales.All()
	default:
		return loaderLabel(value)
	}
}

func (p *Resources) missing(data func() *ResourcesData, actions ResourcesActions) {
	open := dialogOpen(func() bool { d := data(); return d != nil && d.MissingOpen && !d.UpdatesOpen }, actions.CloseMissing)
	kit.Dialog(open, kit.DialogM, func(_, panel ui.Element) {
		panel.Style(
			s.Height(func() s.Length { return s.Px(float32(min(510, 280+min(4, len(data().Missing))*56))) }),
			s.MaxHeight(s.Percent(85)),
		).Children(func() {
			kit.DialogHeader(locales.AddMissingResourceFiles(), actions.CloseMissing)
			p.missingBody(data, actions)
		})
	})
}

func (p *Resources) missingBody(data func() *ResourcesData, actions ResourcesActions) {
	kit.Label(locales.SelectOrDropDownloadedFiles(), kit.Body).Style(s.TextColor(kit.Muted), s.Wrap(true))
	ui.Show(func() bool { return data().MissingError != "" }, func() {
		kit.ErrorText(func() string { return data().MissingError }).Style(s.MaxLines(3), s.Ellipsis("…"))
	})
	ui.List(func() []resourcecatalog.MissingFile { return data().Missing }, func(f resourcecatalog.MissingFile) string {
		return f.SHA1 + ":" + f.Name
	}, func(file resourcecatalog.MissingFile, _ ui.ListRow) {
		ui.Row().Style(s.Width(s.Fill), s.Padding(8, 0), s.Gap(12), s.Align(s.Center)).Children(func() {
			ui.Column().Style(s.Grow(1), s.MinWidth(0), s.Gap(4)).Children(func() {
				kit.Label(file.Name, kit.Body).Style(s.MaxLines(1), s.Ellipsis("…"))
				kit.Label(fmt.Sprintf("%.2f MiB", float64(file.Size)/(1<<20)), kit.Body).Style(s.TextColor(kit.Muted))
			})
			kit.Button(locales.DownloadInBrowser(), func() { _ = mygo.Shell.OpenExternal(file.Website) }).Disabled(file.Website == "")
		})
	}).Scrollbars(false).Style(s.Width(s.Fill), s.Grow(1), s.MinHeight(0), s.Padding(0, kit.ScrollbarGutter, 0, 0))
	ui.Show(func() bool { return data().MissingStatus != "" }, func() {
		kit.Label(func() string { return data().MissingStatus }, kit.Body).Style(s.TextColor(kit.Muted), s.MaxLines(2), s.Ellipsis("…"))
	})
	ui.Show(func() bool { return data().MissingBusy }, func() {
		ui.Row().Style(s.Gap(8), s.Align(s.Center)).Children(func() {
			ui.Spinner().Style(s.Width(16), s.Height(16))
			kit.Label(locales.VerifyingFiles(), kit.Body).Style(s.TextColor(kit.Muted))
		})
	})
	kit.DialogFooter(func() {
		disabled := func() bool { d := data(); return d.Busy || d.MissingBusy }
		kit.Button(locales.ChooseFiles(), actions.Supplement).Disabled(disabled)
		kit.Primary(locales.Retry(), actions.RetryMissing).Disabled(disabled)
	})
}

func typeChannel(channel string) string {
	switch channel {
	case "release":
		return locales.Release()
	case "beta":
		return "Beta"
	case "alpha":
		return "Alpha"
	}
	return channel
}

func downloadCount(count int64) string {
	if strings.HasPrefix(strings.ToLower(i18n.Locale()), "en") {
		if count >= 1000000000 {
			return fmt.Sprintf("%.1f B", float64(count)/1e9)
		}
		if count >= 1000000 {
			return fmt.Sprintf("%.1f M", float64(count)/1e6)
		}
		if count >= 1000 {
			return fmt.Sprintf("%.1f K", float64(count)/1e3)
		}
		return fmt.Sprint(count)
	}
	if count >= 100000000 {
		return fmt.Sprintf("%.1f 亿", float64(count)/100000000)
	}
	if count >= 10000 {
		return fmt.Sprintf("%.1f 万", float64(count)/10000)
	}
	return fmt.Sprint(count)
}
