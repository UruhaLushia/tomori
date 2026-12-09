package kit

import (
	"math"
	"strconv"
	"time"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// StepSlider previews immediately and commits only on release or keyboard idle.
func StepSlider(value *ui.Signal[int], lo, hi, step, def int, preview, commit func(int)) ui.Element {
	c := ui.Current()
	step = max(1, step)

	var el ui.Element
	start := value.Peek()
	dragging := false
	var cancelCommit func()
	var rtl bool

	cancelTimer := func() {
		if cancelCommit != nil {
			cancelCommit()
			cancelCommit = nil
		}
	}
	ui.OnCleanup(cancelTimer)

	snap := func(v float64) int {
		return max(lo, min(hi, lo+int(math.Round((v-float64(lo))/float64(step)))*step))
	}
	setPreview := func(n int) {
		if value.Peek() != n {
			value.Set(n)
		}
		if preview != nil {
			preview(n)
		}
	}
	doCommit := func(n int) {
		if value.Peek() != n {
			value.Set(n)
		}
		if commit != nil {
			commit(n)
		}
	}
	revert := func() {
		cancelTimer()
		dragging = false
		setPreview(start)
	}
	update := func(x float32) {
		width := max(1, el.Bounds().W-16)
		f := max(0, min(1, (x-8)/width))
		if rtl {
			f = 1 - f
		}
		n := snap(float64(lo) + float64(f)*float64(hi-lo))
		if n != value.Peek() {
			setPreview(n)
		}
	}

	el = ui.Box().Style(style.Height(ControlH()), style.MinWidth(W(80))).
		Focusable().Role(ui.RoleSlider).
		Value(func() string { return strconv.Itoa(value.Get()) }).
		Range(float64(lo), float64(hi), func() float64 { return float64(value.Get()) }).
		Step(float64(step)).
		FocusRing(false).
		OnFocus(func(focused bool) {
			if !focused && (dragging || cancelCommit != nil) {
				revert()
			}
		}).
		OnPointer(func(ev ui.PointerEvent) {
			switch ev.Kind {
			case ui.PointerPress:
				if ev.Button != 0 {
					return
				}
				cancelTimer()
				if ev.Clicks == 2 {
					dragging = false
					n := snap(float64(def))
					setPreview(n)
					doCommit(n)
					return
				}
				start, dragging = value.Peek(), true
				update(ev.X)
			case ui.PointerMove:
				if dragging {
					update(ev.X)
				}
			case ui.PointerRelease:
				if !dragging {
					return
				}
				dragging = false
				if el.Focused() {
					update(ev.X)
					doCommit(value.Peek())
				} else {
					setPreview(start)
				}
			case ui.PointerCancel:
				if dragging {
					revert()
				}
			}
		}).
		OnKey(func(ev ui.KeyEvent) bool {
			if ev.Mods != 0 {
				return false
			}
			key := ev.Key
			if rtl && (key == ui.KeyLeft || key == ui.KeyRight) {
				key = ui.KeyLeft + ui.KeyRight - key
			}
			n := value.Peek()
			switch key {
			case ui.KeyEscape:
				if !dragging && cancelCommit == nil {
					return false
				}
				revert()
				return true
			case ui.KeyLeft, ui.KeyDown:
				n -= step
			case ui.KeyRight, ui.KeyUp:
				n += step
			case ui.KeyHome:
				n = lo
			case ui.KeyEnd:
				n = hi
			default:
				return false
			}
			if cancelCommit == nil && !dragging {
				start = value.Peek()
			}
			cancelTimer()
			n = snap(float64(n))
			setPreview(n)
			cancelCommit = c.After(300*time.Millisecond, func() {
				cancelCommit = nil
				if el.Valid() && el.Focused() {
					doCommit(value.Peek())
				}
			})
			return true
		})

	el.Draw(func(p *ui.Painter, r ui.Rect) {
		var fraction, defaultAt float32
		if hi > lo {
			fraction = float32(max(0, min(1, float64(value.Peek()-lo)/float64(hi-lo))))
			defaultAt = float32(max(0, min(1, float64(def-lo)/float64(hi-lo))))
		}
		if rtl {
			fraction, defaultAt = 1-fraction, 1-defaultAt
		}
		track := ui.Rect{X: r.X + 8, Y: r.Y + r.H/2 - 2, W: max(0, r.W-16), H: 4}
		p.Fill(track, LineColor, RadiusFull)
		fill := track
		fill.W *= fraction
		if rtl {
			fill.X = track.X + track.W - fill.W
		}
		p.Fill(fill, Accent, RadiusFull)
		p.Fill(ui.Rect{X: track.X + track.W*defaultAt - 1, Y: track.Y + track.H + 4, W: 2, H: 6}, Muted, 1)
		knob := ui.Rect{X: track.X + track.W*fraction - 8, Y: r.Y + r.H/2 - 8, W: 16, H: 16}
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
