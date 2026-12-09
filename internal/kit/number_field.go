package kit

import (
	"math"
	"strconv"
	"strings"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// NumberField commits on Enter, blur, or a focused step with the keyboard or wheel.
func NumberField(value *ui.Signal[int], lo, hi, step int, unit, label string, commit func()) ui.Element {
	step = max(1, step)
	editing := ui.NewSignal(false)
	text := ui.NewSignal(strconv.Itoa(value.Peek()))

	ui.Watch(value.Get, func(v, _ int) {
		if s := strconv.Itoa(v); !editing.Peek() || text.Peek() != s {
			text.Set(s)
		}
	})

	set := func(v int) {
		v = max(lo, min(hi, v))
		v = max(lo, min(hi, lo+int(math.Round((float64(v)-float64(lo))/float64(step)))*step))
		text.Set(strconv.Itoa(v))
		if v != value.Peek() {
			value.Set(v)
			if commit != nil {
				commit()
			}
		}
	}
	parse := func() {
		if v, err := strconv.Atoi(strings.TrimSpace(text.Peek())); err == nil {
			set(v)
		} else {
			text.Set(strconv.Itoa(value.Peek()))
		}
	}
	invalid := func() bool {
		v, err := strconv.Atoi(strings.TrimSpace(text.Get()))
		return err != nil || v < lo || v > hi
	}

	var el ui.Element
	return Input(text, unit).OnSubmit(parse).
		Ref(&el).
		Style(
			style.Width(W(88)),
			style.NoShrink(true),
			style.When(invalid, style.BorderWidth(1), style.BorderColor(Red)),
		).
		Label(label).
		OnFocus(func(focused bool) {
			editing.Set(focused)
			if !focused {
				parse()
			}
		}).
		OnKey(func(ev ui.KeyEvent) bool {
			if ev.Mods != 0 {
				return false
			}
			switch ev.Key {
			case ui.KeyUp:
				set(value.Peek() + step)
			case ui.KeyDown:
				set(value.Peek() - step)
			default:
				return false
			}
			return true
		}).
		OnScroll(func(ev ui.ScrollEvent) bool {
			if ev.DY == 0 || !el.Focused() {
				return false
			}
			if ev.DY < 0 {
				set(value.Peek() + step)
			} else {
				set(value.Peek() - step)
			}
			return true
		})
}
