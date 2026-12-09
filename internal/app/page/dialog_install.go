package page

import (
	"slices"
	"strings"
	"unicode"
	"unicode/utf8"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/UruhaLushia/tomori/internal/config"
	"github.com/UruhaLushia/tomori/internal/kit"
	"github.com/UruhaLushia/tomori/internal/loader"
	"github.com/UruhaLushia/tomori/internal/minecraft"
	"github.com/UruhaLushia/tomori/internal/modpack"
	"github.com/UruhaLushia/tomori/locales"
)

type InstallDialog struct {
	open          *ui.Signal[bool]
	name          *ui.Signal[string]
	nameVersion   string
	version       *ui.Signal[string]
	options       []kit.SelectOption[string]
	query         *ui.Signal[string]
	selected      int
	filtered      []minecraft.VersionSummary
	matches       []minecraft.VersionSummary
	filterSource  *minecraft.VersionSummary
	filterCount   int
	filterQuery   string
	directory     *ui.Signal[string]
	loader        *ui.Signal[string]
	loaderVersion *ui.Signal[string]
}

type LoaderCatalogData struct {
	Game, Kind, Error string
	Loading           bool
	Versions          []loader.Version
}

func (p *InstallDialog) init() {
	if p.open != nil {
		return
	}
	p.open = ui.NewSignal(false)
	p.name = ui.NewSignal("")
	p.version = ui.NewSignal("")
	p.query = ui.NewSignal("")
	p.directory = ui.NewSignal("")
	p.loader = ui.NewSignal("")
	p.loaderVersion = ui.NewSignal("")
}

func (p *InstallDialog) reset() {
	if p.open == nil {
		return
	}
	p.open.Set(false)
	p.name.Set("")
	p.version.Set("")
	p.query.Set("")
	p.directory.Set("")
	p.loader.Set("")
	p.loaderVersion.Set("")
	p.nameVersion, p.filterQuery = "", ""
	p.selected, p.filterCount = 0, 0
	p.options, p.filtered, p.matches, p.filterSource = nil, nil, nil, nil
}

func (p *InstallDialog) OpenSig() *ui.Signal[bool] {
	p.init()
	return p.open
}

func (p *InstallDialog) refreshLoaders(actions InstancesActions) {
	p.init()
	p.loaderVersion.Set("")
	if v, ok := p.target(); ok && actions.Loaders != nil {
		actions.Loaders(v.ID, p.loader.Peek())
	}
}

func (p *InstallDialog) View(data func() InstancesData, actions InstancesActions) {
	p.init()
	ui.Watch(p.open.Get, func(open, prev bool) {
		if !open && prev && actions.AssessInstall != nil {
			actions.AssessInstall("", "", modpack.Loader{})
		}
	})

	kit.Dialog(p.open, kit.DialogS, func(_, panel ui.Element) {
		ui.Watch(func() struct {
			n   int
			q   string
			ver string
		} {
			return struct {
				n   int
				q   string
				ver string
			}{len(data().Versions), p.query.Get(), p.version.Get()}
		}, func(_, _ struct {
			n   int
			q   string
			ver string
		}) {
			p.syncVersion(ui.Untrack(data).Versions)
		})

		ui.Watch(func() struct {
			n   int
			dir string
		} {
			return struct {
				n   int
				dir string
			}{len(data().InstallDirectories), p.directory.Get()}
		}, func(_, _ struct {
			n   int
			dir string
		}) {
			dirs := ui.Untrack(data).InstallDirectories
			if len(dirs) == 0 {
				return
			}
			cur := p.directory.Peek()
			for _, entry := range dirs {
				if entry.Path == cur {
					return
				}
			}
			p.directory.Set(dirs[0].Path)
		})

		ui.Watch(func() struct {
			ver, loader, game, kind string
		} {
			d := data().Loaders
			return struct{ ver, loader, game, kind string }{p.version.Get(), p.loader.Get(), d.Game, d.Kind}
		}, func(st, _ struct{ ver, loader, game, kind string }) {
			if st.loader == "" {
				return
			}
			if v, ok := p.targetFor(st.ver); ok && (st.game != v.ID || st.kind != st.loader) {
				p.refreshLoaders(actions)
			}
		})

		ui.Watch(func() struct {
			n          int
			loader     string
			loaderGame string
			loaderKind string
		} {
			d := data().Loaders
			return struct {
				n          int
				loader     string
				loaderGame string
				loaderKind string
			}{len(d.Versions), p.loader.Get(), d.Game, d.Kind}
		}, func(st, _ struct {
			n          int
			loader     string
			loaderGame string
			loaderKind string
		}) {
			d := ui.Untrack(data).Loaders
			if st.loader != "" && st.loaderKind == st.loader && len(d.Versions) > 0 && p.loaderVersion.Peek() == "" {
				p.loaderVersion.Set(d.Versions[0].ID)
			}
		})

		ui.Watch(func() struct {
			open       bool
			ver, dir   string
			loader, lv string
			versionCnt int
		} {
			return struct {
				open       bool
				ver, dir   string
				loader, lv string
				versionCnt int
			}{p.open.Get(), p.version.Get(), p.directory.Get(), p.loader.Get(), p.loaderVersion.Get(), len(data().Versions)}
		}, func(st, _ struct {
			open       bool
			ver, dir   string
			loader, lv string
			versionCnt int
		}) {
			if !st.open || actions.AssessInstall == nil {
				return
			}
			if v, ok := p.targetFor(st.ver); ok {
				actions.AssessInstall(v.ID, st.dir, modpack.Loader{ID: st.loader, Version: st.lv})
			}
		})

		panel.Children(func() {
			kit.DialogHeader(locales.NewInstance(), func() { p.open.Set(false) }).Label(locales.CloseInstallation())
			ui.ScrollView().Scrollbars(false).Style(s.Width(s.Fill), s.MinHeight(0), s.Shrink(1)).Children(func() {
				ui.Column().Style(s.Width(s.Fill), s.NoShrink(true), s.Gap(16)).Children(func() {
					kit.Field(locales.GameVersion(), func() {
						optionsFn := func() []kit.SelectOption[string] {
							p.filterVersions(data().Versions)
							return slices.Clone(p.options)
						}
						kit.Select(p.version, p.version, optionsFn, 200, 320, func() {
							p.syncVersion(ui.Untrack(data).Versions)
							p.refreshLoaders(actions)
						}).Key("install-version").Style(s.Width(s.Fill)).Disabled(func() bool {
							return data().Busy || len(optionsFn()) == 0
						}).Label(locales.GameVersion())
						ui.Show(func() bool { return data().ManifestLoading }, func() {
							ui.Spinner().Key("manifest-loading").Style(s.Width(16), s.Height(16))
						})
					})
					kit.Field(locales.InstanceName(), func() {
						kit.Input(p.name).Key("install-name").Style(s.Width(s.Fill)).Label(locales.InstanceName()).Disabled(func() bool { return data().Busy })
					})
					p.loaderInput(data, actions)
					kit.Field(locales.InstallLocation(), func() {
						dirOptionsFn := func() []kit.SelectOption[string] {
							dirs := data().InstallDirectories
							options := make([]kit.SelectOption[string], 0, len(dirs))
							for _, entry := range dirs {
								options = append(options, kit.SelectOption[string]{Value: entry.Path, Label: entry.Name})
							}
							return options
						}
						dirLabelFn := func() string {
							cur := p.directory.Get()
							for _, entry := range data().InstallDirectories {
								if entry.Path == cur {
									return entry.Name
								}
							}
							if dirs := data().InstallDirectories; len(dirs) > 0 {
								return dirs[0].Name
							}
							return ""
						}
						kit.Select(p.directory, dirLabelFn, dirOptionsFn, 200, 320, nil).Key("install-directory").
							Style(s.Width(s.Fill)).Disabled(func() bool { return data().Busy }).Label(locales.InstallLocation())
					})
					ui.Show(func() bool { return data().ManifestError != "" }, func() {
						kit.ErrorText(func() string { return data().ManifestError })
					})
					ui.Show(func() bool {
						_, ok := p.targetFor(p.version.Get())
						return ok && p.open.Get() && actions.AssessInstall != nil
					}, func() {
						SpaceSummary(func() SpaceData { return data().Space })
					})
				})
			})
			kit.DialogFooter(func() {
				kit.Ghost(locales.Cancel(), func() { p.open.Set(false) })
				kit.Primary(locales.Install(), func() {
					v, ok := p.target()
					name := strings.TrimSpace(p.name.Peek())
					if !ok {
						return
					}
					p.open.Set(false)
					actions.Install(v.ID, p.directory.Peek(), modpack.Loader{ID: p.loader.Peek(), Version: p.loaderVersion.Peek()}, name)
				}).Disabled(func() bool {
					d := data()
					v, ok := p.targetFor(p.version.Get())
					name := strings.TrimSpace(p.name.Get())
					valid := name != "" && utf8.ValidString(name) && utf8.RuneCountInString(name) <= 128 && !strings.ContainsFunc(name, unicode.IsControl)
					dir := p.directory.Get()
					hasDir := false
					for _, entry := range d.InstallDirectories {
						if entry.Path == dir {
							hasDir = true
							break
						}
					}
					return d.Busy || d.Space.Blocked() || !ok || !valid || !hasDir || !p.loaderReady(d.Loaders, v.ID)
				})
			})
		})
	})
}

func (p *InstallDialog) syncVersion(versions []minecraft.VersionSummary) {
	p.init()
	p.filterVersions(versions)
	ver := p.version.Peek()
	if ver == "" && len(p.filtered) > 0 {
		ver = p.filtered[0].ID
		p.version.Set(ver)
	}
	p.selected = -1
	for i, version := range p.filtered {
		if version.ID == ver {
			p.selected = i
			break
		}
	}
	if p.nameVersion != ver {
		if p.name.Peek() == p.nameVersion {
			p.name.Set(ver)
		}
		p.nameVersion = ver
	}
}

func (p *InstallDialog) target() (minecraft.VersionSummary, bool) {
	return p.targetFor(p.version.Peek())
}

func (p *InstallDialog) targetFor(ver string) (minecraft.VersionSummary, bool) {
	for _, version := range p.filtered {
		if version.ID == ver {
			return version, true
		}
	}
	if p.selected < 0 || p.selected >= len(p.filtered) {
		return minecraft.VersionSummary{}, false
	}
	return p.filtered[p.selected], true
}

func (p *InstallDialog) show() {
	p.init()
	p.open.Set(true)
	p.name.Set("")
	p.nameVersion = ""
	p.version.Set("")
	p.query.Set("")
	p.selected = 0
	p.directory.Set(config.DefaultGameDirectory())
	p.loader.Set("")
	p.loaderVersion.Set("")
}

func (p *InstallDialog) loaderReady(data LoaderCatalogData, game string) bool {
	loaderKind := p.loader.Get()
	if loaderKind == "" {
		return true
	}
	if data.Loading || data.Error != "" || data.Game != game || data.Kind != loaderKind {
		return false
	}
	lv := p.loaderVersion.Get()
	for _, version := range data.Versions {
		if version.ID == lv {
			return true
		}
	}
	return false
}

func (p *InstallDialog) loaderInput(data func() InstancesData, actions InstancesActions) {
	p.init()
	options := []kit.SelectOption[string]{
		{Value: "", Label: locales.Vanilla()},
		{Value: "fabric", Label: "Fabric"},
		{Value: "quilt", Label: "Quilt"},
		{Value: "forge", Label: "Forge"},
		{Value: "neoforge", Label: "NeoForge"},
	}
	kit.Field(locales.Loader(), func() {
		kit.SegmentedValues(p.loader, options, func() { p.refreshLoaders(actions) }).
			Key("install-loader").Style(s.Width(s.Fill)).Disabled(func() bool { return data().Busy }).Label(locales.Loader())
	})
	ui.Show(func() bool { return p.loader.Get() != "" }, func() {
		kit.Field(locales.LoaderVersion(), func() {
			stateFn := func() int {
				d := data().Loaders
				loaderKind := p.loader.Get()
				v, ok := p.targetFor(p.version.Get())
				switch {
				case !ok || d.Game != v.ID || d.Kind != loaderKind || d.Loading:
					return 0
				case d.Error != "":
					return 1
				case len(d.Versions) == 0:
					return 2
				default:
					return 3
				}
			}
			ui.DynamicOn(stateFn, func(st int) {
				switch st {
				case 0:
					ui.Spinner().Key("loader-loading").Style(s.Width(16), s.Height(16))
				case 1:
					kit.Ghost(locales.Retry(), func() { p.refreshLoaders(actions) }).Style(s.Height(kit.TabH()))
				case 2:
					kit.Label(locales.NoCompatibleVersions(), kit.Caption)
				case 3:
					versionsFn := func() []kit.SelectOption[string] {
						vs := data().Loaders.Versions
						versions := make([]kit.SelectOption[string], 0, len(vs))
						for _, version := range vs {
							versions = append(versions, kit.SelectOption[string]{Value: version.ID, Label: version.ID})
						}
						return versions
					}
					kit.Select(p.loaderVersion, p.loaderVersion, versionsFn, 200, 320, nil).
						Key("install-loader-version").Style(s.Width(s.Fill)).
						Disabled(func() bool { return data().Busy }).Label(locales.LoaderVersion())
				}
			})
		})
		ui.Show(func() bool {
			d := data().Loaders
			return d.Kind == p.loader.Get() && d.Error != ""
		}, func() {
			kit.ErrorText(func() string { return data().Loaders.Error })
		})
	})
}

func (p *InstallDialog) filterVersions(versions []minecraft.VersionSummary) []minecraft.VersionSummary {
	p.init()
	query := strings.ToLower(strings.TrimSpace(p.query.Get()))
	var source *minecraft.VersionSummary
	if len(versions) > 0 {
		source = &versions[0]
	}
	if source != p.filterSource || len(versions) != p.filterCount || query != p.filterQuery {
		p.filterSource, p.filterCount, p.filterQuery = source, len(versions), query
		p.filtered = versions
		if query != "" {
			p.matches = p.matches[:0]
			for _, v := range versions {
				if strings.Contains(strings.ToLower(v.ID), query) {
					p.matches = append(p.matches, v)
				}
			}
			p.filtered = p.matches
		}
		p.options = make([]kit.SelectOption[string], 0, len(p.filtered))
		for _, version := range p.filtered {
			p.options = append(p.options, kit.SelectOption[string]{Value: version.ID, Label: version.ID})
		}
	}
	p.selected = max(0, min(p.selected, len(p.filtered)-1))
	return p.filtered
}

func (p *InstallDialog) Open(version string) {
	p.show()
	p.version.Set(version)
}
