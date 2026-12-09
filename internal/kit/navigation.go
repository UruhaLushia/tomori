package kit

import (
	"reflect"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

var (
	selectAnim        = MotionMove
	topNavSelectAnim  = MotionFast
	sidebarSelectAnim = MotionInOut
	sidebarRailAnim   = MotionNavRail
)

func Tabs(selected *ui.Signal[int], labels []string, change func()) ui.Element {
	tabs := ui.TabsBase(selected)
	sel := ui.NewSelector(selected)
	return tabs.List.Style(s.Wrap(true), s.Gap(4)).OnChange(change).Children(func() {
		for i, label := range labels {
			tab := tabs.Tab().Style(
				s.Height(TabH()), s.NoShrink(true), s.Padding(0, 8), s.Radius(RadiusS),
				s.Background(s.Transparent), s.TextColor(Muted),
				s.Hover(s.TextColor(Text)),
				s.Checked(s.Background(AccentSoft), s.TextColor(AccentText)),
				ui.Animate(&ui.Transition{Animation: selectAnim, Colors: true}),
			)
			tab.Children(func() {
				Label(label, Body).Style(
					s.SingleLine(true), s.NoShrink(true),
					s.When(func() bool { return sel.Is(i) }, s.FontWeight(s.Weight(weight(Strong)))),
				).ContentTransition(ValueMotion)
			})
		}
	})
}

func NavRow[B ui.BoolValue](icon *ui.SVG, label string, selected B, onClick func()) ui.Element {
	el := RowButton(label, selected, onClick).Style(s.Height(ControlH()), s.Padding(0, 8), s.Gap(8), s.Radius(RadiusS))
	return el.Children(func() {
		if icon != nil {
			ui.Icon(icon).Style(
				s.FontSize(IconPx(16)), s.TextColor(Muted),
				whenCond(selected, s.TextColor(AccentText)),
				ui.Animate(&ui.Transition{Animation: sidebarSelectAnim, Colors: true}),
			)
		}
		Line(label, Body).Style(
			s.Grow(1), s.TextColor(Text),
			whenCond(selected, s.TextColor(AccentText), s.FontWeight(s.Weight(weight(Strong)))),
			ui.Animate(&ui.Transition{Animation: sidebarSelectAnim, Colors: true}),
		)
	})
}

func NavSubRow[B ui.BoolValue](label string, selected B, onClick func()) ui.Element {
	return RowButton(label, false, onClick).Style(s.Height(TabH()), s.Padding(0, 8), s.Radius(RadiusS)).Children(func() {
		Label(label, Body).Style(
			s.SingleLine(true), s.NoShrink(true), s.TextColor(Muted),
			whenCond(selected, s.TextColor(AccentText), s.FontWeight(s.Weight(weight(Strong)))),
			ui.Animate(&ui.Transition{Animation: sidebarSelectAnim, Colors: true}),
		)
	})
}

func intReader[I interface {
	~int | func() int | *ui.Signal[int] | *ui.Memo[int]
}](v I) (func() int, bool) {
	switch x := any(v).(type) {
	case int:
		return func() int { return x }, false
	case func() int:
		return x, true
	case *ui.Signal[int]:
		return x.Get, true
	case *ui.Memo[int]:
		return x.Get, true
	default:
		n := int(reflect.ValueOf(v).Int())
		return func() int { return n }, false
	}
}

// NavSubGroup owns the continuous rail so its selected segment moves between
// rows without recreating or fading it (L-SHELL-4).
func NavSubGroup[I interface {
	~int | func() int | *ui.Signal[int] | *ui.Memo[int]
}](selected I, rows func()) ui.Element {
	get, reactive := intReader(selected)
	return ui.Column().Style(s.Width(s.Fill), s.Gap(4), s.Padding(0, 0, 0, 24)).Children(func() {
		ui.Box().Style(s.Position(s.Absolute), s.Left(16), s.Top(2), s.Bottom(2), s.Width(1), s.Background(LineColor)).PassThrough(true)
		railStyle := s.Of(s.Position(s.Absolute), s.Left(15.5), s.Top(0), s.Width(2), s.Height(16), s.Radius(RadiusFull), s.Background(Accent))
		if !reactive {
			if n := get(); n >= 0 {
				ui.Box().Key("sub-selection").Style(
					railStyle,
					s.Y(float32(n)*(TabH()+4)+(TabH()-16)/2),
					ui.Animate(&ui.Transition{Animation: LayoutAnimation(sidebarRailAnim), Pose: true}),
				).PassThrough(true)
			}
		} else {
			ui.Show(func() bool { return get() >= 0 }, func() {
				ui.Box().Key("sub-selection").Style(
					railStyle,
					s.Y(func() float32 { return float32(max(0, get()))*(TabH()+4) + (TabH()-16)/2 }),
					ui.Animate(&ui.Transition{Animation: sidebarRailAnim, Pose: true}),
				).PassThrough(true)
			})
		}
		rows()
	})
}

func SideHeading[V ui.StringValue](label V) ui.Element {
	return Label(label, SectionText).Style(s.Padding(8, 8, 4, 8), s.TextColor(Muted))
}

func NavPill[B ui.BoolValue](icon *ui.SVG, label string, selected B, onClick func()) ui.Element {
	if icon == nil {
		return NavTab(label, selected, onClick)
	}
	return ui.ButtonBase().Style(
		s.Height(TabH()), s.Gap(8), s.Padding(0, 8), s.Radius(RadiusS), s.Align(s.Center),
		s.Background(s.Transparent), s.TextColor(Muted),
		s.Hover(s.Background(Hover)),
		s.FocusVisible(s.Background(Hover)),
		whenCond(selected, s.TextColor(AccentText), s.Hover(), s.FocusVisible()),
		ui.Animate(&ui.Transition{Animation: topNavSelectAnim, Colors: true}),
	).OnClick(onClick).Label(label).Children(func() {
		ui.Show(selected, func() {
			ui.Box().Key("top-nav-selection").Style(
				s.Position(s.Absolute), s.Width(s.Fill), s.Height(s.Fill), s.Radius(RadiusS), s.Background(AccentSoft),
				ui.Animate(&ui.Transition{Animation: MotionNavRail, Position: true, Size: true, Colors: true, Match: "top-nav-selection"}),
			).PassThrough(true)
		})
		ui.Icon(icon).Style(s.FontSize(IconPx(16)))
		Label(label, Body).Style(
			s.SingleLine(true), s.NoShrink(true),
			whenCond(selected, s.FontWeight(s.Weight(weight(Strong)))),
		)
	})
}

func NavTab[B ui.BoolValue](label string, selected B, onClick func()) ui.Element {
	return ui.ButtonBase().Style(
		s.Height(TabH()), s.Padding(0, 8), s.Radius(RadiusS), s.Align(s.Center),
		s.Background(s.Transparent), s.TextColor(Muted),
		s.Hover(s.Background(Hover)),
		s.FocusVisible(s.Background(Hover)),
		whenCond(selected, s.Background(AccentSoft), s.TextColor(AccentText), s.Hover(), s.FocusVisible()),
		ui.Animate(&ui.Transition{Animation: topNavSelectAnim, Colors: true}),
	).OnClick(onClick).Label(label).Children(func() {
		Label(label, Body).Style(
			s.SingleLine(true), s.NoShrink(true),
			whenCond(selected, s.FontWeight(s.Weight(weight(Strong)))),
		)
	})
}

func IconTab[B ui.BoolValue](icon *ui.SVG, label string, selected B, onClick func()) ui.Element {
	return ui.ButtonBase().Style(
		s.Height(TabH()), s.Padding(0, 10, 0, 8), s.Gap(6), s.Radius(RadiusS), s.Align(s.Center),
		s.Background(s.Transparent), s.TextColor(Muted),
		s.Hover(s.Background(Hover), s.TextColor(Text)),
		s.FocusVisible(s.Background(Hover)),
		whenCond(selected, s.Background(AccentSoft), s.TextColor(AccentText), s.Hover(), s.FocusVisible()),
		ui.Animate(&ui.Transition{Animation: topNavSelectAnim, Colors: true}),
	).OnClick(onClick).Label(label).Children(func() {
		ui.Icon(icon).Style(s.FontSize(IconPx(14)))
		Label(label, Body).Style(
			s.SingleLine(true), s.NoShrink(true),
			whenCond(selected, s.FontWeight(s.Weight(weight(Strong)))),
		)
	})
}
