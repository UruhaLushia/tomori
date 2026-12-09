package page

import (
	"fmt"
	"path/filepath"
	"slices"
	"strings"

	"github.com/egoist/mygo"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/UruhaLushia/tomori/internal/config"
	"github.com/UruhaLushia/tomori/internal/kit"
	"github.com/UruhaLushia/tomori/internal/modpack"
	"github.com/UruhaLushia/tomori/locales"
)

type PackImportData struct {
	Space                                     SpaceData
	Open, Loading, Busy, Optional, Deferred   bool
	Step                                      int
	Entry                                     string
	Path, Name, Description, Directory, Error string
	Mode, URL, LoadingLabel, IconURL          string
	Icon                                      *ui.Bitmap
	Info                                      modpack.Info
	Directories                               []config.GameDirectory
	LocalCount                                int
	Missing                                   []modpack.MissingFile
	SelectedOptional                          map[string]bool
	Estimate                                  int64
}

type PackImportActions struct {
	Close, Browse, Import, Supplement func()
	FetchURL, Online                  func()
	ChangeSource                      func(string)
	Drop                              func([]string)
}

func packImportState(d *PackImportData) (step int, entry, mode string) {
	step, entry, mode = d.Step, d.Entry, d.Mode
	if step == 0 {
		step = 1
	}
	if entry == "" {
		entry = "import"
	}
	if mode == "" {
		mode = "local"
	}
	return step, entry, mode
}

func PackImport(data func() *PackImportData, actions PackImportActions) {
	open := dialogOpen(func() bool { return data().Open }, actions.Close)
	kit.Dialog(open, kit.DialogM, func(_, panel ui.Element) {
		drag := ui.NewSignal(false)
		optRev := ui.NewSignal[uint64](0)
		urlSig, _ := bindReader(func() string { return data().URL }, func(v string) { data().URL = v }, nil)
		nameSig, commitName := bindReader(func() string { return data().Name }, func(v string) { data().Name = v }, nil)
		dirSig, commitDir := bindReader(func() string { return data().Directory }, func(v string) { data().Directory = v }, nil)
		optSig, commitOpt := bindReader(func() bool { return data().Optional }, func(v bool) { data().Optional = v }, nil)

		panel.Key("pack-import").
			OnFileDragOver(func(over bool) {
				d := data()
				drag.Set(over && !d.Busy && actions.Drop != nil)
			}).
			OnFileDrop(func(files []string) {
				drag.Set(false)
				d := data()
				if !d.Busy && actions.Drop != nil && len(files) > 0 {
					actions.Drop(files)
				}
			}).
			Children(func() {
				type headerKey struct {
					entry string
					step  int
					mode  string
				}
				ui.DynamicOn(func() headerKey {
					step, entry, mode := packImportState(data())
					return headerKey{entry: entry, step: step, mode: mode}
				}, func(k headerKey) {
					title := locales.ImportModpack()
					if k.entry == "detail" {
						title = locales.InstallModpack()
					}
					var back func()
					if k.entry == "import" && k.step == 2 {
						back = func() { kit.BackButton(locales.ChooseSource(), func() { actions.ChangeSource(k.mode) }) }
					}
					kit.DialogHeader(title, actions.Close, back)
				})
				type stepKey struct {
					step int
					mode string
				}
				ui.DynamicOn(func() stepKey {
					step, _, mode := packImportState(data())
					return stepKey{step: step, mode: mode}
				}, func(sk stepKey) {
					stepID := fmt.Sprintf("pack-step:%d:%s", sk.step, sk.mode)
					kit.SlideMotion(ui.Column().Key(stepID).Style(s.Width(s.Fill), s.MinHeight(0), s.Shrink(1), s.Gap(16)), sk.step > 1).Children(func() {
						if sk.step == 1 {
							packImportSource(data, actions, drag, urlSig)
							return
						}
						type step2Stage int
						const (
							step2Loading step2Stage = iota
							step2Form
							step2Error
							step2Idle
						)
						ui.DynamicOn(func() step2Stage {
							d := data()
							switch {
							case d.Loading:
								return step2Loading
							case d.Info.Format != "":
								return step2Form
							case d.Error != "":
								return step2Error
							default:
								return step2Idle
							}
						}, func(st step2Stage) {
							switch st {
							case step2Loading:
								ui.Row().Key("pack-reading").Style(s.Width(s.Fill), s.Height(kit.H(80, kit.Body)), s.Gap(8), s.Align(s.Center), s.Justify(s.Center)).Children(func() {
									ui.Spinner().Style(s.Width(16), s.Height(16))
									kit.Label(locales.ReadingModpack2(), kit.BodyMuted)
								})
							case step2Form:
								packInstallForm(data, actions, nameSig, dirSig, optSig, commitDir, commitOpt, optRev)
							case step2Error:
								kit.ErrorText(func() string { return data().Error }).Style(s.Wrap(true))
							}
						})
					})
				})
				ui.Row().Style(s.Width(s.Fill), s.Wrap(true), s.Gap(8), s.Align(s.Center), s.NoShrink(true)).Children(func() {
					ui.Show(func() bool { _, entry, _ := packImportState(data()); return entry == "import" }, func() {
						kit.Line(func() string {
							step, _, _ := packImportState(data())
							return fmt.Sprintf(locales.StepOf2(), step)
						}, kit.Caption).ContentTransition(kit.NumberMotion)
					}, func() {
						ui.Show(func() bool { return !data().Loading }, func() {
							kit.Line(func() string {
								_ = optRev.Get()
								return locales.EstimatedDownload() + " " + transferSize(packEstimate(data()))
							}, kit.Caption)
						})
					})
					ui.Spacer()
					kit.Ghost(locales.Cancel(), actions.Close)
					ui.Show(func() bool { step, _, mode := packImportState(data()); return step == 1 && mode == "url" }, func() {
						kit.Primary(locales.ReadingModpack(), func() {
							data().URL = urlSig.Peek()
							if actions.FetchURL != nil {
								actions.FetchURL()
							}
						}).Disabled(func() bool { return data().Busy || strings.TrimSpace(urlSig.Get()) == "" })
					})
					ui.Show(func() bool {
						d := data()
						step, _, _ := packImportState(d)
						return step == 2 && !d.Loading && d.Info.Format != ""
					}, func() {
						kit.Primary(locales.Install(), func() {
							commitName()
							commitDir()
							commitOpt()
							if actions.Import != nil {
								actions.Import()
							}
						}).Disabled(func() bool {
							d := data()
							return d.Busy || d.Space.Blocked() || strings.TrimSpace(nameSig.Get()) == "" || dirSig.Get() == "" || len(d.Info.Warnings) > 0
						})
					})
				})
			})
	})
}

func packImportSource(data func() *PackImportData, actions PackImportActions, drag *ui.Signal[bool], urlSig *ui.Signal[string]) {
	modeSig, commitMode := bindReader(func() string {
		_, _, mode := packImportState(data())
		return mode
	}, func(v string) { data().Mode = v }, func() {
		if actions.ChangeSource != nil {
			actions.ChangeSource(data().Mode)
		}
	})
	kit.SegmentedValues(modeSig, []kit.SelectOption[string]{{Value: "local", Label: locales.LocalFile()}, {Value: "url", Label: locales.Link2()}}, commitMode).
		Style(s.AlignSelf(s.Start))
	ui.Show(func() bool { return modeSig.Get() == "url" }, func() {
		kit.Field(locales.ModpackLink(), func() {
			kit.Input(urlSig).
				Placeholder(locales.DownloadLinkOrProjectPage()).
				OnChange(func() { data().URL = urlSig.Peek() }).
				OnSubmit(actions.FetchURL).
				Key("pack-url").
				Style(s.Width(s.Fill)).
				Label(locales.ModpackUrl()).
				Disabled(func() bool { return data().Busy })
		})
		kit.Label(locales.AModrinthOrCurseForgeProjectOrADirectZipMrpackLink(), kit.Caption).Style(s.Wrap(true))
		ui.Show(func() bool { return data().Error != "" }, func() {
			kit.ErrorText(func() string { return data().Error }).Style(s.Wrap(true))
		})
	}, func() {
		bgColor := func() s.Color {
			if drag.Get() {
				return kit.AccentSoft
			}
			if data().Error != "" {
				return kit.RedSoft
			}
			return kit.InsetColor
		}
		ui.Column().Style(
			s.Width(s.Fill),
			s.Height(kit.H(160, kit.Strong, kit.Caption, kit.Body)),
			s.Radius(kit.RadiusM),
			s.Background(bgColor),
			s.Align(s.Center),
			s.Justify(s.Center),
		).Children(func() {
			ui.DynamicOn(func() int {
				if drag.Get() {
					return 1
				}
				if data().Error != "" {
					return 2
				}
				return 0
			}, func(state int) {
				iconColor := kit.Muted
				switch state {
				case 1:
					iconColor = kit.Accent
				case 2:
					iconColor = kit.Red
				}
				kit.IconBadge(kit.Download, 40, iconColor).Style(s.Background(kit.Surface))
			})
			kit.Label(locales.DropAModpackFileHere(), kit.Strong).Style(s.Margin(12, 0, 4, 0))
			kit.Label(locales.ZipMrpackModrinthCurseForgeMultiMc(), kit.Caption).Style(s.MaxLines(2), s.Wrap(true), s.TextAlign(s.Center))
			kit.Button(locales.ChooseFile(), actions.Browse).Style(s.Margin(16, 0, 0, 0)).Disabled(func() bool { return data().Busy })
		})
		ui.Show(func() bool { return data().Error != "" }, func() {
			kit.ErrorText(func() string { return data().Error }).Style(s.Wrap(true))
		})
	})
}

func packInstallForm(
	data func() *PackImportData,
	actions PackImportActions,
	nameSig, dirSig *ui.Signal[string],
	optSig *ui.Signal[bool],
	commitDir, commitOpt func(),
	optRev *ui.Signal[uint64],
) {
	ui.ScrollView().Scrollbars(false).Style(s.Width(s.Fill), s.MinHeight(0), s.Shrink(1)).Children(func() {
		ui.Column().Style(s.Width(s.Fill), s.NoShrink(true), s.Gap(16)).Children(func() {
			ui.Dynamic(func() {
				d := data()
				ui.Row().Style(s.Width(s.Fill), s.MinHeight(kit.H(44, kit.Strong, kit.Caption)), s.Gap(12), s.Align(s.Center)).Children(func() {
					kit.ProjectIcon(d.Icon, 44)
					ui.Column().Style(s.Grow(1), s.MinWidth(0)).Children(func() {
						kit.Line(kit.MetaLine(d.Info.Name, d.Info.Version), kit.Strong)
						modCount := d.Info.ModCount
						if modCount == 0 {
							modCount = len(d.Info.Files)
						}
						kit.Line(kit.MetaLine(d.Info.GameVersion, d.Info.LoaderLabel(), fmt.Sprintf(locales.Mods2(), modCount)), kit.Caption)
					})
				})
			})
			kit.Field(locales.InstanceName(), func() {
				kit.Input(nameSig).
					OnChange(func() { data().Name = nameSig.Peek() }).
					Key("pack-name").
					Style(s.Width(s.Fill)).
					Label(locales.InstanceName()).
					Disabled(func() bool { return data().Busy })
			})
			kit.Field(locales.InstallLocation2(), func() {
				options := ui.NewMemoFunc(func() []kit.SelectOption[string] {
					dirs := data().Directories
					opts := make([]kit.SelectOption[string], 0, len(dirs))
					for _, directory := range dirs {
						opts = append(opts, kit.SelectOption[string]{Value: directory.Path, Label: directory.Name})
					}
					return opts
				}, slices.Equal)
				dirLabel := func() string {
					cur := dirSig.Get()
					label := cur
					for _, directory := range data().Directories {
						if directory.Path == cur {
							label = directory.Name
							break
						}
					}
					return locales.GameDirectories() + " · " + label
				}
				kit.Select(dirSig, dirLabel, options, 200, 320, commitDir).
					Key("pack-directory").
					Style(s.Width(s.Fill)).
					Label(locales.InstallLocation2()).
					Disabled(func() bool { return data().Busy })
			})
			optionalMemo := ui.NewMemoFunc(func() []modpack.File {
				var out []modpack.File
				for _, file := range data().Info.Files {
					if file.Optional {
						out = append(out, file)
					}
				}
				return out
			}, nil)
			ui.Show(func() bool { return len(optionalMemo.Get()) > 0 }, func() {
				optional := optionalMemo.Peek()
				d := ui.Untrack(data)
				if d.SelectedOptional == nil {
					d.SelectedOptional = make(map[string]bool)
				}
				kit.FormGroup(locales.OptionalFiles(), func() { kit.Label(fmt.Sprintf(locales.Items3(), len(optional)), kit.Caption) }, func() {
					for i, file := range optional {
						if i > 0 {
							kit.Divider()
						}
						key := file.SelectionKey()
						sel := ui.NewSignal(d.SelectedOptional[key])
						name := filepath.Base(file.Path)
						if file.Path == "" {
							name = fmt.Sprintf("CurseForge · %d / %d", file.ProjectID, file.FileID)
						}
						kit.FormRow(name, "", func() {
							kit.Switch(sel).Label(name).OnChange(func() {
								cur := data()
								if cur.SelectedOptional == nil {
									cur.SelectedOptional = make(map[string]bool)
								}
								cur.SelectedOptional[key] = sel.Peek()
								optRev.Set(optRev.Peek() + 1)
							})
						})
					}
				})
			}, func() {
				ui.Show(func() bool { return data().Deferred }, func() {
					kit.FormRow(locales.InstallOptionalFiles2(), "", func() {
						kit.Switch(optSig).OnChange(commitOpt)
					})
				})
			})
			ui.Show(func() bool { return data().Error != "" }, func() {
				kit.ErrorText(func() string { return data().Error }).Style(s.Wrap(true))
			})
			ui.Show(func() bool { return len(data().Info.Warnings) > 0 }, func() {
				kit.ErrorText(func() string { return strings.Join(data().Info.Warnings, "；") }).Style(s.Wrap(true))
			})
			ui.Show(func() bool { return len(data().Missing) > 0 }, func() {
				kit.FormGroup(locales.AddMissingFiles(), nil, func() {
					ui.For(func() []modpack.MissingFile { return data().Missing }, func(f modpack.MissingFile) string { return f.Name }, func(file modpack.MissingFile) {
						kit.FormRow(file.Name, "", func() {
							if file.Website != "" {
								kit.Ghost(locales.DownloadsPage(), func() { _ = mygo.Shell.OpenExternal(file.Website) })
							}
						})
					})
					kit.Button(locales.ChooseDownloadedFile(), actions.Supplement).Disabled(func() bool { return data().Busy })
				})
			})
			ui.Show(func() bool { return data().LocalCount > 0 }, func() {
				kit.Label(func() string { return fmt.Sprintf(locales.AddedFiles(), data().LocalCount) }, kit.Caption)
			})
			ui.Show(func() bool { _, entry, _ := packImportState(data()); return entry == "import" }, func() {
				kit.Label(func() string {
					_ = optRev.Get()
					return locales.EstimatedDownload() + " " + transferSize(packEstimate(data()))
				}, kit.Caption)
			})
			SpaceSummary(func() SpaceData { return data().Space })
		})
	})
}

func packEstimate(data *PackImportData) int64 {
	if data.Deferred {
		return data.Estimate
	}
	var total int64
	for _, file := range data.Info.Files {
		if !file.Optional || data.SelectedOptional[file.SelectionKey()] {
			total += max(0, file.Size)
		}
	}
	return total
}
