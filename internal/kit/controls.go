package kit

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func Switch(on *ui.Signal[bool]) ui.Element {
	c := ui.Current()
	el := ui.SwitchBase(on).Style(
		s.Width(32), s.Height(18), s.NoShrink(true),
		s.Padding(2), s.Align(s.Center), s.Radius(RadiusFull),
		s.Background(Faint),
		s.Checked(s.Background(Accent)),
		ui.Animate(&ui.Transition{Animation: MotionFast, Colors: true}),
	).FocusRingOffset(2).FocusRingColor(Accent)
	return el.Children(func() {
		ui.Box().Style(
			s.Width(14), s.Height(14), s.Radius(RadiusFull), s.Background(ImageInk),
			s.X(func() float32 {
				if !on.Get() {
					return 0
				}
				if c.Direction() == ui.RightToLeft {
					return -14
				}
				return 14
			}),
			ui.Animate(&ui.Transition{Animation: MotionFast, Pose: true}),
		)
	})
}

func Slider(value *ui.Signal[float64], lo, hi float64) ui.Element {
	c := ui.Current()
	el := ui.SliderBase(value, lo, hi).Style(s.Height(ControlH()), s.MinWidth(80), s.Padding(0, 8)).FocusRing(false)
	var rtl bool
	el.Draw(func(p *ui.Painter, r ui.Rect) {
		fraction := float32(0)
		if hi > lo {
			fraction = float32(max(0, min(1, (value.Peek()-lo)/(hi-lo))))
		}
		if rtl {
			fraction = 1 - fraction
		}
		track := ui.Rect{X: r.X + 8, Y: r.Y + r.H/2 - 2, W: max(0, r.W-16), H: 4}
		x := track.X + track.W*fraction
		p.Fill(track, LineColor, RadiusFull)
		fill := track
		fill.W = x - track.X
		if rtl {
			fill.X, fill.W = x, track.X+track.W-x
		}
		p.Fill(fill, Accent, RadiusFull)
		knob := ui.Rect{X: x - 8, Y: r.Y + r.H/2 - 8, W: 16, H: 16}
		p.Fill(knob, ImageInk, RadiusFull)
		p.Border(knob, LineColor, 1, RadiusFull)
		if el.FocusVisible() {
			p.Border(ui.Rect{X: knob.X - 4, Y: knob.Y - 4, W: 24, H: 24}, Accent, 2, RadiusFull)
		}
	})
	ui.Effect(func() {
		rtl = c.Direction() == ui.RightToLeft
		value.Get()
		el.FocusVisible()
		el.Repaint()
	})
	return el
}
