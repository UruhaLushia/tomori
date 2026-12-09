package page

import (
	"strconv"
	"strings"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/UruhaLushia/tomori/internal/kit"
)

// Keep partial edits until they form a valid integer or the user submits them.
type integerSetting struct{}

func (n *integerSetting) input(value *ui.Signal[int], lo, hi int, width float32, label string, save func(), unit ...string) ui.Element {
	text := ui.NewSignal(strconv.Itoa(value.Peek()))
	editing := ui.NewSignal(false)
	ui.Watch(value.Get, func(v, _ int) {
		if editing.Peek() {
			if pv, err := strconv.Atoi(strings.TrimSpace(text.Peek())); err == nil && pv == v {
				return
			}
		}
		text.Set(strconv.Itoa(v))
	})
	invalid := func() bool {
		v, err := strconv.Atoi(strings.TrimSpace(text.Get()))
		return err != nil || v < lo || v > hi
	}
	return kit.Input(text, unit...).OnChange(func() {
		v, err := strconv.Atoi(strings.TrimSpace(text.Peek()))
		if err == nil && v >= lo && v <= hi && v != value.Peek() {
			value.Set(v)
			if save != nil {
				save()
			}
		}
	}).OnSubmit(func() {
		text.Set(strconv.Itoa(value.Peek()))
	}).Style(
		s.Width(width),
		s.Height(kit.ControlH()),
		s.Radius(kit.RadiusS),
		s.Background(kit.InsetColor),
		s.BorderWidth(0),
		s.BorderColor(s.Transparent),
		s.When(invalid, s.BorderWidth(1), s.BorderColor(kit.Red)),
	).Label(label).OnFocus(func(focused bool) {
		editing.Set(focused)
	})
}
