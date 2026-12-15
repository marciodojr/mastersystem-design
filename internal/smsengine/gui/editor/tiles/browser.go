package tiles

import (
	"fmt"
	"image"
	"slices"
	"strconv"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/marciodojr/mastersystem-design/internal/frontend/interaction"
	"github.com/marciodojr/mastersystem-design/internal/frontend/ui"
	"github.com/marciodojr/mastersystem-design/internal/romkit/tile"
)

type dock struct {
	height, offset, grab int
	resizing             bool
}
type browserState struct {
	cache                          thumbnailCache
	menu, query                    string
	search                         interaction.TextInput
	zoom, anchor                   int
	focus, ids, grid, drag, reveal bool
	extra                          []int
}

func (e *editor) tileID(slot int) tile.TileID {
	if e.project.Catalog != nil {
		return e.project.Catalog.Slots[slot].ID
	}
	return tile.TileID(slot + 1)
}

func (l editorLayout) browserGrip() image.Rectangle {
	return box(l.browser.Min.X, l.browser.Min.Y-6, l.browser.Dx(), 12)
}

func (e *editor) dockInput(l editorLayout, clicked bool) bool {
	if l.browser.Empty() {
		return false
	}
	d := &e.docks[e.mode()]
	if clicked && e.cursor.In(l.browserGrip()) {
		d.resizing = true
		d.grab = e.cursor.Y - l.browser.Min.Y
	}
	if !d.resizing {
		return false
	}
	d.height = max(100, min(e.size.Y-400, l.browser.Max.Y-e.cursor.Y+d.grab))
	e.browser.reveal = true
	d.resizing = e.Events.MouseHeld()
	return true
}

func (l editorLayout) trigger() ui.Dropdown {
	return ui.NewDropdown(box(l.browser.Min.X+8, l.browser.Min.Y, 148, 48)).Above()
}

func (l editorLayout) find() image.Rectangle {
	return box(l.browser.Min.X+162, l.browser.Min.Y+9, 75, 30)
}

func (l editorLayout) op(i int) image.Rectangle {
	return box(l.browser.Max.X-ui.ButtonMargin*2-(len(browserOps)-i)*(ui.PanelButtonHeight+3), l.find().Min.Y, ui.PanelButtonHeight+1, ui.PanelButtonHeight)
}

func (e *editor) menuControls() tileControls {
	switch e.browser.menu {
	case "arrange":
		return arrangeOps
	case "sets":
		return setsOps
	}
	return tilesOps
}

func (e *editor) menuBounds(l editorLayout) ui.Dropdown {
	return ui.NewDropdown(box(l.op(0).Min.X, l.browser.Min.Y, 186, 48)).Above()
}

func (e *editor) drawMenus(s *ebiten.Image, l editorLayout) {
	if l.browser.Empty() {
		return
	}
	e.tileFilter.DrawMenu(s, e.face, l.trigger(), e.project)
	if e.browser.menu != "" {
		menu := e.menuBounds(l)
		for i, item := range e.menuControls() {
			theme.DrawDropdownOption(s, e.face, menu, i, item.label, e.cursor.In(menu.Row(i)))
		}
	}
	if e.setName != nil {
		r := box(l.browser.Min.X+6, l.browser.Min.Y+6, l.browser.Dx()-12, 36)
		rect(s, r, theme.Canvas)
		theme.DrawTextInput(s, e.face, box(r.Min.X, r.Min.Y, r.Dx()-240, 36), e.setName.field, e.setName.name, tileLabels["set_name"], true)
		e.caption(s, box(r.Max.X-230, r.Min.Y, 230, 36), interaction.ConfirmationHelp(tileLabels["set_help"]))
	}
}

func (e *editor) tileOp(id string) {
	b := &e.browser
	set := e.activeSet()
	switch id {
	case "sets", "arrange":
		b.menu = id
	case "add", "duplicate":
		if e.tileLimit != nil && len(e.project.Tiles) >= e.tileLimit() {
			e.report("Tile limit reached.", true)
			return
		}
		var t tile.Tile
		if id == "duplicate" {
			if e.sheet != nil {
				t = e.sheet.pixels[e.sheet.active]
			} else {
				t = e.project.Tiles[e.selectedTile]
			}
		}
		if err := e.project.AddTiles(set.ID, []tile.Tile{t}); err != nil {
			e.report(err.Error(), true)
			return
		}
		e.selectedTile = len(e.project.Tiles) - 1
		e.resetArt()
		e.showRoom = false
		e.markDirty()
	case "remove":
		e.confirmRemoval(false)
	case "left":
		e.navigateTiles(-1, true)
	case "right":
		e.navigateTiles(1, true)
	case "copy", "paste":
		e.showRoom = false
		e.applyPixels(id)
	case "in", "out":
		b.zoom = max(1, min(8, b.zoom+map[string]int{"in": 1, "out": -1}[id]))
		if b.zoom > 5 && e.docks[0].height < 120 {
			e.docks[0].height = 180
		}
		b.reveal = true
	case "ids":
		b.ids = !b.ids
	case "grid":
		b.grid = !b.grid
	case "expand":
		d := &e.docks[tileModeEditor]
		if d.height > 110 {
			b.zoom = min(b.zoom, 5)
			d.height = 0
		} else {
			d.height = 252
		}
		b.reveal = true
	}
}

type thumbGrid struct {
	area                   image.Rectangle
	cols, size, first, end int
}

func (e *editor) thumbs(l editorLayout, count int) thumbGrid {
	area := l.browser.Inset(8)
	area.Min.Y += 38
	size := min(area.Dy()/8, max(1, e.browser.zoom)) * 8
	if e.setLibrary.open {
		size = min(area.Dy()/8, e.setLibrary.zoomStep()) * 8
	}
	cols := max(1, area.Dx()/size)
	rows := max(1, area.Dy()/size)
	d := &e.docks[e.mode()]
	if e.mode() == tileModeEditor && e.browser.reveal {
		row := max(0, slices.Index(e.browserSlots(), e.selectedTile)) / cols
		d.offset = max(row-rows+1, min(d.offset, row))
		e.browser.reveal = false
	}
	d.offset = min(max(0, d.offset), max(0, (count+cols-1)/cols-rows))
	return thumbGrid{area, cols, size, d.offset * cols, min(count, (d.offset+rows)*cols)}
}

func (g thumbGrid) cell(i int) image.Rectangle {
	return box(g.area.Min.X+i%g.cols*g.size, g.area.Min.Y+(i-g.first)/g.cols*g.size, g.size, g.size)
}

func (g thumbGrid) at(c image.Point) int {
	p := c.Sub(g.area.Min).Div(g.size)
	i := g.first + p.Y*g.cols + p.X
	if c.In(g.area) && p.X < g.cols && i < g.end {
		return i
	}
	return -1
}

func (e *editor) drawTileList(s *ebiten.Image, l editorLayout) {
	b := &e.browser
	slots := e.browserSlots()
	project := e.project
	active := e.selectedTile
	if e.setLibrary.open {
		project = e.setLibrary.preview
		project.Palette = e.libraryPalette(project)
		active = e.setLibrary.tile
		slots = e.browserBuffer[:len(project.Tiles)]
		for i := range slots {
			slots[i] = i
		}
		e.caption(s, box(l.browser.Min.X+10, l.browser.Min.Y+8, l.browser.Dx()-18, 30), fmt.Sprintf("Set contents    %d / %d     •     Wheel to scroll    "+interaction.Gesture("canvas.zoom").Label()+" + wheel to zoom", min(active+1, len(slots)), len(slots)))
	} else {
		theme.DrawTextInput(s, e.face, l.find(), b.search, b.query, tileLabels["find"], true)
		summary := fmt.Sprintf("%d tiles · %d×", len(slots), min(b.zoom, (l.browser.Dy()-54)/8))
		if e.sheet != nil && len(e.sheet.layout.Stored) > 0 {
			summary = fmt.Sprintf("%d in slots · %d stored", len(slots), len(e.sheet.layout.Stored))
		}
		e.caption(s, box(l.find().Max.X+6, l.find().Min.Y, l.op(0).Min.X-l.find().Max.X-8, 30), summary)
		for i, op := range browserOps {
			r := l.op(i)
			e.button(s, r, op.label, op.id == "ids" && b.ids || op.id == "grid" && b.grid || op.id == "expand" && l.browser.Dy() > 110)
			if e.cursor.In(r) {
				ui.Hint(s, r, interaction.Shortcut("tile.browser."+op.id).Hint(op.hint))
			}
		}
	}
	g := e.thumbs(l, len(slots))
	for i := g.first; i < g.end; i++ {
		slot := slots[i]
		r := g.cell(i)
		ui.Pointer(s, r)
		if !e.setLibrary.open {
			project.Palette = e.previewBank(slot, e.colors.bank)
		}
		b.cache.draw(s, r, project, slot)
		if b.grid && !e.setLibrary.open {
			border(s, r, 1, theme.Border)
		}
		id := tile.TileID(i + 1)
		if !e.setLibrary.open {
			id = e.tileID(slot)
		}
		if b.ids && !e.setLibrary.open && g.size >= 32 {
			tag := box(r.Min.X+2, r.Min.Y+2, min(g.size-4, 34), 17)
			rect(s, tag, theme.Canvas)
			e.caption(s, tag, fmt.Sprint(id))
		}
		switch {
		case !e.setLibrary.open && ((e.sheet == nil && slices.Contains(e.art.slots, slot)) || slices.Contains(b.extra, slot)):
			ui.DrawSelectedCell(s, r.Min, r.Dx(), image.Point{}, func(p image.Point) bool { return p == (image.Point{}) })
		case slot == active:
			border(s, r, 2, theme.Caution)
		case e.cursor.In(r):
			border(s, r, 1, theme.Text)
		}
		if e.cursor.In(r) {
			ui.Hint(s, r, fmt.Sprintf("Select tile #%d", id))
		}
	}
}

func (e *editor) selectRectangle(slots []int, cols, first, last int) bool {
	if cols <= 0 {
		return false
	}
	x0, y0 := first%cols, first/cols
	x1, y1 := last%cols, last/cols
	r := image.Rect(x0, y0, x1, y1)
	if first < 0 || last < 0 || r.Max.Y*cols+r.Max.X >= len(slots) {
		return false
	}
	e.resetArt()
	e.selectedTile = slots[last]
	for y := r.Min.Y; y <= r.Max.Y; y++ {
		e.art.slots = append(e.art.slots, slots[y*cols+r.Min.X:y*cols+r.Max.X+1]...)
	}
	e.art.columns = r.Dx() + 1
	return true
}

func (e *editor) browserInput(l editorLayout, clicked bool) bool {
	b := &e.browser
	c := e.cursor

	if e.Events.Pressed("cancel") && !b.focus && !e.overflow {
		if b.menu != "" || e.tileFilter.Open {
			b.menu = ""
			e.tileFilter.Open = false
		} else if !e.art.selection.Empty() {
			e.art.selection = image.Rectangle{}
			if e.sheet != nil {
				e.sheet.mask = nil
			}
		} else {
			e.resetArt()
		}
		return true
	}
	if l.browser.Empty() || e.overflow {
		return false
	}
	wheel := e.Events.WheelY
	if b.menu != "" {
		if clicked {
			i := e.menuBounds(l).RowAt(c, len(e.menuControls()))
			items := e.menuControls()
			menu := b.menu
			b.menu = ""
			if i >= 0 {
				if menu == "arrange" {
					size := map[string]image.Point{"one": {1, 1}, "wide": {2, 1}, "tall": {1, 2}, "square": {2, 2}, "large": {4, 4}}[items[i].id]
					slots := e.browserSlots()
					start := slices.Index(slots, e.selectedTile)
					count := size.X * size.Y
					if start < 0 || start+count > len(slots) {
						e.report("Not enough tiles after the active tile in this set.", true)
						return true
					}
					e.selectRectangle(slots[start:start+count], size.X, count-1, 0)
					e.showRoom = false
				} else if menu == "sets" {
					set := e.activeSet()
					switch items[i].id {
					case "new_sheet":
						e.setName = &setNameEdit{blank: true}
					case "resize_sheet":
						if sheet, ok := e.project.SheetFor(set.ID); ok {
							e.sizing = true
							e.arrangement = &sheet
						} else {
							e.report("Arrange this set as a sheet first.", true)
						}
					case "arrange_sheet":
						e.beginArrangement(set.ID)
					case "artwork":
						e.openImport()
					case "new":
						e.setName = &setNameEdit{}
					case "rename":
						e.setName = &setNameEdit{id: set.ID, name: set.Name}
					case "duplicate":
						e.setName = &setNameEdit{copyFrom: set.ID, name: set.Name + " Copy"}
					case "remove":
						e.confirmRemoval(true)
					}
					if e.setName != nil {
						e.setName.field.Focus(e.setName.name)
					}
				} else {
					e.execute("tile.browser."+items[i].id, l)
				}
			}
		}
		return true
	}
	if e.tileFilter.Open || clicked && c.In(l.trigger().Trigger()) {
		b.focus = false
		b.search.Blur()
		if clicked && e.tileFilter.ClickMenu(c, l.trigger(), e.project) {
			if !e.openSheet(e.tileFilter.Set) {
				e.resetArt()
				e.selectFilteredTile()
			}
		}
		e.tileFilter.ScrollMenu(l.trigger(), c, e.project, wheel)
		return true
	}
	slots := e.browserSlots()
	var captured bool
	b.query, captured = b.search.Update(e.Events, l.find(), c, clicked, b.query, 20, func(r rune) bool { return r >= '0' && r <= '9' })
	b.focus = captured && !e.Events.Pressed("cancel") && !e.Events.Pressed("confirm")
	if captured {
		if e.Events.Pressed("confirm") {
			id, _ := strconv.ParseUint(b.query, 10, 64)
			for _, slot := range slots {
				if uint64(e.tileID(slot)) == id {
					e.resetArt()
					e.selectedTile = slot
					e.showRoom = false
					return true
				}
			}
			e.report("No matching tile in this set.", true)
		}
		return true
	}
	if clicked {
		for i, op := range browserOps {
			if c.In(l.op(i)) {
				e.execute("tile.browser."+op.id, l)
				return true
			}
		}
	}
	g := e.thumbs(l, len(slots))
	for i, k := range []interaction.Shortcut{"tile.navigate.left", "tile.navigate.right", "tile.navigate.up", "tile.navigate.down"} {
		if e.Events.Pressed(k) && len(slots) > 0 {
			e.resetArt()
			e.navigateTiles([]int{-1, 1, -g.cols, g.cols}[i], false)
			return true
		}
	}
	if c.In(l.browser) && wheel != 0 && e.Events.Held("canvas.zoom") {
		if wheel > 0 {
			e.execute("tile.browser.in", l)
		} else {
			e.execute("tile.browser.out", l)
		}
		return true
	}
	if c.In(l.browser) && wheel != 0 {
		e.docks[tileModeEditor].offset -= wheelStep(wheel)
		return true
	}
	index := g.at(c)
	if b.drag {
		if !e.Events.MouseHeld() {
			b.drag = false
		} else if index >= 0 && slots[index] != e.selectedTile {
			e.selectRectangle(slots, g.cols, b.anchor, index)
		}
		return true
	}
	if index < 0 {
		return false
	}
	right := e.Events.Right.Clicked
	if !clicked && !right {
		return false
	}
	active := e.selectedTile
	extra := b.extra
	e.resetArt()
	e.selectedTile = slots[index]
	e.showRoom = false
	switch {
	case right:
		b.menu = "tiles"
	case e.Events.Held("tile.toggle_selection"):
		if len(extra) == 0 {
			extra = []int{active}
		}
		if j := slices.Index(extra, e.selectedTile); j >= 0 && len(extra) > 1 {
			extra = slices.Delete(extra, j, j+1)
			e.selectedTile = extra[len(extra)-1]
		} else if j < 0 {
			extra = append(extra, e.selectedTile)
		}
		b.extra = extra
	case e.Events.Held("tile.range_selection"):
		start := max(0, slices.Index(slots, active))
		b.extra = slices.Clone(slots[min(start, index) : max(start, index)+1])
	default:
		b.drag = true
		b.anchor = index
	}
	return true
}
