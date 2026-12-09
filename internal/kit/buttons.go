package kit

import (
	"reflect"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// boolReader returns a getter for v and whether v is reactive.
func boolReader[B ui.BoolValue](v B) (func() bool, bool) {
	switch x := any(v).(type) {
	case bool:
		return func() bool { return x }, false
	case func() bool:
		return x, true
	case *ui.Signal[bool]:
		return x.Get, true
	case *ui.Memo[bool]:
		return x.Get, true
	case *ui.Async[bool]:
		return x.Get, true
	default:
		b := reflect.ValueOf(v).Bool()
		return func() bool { return b }, false
	}
}

// whenCond bridges ui.BoolValue to style.When.
func whenCond[B ui.BoolValue](v B, attrs ...s.Attr) s.Attr {
	switch x := any(v).(type) {
	case bool:
		return s.When(x, attrs...)
	case func() bool:
		return s.When(x, attrs...)
	case *ui.Signal[bool]:
		return s.When(x, attrs...)
	case *ui.Memo[bool]:
		return s.When(x, attrs...)
	case *ui.Async[bool]:
		return s.When(x.Get, attrs...)
	default:
		return s.When(reflect.ValueOf(v).Bool(), attrs...)
	}
}

func IconButton[B ui.BoolValue](icon *ui.SVG, active B, onClick func()) ui.Element {
	return iconButton(icon, active, onClick, s.Attr{})
}

func SideNavIconButton[B ui.BoolValue](icon *ui.SVG, active B, onClick func()) ui.Element {
	return iconButton(icon, active, onClick, ui.Animate(&ui.Transition{Animation: MotionInOut, Colors: true, Position: true, Pose: true}))
}

func iconButton[B ui.BoolValue](icon *ui.SVG, active B, onClick func(), anim s.Attr) ui.Element {
	return ControlMotion(ui.ButtonBase()).Style(
		s.Size(32, 32), s.NoShrink(true), s.Radius(RadiusS), s.Align(s.Center), s.Justify(s.Center),
		s.Background(s.Transparent), s.TextColor(Muted),
		s.Hover(s.Background(Hover), s.TextColor(Text)),
		whenCond(active, s.Background(AccentSoft), s.TextColor(AccentText), s.Hover()),
		anim,
	).OnClick(onClick).Children(func() {
		ui.Icon(icon).Style(s.FontSize(IconPx(16))).ContentTransition(ImageMotion)
	})
}

func WindowButton(icon *ui.SVG, danger bool, onClick func()) ui.Element {
	hover := s.Hover(s.Background(Hover))
	if danger {
		hover = s.Hover(s.Background(Red), s.TextColor(accentInk(Red)))
	}
	return ui.ButtonBase().Style(
		s.Size(28, 28), s.NoShrink(true), s.Radius(RadiusS), s.Align(s.Center), s.Justify(s.Center),
		s.Background(s.Transparent), s.TextColor(Muted),
		hover,
		ui.Animate(&ui.Transition{Animation: MotionFast, Colors: true}),
	).OnClick(onClick).Children(func() {
		ui.Icon(icon).Style(s.FontSize(IconPx(16)))
	})
}

func Button[V ui.StringValue](label V, onClick func()) ui.Element {
	return labelButton(label, false, onClick)
}

func Primary[V ui.StringValue](label V, onClick func()) ui.Element {
	return labelButton(label, true, onClick)
}

func Danger[V ui.StringValue](label V, onClick func()) ui.Element {
	return ControlMotion(ui.ButtonBase()).Style(
		s.Height(ControlH()), s.Padding(0, 12), s.Radius(RadiusS), s.NoShrink(true), s.Align(s.Center), s.Justify(s.Center),
		s.Background(RedSoft),
		s.Hover(s.Background(Hover)),
		s.FocusVisible(s.Background(Hover)),
		s.Pressed(s.Background(Press)),
	).OnClick(onClick).Label(label).Children(func() {
		Label(label, Strong).Style(s.TextColor(Red), s.SingleLine(true), s.NoShrink(true))
	})
}

func labelButton[V ui.StringValue](label V, primary bool, onClick func()) ui.Element {
	st := Body
	if primary {
		st = Strong
	}
	return buttonFace(ui.ButtonBase(), primary, false).Style(s.NoShrink(true), s.Justify(s.Center)).Label(label).OnClick(onClick).Children(func() {
		Label(label, st).Style(s.SingleLine(true), s.NoShrink(true)).ContentTransition(ValueMotion)
	})
}

func TextButton[V ui.StringValue](label V, onClick func()) ui.Element {
	return ControlMotion(ui.ButtonBase()).Style(
		s.NoShrink(true), s.Height(TabH()), s.Padding(0, 8), s.Radius(RadiusS),
		s.TextColor(Muted),
		s.Hover(s.TextColor(AccentText)),
		s.Pressed(s.TextColor(AccentText)),
	).OnClick(onClick).Children(func() {
		Label(label, Body).Style(s.SingleLine(true)).ContentTransition(ValueMotion)
	})
}

func BackButton[V ui.StringValue](label V, onClick func()) ui.Element {
	return ControlMotion(ui.ButtonBase()).Style(
		s.NoShrink(true), s.Height(ControlH()), s.Padding(0, 8), s.Gap(8), s.Radius(RadiusS), s.Align(s.Center),
		s.Background(s.Transparent), s.TextColor(Text),
		s.Hover(s.Background(Hover)),
		s.Pressed(s.Background(Hover)),
	).Label(label).OnClick(onClick).Children(func() {
		ui.Icon(ArrowLeft).Style(s.FontSize(IconPx(16)), s.TextColor(Text))
		Label(label, Body).Style(s.TextColor(Text), s.SingleLine(true))
	})
}

func Ghost[V ui.StringValue](label V, onClick func()) ui.Element {
	return ControlMotion(ui.ButtonBase()).Style(
		s.NoShrink(true), s.Height(ControlH()), s.Padding(0, 8), s.Radius(RadiusS),
		s.Background(s.Transparent),
		s.Hover(s.Background(Hover)),
		s.Pressed(s.Background(Hover)),
	).OnClick(onClick).Label(label).Children(func() {
		Label(label, Body).Style(s.SingleLine(true), s.NoShrink(true)).ContentTransition(ValueMotion)
	})
}

func IconLabel[V ui.StringValue](icon *ui.SVG, label V, onClick func()) ui.Element {
	return buttonFace(ui.ButtonBase(), false, false).Style(s.NoShrink(true)).OnClick(onClick).Label(label).Children(func() {
		ui.Icon(icon).Style(s.FontSize(IconPx(16)))
		Label(label, Body)
	})
}

func HeroButton[V ui.StringValue](label V, onClick func()) ui.Element {
	return ControlMotion(ui.ButtonBase()).Style(
		s.NoShrink(true), s.Height(H(40, Strong)), s.Padding(0, 12), s.Gap(8), s.Radius(RadiusM), s.TextColor(AccentInk),
		s.Background(Accent),
		s.Hover(s.Background(AccentHi)),
	).OnClick(onClick).Label(label)
}

func SelectTrigger[B ui.BoolValue](el ui.Element, open B) ui.Element {
	return buttonFace(el, false, open)
}

func MenuButton[B ui.BoolValue](el ui.Element, label string, open B) ui.Element {
	return menuButton(el, label, false, open)
}

func PrimaryMenuButton[B ui.BoolValue](el ui.Element, label string, open B) ui.Element {
	return menuButton(el, label, true, open)
}

func menuButton[B ui.BoolValue](el ui.Element, label string, primary bool, open B) ui.Element {
	st := Body
	if primary {
		st = Strong
	}
	return buttonFace(el, primary, open).Style(s.NoShrink(true)).Role(ui.RoleMenuButton).Label(label).Value("").Children(func() {
		Label(label, st).Style(s.SingleLine(true), s.NoShrink(true)).ContentTransition(ValueMotion)
	})
}

type LaunchFace int

const (
	LaunchPrimary LaunchFace = iota
	LaunchSecondary
	LaunchDanger
)

func faceLook(face LaunchFace) (bg, hoverBg, ink s.Color, border s.Attr) {
	switch face {
	case LaunchPrimary:
		return Accent, AccentHi, AccentInk, s.Attr{}
	case LaunchDanger:
		return RedSoft, Hover, Red, s.Attr{}
	default:
		return Surface, Hover, Text, s.Of(s.BorderWidth(1), s.BorderColor(LineColor))
	}
}

func LaunchButton[V ui.StringValue](face LaunchFace, icon *ui.SVG, label V, onClick func()) ui.Element {
	bg, hoverBg, ink, border := faceLook(face)
	return ui.ButtonBase().Style(
		s.Width(W(160)), s.Height(H(40, Strong)), s.NoShrink(true), s.Padding(0, 12), s.Gap(8), s.Radius(RadiusM), s.Align(s.Center), s.Justify(s.Center),
		border,
		s.Background(bg),
		s.Hover(s.Background(hoverBg)),
		s.FocusVisible(s.Background(hoverBg)),
		s.Pressed(s.Background(Press)),
		ui.Animate(&ui.Transition{Animation: MotionFast, Colors: true}),
	).OnClick(onClick).Label(label).Children(func() {
		ui.Icon(icon).Style(s.FontSize(IconPx(16)), s.TextColor(ink)).ContentTransition(ImageMotion)
		Label(label, Strong).Style(s.SingleLine(true), s.NoShrink(true), s.TextColor(ink)).ContentTransition(ValueMotion)
	})
}

func QuickAction[B ui.BoolValue, V ui.StringValue](running B, label V, onClick func()) ui.Element {
	return ControlMotion(ui.ButtonBase()).Style(
		s.Size(28, 28), s.NoShrink(true), s.Radius(RadiusFull), s.Align(s.Center), s.Justify(s.Center),
		s.Background(AccentSoft), s.TextColor(AccentText),
		whenCond(running, s.Background(RedSoft), s.TextColor(Red)),
		s.Hover(s.Background(Hover)),
		s.FocusVisible(s.Background(Hover)),
		s.Pressed(s.Background(Press)),
	).Label(label).Tooltip(label).OnClick(onClick).Children(func() {
		get, reactive := boolReader(running)
		if reactive {
			ui.Icon(func() *ui.SVG {
				if get() {
					return Stop
				}
				return Play
			}).Style(s.FontSize(IconPx(12)))
			return
		}
		icon := Play
		if get() {
			icon = Stop
		}
		ui.Icon(icon).Style(s.FontSize(IconPx(12)))
	})
}

func ActionButton[V ui.StringValue](face LaunchFace, icon *ui.SVG, label V, click func()) ui.Element {
	bg, hoverBg, ink, border := faceLook(face)
	return ControlMotion(ui.ButtonBase()).Style(
		s.Height(ControlH()), s.NoShrink(true), s.Padding(0, 12), s.Gap(8), s.Radius(RadiusS), s.Align(s.Center), s.Justify(s.Center),
		border,
		s.Background(bg),
		s.Hover(s.Background(hoverBg)),
		s.FocusVisible(s.Background(hoverBg)),
		s.Pressed(s.Background(Press)),
	).OnClick(click).Label(label).Children(func() {
		ui.Icon(icon).Style(s.FontSize(IconPx(16)), s.TextColor(ink))
		Label(label, Strong).Style(s.TextColor(ink), s.SingleLine(true), s.NoShrink(true))
	})
}

func buttonFace[B ui.BoolValue](el ui.Element, primary bool, active B) ui.Element {
	base, hover, pressed, ink := s.Palette.Surface, s.Palette.SurfaceHover, s.Palette.SurfacePressed, s.Palette.Text
	border := s.Of(s.BorderWidth(1), s.BorderColor(s.Palette.Border))
	if primary {
		base, hover, pressed, ink = s.Palette.Accent, s.Palette.AccentHover, s.Palette.AccentPressed, s.Palette.AccentText
		border = s.Of(s.BorderWidth(0), s.BorderColor(s.Transparent))
	}
	return ControlMotion(el).Style(
		s.Height(ControlH()), s.Padding(0, 12), s.Gap(8), s.Radius(RadiusS),
		s.FontSize(FontPx(Body)), s.Align(s.Center), s.TextColor(ink),
		border,
		s.Background(base),
		s.Hover(s.Background(hover)),
		s.Pressed(s.Background(pressed)),
		whenCond(active, s.Background(pressed)),
		s.Disabled(s.Background(base)),
	)
}
