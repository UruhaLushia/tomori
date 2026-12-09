package page

import (
	"path/filepath"
	"slices"
	"strconv"
	"strings"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/UruhaLushia/tomori/internal/fsutil"
	"github.com/UruhaLushia/tomori/internal/kit"
	"github.com/UruhaLushia/tomori/locales"
)

type DirectoryPickerData struct {
	ID                          uint64
	Open, Loading, Saving       bool
	Title, Path, Current, Error string
	ShowHidden                  bool
	CanBack, CanForward         bool
	Directories, Locations      []fsutil.DirectoryEntry
	Files                       bool
	Extensions, SelectedFiles   []string
	FileNames                   []string
	SingleFile                  bool
	ConfirmLabel                string
}

type DirectoryPickerActions struct {
	Navigate        func(string)
	Create          func(string)
	Confirm, Cancel func()
	Back, Forward   func()
}

type DirectoryPicker struct{}

func (p *DirectoryPicker) View(data func() *DirectoryPickerData, actions DirectoryPickerActions) {
	c := ui.Current()
	creating := ui.NewSignal(false)
	newFolder := ui.NewSignal("")
	address := ui.NewSignal("")
	filter := ui.NewSignal("")
	editingAddress := ui.NewSignal(false)
	selected := ui.NewSignal("")
	chosen := ui.NewSet[string]()
	var addressEl ui.Element

	pathSig, commitPath := bindReader(func() string {
		if d := data(); d != nil {
			return d.Path
		}
		return ""
	}, func(v string) {
		if d := data(); d != nil {
			d.Path = v
		}
	}, nil)

	showHidden, commitShowHidden := bindReader(func() bool {
		d := data()
		return d != nil && d.ShowHidden
	}, func(v bool) {
		if d := data(); d != nil {
			d.ShowHidden = v
		}
	}, nil)

	resetSelection := func() {
		chosen.Clear()
		selected.Set("")
		if d := data(); d != nil {
			d.SelectedFiles = nil
			d.Path = d.Current
			pathSig.Set(d.Current)
		}
	}

	ui.Watch(func() uint64 {
		if d := data(); d != nil {
			return d.ID
		}
		return 0
	}, func(_, _ uint64) {
		creating.Set(false)
		newFolder.Set("")
		filter.Set("")
		editingAddress.Set(false)
		selected.Set("")
		chosen.Clear()
		if d := data(); d != nil {
			address.Set(d.Path)
		}
	})

	ui.Watch(func() string {
		if d := data(); d != nil {
			return d.Current
		}
		return ""
	}, func(cur, _ string) {
		creating.Set(false)
		newFolder.Set("")
		filter.Set("")
		editingAddress.Set(false)
		selected.Set("")
		chosen.Clear()
		address.Set(cur)
		if d := data(); d != nil {
			d.SelectedFiles = nil
		}
	})

	ui.Watch(selected.Get, func(sel, _ string) {
		if sel == "" {
			return
		}
		if d := data(); d != nil {
			if d.Files && !d.SingleFile && chosen.PeekLen() > 1 {
				return
			}
			d.Path = sel
			pathSig.Set(sel)
		}
	})

	ui.Watch(func() string {
		keys := chosen.Keys()
		slices.Sort(keys)
		return strings.Join(keys, "\x00")
	}, func(_, _ string) {
		d := data()
		if d == nil || !d.Files || d.SingleFile {
			return
		}
		d.SelectedFiles = nil
		for _, entry := range d.Directories {
			if !entry.Directory && chosen.PeekHas(entry.Path) {
				d.SelectedFiles = append(d.SelectedFiles, entry.Path)
			}
		}
		if len(d.SelectedFiles) > 1 {
			label := strconv.Itoa(len(d.SelectedFiles)) + locales.Files2()
			d.Path = label
			pathSig.Set(label)
		} else if len(d.SelectedFiles) == 1 {
			d.Path = d.SelectedFiles[0]
			pathSig.Set(d.SelectedFiles[0])
		}
	})

	editAddress := func() {
		d := data()
		if d == nil || d.Saving {
			return
		}
		address.Set(d.Current)
		editingAddress.Set(true)
		if addressEl.Valid() {
			addressEl.Focus()
		}
	}

	saving := func() bool {
		d := data()
		return d != nil && d.Saving
	}
	loading := func() bool {
		d := data()
		return d != nil && d.Loading
	}

	ui.Show(func() bool {
		d := data()
		return d != nil && d.Open
	}, func() {
		ui.Shortcut(0, ui.KeyEscape, actions.Cancel)
		ui.Shortcut(ui.Alt, ui.KeyLeft, actions.Back)
		ui.Shortcut(ui.Alt, ui.KeyRight, actions.Forward)
		ui.Shortcut(ui.Alt, ui.KeyUp, func() {
			if d := data(); d != nil && !d.Saving && d.Current != "" {
				actions.Navigate(filepath.Dir(d.Current))
			}
		})
		ui.Shortcut(ui.Cmd, ui.KeyL, editAddress)

		bar := c.TitleBar()
		ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Background(kit.Surface)).Children(func() {
			ui.Row().Style(
				s.Width(s.Fill),
				s.Height(func() s.Length { return s.Px(max(40, bar.Get().Height)) }),
				s.NoShrink(true),
				s.Padding(func() s.Edges {
					b := bar.Get()
					return s.Pad(0, b.Right+16, 0, b.Left+16)
				}),
				s.Align(s.Center),
			).DragWindow().Children(func() {
				kit.Label(func() string {
					if d := data(); d != nil {
						return d.Title
					}
					return ""
				}, kit.Body).Style(s.Grow(1))
				kit.WindowButton(kit.Close, true, actions.Cancel).Label(locales.Close())
			})

			ui.Column().Style(s.Grow(1), s.Width(s.Fill), s.Padding(12, 16, 16, 16), s.Gap(12)).Children(func() {
				p.navigation(data, actions, address, editingAddress, &addressEl, editAddress, saving)
				p.browser(data, actions, filter, showHidden, commitShowHidden, selected, chosen, resetSelection, loading, saving)

				ui.Row().Style(s.Width(s.Fill), s.Gap(12), s.Align(s.Center)).Children(func() {
					kit.Label(func() string {
						if d := data(); d != nil && d.Files {
							return locales.Filename()
						}
						return locales.SelectedFolder()
					}, kit.Body).Style(s.Width(56), s.TextColor(kit.Muted))
					kit.Input(pathSig).OnChange(func() {
						commitPath()
						selected.Set("")
						chosen.Clear()
						if d := data(); d != nil {
							d.SelectedFiles = nil
						}
					}).Key("selected-directory").Style(s.Grow(1), s.MinWidth(0)).Label(locales.SelectedFolder()).Disabled(func() bool {
						return loading() || saving()
					})
				})

				ui.Show(func() bool {
					d := data()
					return d != nil && d.Error != ""
				}, func() {
					kit.ErrorText(func() string {
						if d := data(); d != nil {
							return d.Error
						}
						return ""
					})
				})

				p.footer(data, actions, creating, newFolder, pathSig, loading, saving)
			})
		})
	})
}

func (p *DirectoryPicker) navigation(
	data func() *DirectoryPickerData,
	actions DirectoryPickerActions,
	address *ui.Signal[string],
	editingAddress *ui.Signal[bool],
	addressEl *ui.Element,
	editAddress func(),
	saving func() bool,
) {
	ui.Row().Style(s.Width(s.Fill), s.Gap(4), s.Align(s.Center)).Children(func() {
		kit.IconButton(kit.ArrowLeft, false, actions.Back).Key("back").Label(locales.Back2()).Disabled(func() bool {
			d := data()
			return d == nil || d.Saving || !d.CanBack
		})
		kit.IconButton(kit.ArrowRight, false, actions.Forward).Key("forward").Label(locales.Forward()).Disabled(func() bool {
			d := data()
			return d == nil || d.Saving || !d.CanForward
		})
		kit.IconButton(kit.ArrowUp, false, func() {
			if d := data(); d != nil {
				actions.Navigate(filepath.Dir(d.Current))
			}
		}).Key("parent").Label(locales.Up()).Disabled(func() bool {
			d := data()
			return d == nil || d.Saving || d.Current == "" || filepath.Dir(d.Current) == d.Current
		})

		ui.Show(func() bool {
			d := data()
			return editingAddress.Get() || d == nil || d.Current == ""
		}, func() {
			kit.Input(address).OnSubmit(func() { actions.Navigate(address.Peek()) }).
				Key("directory-address").Ref(addressEl).AutoFocus().
				Style(s.Grow(1), s.MinWidth(0)).Label(locales.CurrentLocation()).Disabled(saving)
			kit.IconButton(kit.ArrowRight, false, func() { actions.Navigate(address.Peek()) }).
				Key("go").Label(locales.Go()).Disabled(func() bool {
				return saving() || strings.TrimSpace(address.Get()) == ""
			})
		}, func() {
			p.breadcrumbs(data, actions, saving)
			kit.IconButton(kit.Edit, false, editAddress).Key("edit-address").Label(locales.EditPath()).Disabled(saving)
		})
	})
}

func (p *DirectoryPicker) breadcrumbs(data func() *DirectoryPickerData, actions DirectoryPickerActions, saving func() bool) {
	parts := ui.NewMemoFunc(func() []fsutil.DirectoryEntry {
		d := data()
		if d == nil || d.Current == "" {
			return nil
		}
		root := filepath.VolumeName(d.Current) + string(filepath.Separator)
		res := []fsutil.DirectoryEntry{{Name: root, Path: root}}
		relative := strings.TrimPrefix(d.Current, root)
		cur := root
		for name := range strings.SplitSeq(relative, string(filepath.Separator)) {
			if name == "" {
				continue
			}
			cur = filepath.Join(cur, name)
			res = append(res, fsutil.DirectoryEntry{Name: name, Path: cur})
		}
		return res
	}, slices.Equal)

	c := ui.Current()
	ui.ScrollView().Style(s.Direction(s.Horizontal), s.Overflow(s.ScrollX), s.Grow(1), s.MinWidth(0), s.Height(kit.ControlH()), s.Radius(kit.RadiusM), s.BorderWidth(1), s.BorderColor(kit.LineSoft)).Scrollbars(false).Children(func() {
		ui.Row().Style(s.NoShrink(true), s.Height(s.Fill), s.Padding(0, 4), s.Align(s.Center)).Children(func() {
			ui.For(parts, func(part fsutil.DirectoryEntry) string { return part.Path }, func(part fsutil.DirectoryEntry) {
				ui.Show(func() bool {
					ps := parts.Get()
					return len(ps) > 0 && ps[0].Path != part.Path
				}, func() {
					ui.Icon(kit.ChevronRight).Style(s.FontSize(12), s.TextColor(kit.Muted))
				})
				var item ui.Element
				kit.Ghost(part.Name, func() { actions.Navigate(part.Path) }).Key(part.Path).Ref(&item).
					Style(s.Height(kit.TabH()), s.Padding(0, 8), s.NoShrink(true)).Disabled(saving)
				ui.Effect(func() {
					ps := parts.Get()
					if len(ps) > 0 && ps[len(ps)-1].Path == part.Path {
						c.Post(func() {
							if item.Valid() {
								item.ScrollIntoView(ui.ScrollIntoViewOptions{})
							}
						})
					}
				})
			})
		})
	})
}

func (p *DirectoryPicker) browser(
	data func() *DirectoryPickerData,
	actions DirectoryPickerActions,
	filter *ui.Signal[string],
	showHidden *ui.Signal[bool],
	commitShowHidden func(),
	selected *ui.Signal[string],
	chosen *ui.Set[string],
	resetSelection func(),
	loading, saving func() bool,
) {
	visible := ui.NewMemoFunc(func() []fsutil.DirectoryEntry {
		d := data()
		if d == nil {
			return nil
		}
		query := strings.ToLower(filter.Get())
		hidden := showHidden.Get()
		out := make([]fsutil.DirectoryEntry, 0, len(d.Directories))
		for _, entry := range d.Directories {
			if !hidden && strings.HasPrefix(entry.Name, ".") {
				continue
			}
			if query == "" || strings.Contains(strings.ToLower(entry.Name), query) {
				out = append(out, entry)
			}
		}
		return out
	}, slices.Equal)

	ui.Row().Style(s.Width(s.Fill), s.Grow(1), s.MinHeight(140), s.Radius(kit.RadiusL), s.BorderWidth(1), s.BorderColor(kit.LineSoft), s.Overflow(s.Clip)).Children(func() {
		ui.ScrollView().Scrollbars(false).Style(s.Width(140), s.NoShrink(true), s.Height(s.Fill), s.Background(kit.InsetColor)).Children(func() {
			ui.Column().Style(s.Width(s.Fill), s.NoShrink(true), s.Padding(8), s.Gap(4)).Children(func() {
				kit.Label(locales.Locations(), kit.Body).Style(s.TextColor(kit.Muted), s.Padding(8, 12))
				ui.For(func() []fsutil.DirectoryEntry {
					if d := data(); d != nil {
						return d.Locations
					}
					return nil
				}, func(l fsutil.DirectoryEntry) string { return l.Path }, func(location fsutil.DirectoryEntry) {
					active := func() bool {
						d := data()
						return d != nil && d.Current == location.Path
					}
					kit.RowButton("", active, func() { actions.Navigate(location.Path) }).Key(location.Path).
						Style(s.Width(s.Fill), s.Height(kit.ControlH()), s.Padding(0, 12), s.Gap(8)).Disabled(saving).
						Children(func() {
							icon := kit.Folder
							if location.Name == locales.Home() {
								icon = kit.Home
							}
							ui.Icon(icon).Style(
								s.FontSize(16), s.TextColor(kit.Muted),
								s.When(active, s.TextColor(kit.Accent)),
							)
							kit.Label(location.Name, kit.Body).Style(s.Grow(1), s.MinWidth(0), s.MaxLines(1), s.Ellipsis("…"))
						})
				})
			})
		})

		ui.Column().Style(s.Grow(1), s.Height(s.Fill), s.MinWidth(0), s.Padding(8), s.Gap(8)).Children(func() {
			ui.Row().Style(s.Width(s.Fill), s.Gap(12), s.Align(s.Center)).Children(func() {
				kit.Input(filter).Placeholder(func() string {
					if d := data(); d != nil && d.Files {
						return locales.FilterFiles()
					}
					return locales.FilterFolders()
				}).OnChange(resetSelection).Key("directory-filter").Style(s.Grow(1), s.MinWidth(0)).Disabled(saving)
				ui.Checkbox(showHidden, locales.HiddenFolders()).Key("show-hidden").Disabled(saving).OnChange(func() {
					commitShowHidden()
					resetSelection()
				})
			})

			ui.Show(loading, func() {
				kit.Loading()
			}, func() {
				ui.Show(func() bool { return len(visible.Get()) == 0 }, func() {
					ui.Column().Style(s.Grow(1), s.Width(s.Fill), s.Gap(8), s.Align(s.Center), s.Justify(s.Center)).Children(func() {
						ui.Icon(kit.Folder).Style(s.FontSize(20), s.TextColor(kit.Faint))
						kit.Label(func() string {
							if filter.Get() != "" {
								return locales.NoMatchingFolders()
							}
							return locales.NoSubfolders()
						}, kit.Body).Style(s.TextColor(kit.Muted))
					})
				}, func() {
					ui.DynamicOn(func() struct {
						cur   string
						multi bool
					} {
						d := data()
						if d == nil {
							return struct {
								cur   string
								multi bool
							}{}
						}
						return struct {
							cur   string
							multi bool
						}{cur: d.Current, multi: d.Files && !d.SingleFile}
					}, func(key struct {
						cur   string
						multi bool
					}) {
						list := ui.List(visible, func(e fsutil.DirectoryEntry) string { return e.Path }, func(entry fsutil.DirectoryEntry, _ ui.ListRow) {
							ui.Row().Style(s.Width(s.Fill), s.Height(kit.ControlH()), s.Padding(0, 12), s.Gap(12), s.Radius(kit.RadiusS), s.Align(s.Center)).Children(func() {
								ui.Icon(func() *ui.SVG {
									if d := data(); entry.Directory || d == nil || !d.Files {
										return kit.Folder
									}
									return kit.Cube
								}).Style(
									s.FontSize(16), s.TextColor(kit.Muted),
									s.When(func() bool {
										d := data()
										return entry.Directory || d == nil || !d.Files
									}, s.TextColor(kit.AccentText)),
								)
								kit.Label(entry.Name, kit.Body).Style(s.Grow(1), s.MinWidth(0), s.MaxLines(1), s.Ellipsis("…"))
							})
						}).RowLabel(func(e fsutil.DirectoryEntry) string { return e.Name }).OnActivate(func(entry fsutil.DirectoryEntry) {
							d := data()
							if entry.Directory || d == nil || !d.Files {
								actions.Navigate(entry.Path)
							} else {
								actions.Confirm()
							}
						})
						if key.multi {
							list.SelectMany(chosen)
						} else {
							list.Select(selected)
						}
						kit.PresenceMotion(list.Style(s.Grow(1), s.Width(s.Fill), s.Padding(0, 12, 0, 0)).Element).Key(key.cur).Scrollbars(false).Disabled(saving)
					})
					kit.Label(func() string {
						unit := locales.Folders()
						if d := data(); d != nil && d.Files {
							unit = locales.Items()
						}
						return strconv.Itoa(len(visible.Get())) + unit
					}, kit.Body).Style(s.TextColor(kit.Muted), s.Padding(0, 12))
				})
			})
		})
	})
}

func (p *DirectoryPicker) footer(
	data func() *DirectoryPickerData,
	actions DirectoryPickerActions,
	creating *ui.Signal[bool],
	newFolder, pathSig *ui.Signal[string],
	loading, saving func() bool,
) {
	busy := func() bool { return loading() || saving() }
	ui.Row().Style(s.Width(s.Fill), s.Gap(8), s.Align(s.Center)).Children(func() {
		ui.Show(func() bool {
			d := data()
			return d == nil || !d.Files
		}, func() {
			ui.Show(creating, func() {
				kit.Input(newFolder).Placeholder(locales.FolderName()).OnSubmit(func() { actions.Create(newFolder.Peek()) }).
					Style(s.Width(kit.W(160))).Disabled(busy)
				kit.Button(locales.Create(), func() { actions.Create(newFolder.Peek()) }).
					Disabled(func() bool { return busy() || strings.TrimSpace(newFolder.Get()) == "" })
				kit.IconButton(kit.Close, false, func() { creating.Set(false) }).Label(locales.CancelNewFolder())
			}, func() {
				kit.Button(locales.NewFolder(), func() {
					newFolder.Set("")
					creating.Set(true)
				}).Disabled(func() bool {
					d := data()
					return busy() || d == nil || d.Current == ""
				})
			})
		})
		ui.Spacer()
		kit.Primary(func() string {
			d := data()
			if d == nil {
				return locales.ChooseFolder()
			}
			if d.ConfirmLabel != "" {
				return d.ConfirmLabel
			}
			if d.Files {
				return locales.Import()
			}
			return locales.ChooseFolder()
		}, actions.Confirm).Disabled(func() bool {
			d := data()
			p := pathSig.Get()
			if busy() || strings.TrimSpace(p) == "" {
				return true
			}
			return d != nil && d.Files && len(d.SelectedFiles) == 0 && p == d.Current
		})
	})
}
