package tiles

import (
	"image"
	"slices"
	"strconv"
	"strings"

	"github.com/marciodojr/mastersystem-design/internal/edit"

	"github.com/marciodojr/mastersystem-design/internal/romkit/tile"
	"github.com/marciodojr/mastersystem-design/internal/romkit/tilemap"
)

// An explicit selection keeps its identity even when another group shares its bounds.
type selectionSource struct {
	wholeSet     bool
	focusedGroup uint64
}

// Slots index filtered project patterns or displayed sheet occurrences.
// Disjoint browser selections never participate in pixel addressing.
type artwork struct {
	slots     []int
	columns   int
	selection image.Rectangle
	selectionSource
	mask map[image.Point]bool
	step int
}

func (a *artwork) clearSelection() {
	a.selectionSource = selectionSource{}
	a.selection = image.Rectangle{}
	a.mask = nil
	a.step = 0
}

func (e *editor) region() artwork {
	if len(e.art.slots) > 0 {
		return e.art
	}
	a := e.art
	a.slots = []int{e.selectedTile}
	a.columns = 1
	return a
}

func (a artwork) bounds() image.Rectangle {
	return box(0, 0, a.columns*8, (len(a.slots)+a.columns-1)/a.columns*8)
}

func (a artwork) area() image.Rectangle {
	if !a.selection.Empty() {
		return a.selection
	}
	return a.bounds()
}

func (a artwork) occupied(p image.Point) bool {
	return p.In(a.bounds()) && p.Y/8*a.columns+p.X/8 < len(a.slots)
}

func (a artwork) pixel(tiles []tile.Tile, p image.Point) *byte {
	slot := a.slots[p.Y/8*a.columns+p.X/8]
	return &tiles[slot][p.Y%8*8+p.X%8]
}

func (e *editor) resetArt() {
	if e.sheet != nil {
		e.zoomStep = 0
	}
	e.sheet = nil
	e.art = artwork{}
	e.pixelOffset = image.Point{}
	e.panned = false
	e.zoomShift = image.Point{}
	e.zoomAnchor = zoomAnchor{}
	e.gesture.Release()
}

type patch struct {
	size image.Point
	step int
	data []byte
	// A nil mask includes every pixel. A selected zero is distinct from a gap.
	mask []bool
}

func (p patch) includes(i int) bool { return p.mask == nil || p.mask[i] }

func (p patch) pixelCount() int {
	if p.mask == nil {
		return len(p.data)
	}
	n := 0
	for _, selected := range p.mask {
		if selected {
			n++
		}
	}
	return n
}

func (e *editor) capture(area image.Rectangle) patch {
	a := e.region()
	result := patch{size: area.Size(), step: a.step, data: make([]byte, area.Dx()*area.Dy())}
	if a.mask != nil {
		result.mask = make([]bool, len(result.data))
	}
	for i := range result.data {
		p := area.Min.Add(image.Pt(i%area.Dx(), i/area.Dx()))
		if result.mask != nil {
			result.mask[i] = e.selectedPixel(p)
			if !result.mask[i] {
				continue
			}
		}
		if a.occupied(p) {
			result.data[i] = *a.pixel(e.paintTiles(), p)
		}
	}
	return result
}

func (a artwork) canRotate() bool {
	r := a.area()
	return a.mask == nil && !r.Empty() && r.Dx() == r.Dy() && a.occupied(r.Max.Sub(image.Pt(1, 1)))
}

func (e *editor) applyPixels(action string) {
	if action == "paste" {
		e.pastePixels()
		return
	}
	if (action == "fill" || action == "clear") && e.art.selection.Empty() {
		return
	}
	a := e.region()
	r := a.area()
	if (action == "rotate_left" || action == "rotate_right") && !a.canRotate() {
		e.report(tileLabels["rotate_square"], true)
		return
	}
	supportsMask := action == "clear" || action == "fill" || action == "copy" || action == "cut"
	if e.art.mask != nil && !supportsMask {
		e.report(tileLabels["transform_rectangle"], true)
		return
	}
	if !supportsMask && len(a.slots) == 1 && r == a.bounds() {
		transform := tileTransforms[action]
		if transform != tilemap.Identity {
			pattern := &e.paintTiles()[a.slots[0]]
			if result := transform.Apply(*pattern); result != *pattern {
				*pattern = result
				e.finishPixels()
			}
			return
		}
	}
	if a.mask == nil && !a.occupied(r.Max.Sub(image.Pt(1, 1))) && action != "clear" && action != "fill" {
		e.report("Select a rectangle without empty cells.", true)
		return
	}
	outline := action == "fill" && e.Events.Shift
	contains := func(p image.Point) bool { return p.In(r) && a.occupied(p) && e.selectedPixel(p) }
	src := e.capture(r)
	if action == "copy" {
		e.clip = src
		count := src.pixelCount()
		label := tileLabels["copied_pixels"]
		if count == 1 {
			label = tileLabels["copied_pixel"]
		}
		e.report(strings.ReplaceAll(label, "{count}", strconv.Itoa(count)), false)
		return
	}
	w, h := r.Dx(), r.Dy()
	pass := paintPass{bank: e.inkSlot()}
	changed := false
	for i, v := range src.data {
		x, y := i%w, i/w
		switch action {
		case "fill":
			if outline && !edit.SelectionEdge(r.Min.Add(image.Pt(x, y)), contains) {
				continue
			}
			if !src.includes(i) || !contains(r.Min.Add(image.Pt(x, y))) {
				continue
			}
			v = e.resolveInk(&pass, r.Min.Add(image.Pt(x, y)), e.selectedColor)
			if pass.conflict {
				e.rejectInk(pass, "fill_conflict")
				return
			}
		case "cut", "clear":
			v = 0
		case "flip_horizontal":
			v = src.data[y*w+w-1-x]
		case "flip_vertical":
			v = src.data[(h-1-y)*w+x]
		case "rotate_left":
			v = src.data[x*w+w-1-y]
		case "rotate_right":
			v = src.data[(h-1-x)*w+y]
		case "shift":
			v = src.data[y*w+(x+w-1)%w]
		}
		if src.includes(i) && v != src.data[i] && a.occupied(r.Min.Add(image.Pt(x, y))) {
			*a.pixel(e.paintTiles(), r.Min.Add(image.Pt(x, y))) = v
			changed = true
		}
	}
	if changed {
		// A repeated Cut on cleared pixels must keep the original clipboard.
		if action == "cut" {
			e.clip = src
		}
		if action == "fill" {
			e.finishPaint(pass, nil)
		} else {
			e.finishPixels()
		}
	}
}

type stroke struct {
	paintPass
	outside         map[image.Point]byte
	toggle          bool
	rangeSelection  bool
	priorMask       map[image.Point]bool
	right, dirty    bool
	step, priorStep int
	origin          image.Point
	ink             byte
	before          []tile.Tile
	revision        uint64
	prior           image.Rectangle
}

func (e *editor) usesInkBrush() bool { return e.tool == "pencil" || e.tool == "line" }

func (e *editor) canGrow() bool {
	return e.sheet != nil && e.usesInkBrush() && e.art.selection.Empty() && e.art.mask == nil
}

func (e *editor) startStroke(p image.Point, right bool) {
	e.cancelStroke()
	a := e.region()
	if e.tool == "pick" {
		v := *a.pixel(e.paintTiles(), p)
		if e.sheet != nil && !e.spritePreview() {
			bank := e.sheet.layout.Cells[p.Y/8*a.columns+p.X/8].Palette == 1
			if right {
				e.colors.secondaryBank = bank
			} else {
				e.colors.bank = bank
			}
		}
		if right {
			e.secondary = v
		} else {
			e.selectedColor = v
		}
		return
	}
	step := 1
	rangeSelection := e.tool == "select" && e.Events.Held("tile.range_selection")
	priorTileSelection := e.tileSelection
	priorSource := e.art.selectionSource
	if rangeSelection {
		e.tool = "select_tiles"
		e.tileSelection = true
	}
	if e.tool == "select_tiles" {
		step = 8
	}
	toggle := e.Events.Held("tile.toggle_selection") && e.art.step == step
	s := stroke{
		toggle: toggle, rangeSelection: rangeSelection, step: step,
		priorStep: e.art.step, priorMask: e.art.mask, prior: e.art.selection,
		right: right, dirty: e.dirty, origin: p, ink: e.selectedColor,
		before: slices.Clone(e.paintTiles()), revision: e.editRevision,
	}
	s.bank = e.inkSlot()
	if right {
		s.ink = e.secondary
		if !e.spritePreview() {
			s.bank = 0
			if e.colors.secondaryBank {
				s.bank = 1
			}
		}
	}
	if e.tool == "erase" {
		s.ink = 0
	}
	e.stroke = s
	e.lastCell = p
	e.gesture.Begin(p, e.dragStroke, func(committed bool) {
		if !committed {
			copy(e.paintTiles(), e.stroke.before)
			e.dirty = e.stroke.dirty
			e.editRevision = e.stroke.revision
			e.art.selection = e.stroke.prior
			e.art.selectionSource = priorSource
			e.art.mask, e.art.step = e.stroke.priorMask, e.stroke.priorStep
			if e.stroke.rangeSelection {
				e.tool = "select"
				e.tileSelection = priorTileSelection
			}
		} else if e.stroke.conflict {
			e.rejectInk(e.stroke.paintPass, "stroke_conflict")
		} else if e.sheet != nil && (!slices.Equal(e.paintTiles(), e.stroke.before) || len(e.stroke.outside) > 0) {
			e.finishPaint(e.stroke.paintPass, e.stroke.outside)
		} else if e.editRevision != e.stroke.revision {
			e.changes.Commit(e.project, e.editRevision)
		}
		e.stroke = stroke{}
	})
}

func (e *editor) cancelStroke() { e.gesture.Cancel() }

// Even tips place the pointer on the upper-left of the four center pixels.
func (e *editor) tipBounds(center image.Point) image.Rectangle {
	size := 1
	if e.usesInkBrush() || e.tool == "erase" {
		size = max(1, e.brushSize)
	}
	offset := (size - 1) / 2
	return box(center.X-offset, center.Y-offset, size, size)
}

func (e *editor) dragStroke(p image.Point) {
	a := e.region()
	s := &e.stroke
	if e.selecting() {
		e.selectShape(p, a, s)
		e.lastCell = p
		return
	}
	from := e.lastCell
	if e.tool == "line" {
		// Rebuild from the press snapshot so a moving endpoint never leaves a trail.
		from = s.origin
		copy(e.paintTiles(), s.before)
		s.outside = nil
		s.paintPass = paintPass{bank: s.bank}
	}
	area := a.area()
	changed := false
	recordPixel := func(q image.Point) {
		if e.tool == "pencil" {
			s.pencilChanges++
			s.pencilPixel = q
		}
	}
	put := func(q image.Point) {
		if e.canGrow() && !a.occupied(q) && s.ink != 0 {
			if s.outside == nil {
				s.outside = map[image.Point]byte{}
			}
			if _, seen := s.outside[q]; !seen {
				recordPixel(q)
			}
			s.outside[q] = s.ink
			return
		}
		if e.selectedPixel(q) && q.In(area) && a.occupied(q) {
			v := a.pixel(e.paintTiles(), q)
			ink := s.ink
			if e.usesInkBrush() {
				ink = e.resolveInk(&s.paintPass, q, ink)
			}
			if !s.conflict && *v != ink {
				*v = ink
				recordPixel(q)
				changed = true
			}
		}
	}
	edit.GridLine(from, p, func(center image.Point) {
		tip := e.tipBounds(center)
		for y := tip.Min.Y; y < tip.Max.Y; y++ {
			for x := tip.Min.X; x < tip.Max.X; x++ {
				put(image.Pt(x, y))
			}
		}
	})
	if changed && e.sheet == nil && e.editRevision == s.revision {
		e.markDirty()
	}
	e.lastCell = p
}

func (e *editor) selecting() bool {
	return e.tool == "select" || e.tool == "select_tiles" || e.tool == "wand"
}

func (e *editor) selectShape(p image.Point, a artwork, s *stroke) {
	region := edit.GridRectangle(s.origin, p, s.step)
	e.art.selectionSource = selectionSource{}
	e.art.step = s.step
	e.art.mask = nil
	if s.toggle || e.tool == "wand" || !a.occupied(region.Max.Mul(s.step).Sub(image.Pt(1, 1))) {
		tiles := e.paintTiles()
		ink := *a.pixel(tiles, s.origin)
		cells := edit.SelectionShape(e.tool, s.origin, p, s.step, func(q image.Point) bool { return a.occupied(q) && *a.pixel(tiles, q) == ink })
		if s.toggle {
			prior := s.priorMask
			if prior == nil && !s.prior.Empty() {
				prior = edit.GridSelection(nil, image.Rectangle{Min: s.prior.Min.Div(s.step), Max: s.prior.Max.Div(s.step)}, false)
			}
			edit.ToggleCells(cells, prior)
		}
		region = image.Rectangle{}
		for pt := range cells {
			if !a.occupied(pt.Mul(s.step)) {
				delete(cells, pt)
				continue
			}
			region = region.Union(box(pt.X, pt.Y, 1, 1))
		}
		if region.Dx()*region.Dy() != len(cells) {
			e.art.mask = cells
		}
	}
	e.art.selection = image.Rectangle{Min: region.Min.Mul(s.step), Max: region.Max.Mul(s.step)}
}

func (e *editor) selectedPixel(p image.Point) bool {
	return e.art.mask == nil || e.art.mask[p.Div(e.art.step)]
}
