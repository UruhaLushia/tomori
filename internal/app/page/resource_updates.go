package page

import (
	"fmt"
	"strings"

	"github.com/egoist/mygo"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/UruhaLushia/tomori/internal/kit"
	"github.com/UruhaLushia/tomori/internal/resourcecatalog"
	"github.com/UruhaLushia/tomori/locales"
)

func (p *Resources) updates(data func() *ResourcesData, actions ResourcesActions) {
	open := dialogOpen(func() bool { d := data(); return d != nil && d.UpdatesOpen }, actions.CloseUpdates)
	kit.Dialog(open, kit.DialogL, func(_, panel ui.Element) {
		winSize := ui.Current().Size()
		panel.Style(
			s.Height(func() s.Length {
				d := data()
				h := float32(320)
				if d.UpdateCheck != nil {
					h = float32(min(510, max(320, 220+len(d.UpdateCheck.Updates)*68)))
				}
				if d.UpdateDetail != nil {
					h = 510
				}
				if d.MissingOpen {
					h = float32(min(510, max(360, 250+len(d.Missing)*58)))
				}
				return s.Px(h)
			}),
			s.MaxHeight(s.Percent(90)),
		).Children(func() {
			ui.Row().Style(s.Width(s.Fill), s.Gap(12), s.Align(s.Center)).Children(func() {
				ui.Show(func() bool { return data().MissingOpen }, func() {
					kit.Button(locales.Back(), actions.CloseMissing).Disabled(func() bool { d := data(); return d.Busy || d.MissingBusy })
				})
				title := func() string {
					if data().MissingOpen {
						return locales.AddMissingResourceFiles()
					}
					return locales.ResourceUpdates()
				}
				kit.Label(title, kit.Body).Style(s.Grow(1))
				kit.IconButton(kit.Close, false, actions.CloseUpdates).Label(locales.CloseResourceUpdates())
			})
			type updateStage struct {
				missing bool
				detail  string
			}
			ui.DynamicOn(func() updateStage {
				d := data()
				detail := ""
				if d.UpdateDetail != nil {
					detail = d.UpdateDetail.Entry.Relative
				}
				return updateStage{missing: d.MissingOpen, detail: detail}
			}, func(st updateStage) {
				if st.missing {
					p.missingBody(data, actions)
					return
				}
				if st.detail != "" {
					p.updateDetailBody(data, actions)
					return
				}
				p.updateListBody(data, actions, winSize)
			})
		})
	})
}

func (p *Resources) updateDetailBody(data func() *ResourcesData, actions ResourcesActions) {
	item := ui.Untrack(func() *resourcecatalog.ResourceUpdate { return data().UpdateDetail })
	if item == nil {
		return
	}
	ui.Row().Style(s.Width(s.Fill), s.Gap(8), s.Align(s.Center)).Children(func() {
		kit.Button(locales.Back(), actions.BackUpdates)
		kit.Label(item.Entry.DisplayName(), kit.Body).Style(s.Grow(1), s.MinWidth(0), s.MaxLines(1), s.Ellipsis("…"))
		kit.Button(locales.ViewWebsite(), func() { _ = mygo.Shell.OpenExternal(item.Version.Website) }).Disabled(item.Version.Website == "")
	})
	kit.Label(item.Origin.Number+" → "+item.Version.Number, kit.Body).Style(s.TextColor(kit.Muted), s.MaxLines(1), s.Ellipsis("…"))
	ui.Show(func() bool { return data().UpdateError != "" }, func() {
		kit.ErrorText(func() string { return data().UpdateError })
	})
	ui.Show(func() bool { return data().UpdatesLoading }, func() {
		ui.Column().Style(s.Grow(1), s.Width(s.Fill), s.Align(s.Center), s.Justify(s.Center)).Children(func() { ui.Spinner() })
	}, func() {
		ui.Show(func() bool { return len(data().UpdateDetails.GameVersions) > 0 }, func() {
			kit.Label(func() string {
				return locales.CompatibleVersions() + " · " + strings.Join(data().UpdateDetails.GameVersions, ", ")
			}, kit.Body).Style(s.TextColor(kit.Muted), s.MaxLines(2), s.Ellipsis("…"))
		})
		ui.Show(func() bool { return len(data().UpdateDetails.Loaders) > 0 }, func() {
			kit.Label(func() string { return strings.Join(data().UpdateDetails.Loaders, ", ") }, kit.Body).
				Style(s.TextColor(kit.Muted), s.MaxLines(1), s.Ellipsis("…"))
		})
		ui.ScrollView().Scrollbars(false).Style(s.Grow(1), s.Width(s.Fill), s.MinHeight(0)).Children(func() {
			kit.Label(func() string {
				if text := data().UpdateDetails.Changelog; text != "" {
					return text
				}
				return locales.NoChangelogAvailable()
			}, kit.Body).Style(s.Width(s.Fill), s.Wrap(true))
		})
	})
}

func (p *Resources) updateListBody(data func() *ResourcesData, actions ResourcesActions, winSize ui.Reader[ui.Size]) {
	sourceSig, commitSource := bindReader(func() resourcecatalog.Source { return data().UpdateSource }, func(v resourcecatalog.Source) { data().UpdateSource = v }, actions.CheckUpdates)
	ui.Row().Style(s.Width(s.Fill), s.Gap(8), s.Align(s.Center)).Children(func() {
		kit.Select(sourceSig, func() string { return sourceSig.Get().Label() }, []kit.SelectOption[resourcecatalog.Source]{{Value: resourcecatalog.Modrinth, Label: "Modrinth"}, {Value: resourcecatalog.CurseForge, Label: "CurseForge"}}, 130, 160, commitSource).
			Label(locales.UpdateSource()).Disabled(func() bool { return data().Busy })
		hint := func() string {
			d := data()
			text := "Minecraft " + d.GameVersion
			if d.Loader != "" {
				text += " · " + d.Loader
			}
			return text
		}
		kit.Label(hint, kit.Body).Style(s.TextColor(kit.Muted), s.Grow(1), s.MinWidth(0), s.MaxLines(1), s.Ellipsis("…"))
		disabled := func() bool { d := data(); return d.Busy || d.UpdatesLoading }
		ui.Show(func() bool { return winSize.Get().Width < 520 }, func() {
			kit.IconButton(kit.Refresh, false, actions.CheckUpdates).Key("check-resource-updates").
				Label(locales.CheckForUpdates()).Tooltip(locales.CheckForUpdates()).Disabled(disabled)
		}, func() {
			kit.Button(locales.CheckForUpdates(), actions.CheckUpdates).Key("check-resource-updates").Disabled(disabled)
		})
	})
	ui.Show(func() bool { return data().UpdateError != "" }, func() {
		kit.ErrorText(func() string { return data().UpdateError })
	})
	kit.Card(ui.Column()).Style(s.Grow(1), s.MinHeight(0), s.Overflow(s.Clip)).Children(func() {
		type listStage int
		const (
			stageUpdates listStage = iota
			stageLoading
			stageEmpty
		)
		ui.DynamicOn(func() listStage {
			d := data()
			if d.UpdatesLoading {
				return stageLoading
			}
			if d.UpdateCheck == nil || len(d.UpdateCheck.Updates) == 0 {
				return stageEmpty
			}
			return stageUpdates
		}, func(st listStage) {
			switch st {
			case stageLoading:
				kit.Loading()
			case stageEmpty:
				ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Align(s.Center), s.Justify(s.Center)).Children(func() {
					kit.Label(func() string {
						if data().UpdateCheck != nil {
							return locales.NoUpdatesAvailable()
						}
						return locales.CheckForCompatibleReleases()
					}, kit.Body).Style(s.TextColor(kit.Muted))
				})
			default:
				updates := ui.NewMemoFunc(func() []resourcecatalog.ResourceUpdate {
					if check := data().UpdateCheck; check != nil {
						return check.Updates
					}
					return nil
				}, nil)
				ui.List(updates, func(u resourcecatalog.ResourceUpdate) string { return u.Entry.Relative }, func(item resourcecatalog.ResourceUpdate, r ui.ListRow) {
					ui.Column().Style(s.Width(s.Fill)).Children(func() {
						ui.Row().Style(s.Width(s.Fill), s.Padding(12), s.Gap(8), s.Align(s.Center)).Children(func() {
							checked := ui.NewSignal(p.updateSelected.PeekHas(item.Entry.Relative))
							ui.Watch(func() bool { return p.updateSelected.Has(item.Entry.Relative) }, func(v, _ bool) { checked.Set(v) })
							ui.Checkbox(checked, "").Label(locales.SelectUpdate() + item.Entry.File).
								Disabled(func() bool { return data().Busy }).
								OnChange(func() {
									p.updateSelected.Set(item.Entry.Relative, checked.Peek())
									p.updateSpaceDirty.Set(p.updateSpaceDirty.Peek() + 1)
								})
							ui.Column().Style(s.Grow(1), s.MinWidth(0), s.Gap(4)).Children(func() {
								kit.Label(item.Entry.DisplayName(), kit.Body).Style(s.MaxLines(1), s.Ellipsis("…"))
								kit.Label(item.Origin.Number+" → "+item.Version.Number, kit.Body).Style(s.TextColor(kit.Muted), s.MaxLines(1), s.Ellipsis("…"))
								if !item.Version.Downloadable {
									kit.Label(locales.ManualDownloadRequired(), kit.Body).Style(s.TextColor(kit.Muted))
								} else if !item.Entry.Enabled {
									kit.Label(locales.KeepDisabled(), kit.Body).Style(s.TextColor(kit.Muted))
								}
							})
							kit.Button(locales.Details(), func() { actions.UpdateDetails(item) }).
								Label(locales.ViewUpdateDetails() + item.Entry.File).Disabled(func() bool { return data().Busy })
						})
						ui.Show(func() bool { return r.Index() < len(updates.Get())-1 }, func() {
							kit.Divider().Style(s.Margin(0, 12))
						})
					})
				}).Scrollbars(false).Key("resource-updates").
					Style(s.Grow(1), s.Width(s.Fill), s.Padding(0, kit.ScrollbarGutter, 0, 0))
			}
		})
	})
	ui.Show(func() bool {
		c := data().UpdateCheck
		return c != nil && (c.Unknown > 0 || c.Conflicts > 0)
	}, func() {
		kit.Label(func() string {
			c := data().UpdateCheck
			if c == nil {
				return ""
			}
			return fmt.Sprintf(locales.SkippedUnrecognizedDuplicates(), c.Unknown, c.Conflicts)
		}, kit.Body).Style(s.TextColor(kit.Muted), s.MaxLines(2), s.Ellipsis("…"))
	})
	spaceMemo := ui.NewMemoFunc(func() SpaceData {
		d := data()
		_ = p.updateSpaceDirty.Get()
		if actions.AssessUpdates == nil || d.UpdateCheck == nil {
			return SpaceData{}
		}
		p.updateSpaceItems = p.updateSpaceItems[:0]
		for _, item := range d.UpdateCheck.Updates {
			if p.updateSelected.Has(item.Entry.Relative) {
				p.updateSpaceItems = append(p.updateSpaceItems, item)
			}
		}
		p.updateSpaceVersion++
		p.updateSpaceKey = fmt.Sprintf("%d:%p:%d", d.ID, d.UpdateCheck, p.updateSpaceVersion)
		return actions.AssessUpdates(p.updateSpaceKey, p.updateSpaceItems)
	}, nil)
	ui.Show(func() bool { return actions.AssessUpdates != nil && data().UpdateCheck != nil }, func() {
		SpaceSummary(func() SpaceData { return spaceMemo.Get() })
	})
	ui.Row().Style(s.Width(s.Fill), s.Align(s.Center), s.Gap(8)).Children(func() {
		kit.Label(func() string { return fmt.Sprintf(locales.Selected(), p.updateSelected.Len()) }, kit.Body).
			Style(s.TextColor(kit.Muted), s.Grow(1))
		kit.Primary(locales.UpdateSelected(), func() {
			var chosen []resourcecatalog.ResourceUpdate
			if check := data().UpdateCheck; check != nil {
				for _, item := range check.Updates {
					if p.updateSelected.PeekHas(item.Entry.Relative) {
						chosen = append(chosen, item)
					}
				}
			}
			actions.Update(chosen)
		}).Disabled(func() bool {
			d := data()
			return d.Busy || d.UpdatesLoading || p.updateSelected.Len() == 0 || spaceMemo.Get().Blocked()
		})
	})
}
