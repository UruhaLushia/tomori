package kit

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func SegmentedValues[T comparable](value *ui.Signal[T], options []SelectOption[T], change func()) ui.Element {
	indexOf := func(v T) int {
		for i, option := range options {
			if option.Value == v {
				return i
			}
		}
		return 0
	}
	idx := ui.NewSignal(indexOf(value.Peek()))
	labels := make([]string, len(options))
	for i, option := range options {
		labels[i] = option.Label
	}
	ui.Watch(value.Get, func(v, _ T) {
		if want := indexOf(v); idx.Peek() != want {
			idx.Set(want)
		}
	})
	group := Segmented(idx, labels...).Style(s.NoShrink(false), s.Shrink(1), s.MinWidth(0), s.MaxWidth(s.Percent(100)))
	return group.OnChange(func() {
		if i := idx.Peek(); i >= 0 && i < len(options) && value.Peek() != options[i].Value {
			value.Set(options[i].Value)
		}
		if change != nil {
			change()
		}
	})
}

func Segmented(selected *ui.Signal[int], labels ...string) ui.Element {
	parts := ui.SegmentedBase(selected)
	sel := ui.NewSelector(selected)
	track := parts.Group.Style(
		s.Height(ControlH()), s.NoShrink(true), s.Padding(4), s.Gap(4),
		s.Radius(RadiusM), s.Background(InsetColor), s.BorderWidth(0), s.BorderColor(s.Transparent),
	)
	track.Children(func() {
		for i, label := range labels {
			segment := ControlMotion(parts.Segment()).Style(
				s.Height(H(24, Body)), s.NoShrink(true), s.Padding(0, 10), s.Radius(RadiusS),
				s.Align(s.Center), s.Justify(s.Center),
				s.Background(s.Transparent), s.BorderWidth(0), s.BorderColor(s.Transparent),
				s.Hover(s.Background(Hover)),
				s.FocusVisible(s.Background(Hover)),
				s.Checked(s.Background(AccentSoft)),
				ui.Animate(&ui.Transition{Animation: MotionFast, Colors: true, Pose: true, Position: true}),
			)
			segment.Children(func() {
				isSelected := func() bool { return sel.Is(i) }
				Label(label, Body).Style(
					s.TextColor(Text), s.SingleLine(true),
					s.When(isSelected, s.TextColor(AccentText), s.FontWeight(s.Weight(weight(Strong)))),
					ui.Animate(&ui.Transition{Animation: MotionFast, Colors: true}),
				)
			})
		}
	})
	return track
}
