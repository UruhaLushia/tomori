package kit

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

type contextMenuState struct {
	open, triggerOpen *ui.Signal[bool]
	build             func(*ContextActions)
}

var contextMenus = map[ui.Element]*contextMenuState{}

func contextMenuFor(target ui.Element) *contextMenuState {
	if state, ok := contextMenus[target]; ok {
		return state
	}
	state := &contextMenuState{
		open:        ui.NewSignal(false),
		triggerOpen: ui.NewSignal(false),
	}
	contextMenus[target] = state
	return state
}

type ContextActions struct {
	menu             *ui.MenuParts
	open             *ui.Signal[bool]
	first            bool
	rows, separators int
}

func MoreMenu(label string, build func(*ContextActions)) ui.Element {
	el := ui.Box().Style(s.Width(28), s.Height(28), s.NoShrink(true))
	el.Children(func() { ContextMenuButton(el, label) })
	ContextMenu(el, build)
	return el
}

// ContextMenuButton opens the row's existing context menu, so pointer and
// keyboard entry points always expose the same actions.
func ContextMenuButton(target ui.Element, label string) ui.Element {
	button := IconButton(More, false, nil).Style(s.Width(28), s.Height(28)).Label(label).Tooltip(label)
	ContextMenuTrigger(target, button)
	return button
}

func ContextMenuTrigger(target, trigger ui.Element) {
	state := contextMenuFor(target)
	trigger.OnClick(func() {
		state.open.Set(false)
		state.triggerOpen.Set(!state.triggerOpen.Peek())
	})
	ui.PopoverBase(trigger, state.triggerOpen, func(panel ui.Element) {
		if state.build == nil {
			return
		}
		buildContextMenuPanel(panel, trigger, nil, state.triggerOpen, state.build)
	}, ui.Placement{Offset: 4, EdgeMargin: 8})
}

func ContextMenu(target ui.Element, build func(*ContextActions)) {
	state := contextMenuFor(target)
	state.build = build
	ui.OnCleanup(func() { delete(contextMenus, target) })
	target.OnMenuPress(func(ui.Point) { state.triggerOpen.Set(false) })
	menu := ui.ContextMenuBase(target, state.open)
	menu.Popup(func(panel ui.Element) {
		buildContextMenuPanel(panel, target, menu, state.open, build)
	}, ui.Placement{Offset: 4, EdgeMargin: 8})
}

func buildContextMenuPanel(panel, anchor ui.Element, menu *ui.MenuParts, open *ui.Signal[bool], build func(*ContextActions)) {
	if menu == nil {
		panel.Role(ui.RoleMenu).FocusGroup(ui.Vertical)
	}
	actions := &ContextActions{menu: menu, open: open, first: true}
	ui.ScrollView().Scrollbars(false).Style(s.Width(s.Fill), s.Grow(1), s.MinHeight(0)).Children(func() {
		build(actions)
	})
	placePopup(panel, anchor, W(184), float32(actions.rows)*ControlH()+float32(actions.separators*9+8))
}

func (m *ContextActions) Item(key, label string, disabled bool, run func(), tones ...Tone) ui.Element {
	m.rows++
	inactive := disabled || run == nil
	var item ui.Element
	if m.menu != nil {
		item = m.menu.Item().Key(key).Disabled(inactive).OnClick(func() {
			if run != nil {
				run()
			}
		})
	} else {
		item = ui.ButtonBase().Key(key).Disabled(inactive).OnClick(func() {
			m.open.Set(false)
			if run != nil {
				run()
			}
		})
		if m.first && !inactive {
			item.AutoFocus()
			m.first = false
		}
	}
	return MenuItem(item, label, tones...)
}

func (m *ContextActions) Separator() {
	m.separators++
	var sep ui.Element
	if m.menu != nil {
		sep = m.menu.Separator()
	} else {
		sep = ui.Box().Role(ui.RoleSeparator)
	}
	sep.Style(s.AlignSelf(s.Stretch), s.Height(1), s.Margin(4, 8), s.Background(LineSoft))
}
