package tiles

import (
	"fmt"
	"image"
	"image/color"
	"math"
	"strings"
	"time"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/marciodojr/mastersystem-design/internal/frontend/interaction"
	"github.com/marciodojr/mastersystem-design/internal/frontend/tilepreview"
	"github.com/marciodojr/mastersystem-design/internal/frontend/ui"
	"github.com/marciodojr/mastersystem-design/internal/romkit/tile"
)

type sheetBrowser struct {
	query         string
	delay         searchDelay
	applied       string
	matches       []tile.TileSet
	matchRevision uint64
	search        interaction.TextInput

	wheelRows float64
	zoom      int
	offset    int
	reveal    bool
	previews  map[tile.SetID]sheetPreview
}
type sheetPreview struct {
	image    *ebiten.Image
	revision uint64
	palettes tile.PalettePair
}

func (b *sheetBrowser) dispose() {
	for _, p := range b.previews {
		p.image.Dispose()
	}
	b.previews = nil
}

// Rasterize the same oriented occurrences as the canvas, including stored
// patterns. Only visible cards hold textures, bounded even for long strips.
func (e *editor) sheetThumbnail(set tile.TileSet) *ebiten.Image {
	b := &e.browser.sheets
	palettes := e.artworkPair(set)
	if item, ok := b.previews[set.ID]; ok {
		if item.revision == e.editRevision && item.palettes == palettes {
			return item.image
		}
		item.image.Dispose()
		delete(b.previews, set.ID)
	}
	img := e.sheetRaster(set, palettes)
	if img == nil {
		return nil
	}
	if b.previews == nil {
		b.previews = make(map[tile.SetID]sheetPreview)
	}
	src := ebiten.NewImageFromImage(img)
	b.previews[set.ID] = sheetPreview{src, e.editRevision, palettes}
	return src
}

func (e *editor) sheetRaster(set tile.TileSet, palettes tile.PalettePair) *image.RGBA {
	banks := tilepreview.Colors(palettes)
	s, ok := e.project.SheetFor(set.ID)
	if !ok {
		return nil
	}
	patterns, err := e.project.SheetPixels(set.ID)
	if err != nil {
		return nil
	}
	size := image.Pt(s.Columns, s.Rows).Mul(8)
	if longest := max(size.X, size.Y); longest > 512 {
		size = size.Mul(512).Div(longest)
	}
	img := image.NewRGBA(box(0, 0, max(1, size.X), max(1, size.Y)))
	for y := range img.Rect.Dy() {
		py := y * s.Rows * 8 / img.Rect.Dy()
		for x := range img.Rect.Dx() {
			px := x * s.Columns * 8 / img.Rect.Dx()
			i := py/8*s.Columns + px/8
			if i >= len(patterns) {
				continue
			}
			bank := s.Cells[i].Palette
			img.SetRGBA(x, y, banks[bank][patterns[i][py%8*8+px%8]])
		}
	}
	return img
}

func (l editorLayout) setSearch() image.Rectangle {
	return box(l.browser.Min.X+133, l.browser.Min.Y+8, 190, 30)
}
func (l editorLayout) setActions() image.Rectangle {
	const size = ui.IconOnlyButtonSize
	width := len(setsOps)*(size+tileToolbar.Gap) - tileToolbar.Gap
	return box(l.browser.Max.X-10-width, l.browser.Min.Y+6, width, size)
}

func (l editorLayout) setButton(i int) image.Rectangle {
	r := l.setActions()
	return box(r.Min.X+i*(r.Dy()+tileToolbar.Gap), r.Min.Y, r.Dy(), r.Dy())
}

var setIcons = map[string]string{
	"artwork": "Import", "new_sheet": "New", "resize_sheet": "Fit", "rename": "Pencil", "duplicate": "Duplicate", "remove": "Delete",
}

func (e *editor) drawSetActions(screen *ebiten.Image, l editorLayout) {
	for i, op := range setsOps {
		r := l.setButton(i)
		state := ui.SelectionState(false, e.cursor.In(r))
		if op.id == "artwork" {
			op.label = e.importArtworkHint()
		}
		icon := setIcons[op.id]
		if icon == "Pencil" {
			theme.DrawToolbarButton(screen, e.face, r, ui.IconOnly, op.label, state, func(x, y float32, tint color.Color) { drawToolIcon(screen, icon, x, y, tint) })
		} else {
			theme.DrawActionFormat(screen, e.face, r, ui.IconOnly, op.label, icon, state)
		}
		ui.Hint(screen, r, op.label)
	}
}

func (e *editor) chooseSet(id tile.SetID) {
	e.browser.sheets.reveal = true
	if !e.openSheet(id) {
		e.resetArt()
		e.report("Could not open this tile set.", true)
	}
}

func (b *sheetBrowser) applySearch() {
	b.delay.Cancel()
	b.applied = strings.ToLower(strings.TrimSpace(b.query))
	b.offset = 0
	b.wheelRows = 0
	b.matches = nil
}

func (b *sheetBrowser) results(sets []tile.TileSet, revision uint64) []tile.TileSet {
	if b.applied == "" {
		return sets
	}
	if b.matches == nil || b.matchRevision != revision {
		b.matches = make([]tile.TileSet, 0, len(sets))
		for _, set := range sets {
			if strings.Contains(strings.ToLower(set.Name), b.applied) {
				b.matches = append(b.matches, set)
			}
		}
		b.matchRevision = revision
	}
	return b.matches
}

// A filtered-out sheet has no position in the grid. Start at the first
// match, regardless of direction, and keep an empty list unselected.
func sheetArrowTarget(active, count, cols int, key interaction.Shortcut) int {
	if count == 0 {
		return -1
	}
	if active < 0 {
		return 0
	}
	switch key {
	case "tile.navigate.left":
		return max(0, active-1)
	case "tile.navigate.right":
		return min(count-1, active+1)
	case "tile.navigate.up":
		if active >= cols {
			return active - cols
		}
	case "tile.navigate.down":
		if (active/cols+1)*cols < count {
			return min(count-1, active+cols)
		}
	}
	return active
}

// Carry partial rows between wheel samples, but never make a reversal
// pay back motion in the previous direction.
func (b *sheetBrowser) scrollRows(delta float64, last int) {
	if delta*b.wheelRows < 0 {
		b.wheelRows = 0
	}
	b.wheelRows += delta
	// Repeated decimal fractions can land just short of a whole row.
	if nearest := math.Round(b.wheelRows); math.Abs(nearest-b.wheelRows) < 1e-9 {
		b.wheelRows = nearest
	}
	whole, fraction := math.Modf(b.wheelRows)
	b.offset = min(last, max(0, b.offset+int(whole)))
	b.wheelRows = fraction
	if (b.offset == 0 && fraction < 0) || (b.offset == last && fraction > 0) {
		b.wheelRows = 0
	}
	b.reveal = false
}

// Each source owns its selection and textures. Only the Editor exposes
// editing actions. Browse and Publish must never open a project tab here.
type sheetSource struct {
	title, empty, verb string
	count, active      int
	selectAt           func(int)
	card               func(int) (string, string, *ebiten.Image)
	visible            func(first, end int, drawing bool)
}

func (e *editor) activeBrowser() *sheetBrowser {
	if !e.setLibrary.open {
		return &e.browser.sheets
	}
	if e.setLibrary.publish {
		return &e.setLibrary.publishBrowser
	}
	return &e.setLibrary.browse
}

func (e *editor) applyBrowserSearch(b *sheetBrowser) {
	b.applySearch()
	if b == &e.setLibrary.browse {
		e.setLibrary.filterEntries()
	}
}

func (b *sheetBrowser) clearSearchHint() string {
	if b.search.Focused() && b.applied != "" {
		return tileLabels["library_clear_search"]
	}
	return ""
}

func (e *editor) sheetSource(b *sheetBrowser) sheetSource {
	if b == &e.setLibrary.browse {
		return e.librarySource()
	}
	sets := b.results(e.project.Catalog.Sets, e.editRevision)
	id := e.activeSet().ID
	src := sheetSource{title: tileLabels["project_sets"], empty: tileLabels["library_none"], verb: "Open ", count: len(sets), active: -1}
	if b == &e.setLibrary.publishBrowser {
		id = e.setLibrary.local
		src.verb = "Preview "
		src.selectAt = func(i int) { e.selectLocalTileSet(sets[i]) }
	} else {
		src.selectAt = func(i int) { e.chooseSet(sets[i].ID) }
	}
	for i, set := range sets {
		if set.ID == id {
			src.active = i
			break
		}
	}
	src.visible = func(first, end int, drawing bool) {
		if drawing {
			e.browser.sheets.keepVisible(sets[first:end])
		}
	}
	src.card = func(i int) (string, string, *ebiten.Image) {
		set := sets[i]
		sheet, _ := e.project.SheetFor(set.ID)
		return set.Name, fmt.Sprintf("%d × %d tiles", sheet.Columns, sheet.Rows), e.sheetThumbnail(set)
	}
	return src
}

func (b *sheetBrowser) columns(area image.Rectangle) int {

	return max(1, area.Dx()/b.cardWidth())
}

// Drawing, pointer hit tests and keyboard navigation share the card grid.
func (e *editor) sheetList(screen *ebiten.Image, l editorLayout, clicked bool) bool {
	b := e.activeBrowser()
	editing := b == &e.browser.sheets
	search, actions := l.setSearch(), l.setActions()
	c := e.cursor
	captured := false
	if screen == nil {
		old := b.query
		// Search only filters cards. Enter must not blur, select or flush the debounce.
		in := e.Events
		if b.search.Focused() && in.Pressed("confirm") {
			in.Keys = nil
		}
		b.query, captured = e.editSearch(in, &b.search, search, clicked, b.query)
		if b.delay.ready(time.Now(), old, b.query, in, captured) {
			e.applyBrowserSearch(b)
		}
		if editing && clicked && c.In(actions) {
			for i, op := range setsOps {
				if c.In(l.setButton(i)) {
					e.setAction(op.id)
					break
				}
			}
			return true
		}
	}
	src := e.sheetSource(b)
	active := src.active
	choose := func(i int) { b.reveal = true; src.selectAt(i) }
	area := l.browser.Inset(9)
	area.Min.Y += 34
	cols := b.columns(area)
	rows := max(1, area.Dy()/b.cardHeight())
	width, height := area.Dx()/cols, area.Dy()/rows
	last := max(0, (src.count+cols-1)/cols-rows)
	if screen == nil {
		overCards := c.In(area)
		pointerFree := !e.Events.MouseHeld() && !e.Events.Middle.Down
		if overCards && pointerFree {
			delta := 0
			switch {
			case e.Events.Primary:
				delta = wheelStep(e.Events.WheelY)
			case !e.HasTextFocus() && e.Events.Pressed("tile.zoom_in"):
				delta = 1
			case !e.HasTextFocus() && e.Events.Pressed("tile.zoom_out"):
				delta = -1
			}
			if delta != 0 {
				b.wheelRows = 0
				next := max(-1, min(3, b.zoom+delta))
				if next == b.zoom {
					return true
				}
				row := min(rows-1, (c.Y-area.Min.Y)/height)
				col := min(cols-1, (c.X-area.Min.X)/width)
				anchor := min(src.count-1, (b.offset+row)*cols+col)
				b.zoom = next
				newCols := b.columns(area)
				newRows := max(1, area.Dy()/b.cardHeight())
				b.offset = max(0, anchor/newCols-min(row, newRows-1))
				b.reveal = false
				return true
			}
		}
		// Search captures keys, but the pointer can still browse its results.
		if e.Events.WheelY != 0 && !e.Events.Primary && pointerFree && (overCards || (!captured && c.In(l.browser))) {
			b.scrollRows(-e.Events.WheelY, last)
		}
		for _, key := range []interaction.Shortcut{"tile.navigate.left", "tile.navigate.right", "tile.navigate.up", "tile.navigate.down"} {
			if !captured && !e.HasTextFocus() && e.Events.Pressed(key) && src.count > 0 {
				next := sheetArrowTarget(active, src.count, cols, key)
				if active != next {
					choose(next)
				}
				return true
			}
		}
	}
	if b.reveal && active >= 0 {
		b.wheelRows = 0
		b.offset = min(active/cols, max(b.offset, active/cols-rows+1))
		b.reveal = false
	}
	b.offset = max(0, min(b.offset, last))
	first := b.offset * cols
	end := min(src.count, first+rows*cols)
	if screen != nil {
		e.caption(screen, box(area.Min.X, search.Min.Y, 120, 30), src.title)
		theme.DrawTextInput(screen, e.face, search, b.search, b.query, tileLabels["search"], true)
		ui.Hint(screen, search, "Filter by name, then pick a tile set")
		if editing {
			e.drawSetActions(screen, l)
		} else {
			actions.Min.X = area.Max.X
		}
		summary := box(search.Max.X+10, search.Min.Y, actions.Min.X-search.Max.X-14, 30)
		if end == 0 {
			e.caption(screen, area, src.empty)
			if hint := b.clearSearchHint(); hint != "" {
				e.caption(screen, summary, hint)
			}
		} else {
			e.caption(screen, summary, fmt.Sprintf("%d–%d of %d", first+1, end, src.count))
		}
	}
	src.visible(first, end, screen != nil)
	if captured {
		return true
	}
	for i := first; i < end; i++ {
		r := box(area.Min.X+(i-first)%cols*width, area.Min.Y+(i-first)/cols*height, width-5, height-3)
		if screen == nil {
			if clicked && c.In(r) {
				if i != active {
					choose(i)
				}
				return true
			}
			continue
		}
		fill := theme.Control
		if i == active {
			fill = theme.Accent
		} else if c.In(r) {
			fill = theme.Hover
		}
		rect(screen, r, fill)
		if i == active {
			border(screen, r, 1, theme.Focus)
		}
		preview := box(r.Min.X+6, r.Min.Y+5, b.previewWidth(), r.Dy()-10)
		rect(screen, preview, theme.Canvas)
		name, info, texture := src.card(i)
		if texture != nil {
			drawFittedSheet(screen, preview.Inset(2), texture)
		}
		x, y := preview.Max.X+7, r.Min.Y+r.Dy()/2
		e.caption(screen, box(x, y-22, r.Max.X-x-4, 22), name)
		e.caption(screen, box(x, y, r.Max.X-x-4, 21), info)
		ui.Pointer(screen, r)
		ui.Hint(screen, r, src.verb+name+" · "+info)
	}
	// Hover alone must not consume keyboard shortcuts after Search loses focus.
	in := e.Events
	pointer := clicked || in.Right.Clicked || in.Middle.Clicked || in.MouseHeld() || in.Middle.Down || in.WheelX != 0 || in.WheelY != 0
	return screen == nil && pointer && c.In(l.browser) && !c.In(l.browserGrip())
}

func (b *sheetBrowser) keepVisible(sets []tile.TileSet) {
	for id, p := range b.previews {
		keep := false
		for _, set := range sets {
			if set.ID == id {
				keep = true
				break
			}
		}
		if !keep {
			p.image.Dispose()
			delete(b.previews, id)
		}
	}
}

func (b *sheetBrowser) cardWidth() int    { return 178 + 47*max(0, b.zoom) + 28*min(0, b.zoom) }
func (b *sheetBrowser) cardHeight() int   { return 61 + 36*max(0, b.zoom) }
func (b *sheetBrowser) previewWidth() int { return b.cardWidth() - 116 }
