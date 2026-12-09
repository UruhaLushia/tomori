package page

import (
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

func (p *Resources) requestInstall(version resourcecatalog.Version, data *ResourcesData, actions ResourcesActions) {
	if data.FullPage {
		// The downloads page browses without a target: pick a compatible
		// instance after choosing the version.
		p.pendingTarget = &version
		p.pendingTargetPolicy = resource.InstallReplace
		if p.conflictChoice.Peek() == 1 {
			p.pendingTargetPolicy = resource.InstallKeepDisabled
		}
		p.targetOpen.Set(true)
		return
	}
	conflicts := resourceConflicts(data.Entries, version)
	if len(conflicts) == 0 {
		// Manually imported mods do not have an origin record yet. The
		// resolver can still identify them by their provider fingerprint, so
		// let it replace an existing version instead of surfacing a late
		// "enable or remove it first" error.
		policy := resource.InstallDefault
		if data.Kind == resource.Mod {
			policy = resource.InstallReplace
		}
		actions.Install(version, policy, "")
		return
	}
	p.pendingInstall = &version
	p.conflictEntries = conflicts
	p.conflictChoice.Set(0)
	p.conflict.Set(true)
}

func resourceConflicts(entries []resource.Entry, version resourcecatalog.Version) []resource.Entry {
	var conflicts []resource.Entry
	for _, entry := range entries {
		for _, origin := range entry.Origins {
			if origin.Source == string(version.Source) && origin.ProjectID == version.ProjectID {
				conflicts = append(conflicts, entry)
				goto next
			}
		}
		// Origin metadata may be absent for files imported by another launcher.
		// Match the stable filename stem in that case, while avoiding a broad
		// substring match that would flag unrelated resources.
		if resourceNameStem(entry.Name) != "" && resourceNameStem(entry.Name) == resourceNameStem(version.Name) {
			conflicts = append(conflicts, entry)
		}
	next:
	}
	return conflicts
}

func resourceNameStem(value string) string {
	value = strings.ToLower(strings.TrimSpace(value))
	var out []rune
	for _, r := range value {
		switch {
		case r >= 'a' && r <= 'z':
			out = append(out, r)
		case r >= '0' && r <= '9':
			return string(out)
		}
	}
	return string(out)
}

func (p *Resources) targetDialog(data func() *ResourcesData, actions ResourcesActions) {
	kit.Dialog(p.targetOpen, kit.DialogM, func(_, panel ui.Element) {
		panel.Style(s.MaxHeight(s.Percent(85))).Children(func() {
			if p.pendingTarget == nil {
				return
			}
			version := *p.pendingTarget
			d := ui.Untrack(data)
			targets := matchingResourceTargets(d, version, resourcecatalog.CompatibilityFilter{
				GameVersion: p.versionGame.Peek(),
				Loader:      p.versionLoader.Peek(),
			})
			kit.DialogHeader(locales.ChooseTargetInstance(), func() {
				p.targetOpen.Set(false)
				p.pendingTarget = nil
			})
			kit.Label(version.Name, kit.Body).Style(s.TextColor(kit.Muted), s.MaxLines(1), s.Ellipsis("…"))
			if len(targets) == 0 {
				kit.EmptyState(kit.Cube, locales.NoCompatibleInstances(), locales.NoCompatibleInstancesHint(), nil)
				return
			}
			ui.ScrollView().Scrollbars(false).Style(s.Width(s.Fill), s.Grow(1), s.MinHeight(0)).Children(func() {
				ui.Column().Style(s.Width(s.Fill), s.Gap(4)).Children(func() {
					ui.For(targets, func(t minecraft.Instance) string { return t.Key() }, func(target minecraft.Instance) {
						row := kit.RowButton("", false, func() {
							p.targetOpen.Set(false)
							p.pendingTarget = nil
							actions.Install(version, p.pendingTargetPolicy, target.Key())
						}).Style(s.Padding(10, 12), s.Gap(10))
						row.Children(func() {
							kit.InstanceIcon(d.Icons[target.Key()], 32)
							ui.Column().Style(s.Grow(1), s.MinWidth(0), s.Gap(2)).Children(func() {
								kit.Label(target.Name, kit.Strong).Style(s.MaxLines(1), s.Ellipsis("…"))
								kit.Label(kit.MetaLine(target.GameVersion, target.Loader), kit.Caption).Style(s.TextColor(kit.Muted), s.MaxLines(1), s.Ellipsis("…"))
							})
						})
					})
				})
			})
			kit.DialogFooter(func() {
				kit.Button(locales.Cancel(), func() {
					p.targetOpen.Set(false)
					p.pendingTarget = nil
				})
			})
		})
	})
}

// matchingResourceTargets keeps the instances a chosen version can actually be
// installed into under the filters the user picked. An explicit game version
// or loader narrows the list; "all" falls back to what the version declares.
// A version that lists no constraint matches every instance of that kind.
func matchingResourceTargets(data *ResourcesData, version resourcecatalog.Version, compatibility resourcecatalog.CompatibilityFilter) []minecraft.Instance {
	filter := compatibility.Apply(resourcecatalog.Filter{GameVersion: data.GameVersion, Loaders: []string{loaderID(data.Loader)}})
	game, loader := filter.GameVersion, ""
	if data.Kind == resource.Mod {
		loader = strings.Join(filter.Loaders, " / ")
	}
	result := make([]minecraft.Instance, 0, len(data.Targets))
	for _, instance := range data.Targets {
		if !instance.CanLaunch() {
			continue
		}
		if game != "" && instance.GameVersion != game {
			continue
		}
		if game == "" && len(version.GameVersions) > 0 && !slices.Contains(version.GameVersions, instance.GameVersion) {
			continue
		}
		if data.Kind == resource.Mod && len(version.Loaders) > 0 {
			required := version.Loaders
			if loader != "" {
				required = []string{loader}
			}
			instanceLoader := loaderID(instance.Loader)
			matched := slices.ContainsFunc(instance.Loaders, func(value string) bool {
				return slices.ContainsFunc(required, func(item string) bool { return strings.EqualFold(value, item) })
			}) || slices.ContainsFunc(required, func(item string) bool { return strings.EqualFold(instanceLoader, item) })
			if !matched {
				continue
			}
		}
		result = append(result, instance)
	}
	return result
}

func (p *Resources) conflictDialog(data func() *ResourcesData, actions ResourcesActions) {
	kit.Dialog(p.conflict, kit.DialogS, func(_, panel ui.Element) {
		panel.Style(s.MaxHeight(s.Percent(85))).Children(func() {
			closeConflict := func() {
				p.conflict.Set(false)
				p.pendingInstall = nil
				p.conflictEntries = nil
			}
			kit.DialogHeader(locales.HandleDuplicateResource(), closeConflict)
			if p.pendingInstall == nil {
				return
			}
			version := *p.pendingInstall
			kit.Label(version.Name+" · "+version.Number, kit.Body).Style(s.TextColor(kit.Muted), s.MaxLines(1), s.Ellipsis("…"))
			ui.Column().Style(s.Width(s.Fill), s.Gap(8), s.Padding(12), s.Radius(kit.RadiusM), s.Background(kit.InsetColor)).Children(func() {
				kit.Label(func() string { return locales.TargetInstance() + "：" + data().Instance }, kit.Body).Style(s.MaxLines(1), s.Ellipsis("…"))
				kit.Label(locales.AnExistingResourceFromThisProjectWasFound(), kit.Body).Style(s.TextColor(kit.Muted))
				for _, entry := range p.conflictEntries {
					kit.Label(entry.File, kit.Caption).Style(s.MaxLines(1), s.Ellipsis("…"))
				}
			})
			ui.RadioGroup(func() {
				for _, option := range []struct {
					value int
					title string
					hint  string
				}{
					{0, locales.ReplaceExistingVersionRecommended(), locales.DownloadTheNewVersionAndRemoveTheOldFile()},
					{1, locales.DisableAndKeepExistingVersion(), locales.KeepTheOldFileAndDisableIt()},
				} {
					opt := option
					row := kit.RowButton("", func() bool { return p.conflictChoice.Get() == opt.value }, func() { p.conflictChoice.Set(opt.value) }).
						Style(s.Padding(12, 12), s.Gap(8))
					row.Children(func() {
						ui.Radio(p.conflictChoice, opt.value, opt.title)
						kit.Label(opt.hint, kit.Caption).Style(s.Grow(1), s.MinWidth(0), s.MaxLines(2), s.Ellipsis("…"))
					})
				}
			}).Style(s.Width(s.Fill), s.Gap(8))
			kit.DialogFooter(func() {
				kit.Button(locales.Cancel(), closeConflict)
				label := func() string {
					if p.conflictChoice.Get() == 1 {
						return locales.DownloadAndDisableExisting()
					}
					return locales.DownloadAndReplace()
				}
				kit.Primary(label, func() {
					policy := resource.InstallReplace
					if p.conflictChoice.Peek() == 1 {
						policy = resource.InstallKeepDisabled
					}
					closeConflict()
					actions.Install(version, policy, "")
				})
			})
		})
	})
}
