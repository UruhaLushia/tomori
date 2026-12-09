package page

import (
	"fmt"
	"path/filepath"
	"strconv"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/UruhaLushia/tomori/internal/instancecontent"
	"github.com/UruhaLushia/tomori/internal/kit"
	"github.com/UruhaLushia/tomori/locales"
)

func mediaImage(file instancecontent.File, data func() InstancesData, actions InstancesActions, world bool) {
	holder := ui.Box().Style(s.Width(s.Fill), s.Height(s.Fill))
	inView := holder.InView(ui.InViewOptions{})
	ui.Watch(inView.Get, func(visible, _ bool) {
		if !visible {
			return
		}
		if actions.LoadThumbnail != nil {
			actions.LoadThumbnail(file)
		}
		if world && file.Path != "" && actions.LoadWorld != nil {
			actions.LoadWorld(file)
		}
	})
	holder.Children(func() {
		ui.DynamicOn(func() *ui.Bitmap { return data().Content.Thumbnails[file.Cover] }, func(bitmap *ui.Bitmap) {
			if bitmap != nil {
				ui.Image(bitmap).Fit(ui.Cover).Style(s.Width(s.Fill), s.Height(s.Fill)).ContentTransition(kit.ImageMotion)
				return
			}
			ui.Box().Style(s.Width(s.Fill), s.Height(s.Fill), s.Align(s.Center), s.Justify(s.Center), s.Background(kit.AccentSoft)).Children(func() {
				icon := kit.Image
				if world {
					icon = kit.Cube
				}
				ui.Icon(icon).Style(s.FontSize(20), s.TextColor(kit.AccentText))
			})
		})
	})
}

func (p *Instances) contentFiles(data func() InstancesData, actions InstancesActions) {
	world := p.tab.Peek() == "worlds"
	label, subdir := locales.Screenshots(), "screenshots"
	if world {
		label, subdir = locales.Worlds(), "saves"
	}
	filesFn := func() []instancecontent.File {
		if world {
			return data().Content.Summary.Worlds
		}
		return data().Content.Summary.Screenshots
	}
	kit.Toolbar(func() {
		kit.Label(func() string { return fmt.Sprintf(locales.Message(), len(filesFn()), label) }, kit.Caption).Style(s.Grow(1))
		if world {
			p.worldImportMenu(data, actions)
		}
		kit.IconButton(kit.Refresh, false, actions.RefreshContent).Label(locales.Refresh()).Tooltip(locales.Refresh()).Disabled(func() bool { return data().Content.Loading })
		kit.IconButton(kit.Folder, false, func() { actions.Open(filepath.Join(ui.Untrack(data).Content.Root, subdir)) }).Label(locales.OpenFolder()).Tooltip(locales.OpenFolder())
	})
	ui.Show(func() bool { return data().Content.Error != "" }, func() {
		kit.ErrorText(func() string { return data().Content.Error })
	})
	ui.DynamicOn(func() int {
		if data().Content.Loading {
			return 0
		}
		if len(filesFn()) == 0 {
			return 1
		}
		return 2
	}, func(state int) {
		switch state {
		case 0:
			kit.Loading()
		case 1:
			icon := kit.Image
			if world {
				icon = kit.Cube
			}
			kit.EmptyState(icon, locales.No()+label, "", nil)
		case 2:
			if !world {
				grid := ui.GridView(filesFn, func(f instancecontent.File) string { return f.Path }, func(file instancecontent.File, r ui.ListRow) {
					r.Element().Style(s.Padding(0), s.Radius(kit.RadiusM))
					hovered := ui.NewSignal(false)
					button := ui.ButtonBase().Style(s.Width(s.Fill), s.Height(s.Fill), s.Radius(kit.RadiusM), s.Overflow(s.Clip)).
						OnClick(func() { actions.Preview(file.Path) }).
						OnHover(hovered.Set).
						Label(locales.PreviewScreenshot() + file.Name)
					button.Children(func() {
						mediaImage(file, data, actions, false)
						ui.Show(func() bool { return hovered.Get() || button.FocusVisible() }, func() {
							ui.Box().Style(s.Position(s.Absolute), s.Left(0), s.Right(0), s.Bottom(0), s.Padding(16, 8, 8, 8)).Draw(func(p *ui.Painter, r ui.Rect) {
								p.FillGradient(r, ui.LinearGradient{Angle: 180, From: s.Transparent, To: kit.BackdropStrong}, 0)
							}).Children(func() {
								kit.Line(file.Modified.Format("2006-01-02 15:04"), kit.Caption).Style(s.TextColor(kit.ImageInk))
							})
						})
					})
					screenshotContext(button, file, func() bool { return data().Busy }, actions)
				}).CellSize(160, 90).ItemLabel(func(f instancecontent.File) string { return f.Name }).
					Style(s.Padding(0), s.Gap(8), s.Grow(1), s.Width(s.Fill), s.MinHeight(0))
				kit.PresenceMotion(grid.Element)
				gridSize := grid.Size()
				ui.Watch(func() float32 { return gridSize.Get().Width }, func(width, _ float32) {
					if width <= 0 {
						return
					}
					cols := max(1, int((width+8)/(160+8)))
					height := max(90, (width-float32(cols-1)*8)/float32(cols)*9/16)
					grid.CellSize(160, height)
				})
				return
			}
			c := ui.Current()
			list := ui.List(filesFn, func(f instancecontent.File) string { return f.Path }, func(file instancecontent.File, _ ui.ListRow) {
				worldFn := func() instancecontent.World { return data().Content.Worlds[file.Path] }
				nameFn := func() string {
					if w := worldFn(); w.Name != "" {
						return w.Name
					}
					return file.Name
				}
				metaFn := func() string {
					w := worldFn()
					meta := w.Version
					if w.Valid {
						meta = kit.MetaLine(meta, worldMode(w))
					}
					return meta
				}
				modifiedFn := func() string {
					w := worldFn()
					m := file.Modified
					if !w.LastPlayed.IsZero() {
						m = w.LastPlayed
					}
					return m.Format("01-02 15:04")
				}
				hovered := ui.NewSignal(false)
				worldRow := kit.RowButton(nameFn, false, func() { p.worldPath.Set(file.Path) }).
					Style(s.Width(s.Fill), s.Height(kit.RowDoubleH()), s.Padding(0, 8), s.Gap(12), s.Radius(kit.RadiusM)).
					OnHover(hovered.Set)
				ui.Watch(worldRow.InView(ui.InViewOptions{}).Get, func(visible, _ bool) {
					if visible && actions.LoadWorld != nil {
						actions.LoadWorld(file)
					}
				})
				worldRow.Children(func() {
					kit.IconBadge(kit.Folder, 32)
					ui.Column().Style(s.Grow(1), s.MinWidth(0)).Children(func() {
						kit.Line(nameFn, kit.Strong)
						kit.Line(metaFn, kit.Caption)
					})
					ui.Row().Style(s.Width(kit.W(104)), s.NoShrink(true), s.Gap(8), s.Align(s.Center), s.Justify(s.End)).Children(func() {
						ui.Show(func() bool { return hovered.Get() || worldRow.FocusVisible() }, func() {
							kit.ContextMenuButton(worldRow, locales.WorldActions())
						}, func() {
							kit.Line(modifiedFn, kit.Caption)
						})
					})
				})
				kit.ContextMenu(worldRow, func(menu *kit.ContextActions) {
					w := ui.Untrack(worldFn)
					d := ui.Untrack(data)
					menu.Item("details", locales.WorldDetails(), false, func() { p.worldPath.Set(file.Path) })
					if w.HasSeed {
						menu.Item("seed", locales.CopySeed(), false, func() { c.WriteClipboard(strconv.FormatInt(w.Seed, 10)) })
					}
					menu.Item("directory", locales.OpenFolder(), false, func() { actions.Open(file.Path) })
					menu.Separator()
					for _, option := range worldEditOptions(w, d.Busy || d.InstanceBusy) {
						if option.mode == "delete" {
							menu.Separator()
						}
						menu.Item(option.mode, option.label, option.disabled, func() { p.editWorld(file, option.mode, actions) })
					}
				})
			}).RowHeight(kit.RowDoubleH()).Style(s.Grow(1), s.Width(s.Fill), s.MinHeight(0))
			list.Scrollbars(false).Key("world-results")
			kit.PresenceMotion(list.Element)
		}
	})
}

func worldMode(world instancecontent.World) string {
	if world.Hardcore {
		return locales.Hardcore()
	}
	switch world.Mode {
	case 1:
		return locales.Creative()
	case 2:
		return locales.Adventure()
	case 3:
		return locales.Spectator()
	default:
		return locales.Survival()
	}
}

func (p *Instances) worldPreview(data func() InstancesData, actions InstancesActions) {
	c := ui.Current()
	fileFn := func() instancecontent.File {
		path := p.worldPath.Get()
		if path == "" {
			return instancecontent.File{}
		}
		for _, candidate := range data().Content.Summary.Worlds {
			if candidate.Path == path {
				return candidate
			}
		}
		return instancecontent.File{}
	}
	ui.Watch(func() bool { return p.worldPath.Get() != "" && fileFn().Path == "" }, func(missing, _ bool) {
		if missing {
			p.worldPath.Set("")
		}
	})
	closeFn := func() { p.worldPath.Set("") }
	open := dialogOpen(func() bool { return p.worldPath.Get() != "" && fileFn().Path != "" }, closeFn)

	kit.Dialog(open, kit.DialogS, func(_, panel ui.Element) {
		panel.Children(func() {
			kit.DialogHeader(locales.WorldDetails(), closeFn)
			worldFn := func() instancecontent.World {
				return data().Content.Worlds[fileFn().Path]
			}
			ui.Row().Style(s.Width(s.Fill), s.Gap(16), s.Align(s.Center)).Children(func() {
				ui.Box().Style(s.Width(64), s.Height(64), s.Radius(kit.RadiusM), s.Overflow(s.Clip)).Children(func() {
					ui.DynamicOn(func() string { return fileFn().Path }, func(_ string) {
						if f := ui.Untrack(fileFn); f.Path != "" {
							mediaImage(f, data, actions, true)
						}
					})
				})
				ui.Column().Style(s.Grow(1), s.MinWidth(0), s.Gap(4)).Children(func() {
					kit.Label(func() string {
						if w := worldFn(); w.Name != "" {
							return w.Name
						}
						return fileFn().Name
					}, kit.Body).Style(s.MaxLines(2), s.Ellipsis("…"), s.NoWrap(false))
					kit.Line(func() string { return fileFn().Name }, kit.Body).Style(s.TextColor(kit.Muted))
				})
			})
			ui.DynamicOn(func() struct {
				loaded, valid, hasSeed bool
				seed                   int64
				version                string
				mode                   int
				hardcore               bool
				lastPlayed             int64
			} {
				w, loaded := data().Content.Worlds[fileFn().Path]
				return struct {
					loaded, valid, hasSeed bool
					seed                   int64
					version                string
					mode                   int
					hardcore               bool
					lastPlayed             int64
				}{loaded, w.Valid, w.HasSeed, w.Seed, w.Version, w.Mode, w.Hardcore, w.LastPlayed.UnixNano()}
			}, func(st struct {
				loaded, valid, hasSeed bool
				seed                   int64
				version                string
				mode                   int
				hardcore               bool
				lastPlayed             int64
			}) {
				if !st.loaded {
					ui.Box().Style(s.Width(s.Fill), s.Height(80), s.Align(s.Center), s.Justify(s.Center)).Children(func() { ui.Spinner() })
					return
				}
				if !st.valid {
					kit.ErrorText(locales.CouldNotReadWorldDetails())
					return
				}
				w := ui.Untrack(worldFn)
				kit.Group(locales.WorldDetails(), func() {
					kit.DetailRow(locales.GameVersion(), w.Version, nil)
					kit.DetailRow(locales.GameMode(), worldMode(w), nil)
					if w.HasSeed {
						seed := strconv.FormatInt(w.Seed, 10)
						kit.DetailRow(locales.Seed(), seed, func() {
							kit.Button(locales.Copy(), func() { c.WriteClipboard(seed) })
						})
					}
					if !w.LastPlayed.IsZero() {
						kit.DetailRow(locales.LastPlayed(), w.LastPlayed.Local().Format("2006-01-02 15:04"), nil)
					}
				})
			})
			kit.DialogFooter(func() { p.worldMenu(fileFn, worldFn, data, actions) })
		})
	})
}

func (p *Instances) screenshotPreview(data func() InstancesData, actions InstancesActions) {
	indexFn := func() int {
		d := data().Content
		if d.PreviewPath == "" {
			return -1
		}
		for i, file := range d.Summary.Screenshots {
			if file.Path == d.PreviewPath {
				return i
			}
		}
		return -1
	}
	open := dialogOpen(func() bool { return indexFn() >= 0 }, actions.ClosePreview)

	kit.Dialog(open, kit.DialogViewer, func(back, panel ui.Element) {
		back.Style(s.Background(kit.BackdropStrong))
		panel.Style(s.Height(720), s.MaxHeight(s.Percent(90)))
		step := func(offset int) {
			d := ui.Untrack(data).Content
			files := d.Summary.Screenshots
			idx := -1
			for i, file := range files {
				if file.Path == d.PreviewPath {
					idx = i
					break
				}
			}
			if next := idx + offset; idx >= 0 && next >= 0 && next < len(files) {
				actions.Preview(files[next].Path)
			}
		}
		currentFile := func() (instancecontent.File, bool) {
			d := ui.Untrack(data).Content
			for _, file := range d.Summary.Screenshots {
				if file.Path == d.PreviewPath {
					return file, true
				}
			}
			return instancecontent.File{}, false
		}
		panel.OnShortcut(0, ui.KeyLeft, func() { step(-1) }).
			OnShortcut(0, ui.KeyRight, func() { step(1) }).
			OnShortcut(0, ui.KeyHome, func() {
				if files := ui.Untrack(data).Content.Summary.Screenshots; len(files) > 0 {
					actions.Preview(files[0].Path)
				}
			}).
			OnShortcut(0, ui.KeyEnd, func() {
				if files := ui.Untrack(data).Content.Summary.Screenshots; len(files) > 0 {
					actions.Preview(files[len(files)-1].Path)
				}
			}).
			OnShortcut(ui.Cmd, ui.KeyS, func() {
				if ui.Untrack(data).Busy {
					return
				}
				if file, ok := currentFile(); ok {
					actions.EditScreenshot(file, "export")
				}
			}).
			OnShortcut(0, ui.KeyDelete, func() {
				if ui.Untrack(data).Busy {
					return
				}
				if file, ok := currentFile(); ok {
					actions.EditScreenshot(file, "delete")
				}
			})

		panel.Children(func() {
			ui.Row().Style(s.Width(s.Fill), s.Gap(12), s.Align(s.Center)).Children(func() {
				kit.Line(func() string { return filepath.Base(data().Content.PreviewPath) }, kit.Body).Style(s.Grow(1))
				kit.IconButton(kit.Close, false, actions.ClosePreview).Label(locales.CloseScreenshotPreview())
			})
			ui.Box().Style(s.Grow(1), s.Width(s.Fill), s.MinHeight(0), s.Radius(kit.RadiusM), s.Overflow(s.Clip), s.Background(kit.InsetColor)).Children(func() {
				ui.DynamicOn(func() *ui.Bitmap {
					d := data().Content
					if d.Preview != nil {
						return d.Preview
					}
					return d.Thumbnails[d.PreviewPath]
				}, func(bitmap *ui.Bitmap) {
					if bitmap != nil {
						ui.Image(bitmap).Fit(ui.Contain).Style(s.Width(s.Fill), s.Height(s.Fill)).ContentTransition(kit.ImageMotion)
					}
				})
				ui.Show(func() bool { return data().Content.PreviewLoading }, func() {
					ui.Box().Style(s.Position(s.Absolute), s.Right(12), s.Bottom(12), s.Padding(8), s.Radius(kit.RadiusM), s.Background(kit.Surface)).Children(func() {
						ui.Spinner().Style(s.Width(16), s.Height(16))
					})
				})
				ui.Show(func() bool { return data().Content.PreviewError != "" }, func() {
					ui.Box().Style(s.Width(s.Fill), s.Height(s.Fill), s.Align(s.Center), s.Justify(s.Center)).Children(func() {
						kit.ErrorText(func() string { return data().Content.PreviewError })
					})
				})
			})
			ui.Row().Style(s.Width(s.Fill), s.Gap(8), s.Align(s.Center)).Children(func() {
				kit.IconButton(kit.ArrowLeft, false, func() { step(-1) }).Label(locales.PreviousScreenshot()).Disabled(func() bool { return indexFn() <= 0 })
				kit.Label(func() string {
					idx := indexFn()
					n := len(data().Content.Summary.Screenshots)
					return fmt.Sprintf("%d / %d", idx+1, n)
				}, kit.Caption)
				kit.IconButton(kit.ArrowRight, false, func() { step(1) }).Label(locales.NextScreenshot()).Disabled(func() bool {
					idx := indexFn()
					n := len(data().Content.Summary.Screenshots)
					return idx < 0 || idx >= n-1
				})
				ui.Spacer()
				fileFn := func() instancecontent.File {
					idx := indexFn()
					files := data().Content.Summary.Screenshots
					if idx >= 0 && idx < len(files) {
						return files[idx]
					}
					return instancecontent.File{}
				}
				screenshotMenu(fileFn, func() bool { return data().Busy }, actions)
			})
		})
	})
}
