package page

import (
	"fmt"
	"path/filepath"
	"strings"

	"github.com/egoist/mygo"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/UruhaLushia/tomori/internal/kit"
	"github.com/UruhaLushia/tomori/internal/modpack"
	"github.com/UruhaLushia/tomori/internal/packcatalog"
	"github.com/UruhaLushia/tomori/locales"
)

type PackUpdateData struct {
	Open, Loading, Busy, HasOrigin                            bool
	Key, Name, Error, Path, URL, Status, Backup               string
	Mode                                                      int
	Origin                                                    modpack.OriginHeader
	Versions                                                  []packcatalog.Version
	Selected                                                  string
	Info                                                      modpack.Info
	Optional, Deferred, DifferentSource, AllowDifferentSource bool
	OptionalAvailable                                         bool
	Plan                                                      *modpack.UpdatePlan
	Conflicts                                                 []int
	ShowConflicts                                             bool
	Counts                                                    [3]int
	Choices                                                   map[string]modpack.UpdateChoice
	Missing                                                   []modpack.MissingFile
	LocalCount                                                int
	Space                                                     SpaceData
}

type PackUpdateActions struct {
	Close, Browse, FetchURL, Prepare, Apply, Back, ChoicesChanged, SourceChanged, Supplement, OpenBackup func()
	Choose                                                                                               func(packcatalog.Version)
	Drop                                                                                                 func([]string)
}

type PackUpdate struct{}

func (p *PackUpdate) View(data func() *PackUpdateData, actions PackUpdateActions) {
	open := dialogOpen(func() bool { return data().Open }, actions.Close)
	kit.Dialog(open, kit.DialogL, func(_, panel ui.Element) {
		drag := ui.NewSignal(false)
		canDrop := func() bool {
			d := data()
			return actions.Drop != nil && !d.Busy && !d.Loading && d.Plan == nil && d.Backup == ""
		}
		panel.Key("pack-update:"+ui.Untrack(func() string { return data().Key })).
			OnFileDragOver(func(over bool) { drag.Set(over && canDrop()) }).
			OnFileDrop(func(files []string) {
				drag.Set(false)
				if canDrop() && len(files) > 0 {
					actions.Drop(files)
				}
			}).
			Style(
				s.Height(func() s.Length {
					d := data()
					if d.Backup != "" {
						return s.Px(280)
					}
					if d.Plan == nil && d.Mode != 0 && len(d.Missing) == 0 {
						return s.Px(440)
					}
					return s.Px(620)
				}),
				s.When(drag, s.BorderWidth(1), s.BorderColor(kit.Accent)),
			).
			Children(func() {
				kit.DialogHeader(locales.UpdateModpack(), actions.Close).Label(locales.CloseModpackUpdate())
				kit.Label(func() string { return data().Name }, kit.Body).Style(s.TextColor(kit.Muted), s.MaxLines(1), s.Ellipsis("…"))
				ui.Show(func() bool { return data().Error != "" }, func() {
					kit.ErrorText(func() string { return data().Error }).Style(s.MaxLines(3), s.Ellipsis("…"))
				})
				type updateStage int
				const (
					stageMain updateStage = iota
					stageBackup
					stageBusy
					stagePlan
					stageNoOrigin
					stageSupplement
				)
				ui.DynamicOn(func() updateStage {
					d := data()
					switch {
					case d.Backup != "":
						return stageBackup
					case d.Busy:
						return stageBusy
					case d.Plan != nil:
						return stagePlan
					case !d.HasOrigin:
						return stageNoOrigin
					case len(d.Missing) > 0:
						return stageSupplement
					default:
						return stageMain
					}
				}, func(st updateStage) {
					switch st {
					case stageBackup:
						ui.Column().Style(s.Grow(1), s.Width(s.Fill), s.Justify(s.Center), s.Gap(8)).Children(func() {
							kit.Label(locales.UpdateComplete(), kit.Body)
							kit.Label(func() string { return data().Backup }, kit.Body).Style(s.TextColor(kit.Muted), s.MaxLines(2), s.Wrap(true))
						})
						kit.DialogFooter(func() { kit.Button(locales.OpenBackupFolder(), actions.OpenBackup) })
					case stageBusy:
						ui.Column().Style(s.Grow(1), s.Width(s.Fill), s.Align(s.Center), s.Justify(s.Center), s.Gap(12)).Children(func() {
							ui.Spinner()
							kit.Label(func() string { return data().Status }, kit.Body).Style(s.TextColor(kit.Muted), s.MaxLines(2), s.Wrap(true))
						})
					case stagePlan:
						p.review(data, actions)
					case stageNoOrigin:
						ui.Column().Style(s.Grow(1), s.Width(s.Fill), s.Align(s.Center), s.Justify(s.Center)).Children(func() {
							ui.Show(func() bool { return data().Loading }, func() {
								ui.Spinner()
							})
						})
					case stageSupplement:
						ui.Row().Style(s.Width(s.Fill), s.Gap(12), s.Align(s.Center)).Children(func() {
							kit.Label(locales.CurrentVersion(), kit.Body).Style(s.TextColor(kit.Muted))
							kit.Label(func() string { return packVersion(data().Origin.Pack.Version) }, kit.Body).Style(s.Grow(1), s.MinWidth(0), s.MaxLines(1), s.Ellipsis("…"))
						})
						p.supplement(data, actions)
					default:
						p.mainBody(data, actions)
					}
				})
			})
	})
}

func (p *PackUpdate) mainBody(data func() *PackUpdateData, actions PackUpdateActions) {
	modeSig, commitMode := bindReader(func() int { return data().Mode }, func(v int) { data().Mode = v }, actions.SourceChanged)
	urlSig, _ := bindReader(func() string { return data().URL }, func(v string) { data().URL = v }, nil)
	optSig, commitOpt := bindReader(func() bool { return data().Optional }, func(v bool) { data().Optional = v }, nil)
	diffSig, commitDiff := bindReader(func() bool { return data().AllowDifferentSource }, func(v bool) { data().AllowDifferentSource = v }, nil)

	ui.Row().Style(s.Width(s.Fill), s.Gap(12), s.Align(s.Center)).Children(func() {
		kit.Label(locales.CurrentVersion(), kit.Body).Style(s.TextColor(kit.Muted))
		kit.Label(func() string { return packVersion(data().Origin.Pack.Version) }, kit.Body).Style(s.Grow(1), s.MinWidth(0), s.MaxLines(1), s.Ellipsis("…"))
	})
	kit.Segmented(modeSig, locales.OnlineVersions(), locales.LocalFile(), "URL").
		Style(s.Width(s.Fill)).
		OnChange(commitMode)
	ui.DynamicOn(modeSig.Get, func(mode int) {
		switch mode {
		case 0:
			p.versionList(data, actions)
		case 1:
			ui.Row().Style(s.Width(s.Fill), s.Gap(8), s.Align(s.Center)).Children(func() {
				kit.Label(func() string {
					if p := data().Path; p != "" {
						return filepath.Base(p)
					}
					return locales.ZipMrpackDropAFile()
				}, kit.Body).Style(s.TextColor(kit.Muted), s.Grow(1), s.MinWidth(0), s.MaxLines(1), s.Ellipsis("…"))
				kit.Button(locales.ChooseFiles(), actions.Browse).Disabled(func() bool { return data().Loading })
			})
			ui.Spacer()
		default:
			ui.Row().Style(s.Width(s.Fill), s.Gap(8)).Children(func() {
				kit.Input(urlSig).
					Placeholder(locales.DownloadLinkOrProjectPage()).
					OnChange(func() { data().URL = urlSig.Peek() }).
					OnSubmit(actions.FetchURL).
					Style(s.Grow(1), s.MinWidth(0)).
					Label(locales.ModpackUrl()).
					Disabled(func() bool { return data().Loading })
				kit.Button(locales.ReadingModpack(), actions.FetchURL).Disabled(func() bool {
					return data().Loading || strings.TrimSpace(urlSig.Get()) == ""
				})
			})
			ui.Spacer()
		}
	})
	ui.Show(func() bool { return data().Loading }, func() {
		ui.Row().Style(s.Gap(8), s.Align(s.Center)).Children(func() {
			ui.Spinner().Style(s.Width(16), s.Height(16))
			kit.Label(locales.Loading(), kit.Body).Style(s.TextColor(kit.Muted))
		})
	})
	ui.Show(func() bool { return data().Info.Format != "" }, func() {
		kit.Label(func() string {
			info := data().Info
			label := packVersion(info.Version) + " · Minecraft " + packVersion(info.GameVersion)
			if loader := info.LoaderLabel(); loader != "" {
				label += " · " + loader
			}
			return label
		}, kit.Body).Style(s.TextColor(kit.Muted), s.MaxLines(2), s.Wrap(true))
		ui.Show(func() bool { return data().OptionalAvailable }, func() {
			ui.Checkbox(optSig, locales.InstallOptionalFiles2()).OnChange(commitOpt)
		})
		ui.Show(func() bool { return data().DifferentSource }, func() {
			ui.Checkbox(diffSig, locales.ChangeModpackSource()).OnChange(commitDiff)
		})
		ui.Show(func() bool { return len(data().Info.Warnings) > 0 }, func() {
			kit.ErrorText(func() string { return strings.Join(data().Info.Warnings, "；") })
		})
	})
	SpaceSummary(func() SpaceData { return data().Space })
	kit.DialogFooter(func() {
		kit.Primary(locales.CheckingFiles(), func() {
			commitOpt()
			commitDiff()
			if actions.Prepare != nil {
				actions.Prepare()
			}
		}).Disabled(func() bool {
			d := data()
			return d.Loading || d.Info.Format == "" || len(d.Info.Warnings) > 0 || d.DifferentSource && !diffSig.Get() || d.Space.Blocked()
		})
	})
}

func packVersion(value string) string {
	if value == "" {
		return "—"
	}
	return value
}

func (p *PackUpdate) versionList(data func() *PackUpdateData, actions PackUpdateActions) {
	ui.List(func() []packcatalog.Version { return data().Versions }, func(v packcatalog.Version) string { return v.ID }, func(v packcatalog.Version, _ ui.ListRow) {
		selected := func() bool { return data().Selected == v.ID }
		button := kit.RowButton("", selected, func() { actions.Choose(v) }).Style(
			s.Width(s.Fill), s.Padding(12, 12), s.Gap(8),
		).Disabled(v.URL == "")
		button.Children(func() {
			ui.Column().Style(s.Grow(1), s.MinWidth(0), s.Gap(4)).Children(func() {
				kit.Label(v.Name, kit.Body).Style(s.MaxLines(1), s.Ellipsis("…"))
				kit.Label(v.Number+" · "+v.Published.Format("2006-01-02"), kit.Body).Style(s.TextColor(kit.Muted), s.MaxLines(1), s.Ellipsis("…"))
			})
			ui.Show(func() bool { return v.ID == data().Origin.Source.VersionID }, func() {
				kit.Pill(locales.Current(), kit.AccentTone)
			})
		})
	}).Scrollbars(false).Style(s.Grow(1), s.Width(s.Fill), s.MinHeight(0), s.Padding(0, kit.ScrollbarGutter, 0, 0))
	ui.Show(func() bool { d := data(); return !d.Loading && len(d.Versions) == 0 }, func() {
		kit.Label(locales.NoMatchingVersions(), kit.Body).Style(s.TextColor(kit.Muted))
	})
}

func (p *PackUpdate) review(data func() *PackUpdateData, actions PackUpdateActions) {
	showConflictsSig, commitShowConflicts := bindReader(func() bool { return data().ShowConflicts }, func(v bool) { data().ShowConflicts = v }, nil)
	filterRev := ui.NewSignal[uint64](0)

	kit.Label(func() string {
		d := data()
		return packVersion(d.Origin.Pack.Version) + " → " + packVersion(d.Info.Version)
	}, kit.Body).Style(s.MaxLines(1), s.Ellipsis("…"))
	ui.Row().Style(s.Width(s.Fill), s.Gap(12), s.Align(s.Center)).Children(func() {
		kit.Label(func() string {
			c := data().Counts
			return fmt.Sprintf(locales.AddedReplacedRemoved(), c[0], c[1], c[2])
		}, kit.Body).Style(s.TextColor(kit.Muted), s.Grow(1), s.MinWidth(0), s.Wrap(true))
		ui.Show(func() bool { return len(data().Conflicts) > 0 }, func() {
			ui.Checkbox(showConflictsSig, fmt.Sprintf(locales.Conflicts(), len(data().Conflicts))).OnChange(func() {
				commitShowConflicts()
				filterRev.Set(filterRev.Peek() + 1)
			})
		})
	})
	ui.DynamicOn(func() struct {
		plan *modpack.UpdatePlan
		rev  uint64
	} {
		return struct {
			plan *modpack.UpdatePlan
			rev  uint64
		}{plan: data().Plan, rev: filterRev.Get()}
	}, func(st struct {
		plan *modpack.UpdatePlan
		rev  uint64
	}) {
		entries := ui.NewMemoFunc(func() []modpack.UpdateEntry {
			d := data()
			if d.Plan == nil {
				return nil
			}
			if showConflictsSig.Get() {
				out := make([]modpack.UpdateEntry, 0, len(d.Conflicts))
				for _, idx := range d.Conflicts {
					out = append(out, d.Plan.Entry(idx))
				}
				return out
			}
			n := d.Plan.Len()
			out := make([]modpack.UpdateEntry, n)
			for i := range n {
				out[i] = d.Plan.Entry(i)
			}
			return out
		}, nil)
		ui.List(entries, func(e modpack.UpdateEntry) string { return e.Key }, func(entry modpack.UpdateEntry, _ ui.ListRow) {
			ui.Row().Style(s.Width(s.Fill), s.Padding(8, 4), s.Gap(12), s.Align(s.Center)).Children(func() {
				ui.Column().Style(s.Grow(1), s.MinWidth(0), s.Gap(4)).Children(func() {
					kit.Label(entry.Path, kit.Body).Style(s.MaxLines(1), s.Ellipsis("…"))
					label := updateReason(entry.Reason)
					if entry.Disabled {
						label += " · " + locales.KeepDisabled()
					}
					kit.Label(label, kit.Body).Style(s.TextColor(kit.Muted), s.MaxLines(1), s.Ellipsis("…"))
				})
				if entry.Reason == modpack.UpdateUnsafe || entry.Reason == modpack.UpdateAlreadyCurrent {
					kit.Label(locales.Keep(), kit.Body).Style(s.TextColor(kit.Muted))
				} else {
					initial := ui.Untrack(func() modpack.UpdateChoice {
						if value, ok := data().Choices[entry.Key]; ok {
							return value
						}
						return entry.Default
					})
					choiceSig := ui.NewSignal(initial)
					use := locales.UseNewFile()
					if entry.Kind == modpack.UpdateRemove {
						use = locales.Delete()
					}
					choiceLabel := func() string {
						if choiceSig.Get() == modpack.UpdateUsePack {
							return use
						}
						return locales.Keep()
					}
					kit.Select(choiceSig, choiceLabel, []kit.SelectOption[modpack.UpdateChoice]{{Value: modpack.UpdateKeep, Label: locales.Keep()}, {Value: modpack.UpdateUsePack, Label: use}}, 110, 130, func() {
						d := data()
						if d.Choices == nil {
							d.Choices = make(map[string]modpack.UpdateChoice)
						}
						d.Choices[entry.Key] = choiceSig.Peek()
						if actions.ChoicesChanged != nil {
							actions.ChoicesChanged()
						}
					}).Label(locales.FileAction() + " " + entry.Path)
				}
			})
		}).Scrollbars(false).Key(st.plan).Style(s.Grow(1), s.Width(s.Fill), s.MinHeight(0), s.Padding(0, kit.ScrollbarGutter, 0, 0))
	})
	SpaceSummary(func() SpaceData { return data().Space })
	kit.DialogFooter(func() {
		kit.Button(locales.Back(), actions.Back)
		kit.Primary(locales.Update(), actions.Apply).Disabled(func() bool { return data().Space.Blocked() })
	})
}

func updateReason(reason modpack.UpdateReason) string {
	switch reason {
	case modpack.UpdateModified:
		return locales.Modified()
	case modpack.UpdateUserAdded:
		return locales.UserAdded()
	case modpack.UpdateUserDeleted:
		return locales.UserDeleted()
	case modpack.UpdatePersonal:
		return locales.PersonalData()
	case modpack.UpdateUnsafe:
		return locales.PathConflict()
	case modpack.UpdateAlreadyCurrent:
		return locales.AlreadyUpToDate()
	case modpack.UpdateDisabledChange:
		return locales.DisabledResourceUpdated()
	default:
		return locales.Unmodified()
	}
}

func (p *PackUpdate) supplement(data func() *PackUpdateData, actions PackUpdateActions) {
	ui.List(func() []modpack.MissingFile { return data().Missing }, func(f modpack.MissingFile) string { return f.Path }, func(file modpack.MissingFile, _ ui.ListRow) {
		ui.Row().Style(s.Width(s.Fill), s.Padding(8, 0), s.Gap(8), s.Align(s.Center)).Children(func() {
			kit.Label(file.Name, kit.Body).Style(s.Grow(1), s.MinWidth(0), s.MaxLines(1), s.Ellipsis("…"))
			kit.Button(locales.DownloadInBrowser(), func() { _ = mygo.Shell.OpenExternal(file.Website) }).Disabled(file.Website == "")
		})
	}).Scrollbars(false).Style(s.Grow(1), s.Width(s.Fill), s.MinHeight(0), s.Padding(0, kit.ScrollbarGutter, 0, 0))
	ui.Show(func() bool { return data().LocalCount > 0 }, func() {
		kit.Label(func() string { return fmt.Sprintf(locales.AddedFiles(), data().LocalCount) }, kit.Body).Style(s.TextColor(kit.Muted))
	})
	kit.DialogFooter(func() {
		kit.Button(locales.ChooseFiles(), actions.Supplement)
		kit.Primary(locales.Retry(), actions.Prepare)
	})
}
