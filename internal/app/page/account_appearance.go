package page

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/UruhaLushia/tomori/internal/account"
	"github.com/UruhaLushia/tomori/internal/kit"
	"github.com/UruhaLushia/tomori/locales"
)

type AppearanceData struct {
	Open, Loading, Busy, Ready                    bool
	Previewing, Modified, CanUpload, ConfirmReset bool
	ModelAuto                                     bool
	Name, FileName, Error, Variant                string
	Preview                                       *ui.Bitmap
	Fallback                                      *ui.Bitmap
	Skins                                         []SkinItem
	Capes                                         []account.Cape
	CapeID, ActiveCape                            string
}

type SkinItem struct {
	ID, Name string
	Preview  *ui.Bitmap
	Selected bool
}

type AppearanceActions struct {
	Close, Browse, OpenFolder, Model, PreviewCape, Save, Upload, Reset, ApplyCape func()
	Rotate                                                                        func(float32, float32)
	SelectSkin                                                                    func(string)
	Drop                                                                          func([]string)
}

type skinPreviewDrag struct {
	dragging bool
	x, y     float32
}

func AccountAppearance(data func() *AppearanceData, actions AppearanceActions) {
	open := dialogOpen(func() bool {
		d := data()
		return d != nil && d.Open
	}, actions.Close)
	kit.Dialog(open, kit.DialogL, func(back, panel ui.Element) {
		confirmReset, commitConfirmReset := bindReader(func() bool {
			if d := data(); d != nil {
				return d.ConfirmReset
			}
			return false
		}, func(v bool) {
			if d := data(); d != nil {
				d.ConfirmReset = v
			}
		}, nil)
		dragOver := ui.NewSignal(false)
		panel.Key("account-appearance").Style(
			s.MinHeight(0),
			s.When(func() bool {
				d := data()
				return d != nil && !d.Busy && !d.Loading && dragOver.Get()
			}, s.BorderWidth(1), s.BorderColor(kit.Accent)),
		).OnFileDragOver(func(over bool) {
			dragOver.Set(over)
		}).OnFileDrop(func(files []string) {
			dragOver.Set(false)
			if len(files) > 0 && actions.Drop != nil {
				actions.Drop(files)
			}
		}).Children(func() {
			ui.DynamicOn(confirmReset.Get, func(confirm bool) {
				title := locales.SkinAndCape()
				if confirm {
					title = locales.RestoreDefaultSkin()
				}
				kit.DialogHeader(title, actions.Close)
			})
			ui.Show(confirmReset, func() {
				kit.Label(locales.RestoreThisAccountSDefaultSkin(), kit.Body).Style(s.MaxLines(3), s.NoWrap(false))
				ui.Show(func() bool { d := data(); return d != nil && d.Error != "" }, func() {
					kit.ErrorText(func() string {
						if d := data(); d != nil {
							return d.Error
						}
						return ""
					}).Style(s.MaxLines(3), s.Ellipsis("…"))
				})
				kit.DialogFooter(func() {
					busy := func() bool { d := data(); return d != nil && d.Busy }
					ui.Show(busy, func() {
						ui.Spinner().Style(s.Width(16), s.Height(16))
					})
					kit.Button(locales.Back(), func() {
						confirmReset.Set(false)
						commitConfirmReset()
					}).Disabled(busy)
					kit.Primary(locales.Restore2(), actions.Reset).Disabled(busy)
				})
			}, func() {
				ui.Show(func() bool { d := data(); return d != nil && d.Error != "" }, func() {
					kit.ErrorText(func() string {
						if d := data(); d != nil {
							return d.Error
						}
						return ""
					}).Style(s.MaxLines(3), s.Ellipsis("…"))
				})
				ui.ScrollView().Scrollbars(false).Style(s.Grow(1), s.Width(s.Fill), s.MinHeight(0)).Children(func() {
					ui.Row().Style(s.Width(s.Fill), s.Gap(24), s.Align(s.Stretch)).Children(func() {
						appearancePreview(data, actions)
						ui.Column().Style(s.Grow(1), s.Basis(0), s.MinWidth(0), s.Gap(12)).Children(func() {
							appearanceLibrary(data, actions)
							appearanceCape(data, actions)
						})
					})
				})
				kit.DialogFooter(func() {
					busyOrLoading := func() bool { d := data(); return d == nil || d.Busy || d.Loading }
					ui.Row().Style(s.Gap(8), s.Align(s.Center)).Children(func() {
						kit.IconButton(kit.Folder, false, actions.OpenFolder).Label(locales.OpenFolder()).Tooltip(locales.OpenFolder())
						kit.Button(locales.SaveSkin(), actions.Save).Disabled(func() bool { d := data(); return d == nil || d.Busy || d.Preview == nil })
						kit.Button(locales.RestoreDefault(), func() {
							confirmReset.Set(true)
							commitConfirmReset()
						}).Disabled(func() bool { d := data(); return d == nil || d.Busy || d.Loading || !d.Ready })
					})
					ui.Spacer()
					ui.Row().Style(s.Gap(8), s.Align(s.Center)).Children(func() {
						ui.Box().Style(s.Width(16), s.Height(16), s.NoShrink(true), s.Align(s.Center), s.Justify(s.Center)).Children(func() {
							ui.Show(func() bool { d := data(); return d != nil && (d.Busy || d.Previewing) }, func() {
								ui.Spinner().Style(s.Width(16), s.Height(16))
							})
						})
						kit.Button(locales.ImportSkin(), actions.Browse).Disabled(busyOrLoading)
						kit.Primary(locales.UploadSkin(), actions.Upload).
							Disabled(func() bool { d := data(); return d == nil || d.Busy || d.Loading || !d.Modified || !d.CanUpload }).
							Tooltip(func() string {
								if d := data(); d != nil && d.Preview != nil && !d.CanUpload {
									return locales.UploadA6464Or6432PngSkin()
								}
								return ""
							})
					})
				}).Style(s.Wrap(true))
			})
		})
	})
}

func appearancePreview(data func() *AppearanceData, actions AppearanceActions) {
	variant, commitVariant := bindReader(func() string {
		if d := data(); d != nil && d.Variant != "" {
			return d.Variant
		}
		return "classic"
	}, func(v string) {
		if d := data(); d != nil {
			d.Variant = v
		}
	}, actions.Model)
	ui.Column().Style(s.NoShrink(true), s.Gap(8), s.Align(s.Center)).Children(func() {
		height := float32(280)
		preview := ui.Box().Style(s.Width(height*.72), s.Height(height), s.Align(s.Center), s.Justify(s.Center), s.Radius(kit.RadiusM), s.Background(kit.SurfaceHi), s.Overflow(s.Clip))
		var drag skinPreviewDrag
		preview.OnPointer(func(ev ui.PointerEvent) {
			switch ev.Kind {
			case ui.PointerPress:
				if ev.Button == 0 {
					drag = skinPreviewDrag{dragging: true, x: ev.X, y: ev.Y}
				}
			case ui.PointerMove:
				if drag.dragging && actions.Rotate != nil {
					actions.Rotate(ev.X-drag.x, ev.Y-drag.y)
					drag.x, drag.y = ev.X, ev.Y
				}
			case ui.PointerRelease, ui.PointerCancel:
				drag.dragging = false
			}
		}).Children(func() {
			ui.DynamicOn(func() struct{ preview, fallback *ui.Bitmap } {
				d := data()
				if d == nil {
					return struct{ preview, fallback *ui.Bitmap }{}
				}
				return struct{ preview, fallback *ui.Bitmap }{preview: d.Preview, fallback: d.Fallback}
			}, func(imgs struct{ preview, fallback *ui.Bitmap }) {
				if imgs.preview != nil {
					ui.Image(imgs.preview).Fit(ui.Contain).Style(s.Width(s.Fill), s.Height(s.Fill))
				} else if imgs.fallback != nil {
					ui.Image(imgs.fallback).Fit(ui.Contain).Style(s.Width(64), s.Height(64))
				} else {
					ui.Icon(kit.User).Style(s.FontSize(20), s.TextColor(kit.Muted))
				}
			})
		})
		kit.SegmentedValues(variant, []kit.SelectOption[string]{{Value: "classic", Label: locales.Classic()}, {Value: "slim", Label: locales.Slim()}}, commitVariant).
			Disabled(func() bool { d := data(); return d == nil || d.ModelAuto || d.Busy || d.Loading })
	})
}

func appearanceLibrary(data func() *AppearanceData, actions AppearanceActions) {
	library := kit.Card(ui.Column().Style(s.Grow(1), s.Basis(0), s.MinHeight(0), s.Overflow(s.Clip)))
	library.Children(func() {
		ui.DynamicOn(func() int {
			d := data()
			if d == nil || d.Loading {
				return 1
			}
			if len(d.Skins) == 0 {
				return 2
			}
			return 3
		}, func(state int) {
			switch state {
			case 1:
				ui.Column().Key("skin-loading").Style(s.Grow(1), s.Width(s.Fill), s.Gap(8), s.Align(s.Center), s.Justify(s.Center)).Children(func() {
					ui.Spinner().Style(s.Width(16), s.Height(16))
					kit.Label(locales.LoadingAppearance(), kit.Caption)
				})
			case 2:
				kit.EmptyState(kit.Image, locales.NoSkins(), locales.DropASkinFileHere(), nil)
			default:
				ui.GridView(func() []SkinItem {
					if d := data(); d != nil {
						return d.Skins
					}
					return nil
				}, func(skin SkinItem) string { return skin.ID }, func(skin SkinItem, _ ui.ListRow) {
					appearanceSkinTile(skin, actions.SelectSkin)
				}).CellSize(88, kit.H(112, kit.Body)).Style(s.Grow(1), s.Width(s.Fill), s.MinHeight(0), s.Padding(6)).Scrollbars(false)
			}
		})
	})
}

func appearanceSkinTile(skin SkinItem, choose func(string)) {
	tile := ui.ButtonBase().Style(
		s.Direction(s.Vertical), s.Width(s.Fill), s.Height(s.Fill), s.Padding(8, 4), s.Gap(4),
		s.Radius(kit.RadiusM), s.Align(s.Center), s.Justify(s.Center),
	).Label(skin.Name).OnClick(func() {
		if choose != nil {
			choose(skin.ID)
		}
	})
	kit.ListRowBackground(tile, skin.Selected).Children(func() {
		if skin.Preview != nil {
			ui.Image(skin.Preview).Fit(ui.Contain).Style(s.Width(32), s.Height(64))
		}
		color := kit.Text
		if skin.Selected {
			color = kit.AccentText
		}
		kit.Line(skin.Name, kit.Body).Style(s.Width(s.Fill), s.TextAlign(s.Center), s.TextColor(color)).Tooltip(skin.Name)
	})
}

func appearanceCape(data func() *AppearanceData, actions AppearanceActions) {
	capeID, commitCape := bindReader(func() string {
		if d := data(); d != nil {
			return d.CapeID
		}
		return ""
	}, func(v string) {
		if d := data(); d != nil {
			d.CapeID = v
		}
	}, actions.PreviewCape)
	options := func() []kit.SelectOption[string] {
		opts := []kit.SelectOption[string]{{Value: "", Label: locales.HideCape()}}
		d := data()
		if d == nil {
			return opts
		}
		for _, cape := range d.Capes {
			name := cape.Alias
			if name == "" {
				name = cape.ID
			}
			opts = append(opts, kit.SelectOption[string]{Value: cape.ID, Label: name})
		}
		return opts
	}
	label := func() string {
		id := capeID.Get()
		if d := data(); d != nil {
			for _, cape := range d.Capes {
				if cape.ID == id {
					if cape.Alias != "" {
						return cape.Alias
					}
					return cape.ID
				}
			}
		}
		return locales.HideCape()
	}
	ui.Row().Style(s.Width(s.Fill), s.NoShrink(true), s.Gap(8), s.Align(s.Center)).Children(func() {
		kit.Label(locales.Cape(), kit.Body).Style(s.TextColor(kit.Muted), s.NoShrink(true))
		kit.Select(capeID, label, options, 110, 210, commitCape).
			Style(s.Grow(1), s.MinWidth(0)).Label(locales.Cape()).
			Disabled(func() bool { d := data(); return d == nil || d.Busy || d.Loading || !d.Ready })
		kit.Button(locales.Apply(), actions.ApplyCape).Label(locales.ApplyCape()).
			Disabled(func() bool { d := data(); return d == nil || d.Busy || !d.Ready || capeID.Get() == d.ActiveCape })
	})
}
