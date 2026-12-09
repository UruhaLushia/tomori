package app

import (
	"fmt"
	"slices"
	"strings"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/UruhaLushia/tomori/internal/app/page"
	"github.com/UruhaLushia/tomori/internal/kit"
	"github.com/UruhaLushia/tomori/internal/minecraft"
	"github.com/UruhaLushia/tomori/internal/resource"
	"github.com/UruhaLushia/tomori/internal/resourcecatalog"
	"github.com/UruhaLushia/tomori/locales"
)

const (
	downloadCategoryGame = "game"
	downloadCategoryPack = "pack"
)

func downloadResourceKind(category string) (resource.Kind, bool) {
	kind := resource.Kind(category)
	return kind, kind == resource.Mod || kind == resource.ResourcePack || kind == resource.ShaderPack || kind == resource.DataPack || kind == resource.World
}

func (a *app) downloadCategoryTabs() {
	items := make([]kit.ScrollTab, 0, 7)
	for _, item := range []struct {
		category string
		label    string
	}{
		{downloadCategoryGame, locales.GameVersion()},
		{downloadCategoryPack, locales.Modpack()},
		{string(resource.Mod), locales.Mods()},
		{string(resource.ResourcePack), locales.ResourcePacks()},
		{string(resource.ShaderPack), locales.Shaders()},
		{string(resource.World), locales.Worlds()},
		{string(resource.DataPack), locales.DataPacks()},
	} {
		category := item.category
		items = append(items, kit.ScrollTab{
			Label:    item.label,
			Selected: func() bool { return a.downloadCategory.Get() == category },
			OnClick:  func() { a.selectDownloadCategory(category) },
		})
	}
	kit.ScrollTabs(&a.downloadCategoryStrip, items)
}

func (a *app) downloadHeader() {
	ui.Row().Style(s.Width(s.Fill), s.Height(kit.H(40, kit.Heading)), s.Gap(8), s.Align(s.Center)).Children(func() {
		kit.Label(locales.DownloadsPage(), kit.Heading).Style(s.Shrink(0))
		ui.Box().Style(s.Grow(1), s.MinWidth(0)).Children(func() { a.downloadCategoryTabs() })
	})
}

func (a *app) selectDownloadCategory(category string) {
	if category == "" || category == a.downloadCategory.Peek() {
		return
	}
	if a.packBrowser.data.FullPage && category != downloadCategoryPack {
		a.closeDownloadPackBrowser()
	}
	a.downloadCategory.Set(category)
	for i, item := range []string{downloadCategoryGame, downloadCategoryPack, string(resource.Mod), string(resource.ResourcePack), string(resource.ShaderPack), string(resource.World), string(resource.DataPack)} {
		if item == category {
			a.downloadCategoryStrip.Reveal(i)
			break
		}
	}
	if category == downloadCategoryPack {
		a.openDownloadPackBrowser()
		return
	}
	kind, resourceCategory := downloadResourceKind(category)
	r := &a.resources
	if !resourceCategory {
		if r.data.FullPage && r.data.Open {
			a.closeResources()
		}
		return
	}
	if !r.data.FullPage || !r.data.Open {
		a.ensureDownloadResources()
		return
	}
	if r.data.Kind == kind && r.data.Online {
		return
	}
	if kind == resource.World {
		r.data.Source = resourcecatalog.CurseForge
	}
	r.request++
	r.data.ID, r.data.Kind, r.data.Online = r.request, kind, true
	r.data.Category = ""
	r.data.Project, r.data.Versions = nil, nil
	r.data.Search, r.data.Entries = resourcecatalog.SearchResult{}, nil
	r.data.Error, r.data.Status, r.data.Query = "", "", ""
	a.refreshResourceEntries()
	a.searchResources("", 0)
	a.bump(a.dialogsRev)
}

func (a *app) downloadVersions() {
	type filteredVersions struct {
		versions []minecraft.VersionSummary
		latest   string
	}
	filtered := ui.NewMemoFunc(func() filteredVersions {
		a.downloadsRev.Get()
		a.instancesRev.Get()
		filter := a.downloadVersionFilter.Get()
		query := strings.ToLower(strings.TrimSpace(a.downloadVersionQuery.Get()))
		versions := make([]minecraft.VersionSummary, 0, len(a.versions))
		latest := ""
		for _, version := range a.versions {
			channel := 2
			switch version.Type {
			case "release":
				channel = 0
			case "snapshot":
				channel = 1
			}
			if channel != filter {
				continue
			}
			if latest == "" {
				latest = version.ID
			}
			if strings.Contains(strings.ToLower(version.ID), query) {
				versions = append(versions, version)
			}
		}
		return filteredVersions{versions: versions, latest: latest}
	}, func(x, y filteredVersions) bool {
		return x.latest == y.latest && slices.Equal(x.versions, y.versions)
	})

	ui.Column().Style(s.Grow(1), s.MinHeight(0), s.Gap(12)).Children(func() {
		kit.Toolbar(func() {
			kit.Segmented(a.downloadVersionFilter, locales.Release(), locales.Snapshot(), locales.Legacy())
			ui.Spacer()
			kit.SearchField(a.downloadVersionQuery, locales.SearchVersions())
			kit.IconButton(kit.Refresh, false, a.loadManifest).Label(locales.RefreshVersions()).Tooltip(locales.RefreshVersions()).Disabled(func() bool {
				a.downloadsRev.Get()
				a.instancesRev.Get()
				return a.manifestLoading
			})
		})
		ui.DynamicOn(a.downloadVersionFilter.Get, func(filter int) {
			kit.SectionHeader([]string{locales.Release(), locales.Snapshot(), locales.Legacy()}[filter], func() {
				kit.Label(func() string {
					return fmt.Sprintf(locales.Total(), len(filtered.Get().versions))
				}, kit.Caption)
			})
		})
		type versionStage uint8
		const (
			stageList versionStage = iota
			stageLoading
			stageError
			stageEmpty
		)
		type versionViewState struct {
			stage versionStage
			err   string
		}
		ui.DynamicOn(func() versionViewState {
			a.downloadsRev.Get()
			a.instancesRev.Get()
			if len(filtered.Get().versions) > 0 {
				return versionViewState{stage: stageList}
			}
			switch {
			case a.manifestLoading:
				return versionViewState{stage: stageLoading}
			case a.manifestError != "":
				return versionViewState{stage: stageError, err: a.manifestError}
			default:
				return versionViewState{stage: stageEmpty}
			}
		}, func(st versionViewState) {
			switch st.stage {
			case stageLoading:
				kit.Loading()
			case stageError:
				kit.EmptyState(kit.Download, locales.CouldNotLoadVersions(), st.err, func() { kit.Button(locales.Retry(), a.loadManifest) })
			case stageEmpty:
				kit.EmptyState(kit.Download, locales.NoGameVersions(), locales.RefreshTheVersionListToInstall(), func() { kit.Button(locales.Reload(), a.loadManifest) })
			default:
				ui.List(func() []minecraft.VersionSummary { return filtered.Get().versions }, func(v minecraft.VersionSummary) string {
					return v.ID
				}, func(version minecraft.VersionSummary, _ ui.ListRow) {
					progressFn := func() kit.InstallProgress {
						a.downloadsRev.Get()
						a.instancesRev.Get()
						a.dialogsRev.Get()
						return a.installStatus("game:" + version.ID)
					}
					releaseDate := ""
					if !version.ReleaseTime.IsZero() {
						releaseDate = version.ReleaseTime.Format("2006-01-02")
					}
					tags := func() string {
						if p := progressFn(); p.Active {
							return locales.Installing2() + " " + p.Name + " · " + p.Status
						}
						return releaseDate
					}
					countFn := func() int {
						a.instancesRev.Get()
						count := 0
						for _, instance := range a.installedList {
							if instance.GameVersion == version.ID {
								count++
							}
						}
						return count
					}
					kit.ListRow(kit.Row{
						Title: version.ID,
						Tags:  tags,
						Lead: func() {
							ui.DynamicOn(func() bool { return progressFn().Active }, func(active bool) {
								if active {
									ui.Box().Style(s.Width(32), s.Height(32), s.Align(s.Center), s.Justify(s.Center)).Children(func() {
										ui.Spinner().Key("install-spinner").Style(s.Width(16), s.Height(16))
									})
									return
								}
								kit.IconBadge(kit.Cube, 32)
							})
						},
						Badge: func() {
							ui.Show(func() bool { return version.ID == filtered.Get().latest }, func() {
								kit.Badge(locales.Latest(), kit.AccentTone)
							})
						},
					}, func(bool) {
						ui.DynamicOn(func() bool { return progressFn().Active }, func(active bool) {
							if active {
								kit.InstallTail(progressFn, 160)
								return
							}
							ui.Row().Style(s.Width(kit.W(160)), s.NoShrink(true), s.Gap(8), s.Align(s.Center), s.Justify(s.End)).Children(func() {
								ui.Show(func() bool { return countFn() > 0 }, func() {
									kit.Line(func() string { return fmt.Sprintf(locales.InstancesInstalled(), countFn()) }, kit.Caption)
								})
								kit.Button(locales.Install(), func() { a.openDownloadVersion(version.ID) }).
									Style(s.Height(kit.TabH())).
									Disabled(func() bool {
										a.downloadsRev.Get()
										a.instancesRev.Get()
										a.dialogsRev.Get()
										return a.tasksFull() || a.pathBusy
									})
							})
						})
					})
				}).Key("download-version-list").Scrollbars(false).Style(s.Grow(1), s.Width(s.Fill), s.MinHeight(0), s.Padding(0, 0, kit.Pad(), 0))
			}
		})
	})
}

func (a *app) openDownloadVersion(version string) {
	if a.tasksFull() || a.pathBusy {
		return
	}
	a.openInstall(version)
}

func (a *app) downloadPacks() {
	ui.Show(func() bool {
		a.dialogsRev.Get()
		return a.packBrowser.data.Open && a.packBrowser.data.FullPage
	}, func() {
		a.pages.packBrowser.View(func() *page.PackBrowserData {
			a.dialogsRev.Get()
			a.downloadsRev.Get()
			if a.packBrowser.data.InstallStatus == nil {
				a.packBrowser.data.InstallStatus = a.installStatus
			}
			return &a.packBrowser.data
		}, a.downloadPackBrowserActions())
	}, func() {
		ui.Column().Style(s.Grow(1), s.MinHeight(0)).Children(func() {
			kit.EmptyState(kit.Cube, locales.OnlineModpacks(), locales.DownloadAModpackFromModrinthOrCurseForgeToCreateAnInstance(), func() {
				kit.Primary(locales.BrowseModpacks(), a.openPackBrowser).Disabled(func() bool {
					a.downloadsRev.Get()
					a.dialogsRev.Get()
					return a.tasksFull() || a.pathBusy
				})
			})
		})
	})
}

func (a *app) installStatus(source string) kit.InstallProgress {
	for id, op := range a.operations {
		if op.sourceID == source && op.job.data.Active {
			fraction := op.job.data.Fraction()
			if op.job.data.Total == 0 {
				fraction = -1
			}
			return kit.InstallProgress{Active: true, Canceling: op.job.data.Canceling, Name: op.installName, Status: op.job.data.Status, Fraction: fraction, Cancel: func() { a.cancelOperation(id) }}
		}
	}
	return kit.InstallProgress{}
}

func (a *app) downloadNoTarget() {
	ui.Column().Style(s.Grow(1), s.MinHeight(0)).Children(func() {
		kit.EmptyState(kit.Cube, locales.NoAvailableInstances(), locales.CreateOrImportAnInstanceFirstThenDownloadResourcesForIt(), func() {
			kit.Primary(locales.NewInstance(), func() { a.openDownloadVersion("") })
		})
	})
}
