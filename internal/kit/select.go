package kit

import (
	"reflect"
	"strings"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

type SelectOption[T comparable] struct {
	Value    T
	Label    string
	Detail   string
	Disabled bool
	Hint     string
}

func readString[V ui.StringValue](v V) string {
	switch x := any(v).(type) {
	case string:
		return x
	case func() string:
		return x()
	case *ui.Signal[string]:
		return x.Get()
	case *ui.Memo[string]:
		return x.Get()
	case *ui.Async[string]:
		return x.Get()
	default:
		return reflect.ValueOf(v).String()
	}
}

func readList[T any, O ui.ListValue[T]](v O) []T {
	switch x := any(v).(type) {
	case []T:
		return x
	case func() []T:
		return x()
	case *ui.Signal[[]T]:
		return x.Get()
	case *ui.Memo[[]T]:
		return x.Get()
	case *ui.Async[[]T]:
		return x.Get()
	default:
		return nil
	}
}

func PopupPanel(panel ui.Element, width float32, _ ...ui.Element) ui.Element {
	size := ui.Current().Size()
	return PopupMotion(panel).Style(
		s.Width(max(W(160), min(W(320), width))),
		s.MaxHeight(func() s.Length { return s.Px(min(360, max(0, size.Get().Height-16))) }),
		s.Padding(4),
		s.Radius(RadiusL),
		s.Background(Surface),
		s.BorderWidth(1),
		s.BorderColor(LineColor),
		s.Shadow(s.BoxShadow{X: 0, Y: 8, Blur: 24, Color: Shadow}),
	)
}

func MenuItem(el ui.Element, label string, tones ...Tone) ui.Element {
	color := Text
	if len(tones) > 0 && tones[0] == DangerTone {
		color = Red
	}
	return el.Role(ui.RoleMenuItem).Label(label).FocusRing(false).Style(
		s.Width(s.Fill),
		s.Height(ControlH()),
		s.Padding(0, 8),
		s.Radius(RadiusM),
		s.Justify(s.Start),
		s.Align(s.Center),
		s.Background(s.Transparent),
		s.Hover(s.Background(Hover)),
		s.Focused(s.Background(Hover)),
		s.FocusVisible(s.Background(Hover)),
		s.Pressed(s.Background(Press)),
	).Children(func() { Line(label, Body).Style(s.TextColor(color)) })
}

func Select[T comparable, O ui.ListValue[SelectOption[T]], L ui.StringValue](value *ui.Signal[T], label L, options O, width, popupWidth float32, change func()) ui.Element {
	return selectControl(value, label, options, W(max(160, min(200, width))), popupWidth, false, change)
}

func FilterSelect[T comparable, O ui.ListValue[SelectOption[T]], L ui.StringValue](value *ui.Signal[T], label L, options O, popupWidth float32, change func()) ui.Element {
	return selectControl(value, label, options, 0, popupWidth, func() bool {
		lbl := readString(label)
		return strings.Contains(lbl, "跟随") || strings.Contains(lbl, "Follow")
	}, change)
}

func FilterPopover[L ui.StringValue, D ui.BoolValue](label L, derived D, open *ui.Signal[bool], height float32, build func()) ui.Element {
	isDerived := func() bool { return readBool(derived) }
	trigger := ui.ButtonBase().Style(
		s.Height(ControlH()), s.NoShrink(true), s.Padding(0, 8, 0, 10), s.Gap(8), s.Radius(RadiusS), s.Align(s.Center),
		s.Background(Surface), s.BorderWidth(1), s.BorderColor(LineColor),
		s.When(isDerived, s.Background(AccentSoft), s.BorderWidth(0), s.BorderColor(s.Transparent)),
		s.Hover(s.Background(Hover)),
		s.Pressed(s.Background(Press)),
		s.When(open, s.Background(Press), s.Hover(s.Background(Press))),
		ui.Animate(&ui.Transition{Animation: MotionFast, Colors: true}),
	).Role(ui.RoleMenuButton).OnClick(func() { open.Set(!open.Peek()) })

	trigger.Tooltip(func() string {
		lbl := readString(label)
		if middleFit(lbl, W(200)) != lbl {
			return lbl
		}
		return ""
	})

	trigger.Children(func() {
		Line(func() string { return middleFit(readString(label), W(200)) }, Body).Style(
			s.SingleLine(true), s.NoShrink(true),
			s.TextColor(Text),
			s.When(isDerived, s.TextColor(AccentText)),
		)
		ui.Icon(ChevronDown).Style(
			s.FontSize(IconPx(12)),
			s.TextColor(Text),
			s.When(isDerived, s.TextColor(AccentText)),
			s.When(open, s.Rotate(180)),
			ui.Animate(&ui.Transition{Animation: MotionFast, Pose: true, Colors: true}),
		)
	})

	ui.PopoverBase(trigger, open, func(panel ui.Element) {
		placePopup(panel, trigger, W(280), height)
		panel.Children(build)
	}, ui.Placement{Offset: 4, EdgeMargin: 8})
	return trigger
}

func SelectBase[T comparable](value *ui.Signal[T]) *ui.SelectParts[T] {
	return ui.SelectBase(value)
}

func fitSelectLabel(lbl string, width float32, triggerSize ui.Reader[ui.Size], winSize ui.Reader[ui.Size]) (prefix, text, shown string, droppedPrefix bool) {
	prefix, text, found := strings.Cut(lbl, " · ")
	if !found {
		text, prefix = lbl, ""
	}
	var prefixWidth float32
	if prefix != "" {
		prefixWidth = measuredText(prefix+" · ") + 1
	}
	maxValue := W(200)
	own := triggerSize.Get().Width
	available := own
	if own == 0 {
		available = winSize.Get().Width - 2*Pad()
	}
	if width > 0 {
		available = width
	} else {
		// Keep enough room for the current label so switching back to a longer one
		// can expand the trigger again.
		available = max(available, min(maxValue+36, measuredText(text)+prefixWidth+36))
	}
	if prefix != "" && min(maxValue, measuredText(text))+prefixWidth+36 > available {
		prefix, prefixWidth, droppedPrefix = "", 0, true
	}
	maxValue = max(16, min(maxValue, available-prefixWidth-36))
	shown = middleFit(text, maxValue)
	return prefix, text, shown, droppedPrefix
}

func selectControl[T comparable, O ui.ListValue[SelectOption[T]], L ui.StringValue, D ui.BoolValue](value *ui.Signal[T], label L, options O, width, _ float32, derived D, change func()) ui.Element {
	c := ui.Current()
	parts := ui.SelectBase(value)
	trigger := parts.Trigger
	triggerSize := trigger.Size()
	winSize := c.Size()
	isDerived := func() bool { return readBool(derived) }

	trigger.Style(
		s.Height(ControlH()), s.NoShrink(true), s.Padding(0, 8, 0, 10), s.Gap(8), s.Radius(RadiusS), s.Align(s.Center),
		s.When(width > 0, s.Width(width)),
		s.Background(Surface), s.BorderWidth(1), s.BorderColor(LineColor),
		s.When(isDerived, s.Background(AccentSoft), s.BorderWidth(0), s.BorderColor(s.Transparent)),
		s.Hover(s.Background(Hover)),
		s.FocusVisible(s.Background(Hover)),
		s.Pressed(s.Background(Press)),
		ui.Animate(&ui.Transition{Animation: MotionFast, Colors: true}),
	).Label(label).Tooltip(func() string {
		lbl := readString(label)
		_, _, _, droppedPrefix := fitSelectLabel(lbl, width, triggerSize, winSize)
		if droppedPrefix {
			return lbl
		}
		return ""
	})
	if change != nil {
		trigger.OnChange(change)
	}

	trigger.Children(func() {
		ui.Spans(func() []ui.Span {
			lbl := readString(label)
			prefix, _, shown, _ := fitSelectLabel(lbl, width, triggerSize, winSize)
			ink := Text
			if isDerived() {
				ink = AccentText
			}
			spans := make([]ui.Span, 0, 2)
			if prefix != "" {
				color := Muted
				if isDerived() {
					color = AccentText.Alpha(.7)
				}
				spans = append(spans, ui.Span{Text: prefix + " · ", Style: s.TextColor(color)})
			}
			spans = append(spans, ui.Span{Text: shown, Style: s.TextColor(ink)})
			return spans
		}).Style(
			s.FontSize(FontPx(Body)),
			s.FontWeight(s.Weight(weight(Body))),
			s.FixedLineHeight(LinePx(Body)),
			s.SingleLine(true),
			s.MinWidth(0),
			s.When(width > 0, s.Grow(1)),
			s.When(width <= 0, s.NoShrink(true)),
		).Tooltip(func() string {
			lbl := readString(label)
			_, text, shown, _ := fitSelectLabel(lbl, width, triggerSize, winSize)
			if shown != text {
				return text
			}
			return ""
		})
		ui.Icon(ChevronDown).Style(
			s.FontSize(IconPx(12)), s.NoShrink(true), s.TextColor(Text),
			s.When(isDerived, s.TextColor(AccentText)),
			s.When(parts.Open, s.Rotate(180)),
			ui.Animate(&ui.Transition{Animation: MotionFast, Pose: true, Colors: true}),
		)
	})

	parts.Popup(func(panel ui.Element) {
		metrics := ui.NewMemo(func() struct{ width, height float32 } {
			opts := readList[SelectOption[T]](options)
			longest := W(160)
			hasDetail := false
			for _, option := range opts {
				longest = max(longest, measuredText(option.Label)+measuredText(option.Detail)+48)
				if option.Detail != "" {
					hasDetail = true
				}
			}
			h := float32(len(opts)*int(ControlH()) + 8)
			if hasDetail {
				h += 9
			}
			return struct{ width, height float32 }{
				width:  max(longest, trigger.Bounds().W),
				height: h,
			}
		})
		PopupPanel(panel, 0, trigger).Style(
			s.MinWidth(0),
			s.Width(func() s.Length { return s.Px(max(W(160), min(W(320), metrics.Get().width))) }),
			s.MaxWidth(func() s.Length {
				w := winSize.Get().Width
				return s.Px(min(max(W(160), metrics.Get().width), min(W(320), max(0, w-16))))
			}),
			s.Height(func() s.Length {
				h := winSize.Get().Height
				return s.Px(min(metrics.Get().height, max(0, min(360, h-16))))
			}),
			s.MaxHeight(func() s.Length {
				h := winSize.Get().Height
				return s.Px(max(0, min(360, h-16)))
			}),
		)
		ui.ScrollView().Scrollbars(false).Style(s.Width(s.Fill), s.Height(s.Fill), s.MinHeight(0), s.Background(Surface)).Children(func() {
			ui.Column().Style(s.Width(s.Fill), s.Background(Surface)).Children(func() {
				ui.For(options, func(o SelectOption[T]) T { return o.Value }, func(option SelectOption[T]) {
					ui.Column().Style(s.Width(s.Fill)).Children(func() {
						ui.Show(func() bool {
							opts := readList[SelectOption[T]](options)
							return len(opts) > 1 && opts[0].Detail != "" && option.Value == opts[1].Value
						}, func() {
							Divider().Style(s.Margin(4, 8))
						})
						selected := func() bool { return value.Get() == option.Value }
						item := parts.Item(option.Value).Disabled(option.Disabled).FocusRing(false).Style(
							s.Height(ControlH()), s.Width(s.Fill), s.Padding(0, 8), s.Gap(8), s.Radius(RadiusM), s.Align(s.Center),
							s.Background(Surface),
							s.Hover(s.Background(Hover)),
							s.Focused(s.Background(Hover)),
							s.Checked(s.Background(AccentSoft)),
						).Label(option.Label)
						if option.Hint != "" {
							item.Tooltip(option.Hint)
						}
						item.Children(func() {
							line := Line(option.Label, Body).Style(
								s.Grow(1),
								s.TextColor(Text),
								s.When(selected, s.TextColor(AccentText), s.FontWeight(s.Weight(weight(Strong)))),
							)
							if measuredText(option.Label)+48 > W(320) {
								line.Tooltip(option.Label)
							}
							if option.Detail != "" {
								Line(option.Detail, Caption).Style(s.MaxWidth(W(120)))
							}
							ui.Show(selected, func() {
								ui.Icon(Check).Style(s.FontSize(IconPx(16)), s.TextColor(AccentText))
							}, func() {
								ui.Box().Style(s.Width(16), s.Height(16))
							})
						})
					})
				})
			})
		})
	}, ui.Placement{Offset: 4, EdgeMargin: 8})
	return trigger
}

func measuredText(text string) float32 {
	return ui.ShapeText(text, s.Of(s.FontSize(FontPx(Body)), s.FontWeight(s.Weight(weight(Body)))), 0).Width
}

func middleFit(text string, width float32) string {
	if measuredText(text) <= width {
		return text
	}
	runes := []rune(text)
	lo, hi := 1, len(runes)
	for lo < hi {
		mid := (lo + hi + 1) / 2
		if measuredText(MiddleEllipsis(text, mid)) <= width {
			lo = mid
		} else {
			hi = mid - 1
		}
	}
	return MiddleEllipsis(text, lo)
}

func placePopup(panel, anchor ui.Element, width, contentHeight float32) {
	size := ui.Current().Size()
	PopupPanel(panel, width, anchor).Style(
		s.MinWidth(0),
		s.MaxWidth(func() s.Length {
			w := size.Get().Width
			return s.Px(min(max(W(160), width), min(W(320), max(0, w-16))))
		}),
		s.Height(func() s.Length {
			h := size.Get().Height
			return s.Px(min(contentHeight, max(0, min(360, h-16))))
		}),
		s.MaxHeight(func() s.Length {
			h := size.Get().Height
			return s.Px(max(0, min(360, h-16)))
		}),
	)
}
