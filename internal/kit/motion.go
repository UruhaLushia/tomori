package kit

import (
	"reflect"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

type motionStateKey string
type groupMotionKey string
type settingMotionKey string

const (
	motionFast    = 120 * time.Millisecond
	motionMove    = 220 * time.Millisecond
	motionPageTop = 300 * time.Millisecond
	motionPage    = 320 * time.Millisecond
	motionNavRail = 240 * time.Millisecond
	motionUnfold  = 300 * time.Millisecond
	motionShow    = 480 * time.Millisecond
)

var (
	MotionFast    = ui.Animation{Duration: motionFast, Ease: ui.EaseOut}
	MotionMove    = ui.Animation{Duration: motionMove, Ease: ui.EaseOut}
	MotionPageTop = ui.Animation{Duration: motionPageTop, Ease: ui.EaseInOut}
	MotionPage    = ui.Animation{Duration: motionPage, Ease: ui.EaseInOut}
	MotionNavRail = ui.Animation{Duration: motionNavRail, Ease: ui.EaseOut}
	MotionInOut   = ui.Animation{Duration: motionMove, Ease: ui.EaseInOut}
	MotionUnfold  = ui.Animation{Duration: motionUnfold, Ease: ui.EaseOut}
	MotionShow    = ui.Animation{Duration: motionShow, Ease: ui.EaseOut}
	MotionSpring  = ui.Animation{Spring: ui.SpringOptions{Duration: motionMove, Bounce: 0.06}}
	ImageMotion   = ui.ContentTransition{Animation: MotionFast}
	ValueMotion   = ui.ContentTransition{Animation: MotionMove}
	NumberMotion  = ui.ContentTransition{Numeric: true, Animation: MotionMove}

	layoutMotion  = ui.Animate(&ui.Transition{Animation: MotionMove, Position: true})
	contentMotion = s.Of(
		s.Enter(s.Y(4), s.Opacity(0)),
		s.Exit(s.Y(-2), s.Opacity(0)),
		ui.Animate(&ui.Transition{Animation: MotionMove, Position: true, Opacity: true, Pose: true}),
	)
	presenceMotion = s.Of(
		s.Enter(s.Y(3), s.Opacity(0)),
		s.Exit(s.Y(-2), s.Opacity(0)),
		ui.Animate(&ui.Transition{Animation: MotionFast, Position: true, Opacity: true, Pose: true}),
	)
	foldMotion = s.Of(
		s.Enter(s.Collapse(true), s.Opacity(0)),
		s.Exit(s.Collapse(true), s.Opacity(0)),
		ui.Animate(&ui.Transition{Animation: MotionUnfold, Position: true, Opacity: true}),
	)
	crossfadeMotion = s.Of(
		s.Enter(s.Opacity(0)),
		s.Exit(s.Opacity(0)),
		ui.Animate(&ui.Transition{Animation: MotionFast, Opacity: true}),
	)
	controlMotion = s.Of(
		s.Pressed(s.Scale(0.98)),
		s.Disabled(s.Scale(1)),
		ui.Animate(&ui.Transition{Animation: MotionFast, Position: true, Pose: true, Colors: true}),
	)
	cardMotion = s.Of(
		s.Hover(s.Y(-2)),
		s.Pressed(s.Y(0), s.Scale(0.985)),
		s.Disabled(s.Y(0), s.Scale(1)),
		ui.Animate(&ui.Transition{Animation: MotionSpring, Position: true, Pose: true, Colors: true}),
	)
	popupMotion = s.Of(
		s.Origin(0.5, 0),
		s.Enter(s.Y(-4), s.Scale(0.985), s.Opacity(0)),
		s.Exit(s.Y(-2), s.Scale(0.99), s.Opacity(0)),
		ui.Animate(&ui.Transition{Animation: MotionFast, Position: true, Opacity: true, Pose: true}),
	)
	progressTrack = s.Of(
		s.Height(4), s.Radius(RadiusFull), s.Background(LineSoft), s.Overflow(s.Clip),
	)
	progressFillBase = s.Of(
		s.Height(s.Fill), s.Radius(RadiusFull), s.Background(Accent),
	)
	dialogPanelBase = s.Of(
		s.Padding(24), s.Gap(16), s.Radius(RadiusL),
		s.Background(Surface), s.BorderWidth(1), s.BorderColor(LineColor),
		s.Shadow(s.BoxShadow{X: 0, Y: 8, Blur: 24, Spread: 0, Color: Shadow}),
		s.Enter(s.Y(10), s.Opacity(0)),
		s.Exit(s.Y(10), s.Opacity(0)),
		ui.Animate(&ui.Transition{Animation: MotionMove, Position: true, Size: true, Pose: true, Opacity: true, Colors: true}),
	)
)

func NavigationPageMotion(el ui.Element, horizontal bool, direction int) ui.Element {
	if direction == 0 {
		direction = 1
	}
	var offset s.Attr
	animation := MotionPage
	if horizontal {
		offset = s.X(float32(direction * 18))
		animation = MotionPageTop
	} else {
		offset = s.Y(float32(direction * 14))
	}
	return el.Style(
		s.Enter(s.Opacity(0.35), offset),
		ui.Animate(&ui.Transition{Animation: animation, Position: true, Colors: true, Opacity: true, Pose: true}),
	)
}

func PageMotion(el ui.Element) ui.Element {
	return NavigationPageMotion(el, false, 1)
}

func ContentMotion(el ui.Element) ui.Element {
	return el.Style(contentMotion)
}

// SlideMotion uses opposite entry directions for forward and back navigation.
func SlideMotion(el ui.Element, forward bool) ui.Element {
	x := float32(12)
	if !forward {
		x = -x
	}
	return el.Style(
		s.Enter(s.X(x), s.Opacity(0.15)),
		ui.Animate(&ui.Transition{Animation: MotionMove, Position: true, Opacity: true, Pose: true}),
	)
}

func Crossfade(el ui.Element) ui.Element {
	return el.Style(crossfadeMotion)
}

func LayoutMotion(el ui.Element) ui.Element {
	return el.Style(layoutMotion)
}

func PresenceMotion(el ui.Element) ui.Element {
	return el.Style(presenceMotion)
}

func FoldMotion(el ui.Element) ui.Element {
	return el.Style(foldMotion)
}

func MatchedMotion(el ui.Element, key any) ui.Element {
	return el.Style(
		s.Enter(s.Y(3), s.Opacity(0)),
		s.Exit(s.Y(-2), s.Opacity(0)),
		ui.Animate(&ui.Transition{Animation: MotionFast, Position: true, Opacity: true, Pose: true, Match: key}),
	)
}

func ControlMotion(el ui.Element) ui.Element {
	return el.Style(controlMotion)
}

func Progress[F ui.FloatValue](value F) ui.Element {
	static, read := floatReader(value)
	if read == nil {
		if static < 0 {
			return ui.ProgressBar(static).Style(s.Height(4), s.Radius(RadiusFull), s.Background(LineSoft), s.TextColor(Accent))
		}
		pct := float32(max(0, min(1, static))) * 100
		return ui.Box().Style(progressTrack).Role(ui.RoleProgress).Range(0, 1, static).Children(func() {
			ui.Box().Style(progressFillBase, s.Width(s.Percent(pct)))
		})
	}
	return ui.Box().Style(progressTrack).Role(ui.RoleProgress).Range(0, 1, value).Children(func() {
		ui.Show(func() bool { return read() < 0 }, func() {
			ui.ProgressBar(-1).Style(s.Width(s.Fill), s.Height(s.Fill), s.MinWidth(0), s.Radius(RadiusFull), s.Background(s.Transparent), s.TextColor(Accent))
		}, func() {
			ui.Box().Style(
				progressFillBase,
				s.Width(func() s.Length { return s.Percent(float32(max(0, min(1, read()))) * 100) }),
				ui.Animate(&ui.Transition{Animation: MotionFast, Width: true}),
			)
		})
	})
}

func floatReader[F ui.FloatValue](v F) (float64, func() float64) {
	switch x := any(v).(type) {
	case float64:
		return x, nil
	case float32:
		return float64(x), nil
	case int:
		return float64(x), nil
	case func() float64:
		return 0, x
	case interface{ Get() float64 }:
		return 0, x.Get
	default:
		rv := reflect.ValueOf(x)
		if rv.Kind() == reflect.Int {
			return float64(rv.Int()), nil
		}
		return rv.Float(), nil
	}
}

func CardMotion(el ui.Element) ui.Element {
	return el.Style(cardMotion)
}

func PopupMotion(el ui.Element) ui.Element {
	return el.Style(popupMotion)
}

type DialogSize int

const (
	DialogS      DialogSize = 440
	DialogM      DialogSize = 560
	DialogL      DialogSize = 720
	DialogViewer DialogSize = -1
)

func Dialog(open *ui.Signal[bool], size DialogSize, build func(back, panel ui.Element)) ui.Element {
	winSize := ui.Current().Size()
	ui.DialogBase(open, func(back, panel ui.Element) {
		back.Style(s.Background(Backdrop))
		if size == DialogViewer {
			panel.Style(s.Width(s.Percent(90)), s.MaxHeight(s.Percent(90)), dialogPanelBase)
		} else {
			panel.Style(
				s.Width(func() s.Length { return s.Px(min(W(float32(size)), max(0, winSize.Get().Width-48))) }),
				s.MaxHeight(func() s.Length { return s.Px(min(640, winSize.Get().Height*.9)) }),
				dialogPanelBase,
			)
		}
		build(back, panel)
	})
	return ui.Element{}
}
