package kit

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

var (
	rowSelectedStyle = s.Of(
		s.Background(AccentSoft),
		s.Hover(s.Background(AccentSoft)),
		s.FocusVisible(s.Background(AccentSoft)),
		s.Pressed(s.Background(AccentSoft)),
	)
	listRowHoverStyle = s.Of(
		s.Background(s.Transparent),
		s.Hover(s.Background(Hover)),
		s.FocusVisible(s.Background(Hover)),
		s.Pressed(s.Background(Press)),
		ui.Animate(&ui.Transition{Animation: MotionFast, Position: true, Colors: true}),
	)
)

func Inset(el ui.Element) ui.Element {
	return el.Style(s.Radius(RadiusM), s.Background(InsetColor), s.Overflow(s.Clip))
}

func Floating(el ui.Element) ui.Element {
	return Card(el).Style(s.Shadow(s.BoxShadow{X: 0, Y: 4, Blur: 14, Spread: 0, Color: Shadow}))
}

func RowButton[V ui.StringValue, B ui.BoolValue](label V, selected B, onClick func()) ui.Element {
	el := ui.ButtonBase().Style(
		s.Width(s.Fill), s.Radius(RadiusS), s.Align(s.Center), s.Justify(s.Start),
		listRowHoverStyle, whenCond(selected, rowSelectedStyle),
	).OnClick(onClick).Label(label)
	return el
}

func IconBadge(icon *ui.SVG, size float32, colors ...s.Color) ui.Element {
	radius, fontSize := RadiusS, float32(16)
	if size > 32 {
		radius, fontSize = RadiusM, 20
	}
	color := Muted
	if len(colors) > 0 {
		color = colors[0]
	}
	return ui.Box().Style(s.Width(size), s.Height(size), s.NoShrink(true), s.Radius(radius), s.Align(s.Center), s.Justify(s.Center), s.Background(InsetColor)).Children(func() {
		ui.Icon(icon).Style(s.FontSize(IconPx(fontSize)), s.TextColor(color))
	})
}

func Thumb[V ui.StringValue](label V, size float32, onClick func()) ui.Element {
	el := ui.ButtonBase().Style(s.Width(size), s.Height(size), s.NoShrink(true), s.Radius(RadiusM), s.Overflow(s.Clip)).OnClick(onClick).Label(label)
	return CardMotion(el)
}

// StatBlock is the compact, icon-free statistic used by the instance overview.
// It intentionally has no fixed height: the token padding and text line heights
// determine the block size while keeping all four blocks aligned.
func StatBlock[L, V ui.StringValue](label L, value V, onClick func()) ui.Element {
	el := ui.ButtonBase().Style(
		s.Direction(s.Vertical), s.Align(s.Start), s.Grow(1), s.Basis(W(80)), s.MinWidth(W(80)), s.NoShrink(true),
		s.Padding(12), s.Gap(4), s.Radius(RadiusM), s.Background(InsetColor),
		s.Hover(s.Background(Hover)), s.FocusVisible(s.Background(Hover)),
	).OnClick(onClick).Label(label)
	return LayoutMotion(el).Children(func() {
		Line(label, Caption)
		Line(value, Strong).Style(s.TextColor(Text)).ContentTransition(NumberMotion)
	})
}

func Property[L, V ui.StringValue](label L, value V) ui.Element {
	return ui.Row().Style(s.Width(s.Fill), scaledHeight(32, Body), s.Gap(12), s.Align(s.Center)).Children(func() {
		Line(label, Caption).Style(s.Width(W(72)), s.NoShrink(true))
		Label(func() string { return MiddleEllipsis(ReadString(value), 48) }, Body).Style(s.Grow(1), s.Basis(0), s.MinWidth(0)).Selectable().Tooltip(value)
	})
}

func EmptyState(icon *ui.SVG, title, hint string, actions func()) ui.Element {
	return PresenceMotion(ui.Column().Key(motionStateKey("empty")).Style(s.Grow(1), s.Width(s.Fill), s.Align(s.Center), s.Justify(s.Center))).Children(func() {
		if icon != nil {
			IconBadge(icon, 40).Style(s.Margin(0, 0, 12, 0))
		}
		Label(title, Strong)
		if hint != "" {
			Label(hint, Caption).Style(s.Margin(4, 0, 0, 0), s.MaxWidth(W(320)), s.Wrap(true), s.TextAlign(s.Center))
		}
		if actions != nil {
			ui.Row().Style(s.Margin(16, 0, 0, 0), s.Gap(8)).Children(actions)
		}
	})
}

func Loading() ui.Element {
	return PresenceMotion(ui.Box().Key(motionStateKey("loading")).Style(s.Grow(1), s.Width(s.Fill), s.Align(s.Center), s.Justify(s.Center))).Children(func() { ui.Spinner().Style(s.Width(16), s.Height(16)) })
}

func LogLevel(level string, color s.Color) ui.Element {
	return Line(level, Mono).Style(s.FontWeight(s.Weight(weight(Strong))), s.TextColor(color))
}

func ListRowBackground[B ui.BoolValue](el ui.Element, selected B) ui.Element {
	return el.Style(listRowHoverStyle, whenCond(selected, rowSelectedStyle))
}

func StatusDot(color s.Color) ui.Element {
	return ui.Box().Style(
		s.Width(8), s.Height(8), s.Radius(RadiusFull), s.Background(color),
		ui.Animate(&ui.Transition{Animation: MotionFast, Colors: true}),
	)
}

func MetaLine(parts ...string) string {
	result := ""
	for _, part := range parts {
		if part == "" {
			continue
		}
		if result != "" {
			result += " · "
		}
		result += part
	}
	return result
}
