package kit

import (
	"fmt"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

type ScrollTab struct {
	Label    string
	Icon     *ui.SVG
	Selected any
	Count    int
	OnClick  func()
}

type ScrollTabsState struct {
	Scroll  *ui.ScrollState
	tabs    map[string]ui.Element
	order   []string
	reveal  int
	pending bool
	drag    scrollTabsDrag
}

type scrollTabsDrag struct {
	down, moved, suppress bool
	x, y, from            float32
}

func (s *ScrollTabsState) Reveal(index int) {
	s.reveal, s.pending = index, true
	if index >= 0 && index < len(s.order) {
		if el := s.tabs[s.order[index]]; el.Valid() {
			el.ScrollIntoView(ui.ScrollIntoViewOptions{})
			s.pending = false
		}
	}
}

func ScrollTabs(state *ScrollTabsState, tabs []ScrollTab) {
	c := ui.Current()
	if state.Scroll == nil {
		state.Scroll = ui.NewScrollState()
	}
	if state.tabs == nil {
		state.tabs = map[string]ui.Element{}
	} else {
		clear(state.tabs)
	}
	state.order = state.order[:0]

	handleDrag := func(ev ui.PointerEvent) {
		drag := &state.drag
		switch ev.Kind {
		case ui.PointerPress:
			if ev.Button != 0 || state.Scroll.MaxX() <= 0 {
				return
			}
			*drag = scrollTabsDrag{down: true, x: ev.Window.X, y: ev.Window.Y, from: state.Scroll.X()}
		case ui.PointerMove:
			if !drag.down {
				return
			}
			dx, dy := ev.Window.X-drag.x, ev.Window.Y-drag.y
			if dx*dx+dy*dy > 36 {
				drag.moved = true
			}
			if drag.moved {
				if c.Direction() == ui.RightToLeft {
					dx = -dx
				}
				state.Scroll.ScrollTo(max(0, min(state.Scroll.MaxX(), drag.from-dx)), 0)
			}
		case ui.PointerRelease, ui.PointerCancel:
			if !drag.down {
				return
			}
			suppress := drag.moved
			*drag = scrollTabsDrag{suppress: suppress}
			if suppress {
				c.Post(func() { drag.suppress = false })
			}
		}
	}

	ui.ScrollView().Style(
		style.Direction(style.Horizontal),
		style.Overflow(style.ScrollX),
		style.Width(style.Fill),
		style.MinWidth(0),
		style.Height(TabH()),
		style.NoShrink(true),
		style.Gap(4),
	).TrackScroll(state.Scroll).Scrollbars(false).OnScroll(func(ev ui.ScrollEvent) bool {
		if ev.DX != 0 || ev.DY == 0 || ev.Mods != 0 {
			return false
		}
		before, maxX := state.Scroll.X(), state.Scroll.MaxX()
		next := max(0, min(maxX, before+ev.DY))
		if next == before {
			return false
		}
		state.Scroll.ScrollTo(next, 0)
		return true
	}).OnPointer(handleDrag).Children(func() {
		for i, tab := range tabs {
			onClick := tab.OnClick
			if onClick != nil {
				fn := onClick
				onClick = func() {
					if state.drag.suppress {
						state.drag.suppress = false
						return
					}
					fn()
				}
			}
			var el ui.Element
			selected := tab.Selected
			selectedFn := func() bool { return readAnyBool(selected) }
			if tab.Icon != nil {
				el = IconTab(tab.Icon, tab.Label, selectedFn, onClick)
			} else {
				el = NavTab(tab.Label, selectedFn, onClick)
			}
			var ref ui.Element
			el = el.Key(i).Style(style.NoShrink(true)).Ref(&ref).OnPointer(handleDrag)
			state.tabs[tab.Label] = ref
			state.order = append(state.order, tab.Label)
			if ui.Untrack(selectedFn) && state.pending && state.reveal == i {
				el.ScrollIntoView(ui.ScrollIntoViewOptions{})
			}
			if tab.Count > 0 {
				el.Label(fmt.Sprintf("%s %d", tab.Label, tab.Count)).Children(func() {
					Label(fmt.Sprint(tab.Count), Caption)
				})
			}
		}
	})
	state.pending = false
}
