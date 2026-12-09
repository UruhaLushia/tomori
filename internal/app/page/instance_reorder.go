package page

import (
	"cmp"
	"slices"
	"time"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/UruhaLushia/tomori/internal/kit"
	"github.com/UruhaLushia/tomori/internal/minecraft"
)

const instanceHoldDelay = 400 * time.Millisecond

type instanceHold struct {
	started time.Time
	x, y    float32
	held    bool
	armed   bool
	moved   bool
}

type instanceReorder struct {
	preview       *ui.Signal[instanceInsertion]
	slots         map[string]instanceSlot
	passthrough   map[string]ui.Element
	generation    *ui.Signal[uint64]
	hold          instanceHold
	holdCancel    func()
	scrollCancel  func()
	key           string
	pointer       *ui.Signal[ui.Point]
	offset        ui.Point
	card          *ui.Signal[ui.Rect]
	dragging      *ui.Signal[bool]
	suppressClick bool
	scroll        *ui.ScrollState
	scrollAt      time.Time
}

type instanceSlot struct {
	index int
	key   string
	el    ui.Element
}

type instanceSlotHit struct {
	key   string
	index int
	after bool
}

type instanceInsertion struct {
	key      string
	from, to int
}

func (r *instanceReorder) init() {
	if r.preview != nil {
		return
	}
	r.preview = ui.NewSignal(instanceInsertion{})
	r.slots = map[string]instanceSlot{}
	r.passthrough = map[string]ui.Element{}
	r.generation = ui.NewSignal[uint64](0)
	r.pointer = ui.NewSignal(ui.Point{})
	r.card = ui.NewSignal(ui.Rect{})
	r.dragging = ui.NewSignal(false)
	r.scroll = ui.NewScrollState()
}

// Keep layout and hit targets fixed throughout the drag. Only the cards'
// paint positions move; pointer capture stays on the slot while its row is kept.
func (s instanceInsertion) destination(i int) int {
	if s.key == "" || i == s.from {
		return i
	}
	if s.from < s.to && i > s.from && i <= s.to {
		return i - 1
	}
	if s.to < s.from && i >= s.to && i < s.from {
		return i + 1
	}
	return i
}

type instanceGridGeometry struct {
	cols   int
	dx, dy float32
}

func (r *instanceReorder) orderedSlots() []instanceSlot {
	ordered := make([]instanceSlot, 0, len(r.slots))
	for _, slot := range r.slots {
		if slot.el.Valid() {
			ordered = append(ordered, slot)
		}
	}
	slices.SortFunc(ordered, func(a, b instanceSlot) int { return cmp.Compare(a.index, b.index) })
	return ordered
}

func (r *instanceReorder) geometry(rowHeight float32) instanceGridGeometry {
	g := instanceGridGeometry{cols: 1, dy: rowHeight + kit.S8}
	var first ui.Rect
	firstIndex := 0
	for _, slot := range r.orderedSlots() {
		bounds := slot.el.LayoutBounds()
		if bounds.W <= 0 || bounds.H <= 0 {
			continue
		}
		if first.W == 0 {
			first, firstIndex = bounds, slot.index
			continue
		}
		if bounds.Y > first.Y+1 {
			g.cols, g.dy = slot.index-firstIndex, bounds.Y-first.Y
			break
		}
		g.cols++
		if g.dx == 0 {
			g.dx = bounds.X - first.X
		}
	}
	return g
}

func (g instanceGridGeometry) offset(from, to int) ui.Point {
	return ui.Point{
		X: float32(to%g.cols-from%g.cols) * g.dx,
		Y: float32(to/g.cols-from/g.cols) * g.dy,
	}
}

func insertionAt(installed []minecraft.Instance, previous instanceInsertion, hit instanceSlotHit) instanceInsertion {
	from := slices.IndexFunc(installed, func(v minecraft.Instance) bool { return v.Key() == hit.key })
	if from < 0 {
		return instanceInsertion{}
	}
	gap := from
	if previous.key == hit.key && previous.from == from {
		gap = previous.to
	}
	to := hit.index
	if to != gap {
		if hit.after {
			to++
		}
		if to > gap {
			to--
		}
	}
	return instanceInsertion{hit.key, from, max(0, min(to, len(installed)-1))}
}

func (p *Instances) attachSlotReorder(btn, slotEl ui.Element, v minecraft.Instance, installedFn func() []minecraft.Instance, actions InstancesActions) {
	move := actions.Reorder
	r := &p.reorder
	if move == nil {
		return
	}
	key := v.Key()
	btn.OnPointer(func(ev ui.PointerEvent) {
		c := ui.Current()
		bounds := p.gridEl.Bounds()
		point := ui.Point{X: ev.Window.X - bounds.X, Y: ev.Window.Y - bounds.Y}
		switch ev.Kind {
		case ui.PointerPress:
			for _, el := range r.passthrough {
				if area := el.Bounds(); area.W > 0 && area.Contains(ev.Window) {
					return
				}
			}
			if ev.Button != 0 {
				r.cancel()
				return
			}
			r.cancel()
			r.pointer.Set(point)
			r.key = key
			r.hold = instanceHold{started: c.Now(), x: ev.Window.X, y: ev.Window.Y, held: true}
			card := slotEl.LayoutBounds()
			r.card.Set(card)
			r.offset = ui.Point{X: ev.Window.X - card.X, Y: ev.Window.Y - card.Y}
			r.holdCancel = c.After(instanceHoldDelay, func() {
				r.holdCancel = nil
				if r.hold.held && !r.hold.moved && r.key == key {
					r.hold.armed = true
				}
			})
		case ui.PointerMove:
			if !r.hold.held || r.key != key {
				return
			}
			r.pointer.Set(point)
			dx, dy := ev.Window.X-r.hold.x, ev.Window.Y-r.hold.y
			if !r.hold.armed && dx*dx+dy*dy > 36 {
				r.hold.moved = true
				if r.holdCancel != nil {
					r.holdCancel()
					r.holdCancel = nil
				}
			}
			if r.hold.armed && dx*dx+dy*dy >= 16 {
				if !r.dragging.Peek() {
					r.dragging.Set(true)
				}
				p.updateReorderDrag(c, ui.Untrack(installedFn), bounds, point)
			}
		case ui.PointerRelease, ui.PointerCancel:
			if !r.hold.held || r.key != key {
				return
			}
			r.pointer.Set(point)
			wasDragging := r.dragging.Peek()
			wasArmed := r.hold.armed
			installed := ui.Untrack(installedFn)
			if ev.Kind == ui.PointerRelease && wasDragging && insideGrid(bounds, point) {
				hit, _ := r.hit(bounds, point)
				insertion := r.preview.Peek()
				if hit.index >= 0 {
					hit.key = r.key
					insertion = insertionAt(installed, insertion, hit)
				}
				if insertion.key != "" && insertion.from != insertion.to {
					before, index := "", insertion.to
					if index >= insertion.from {
						index++
					}
					if index < len(installed) {
						before = installed[index].Key()
					}
					move(insertion.key, before)
					r.generation.Update(func(g uint64) uint64 { return g + 1 })
				}
			}
			if wasArmed || wasDragging {
				r.suppressClick = true
				c.Post(func() { r.suppressClick = false })
			}
			r.cancel()
		}
	}).OnKey(func(ev ui.KeyEvent) bool {
		if r.hold.held && (ev.Key == ui.KeyEscape || ev.Key == ui.KeyTab) {
			r.cancel()
			return ev.Key == ui.KeyEscape
		}
		return false
	})
}

func (r *instanceReorder) cancel() {
	if r.preview == nil {
		return
	}
	if r.holdCancel != nil {
		r.holdCancel()
		r.holdCancel = nil
	}
	if r.scrollCancel != nil {
		r.scrollCancel()
		r.scrollCancel = nil
	}
	r.hold = instanceHold{}
	r.preview.Set(instanceInsertion{})
	r.key = ""
	r.dragging.Set(false)
	r.scrollAt = time.Time{}
	r.pointer.Set(ui.Point{})
	r.offset = ui.Point{}
	r.card.Set(ui.Rect{})
}

func insideGrid(bounds ui.Rect, point ui.Point) bool {
	return point.X >= 0 && point.X < bounds.W && point.Y >= 0 && point.Y < bounds.H
}

func (r *instanceReorder) hit(grid ui.Rect, point ui.Point) (instanceSlotHit, ui.Rect) {
	x, y := grid.X+point.X, grid.Y+point.Y
	for _, slot := range r.orderedSlots() {
		b := slot.el.LayoutBounds()
		if b.W > 0 && b.H > 0 && x >= b.X && x < b.X+b.W && y >= b.Y && y < b.Y+b.H {
			after := x >= b.X+b.W/2
			if b.W > grid.W*.9 {
				after = y >= b.Y+b.H/2
			}
			return instanceSlotHit{index: slot.index, after: after}, b
		}
	}
	return instanceSlotHit{index: -1}, ui.Rect{}
}

func (p *Instances) updateReorderDrag(c *ui.Context, installed []minecraft.Instance, bounds ui.Rect, point ui.Point) {
	r := &p.reorder
	if !insideGrid(bounds, point) {
		r.preview.Set(instanceInsertion{})
		if r.scrollCancel != nil {
			r.scrollCancel()
			r.scrollCancel = nil
		}
		return
	}
	hit, _ := r.hit(bounds, point)
	if hit.index >= 0 {
		hit.key = r.key
		r.preview.Set(insertionAt(installed, r.preview.Peek(), hit))
	}
	p.scheduleReorderScroll(c, installed)
}

func (p *Instances) scheduleReorderScroll(c *ui.Context, installed []minecraft.Instance) {
	r := &p.reorder
	if !r.dragging.Peek() {
		return
	}
	bounds := p.gridEl.Bounds()
	point := r.pointer.Peek()
	var speed float32
	if point.Y < 32 {
		speed = -(32 - point.Y) * 30
	}
	if bottom := bounds.H - point.Y; bottom < 32 {
		speed = (32 - bottom) * 30
	}
	canScroll := speed < 0 && r.scroll.Y() > 0 || speed > 0 && r.scroll.Y() < r.scroll.MaxY()
	if !canScroll {
		r.scrollAt = time.Time{}
		if r.scrollCancel != nil {
			r.scrollCancel()
			r.scrollCancel = nil
		}
		return
	}
	if r.scrollCancel != nil {
		return
	}
	r.scrollAt = c.Now()
	var step func()
	step = func() {
		r.scrollCancel = nil
		if !r.dragging.Peek() {
			return
		}
		b := p.gridEl.Bounds()
		pt := r.pointer.Peek()
		var sp float32
		if pt.Y < 32 {
			sp = -(32 - pt.Y) * 30
		}
		if bottom := b.H - pt.Y; bottom < 32 {
			sp = (32 - bottom) * 30
		}
		now := c.Now()
		dt := min(now.Sub(r.scrollAt).Seconds(), .05)
		r.scrollAt = now
		nextY := max(0, min(r.scroll.MaxY(), r.scroll.Y()+sp*float32(dt)))
		if nextY == r.scroll.Y() {
			return
		}
		r.scroll.ScrollTo(0, nextY)
		if insideGrid(b, pt) {
			hit, _ := r.hit(b, pt)
			if hit.index >= 0 {
				hit.key = r.key
				r.preview.Set(insertionAt(installed, r.preview.Peek(), hit))
			}
		}
		if sp < 0 && nextY > 0 || sp > 0 && nextY < r.scroll.MaxY() {
			r.scrollCancel = c.After(time.Second/60, step)
		}
	}
	r.scrollCancel = c.After(time.Second/60, step)
}

func (p *Instances) instanceDragPreview(installedFn func() []minecraft.Instance, data func() InstancesData) {
	r := &p.reorder
	ui.Show(func() bool { return r.dragging.Get() && p.gridEl.Valid() }, func() {
		ui.Overlay(func() {
			ui.DynamicOn(func() string { return r.key }, func(key string) {
				if key == "" {
					return
				}
				installed := ui.Untrack(installedFn)
				index := slices.IndexFunc(installed, func(v minecraft.Instance) bool { return v.Key() == key })
				if index < 0 {
					return
				}
				v := installed[index]
				ui.Box().Key("instance-drag-preview").Style(
					style.Position(style.Absolute),
					style.Left(func() float32 { return p.gridEl.Bounds().X + r.pointer.Get().X - r.offset.X }),
					style.Top(func() float32 { return p.gridEl.Bounds().Y + r.pointer.Get().Y - r.offset.Y }),
					style.Width(func() style.Length { return style.Px(r.card.Get().W) }),
					style.Height(func() style.Length { return style.Px(r.card.Get().H) }),
					style.Opacity(.92),
				).PassThrough(true).Children(func() {
					if p.inline.Peek() {
						kit.RowButton("", false, nil).Style(
							style.Width(style.Fill), style.Height(style.Fill),
							style.Padding(0, 8), style.Gap(12), style.Radius(kit.RadiusM), style.Background(kit.Surface),
						).Children(func() {
							p.libraryListBody(v, data, nil, func() bool { return false })
						})
					} else {
						kit.InstanceCell(func() kit.CellData { return libraryCellData(v, ui.Untrack(data)) }, nil)
					}
				})
			})
		})
	})
}
