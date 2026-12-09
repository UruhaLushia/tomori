package kit

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

const ScrollbarGutter = 0

const (
	Bleed         = 8
	RowSingle     = 40
	RowDouble     = 48
	FormRowMin    = 52
	ControlSmallH = 28
	TileMinWidth  = 240
	CellMinWidth  = 136
)

const (
	S4  = 4
	S8  = 8
	S12 = 12
	S16 = 16
	S24 = 24
	S32 = 32

	PagePad = S16 // Deprecated: use Pad() for page geometry.
)

func Compact() bool {
	sz := ui.Current().Size().Get()
	return sz.Width < 860 || sz.Height < 620
}

// CompactWidth keeps horizontal responsive layouts stable while a window is
// being resized vertically.
func CompactWidth() bool {
	return ui.Current().Size().Get().Width < 860
}

// Page spacing stays fixed when responsive content changes at a breakpoint.
func Pad() float32 { return S16 }

func Gap() float32 { return Pad() }

func ColGap() float32 { return S16 }

func Page(build func()) ui.Element {
	pad := Pad()
	return ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.MinWidth(0), s.MinHeight(0), s.Padding(pad, pad, 0, pad), s.Gap(Gap())).Children(build)
}

func PageScroll(build func()) ui.Element {
	pad := Pad()
	return ui.ScrollView().Scrollbars(false).Style(s.Grow(1), s.Width(s.Fill)).Children(func() {
		ui.Column().Style(s.Width(s.Fill), s.NoShrink(true), s.Gap(Gap()), s.Padding(pad, pad, pad, pad)).Children(build)
	})
}

func PageHost(title string, scroll bool, build func()) ui.Element {
	if scroll {
		return PageScroll(func() {
			if title != "" {
				PageTitle(title, "", nil)
			}
			build()
		})
	}
	return Page(build)
}

func PageTitle(title, meta string, trailing func()) ui.Element {
	return ui.Row().Style(s.Width(s.Fill), s.Height(H(40, Heading)), s.Gap(8), s.Align(s.Center), s.NoShrink(true)).Children(func() {
		Label(title, Heading)
		if meta != "" {
			Label(meta, Caption)
		}
		ui.Box().Style(s.Grow(1), s.MinWidth(0))
		if trailing != nil {
			trailing()
		}
	})
}

func Section(title string, trailing func()) ui.Element {
	return ui.Row().Style(s.Width(s.Fill), s.Height(H(24, Caption)), s.Align(s.Center)).Children(func() {
		Label(title, SectionText).Style(s.Grow(1))
		if trailing != nil {
			trailing()
		}
	})
}

func Toolbar(build func()) ui.Element {
	return ui.Row().Style(s.Width(s.Fill), s.Wrap(true), s.Gap(8), s.Align(s.Center), s.NoShrink(true)).Children(build)
}

func SearchField(query *ui.Signal[string], label string, loading ...any) *ui.TextInputElement {
	winSize := ui.Current().Size()
	el := SearchInput(query, label, loading...)
	elSize := el.Size()
	width := ui.NewSignal[float32](240)
	ui.Watch(func() float32 {
		taken := elSize.Get().Width
		if taken <= 0 {
			return width.Peek()
		}
		free := winSize.Get().Width - taken
		cur := width.Peek()
		if cur == 240 && free < 0 {
			return 160
		}
		if cur == 160 && free >= 80 {
			return 240
		}
		return cur
	}, func(w, _ float32) {
		width.Set(w)
	})
	el.Style(s.NoShrink(true), s.Width(width))
	return el
}

func Group(title string, fn func()) ui.Element {
	return FormGroup(title, nil, fn)
}

func Card(el ui.Element) ui.Element {
	return LayoutMotion(el.Style(s.Width(s.Fill), s.Radius(RadiusL), s.Background(Surface), s.BorderWidth(1), s.BorderColor(LineSoft)))
}

func SettingRow[S ui.StringValue](label string, hint S, control func()) ui.Element {
	row := LayoutMotion(ui.Row().Key(settingMotionKey(label)).Style(s.Width(s.Fill), s.MinHeight(H(52, Body, Caption)), s.Padding(8, 0), s.Gap(16), s.Align(s.Center)))
	return row.Children(func() {
		ui.Column().Style(s.Grow(1), s.Basis(0), s.MinWidth(W(120))).Children(func() {
			Line(label, Body)
			ui.Show(func() bool { return readString(hint) != "" }, func() {
				Label(hint, Caption).Style(s.MaxLines(2), s.NoWrap(false))
			})
		})
		ui.Row().Style(s.NoShrink(true), s.MaxWidth(s.Percent(70)), s.Wrap(true), s.Gap(8), s.Align(s.Center), s.Justify(s.End)).Children(control)
	})
}

func PageHeader[C ui.StringValue](title string, count C, tabs, actions func()) ui.Element {
	var titleEl, actionsEl ui.Element
	if tabs == nil {
		return ui.Column().Style(s.Width(s.Fill), s.NoShrink(true)).Children(func() {
			ui.Row().Style(s.Width(s.Fill), s.Height(H(40, Heading)), s.Gap(8), s.Align(s.Center)).Children(func() {
				ui.Row().Style(s.Gap(8), s.NoShrink(true), s.Align(s.Center)).Ref(&titleEl).Children(func() {
					if title != "" {
						Label(title, Heading).Style(s.NoShrink(true))
					}
					ui.Show(func() bool { return readString(count) != "" }, func() {
						Label(count, Caption).Style(s.NoShrink(true))
					})
				})
				ui.Spacer()
				if actions != nil {
					ui.Row().Style(s.Gap(8), s.NoShrink(true), s.Align(s.Center)).Ref(&actionsEl).Children(actions)
				}
			})
		})
	}

	winSize := ui.Current().Size()
	inline := ui.NewSignal(true)
	tabsW := ui.NewSignal[float32](0)
	var titleSize, actSize ui.Reader[ui.Size]

	col := ui.Column().Style(s.Width(s.Fill), s.NoShrink(true)).Children(func() {
		ui.Row().Style(s.Width(s.Fill), s.Height(H(40, Heading)), s.Gap(8), s.Align(s.Center)).Children(func() {
			ui.Row().Style(s.Gap(8), s.NoShrink(true), s.Align(s.Center)).Ref(&titleEl).Children(func() {
				if title != "" {
					Label(title, Heading).Style(s.NoShrink(true))
				}
				ui.Show(func() bool { return readString(count) != "" }, func() {
					Label(count, Caption).Style(s.NoShrink(true))
				})
			})
			titleSize = titleEl.Size()
			ui.Show(inline, func() {
				tabsEl := ui.Row().Style(s.NoShrink(true)).Children(tabs)
				sz := tabsEl.Size()
				ui.Watch(func() float32 { return sz.Get().Width }, func(w, _ float32) {
					if w > 0 {
						tabsW.Set(w)
					}
				})
			})
			ui.Spacer()
			if actions != nil {
				ui.Row().Style(s.Gap(8), s.NoShrink(true), s.Align(s.Center)).Ref(&actionsEl).Children(actions)
				actSize = actionsEl.Size()
			}
		})
		ui.Show(func() bool { return !inline.Get() }, func() {
			ui.Row().Style(s.Width(s.Fill), s.Margin(12, 0, 0, 0)).Children(tabs)
		})
	})
	ui.Watch(func() bool {
		tw := tabsW.Get()
		if tw <= 0 {
			return true
		}
		var aw float32
		if actSize != nil {
			aw = actSize.Get().Width
		}
		return tw <= winSize.Get().Width-titleSize.Get().Width-aw-16
	}, func(v, _ bool) {
		inline.Set(v)
	})
	return col
}

func ScrolledEdge(el ui.Element) ui.Element {
	return el.DrawOver(func(p *ui.Painter, r ui.Rect) {
		p.Fill(ui.Rect{X: r.X, Y: r.Y, W: r.W, H: 1}, LineSoft, 0)
	})
}

func SectionHeader(title string, trailing func()) ui.Element {
	return Section(title, trailing)
}

func FormGroup(title string, trailing, rows func()) ui.Element {
	if title == "" {
		panic("kit.FormGroup: a group requires a title")
	}
	return PresenceMotion(ui.Column().Key(groupMotionKey(title)).Style(s.Width(s.Fill), s.NoShrink(true), s.Gap(4))).Children(func() {
		SectionHeader(title, trailing)
		ui.Column().Style(s.Width(s.Fill), s.Padding(0, 16), s.Radius(RadiusM), s.Background(Surface), s.BorderWidth(1), s.BorderColor(LineSoft)).Children(rows)
	})
}

// FormColumn keeps the header and all setting groups on the same centered grid.
func FormColumn(build func()) ui.Element {
	return ui.Column().Style(s.Width(s.Fill), s.MaxWidth(1120), s.AlignSelf(s.Center), s.MinWidth(0), s.MinHeight(0)).Children(build)
}

func Field(label string, control func()) ui.Element {
	return ui.Column().Style(s.Width(s.Fill), s.NoShrink(true), s.Gap(4)).Children(func() {
		Label(label, SectionText)
		control()
	})
}

func FormRow[S ui.StringValue](label string, hint S, control func()) ui.Element {
	return SettingRow(label, hint, control)
}

func FormWideRow(label, value string, body func()) ui.Element {
	return LayoutMotion(ui.Column().Key(settingMotionKey(label)).Style(s.Width(s.Fill), s.Padding(12, 0), s.Gap(8))).Children(func() {
		if label != "" {
			ui.Row().Style(s.Width(s.Fill), s.Gap(8), s.Align(s.Center)).Children(func() {
				Line(label, Body).Style(s.Grow(1))
				if value != "" {
					Label(value, Caption).Style(s.SingleLine(true), s.NoShrink(true))
				}
			})
		}
		body()
	})
}

func FormValueRow(label, value string, action func()) ui.Element {
	return FormRow(label, "", func() {
		Line(MiddleEllipsis(value, 54), BodyMuted).Style(s.MaxWidth(W(420)), s.Shrink(1)).Tooltip(value).Selectable()
		if action != nil {
			action()
		}
	})
}

func BackBar(parent string, onBack func(), trailing func()) ui.Element {
	return ui.Row().Style(s.Width(s.Fill), s.Height(ControlH()), s.NoShrink(true), s.Gap(8), s.Align(s.Center)).Children(func() {
		BackButton(parent, onBack).Style(s.Margin(0, 0, 0, -8)).AutoFocus()
		ui.Spacer()
		if trailing != nil {
			trailing()
		}
	})
}

func MiddleEllipsis(value string, limit int) string {
	runes := []rune(value)
	if len(runes) <= limit {
		return value
	}
	left := (limit - 1) / 2
	return string(runes[:left]) + "…" + string(runes[len(runes)-(limit-left-1):])
}

func DetailRow(label, value string, control func()) ui.Element {
	return ui.Row().Style(s.Width(s.Fill), s.Padding(10, 2), s.Gap(12), s.Align(s.Center)).Children(func() {
		Line(label, Caption).Style(s.NoShrink(true))
		Label(value, Caption).Style(s.Grow(1), s.MinWidth(0), s.MaxLines(2), s.NoWrap(false)).Selectable()
		if control != nil {
			control()
		}
	})
}

func Divider() ui.Element {
	return ui.Divider()
}

func Scroll(fn func()) ui.Element {
	pad := Pad()
	return ui.ScrollView().Scrollbars(false).Style(s.Grow(1), s.Width(s.Fill)).Children(func() {
		ui.Column().Style(s.Width(s.Fill), s.NoShrink(true), s.Gap(S24), s.Padding(0, ScrollbarGutter, pad, 0)).Children(fn)
	})
}

func ErrorText[V ui.StringValue](text V) ui.Element {
	return FoldMotion(Label(text, Caption).Key(motionStateKey("error")).Style(s.TextColor(Red), s.MaxLines(3), s.NoWrap(false))).ContentTransition(ValueMotion)
}
