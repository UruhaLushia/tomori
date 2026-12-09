package page

import (
	"github.com/UruhaLushia/tomori/internal/resource"
	"github.com/egoist/mygo/ui"
)

func (p *Resources) selectResource(entries []resource.Entry, index int, mods ui.Modifiers, checkbox bool) {
	if index < 0 || index >= len(entries) {
		return
	}
	key := entries[index].Relative
	if mods&ui.Shift != 0 {
		from := index
		for i, entry := range entries {
			if entry.Relative == p.selectionAnchor {
				from = i
				break
			}
		}
		if mods&ui.Cmd == 0 {
			p.selected.Clear()
		}
		for i := min(from, index); i <= max(from, index); i++ {
			p.selected.Add(entries[i].Relative)
		}
	} else {
		p.selectionAnchor = key
		if checkbox || mods&ui.Cmd != 0 {
			p.selected.Toggle(key)
		}
	}
	if p.list != nil {
		p.list.Focus()
	}
}
