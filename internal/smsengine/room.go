package smsengine

import (
	"fmt"
	"image"
	"image/color"
	"math"
	"slices"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/vector"
	"github.com/marciodojr/mastersystem-design/internal/frontend/tilepreview"
	"github.com/marciodojr/mastersystem-design/internal/frontend/ui"
	"github.com/marciodojr/mastersystem-design/internal/romkit/actor"
	"github.com/marciodojr/mastersystem-design/internal/romkit/tile"
	"github.com/marciodojr/mastersystem-design/internal/romkit/tileeditor"
	"github.com/marciodojr/mastersystem-design/internal/romkit/tilemap"
)

const (
	pickerColumns  = 7
	pickerRows     = 9
	pickerCount    = pickerColumns * pickerRows
	maxPickerCell  = 5 * tile.Side
	brushScale     = 9
	brushGap       = 20
	brushButtonGap = 4
)

var mapGridColor = color.NRGBA{R: 125, G: 145, B: 165, A: 85}

var (
	createRoom     = image.Rect(12, 108, 154, 140)
	roomTransforms = []struct {
		value tilemap.Transform
		label string
	}{
		{tilemap.FlipHorizontal, "Flip H"},
		{tilemap.FlipVertical, "Flip V"},
		{tilemap.Rotate270, "Rotate Left"},
		{tilemap.Rotate90, "Rotate Right"},
	}
)

type mapLayout struct {
	toolbar                 ui.EditorToolbar
	rail, sidebar, viewport image.Rectangle
	picker                  image.Rectangle
	pickerPanel             image.Rectangle
	context                 image.Point
	pickerCell, brushScale  int
	brush                   image.Point
}

func (w *workspace) mapLayout() mapLayout {
	content := w.contentBounds().Size()
	toolbar, columns := w.workspaceColumns(ui.ToolRailWidth, ui.InspectorWidth(content.X))
	toolbar = toolbar.CenterArtworkToolbar()
	sidebar := columns.Right
	viewport := columns.Center
	viewport.Max.Y = max(viewport.Min.Y, viewport.Max.Y-16)
	viewport.Max.X = max(viewport.Min.X, viewport.Max.X-12)
	rail := columns.Left
	rail.Min.Y = viewport.Min.Y
	priority := (mapLayout{sidebar: sidebar}).priorityDropdown()
	context := image.Pt(sidebar.Min.X+ui.PanelPadding, priority.Max.Y+4+ui.DropdownTriggerHeight+2)
	const gap, verticalPadding, gutter, minimumPadding = 10, 3, 16, 4
	panelWidth := sidebar.Max.X - ui.PanelPadding - context.X
	tileAreaWidth := panelWidth - gutter
	// Leave room for the panel padding, brush, and two rows of controls.
	controlsHeight := 2*ui.ToolbarButtonHeight + ui.ToolbarButtonGap
	availableHeight := sidebar.Max.Y - context.Y - gap - 2*verticalPadding -
		brushGap - brushScale*tile.Side - brushButtonGap - controlsHeight
	cell := min(maxPickerCell, max(tile.Side, min(
		availableHeight/pickerRows, (tileAreaWidth-2*minimumPadding)/pickerColumns,
	)/tile.Side*tile.Side))
	xPadding := (tileAreaWidth - pickerColumns*cell) / 2
	picker := context.Add(image.Pt(xPadding, gap+verticalPadding))
	pickerBounds := image.Rectangle{Min: picker, Max: picker.Add(image.Pt(pickerColumns*cell, pickerRows*cell))}
	pickerPanel := image.Rect(context.X, context.Y+gap, context.X+panelWidth, pickerBounds.Max.Y+verticalPadding)
	previewSpace := sidebar.Max.Y - pickerPanel.Max.Y - brushButtonGap - controlsHeight
	previewGap := min(brushGap, max(8, previewSpace-tile.Side))
	brush := image.Pt(context.X, pickerPanel.Max.Y+previewGap)
	previewScale := min(brushScale, max(1, (sidebar.Max.Y-brush.Y-brushButtonGap-controlsHeight)/tile.Side))
	return mapLayout{
		toolbar:     toolbar,
		rail:        rail,
		sidebar:     sidebar,
		viewport:    viewport,
		picker:      pickerBounds,
		pickerPanel: pickerPanel,
		context:     context,
		pickerCell:  cell,
		brush:       brush,
		brushScale:  previewScale,
	}
}

func (layout mapLayout) control(index int) image.Rectangle {
	return layout.tileControl(layout.brush.Add(image.Pt(0, layout.brushScale*tile.Side+brushButtonGap)), index)
}

func (layout mapLayout) tileControl(origin image.Point, index int) image.Rectangle {
	top := origin.Y + index/3*(ui.ToolbarButtonHeight+ui.ToolbarButtonGap)
	toolbar := ui.Toolbar{
		Bounds:      image.Rect(layout.sidebar.Min.X, top, layout.sidebar.Max.X, top+ui.ToolbarButtonHeight),
		Orientation: ui.ToolbarHorizontal,
	}
	offset := (layout.sidebar.Dx()-ui.ToolbarGroupWidth(3))/2 + index%3*ui.ToolbarButtonStride
	return toolbar.Button(offset)
}

func (layout mapLayout) contextButton(index int) image.Rectangle {
	top := layout.context.Y - layout.sidebar.Min.Y + index*(ui.PanelButtonHeight+ui.PanelButtonGap)
	return ui.PanelButtonBounds(layout.sidebar, top, 0, 1, ui.PanelButtonHeight)
}

func (layout mapLayout) overlayOption(index int) image.Rectangle {
	origin := layout.sidebar.Min.Add(image.Pt(ui.PanelPadding+index%2*((layout.sidebar.Dx()-2*ui.PanelPadding)/2), 30+index/2*ui.CheckboxRowHeight))
	return image.Rectangle{Min: origin, Max: origin.Add(image.Pt((layout.sidebar.Dx()-2*ui.PanelPadding)/2, ui.CheckboxRowHeight))}
}

type roomEditor struct {
	roomViewport
	hideGrid bool
	tilemap.Layers
	previewPalette      [tilemap.Rows][tilemap.Columns]uint8
	selected, pickerRow int
	pickerDrag          bool
	pickerGrab          int
	tileCount           int
	pickerFilter        tileeditor.TileSetFilter
	pickerSlots         []int
	transform           tilemap.Transform
	palette             uint8
	priority            bool
	alternatePalette    *[tile.Colors]byte
	dirty, redraw       bool
	preview             *ebiten.Image
	picker              *ebiten.Image
	brush               *ebiten.Image
	tool                roomTool
	overlays            [8]bool
	menu                roomMenu
	gameplayPreview     *ebiten.Image
	sceneSprites        int
	peakScanline        int
	moveEntity          bool
	definitionOffset    int
	inspectEnvironment  bool
	inspected           image.Point
	hasInspected        bool
	selectedEntity      string
	definition          string
	selection           map[image.Point]bool
	selectionBefore     map[image.Point]bool
	selectionStart      image.Point
	selectionDragging   bool
	selectionScenery    bool
	selectionAnchor     *image.Point
	selectionDelta      image.Point
	selectionDropValid  bool
	history             roomHistory
	solidStroke         bool
	solidVisited        [tilemap.Rows][tilemap.Columns]bool
}

type roomTool int

const (
	paintTiles roomTool = iota
	paintScenery
	paintSolid
	placeSpawn
	placePickup
	selectCells
)

var roomToolLabels = [...]string{"Visual", "Env.", "Entities", "Select"}
var roomPrimaryTools = [...]roomTool{paintTiles, paintSolid, placeSpawn, selectCells}

func (tool roomTool) layer() int {
	switch tool {
	case selectCells:
		return 3
	case paintSolid:
		return 1
	case placeSpawn, placePickup:
		return 2
	default:
		return 0
	}
}

func (layout mapLayout) tool(index int) image.Rectangle {
	return ui.ToolButtonBounds(layout.rail, index)
}

func (room *roomEditor) markDirty() {
	room.dirty, room.redraw = true, true
}

func pickerRowLimit(count int) int {
	return max(0, (count+pickerColumns-1)/pickerColumns-pickerRows)
}

func (room *roomEditor) scrollPicker(row, count int) {
	row = min(max(0, row), pickerRowLimit(count))
	if room.pickerRow != row {
		room.pickerRow = row
		room.redraw = true
	}
}

func (room *roomEditor) syncPicker(project tile.Project) {
	room.pickerSlots = project.AppendSetSlots(room.pickerSlots[:0], room.pickerFilter.Set, tilemap.PatternLimit)
	room.scrollPicker(room.pickerRow, len(room.pickerSlots))
	room.redraw = true
}

func (room *roomEditor) selectFilteredTile() {
	if len(room.pickerSlots) > 0 && !slices.Contains(room.pickerSlots, room.selected) {
		room.selected = room.pickerSlots[0]
		room.transform = tilemap.Identity
	}
	room.revealPickerTile()
}

func (room *roomEditor) revealPickerTile() {
	index := slices.Index(room.pickerSlots, room.selected)
	if index < 0 {
		return
	}
	row := index / pickerColumns
	room.scrollPicker(min(max(room.pickerRow, row-pickerRows+1), row), len(room.pickerSlots))
}

func (room *roomEditor) pickerScrollbar(layout mapLayout, count int) ui.Scrollbar {
	track := image.Rect(layout.pickerPanel.Max.X-14, layout.picker.Min.Y, layout.pickerPanel.Max.X-2, layout.picker.Max.Y)
	return ui.LayoutScrollbar(track, true, pickerRows, pickerRowLimit(count), room.pickerRow)
}

func (room *roomEditor) updatePickerScroll(cursor image.Point, clicked, pressed bool, bar ui.Scrollbar) bool {
	if !pressed || bar.Thumb.Empty() {
		room.pickerDrag = false
	}
	if clicked && !bar.Thumb.Empty() && cursor.In(bar.Track) {
		room.pickerDrag = true
		room.pickerGrab = bar.Grab(cursor)
	}
	if !room.pickerDrag {
		return false
	}
	if row := bar.OffsetAt(cursor, room.pickerGrab); row != room.pickerRow {
		room.pickerRow, room.redraw = row, true
	}
	return true
}

// swap preserves artwork in both background layers when tile slots move.
func (room *roomEditor) swap(from, to int) bool {
	if max(from, to) >= tilemap.PatternLimit {
		for row, cells := range room.Visual {
			for column, cell := range cells {
				scenery := room.Scenery[row][column]
				if cell.Tile == from || cell.Tile == to ||
					scenery != nil && (scenery.Tile == from || scenery.Tile == to) {
					return false
				}
			}
		}
	}
	room.clearHistory()
	changed := false
	update := func(cell *tilemap.Cell) {
		switch cell.Tile {
		case from:
			cell.Tile = to
			changed = true
		case to:
			cell.Tile = from
			changed = true
		}
	}
	for row, cells := range room.Visual {
		for column := range cells {
			update(&cells[column])
			if scenery := room.Scenery[row][column]; scenery != nil {
				update(scenery)
			}
		}
	}
	if changed {
		room.newRevision()
	}
	return true
}

func (w *workspace) updateRoom(cursor image.Point, clicked, pressed bool) {
	room := &w.room
	if !pressed || clicked {
		room.solidStroke = false
		room.history.strokeRecorded = false
	}
	layout := w.mapLayout()
	if room.menu != noRoomMenu {
		if clicked {
			w.updateRoomMenu(cursor, layout)
		}
		return
	}
	undo, redo := room.historyButtons(layout.toolbar)
	if clicked && (cursor.In(undo) || cursor.In(redo)) {
		room.restoreHistory(cursor.In(redo))
		return
	}
	if clicked && cursor.In(layout.toolbar.GridButton()) && room.Visual != nil {
		room.hideGrid = !room.hideGrid
		return
	}

	if room.Visual == nil {
		if clicked && cursor.In(createRoom) {
			room.recordEdit()
			room.Layers = tilemap.NewLayers()
		}
		return
	}

	if clicked && room.pickerFilter.Captures(cursor, layout.toolbar) {
		graphics, _ := w.tiles.Snapshot()
		if room.pickerFilter.Click(cursor, layout.toolbar, graphics) {
			room.pickerRow = 0
			room.syncPicker(graphics)
			room.selectFilteredTile()
		}
		return
	}
	if room.pickerFilter.Open {
		return
	}
	count := len(room.pickerSlots)
	if clicked && w.updateRoomMenu(cursor, layout) {
		return
	}
	if room.updateViewport(cursor, clicked, pressed, layout.toolbar.ZoomSlider()) {
		return
	}
	if room.tool.layer() == 2 && cursor.In(layout.sidebar) {
		_, wheel := ebiten.Wheel()
		if wheel != 0 {
			room.definitionOffset = min(max(room.definitionOffset-int(math.Copysign(1, wheel)), 0), max(0, len(w.actors.library.Entities)-1))
		}
	}
	if room.tool == selectCells && w.updateRoomSelection(cursor, layout, clicked, pressed) {
		return
	}
	if room.tool.layer() == 0 && room.updatePickerScroll(cursor, clicked, pressed, room.pickerScrollbar(layout, count)) {
		return
	}
	if clicked {
		for index, tool := range roomPrimaryTools {
			if cursor.In(layout.tool(index)) {
				if room.tool.layer() != index {
					room.tool = tool
				}
				return
			}
		}
		for index := range overlayLabels {
			if cursor.In(layout.overlayOption(index)) {
				room.overlays[index] = !room.overlays[index]
				room.redraw = true
				return
			}
		}
		if w.updateRoomContext(cursor, layout) {
			return
		}
	}
	switch {
	case clicked && room.tool.layer() == 0 && cursor.In(layout.picker):
		cell := cursor.Sub(layout.picker.Min).Div(layout.pickerCell)
		index := (room.pickerRow+cell.Y)*pickerColumns + cell.X
		if index < count {
			slot := room.pickerSlots[index]
			if slot != room.selected || room.transform != tilemap.Identity {
				room.selected = slot
				room.transform = tilemap.Identity
				room.redraw = true
			}
		}
	case clicked && room.tool.layer() == 0 && cursor.In(layout.control(4)):
		room.priority = !room.priority
	case clicked && room.tool.layer() == 0 && cursor.In(layout.control(5)):
		room.palette ^= 1
		room.redraw = true
	case pressed && cursor.In(room.bounds):
		if position, ok := room.cellAt(cursor); ok {
			if room.tool == paintTiles || room.tool == paintScenery {
				if len(room.pickerSlots) == 0 {
					return
				}
				brush := tilemap.Cell{Tile: room.selected, Transform: room.transform, Palette: room.palette, Priority: room.priority}
				if room.tool == paintScenery {
					scenery := &room.Scenery[position.Y][position.X]
					if *scenery == nil || **scenery != brush {
						room.recordStroke()
						*scenery = &brush
					}
				} else if room.Visual[position.Y][position.X] != brush {
					room.recordStroke()
					room.Visual[position.Y][position.X] = brush
				}
			} else if room.tool == paintSolid {
				if clicked {
					room.inspected, room.hasInspected = position, true
					if room.inspectEnvironment {
						return
					}
					room.solidStroke = true
					room.solidVisited = [tilemap.Rows][tilemap.Columns]bool{}
				}
				if room.solidStroke && !room.solidVisited[position.Y][position.X] {
					room.solidVisited[position.Y][position.X] = true
					w.toggleRoomProperty(position)
				}
			} else if clicked {
				w.toggleRoomProperty(position)
			}
		}
	case clicked && room.tool.layer() == 0:
		for i, transform := range roomTransforms {
			if cursor.In(layout.control(i)) {
				room.transform = room.transform.Then(transform.value)
				room.redraw = true
				break
			}
		}
	}
}

func (w *workspace) updateRoomContext(cursor image.Point, layout mapLayout) bool {
	room := &w.room
	switch room.tool.layer() {
	case 0:
		return false
	case 1:
		switch {
		case cursor.In(layout.contextButton(0)):
			room.inspectEnvironment = false
		case cursor.In(layout.contextButton(1)):
			room.inspectEnvironment = true
		case cursor.In(layout.contextButton(2)):
			if room.hasInspected {
				cell := &room.Environment[room.inspected.Y][room.inspected.X]
				if cell.Properties != 0 {
					room.recordEdit()
					cell.Properties = 0
				}
			}
		default:
			return false
		}
	case 2:
		for i, definition := range w.actors.library.Entities {
			if !cursor.In(layout.entityOption(i - room.definitionOffset)) {
				continue
			}
			room.moveEntity = false
			room.definition = definition.ID
			room.tool = placePickup
			if definition.Kind == "player" {
				room.tool = placeSpawn
			}
			return true
		}
		switch {
		case cursor.In(layout.contextButton(0)):
			room.moveEntity = false
			room.tool = placeSpawn
			room.definition = "default-player"
		case cursor.In(layout.contextButton(1)):
			room.moveEntity = false
			room.tool = placePickup
			room.definition = "default-gem"
		default:
			return false
		}
	}
	return true
}

func (room *roomEditor) removeSelectedEntity() {
	room.moveEntity = false
	for i, entry := range room.Placements {
		if entry.ID == room.selectedEntity {
			room.recordEdit()
			room.Placements = slices.Delete(room.Placements, i, i+1)
			room.selectedEntity = ""
			return
		}
	}
}

func (w *workspace) toggleRoomProperty(position image.Point) {
	room := &w.room
	environment := &room.Environment[position.Y][position.X]
	if room.tool == paintSolid {
		if environment.Properties&tilemap.Solid == 0 {
			for _, entity := range room.Placements {
				if entity.Row == position.Y && entity.Column == position.X {
					w.warn(fmt.Errorf("move or remove the entity before making its cell solid"))
					return
				}
			}
		}
		room.recordStroke()
		environment.Properties ^= tilemap.Solid
		return
	}
	if environment.Properties&tilemap.Solid != 0 {
		w.warn(fmt.Errorf("clear Solid on this cell before placing an entity"))
		return
	}
	if room.moveEntity {
		for i, entry := range room.Placements {
			if entry.ID != room.selectedEntity {
				continue
			}
			for _, other := range room.Placements {
				if other.ID != entry.ID && other.Type == entry.Type && other.Row == position.Y && other.Column == position.X {
					w.warn(fmt.Errorf("this cell already contains a %s", entry.Type))
					return
				}
			}
			if entry.Row != position.Y || entry.Column != position.X {
				room.recordEdit()
				room.Placements[i].Row, room.Placements[i].Column = position.Y, position.X
			}
			break
		}
		room.moveEntity = false
		return
	}
	kind := tilemap.Pickup
	if room.tool == placeSpawn {
		kind = tilemap.Spawn
	}
	definitionID := room.definition
	expected := actor.Pickup
	if kind == tilemap.Spawn {
		expected = actor.Player
	}
	selected, ok := w.actors.library.Entity(definitionID)
	if !ok || selected.Kind != expected {
		definitionID = "default-gem"
		if kind == tilemap.Spawn {
			definitionID = "default-player"
		}
	}
	if _, ok := w.actors.library.Entity(definitionID); !ok {
		definitionID = ""
	}
	for i, entry := range room.Placements {
		if entry.Type != kind {
			continue
		}
		if entry.Row == position.Y && entry.Column == position.X {
			room.recordEdit()
			room.Placements = slices.Delete(room.Placements, i, i+1)
			room.selectedEntity = ""
			return
		}
		if kind == tilemap.Spawn {
			room.recordEdit()
			room.Placements[i].Row, room.Placements[i].Column = position.Y, position.X
			if definitionID != "" {
				room.Placements[i].DefinitionID = definitionID
			}
			room.selectedEntity = entry.ID
			return
		}
	}
	prefix := fmt.Sprintf("%s-%d-%d", kind, position.Y, position.X)
	id := prefix
	for ordinal := 2; ; ordinal++ {
		if !slices.ContainsFunc(room.Placements, func(p tilemap.Placement) bool { return p.ID == id }) {
			break
		}
		id = fmt.Sprintf("%s-%d", prefix, ordinal)
	}
	room.recordEdit()
	room.Placements = append(room.Placements, tilemap.Placement{ID: id, Type: kind, Row: position.Y, Column: position.X, DefinitionID: definitionID})
	room.selectedEntity = id
}

func (room *roomEditor) rightClick(cursor image.Point, graphics tile.Project) {
	position, ok := room.cellAt(cursor)
	if room.Visual == nil || !ok {
		return
	}
	switch room.tool {
	case selectCells:
		room.clearSelection()
	case paintTiles:
		room.pickCell(cursor, graphics)
	case paintScenery:
		cell := &room.Scenery[position.Y][position.X]
		if *cell != nil {
			room.recordEdit()
			*cell = nil
		}
	case paintSolid:
		room.inspected, room.hasInspected = position, true
	default:
		next := ""
		for _, entry := range room.Placements {
			if entry.Row != position.Y || entry.Column != position.X {
				continue
			}
			if next == "" {
				next = entry.ID
			}
			if entry.ID != room.selectedEntity {
				next = entry.ID
				break
			}
		}
		room.selectedEntity = next
	}
}

func (room *roomEditor) pickCell(cursor image.Point, graphics tile.Project) {
	position, ok := room.cellAt(cursor)
	if room.Visual == nil || !ok {
		return
	}
	cell := room.Visual[position.Y][position.X]
	room.selected, room.transform = cell.Tile, cell.Transform
	room.palette, room.priority = cell.Palette, cell.Priority
	if !slices.Contains(room.pickerSlots, room.selected) {
		room.pickerFilter.Set = 0
		room.syncPicker(graphics)
	}
	room.revealPickerTile()
	room.redraw = true
}

func (w *workspace) drawRoomTools(screen *ebiten.Image, layout mapLayout) {
	ui.FillRect(screen, layout.rail, theme.Panel)
	x, y := ebiten.CursorPosition()
	cursor := image.Pt(x, y).Sub(w.contentBounds().Min)
	for index, label := range roomToolLabels {
		tool := roomPrimaryTools[index]
		bounds := layout.tool(index)
		state := ui.ButtonDefault
		switch {
		case index == w.room.tool.layer():
			state = ui.ButtonSelected
		case cursor.In(bounds):
			state = ui.ButtonHovered
		}
		theme.DrawIconButton(screen, w.face.Source, bounds, label, state,
			func(x, y float32, tint color.Color) { drawRoomToolIcon(screen, tool, x, y, tint) })
	}
}

func drawRoomToolIcon(screen *ebiten.Image, tool roomTool, x, y float32, tint color.Color) {
	line := func(x1, y1, x2, y2 float32) {
		const scale = ui.ButtonIconSize / 20.0
		vector.StrokeLine(screen, x+x1*scale, y+y1*scale, x+x2*scale, y+y2*scale, ui.ButtonIconStroke, tint, true)
	}
	switch tool {
	case selectCells:
		for _, sx := range []float32{-1, 1} {
			for _, sy := range []float32{-1, 1} {
				line(sx*9, sy*4, sx*9, sy*9)
				line(sx*9, sy*9, sx*4, sy*9)
			}
		}
	case paintTiles:
		vector.StrokeRect(screen, x-ui.ButtonIconSize/2, y-ui.ButtonIconSize/2, ui.ButtonIconSize, ui.ButtonIconSize, ui.ButtonIconStroke, tint, true)
		line(0, -9, 0, 9)
		line(-9, 0, 9, 0)
	case paintScenery:
		line(-10, 1, -4, -7)
		line(-4, -7, 0, -2)
		line(0, -2, 5, -9)
		line(5, -9, 10, 1)
		line(-10, 6, 10, 6)
	case paintSolid:
		vector.StrokeRect(screen, x-ui.ButtonIconSize/2, y-7, ui.ButtonIconSize, 14, ui.ButtonIconStroke, tint, true)
		line(-10, 0, 10, 0)
		line(-3, -7, -3, 0)
		line(3, 0, 3, 7)
	case placeSpawn:
		vector.StrokeCircle(screen, x, y-3, 6, ui.ButtonIconStroke, tint, true)
		vector.FillCircle(screen, x, y-3, 2, tint, true)
		line(-5, 0, 0, 9)
		line(5, 0, 0, 9)
	case placePickup:
		line(-10, -2, -5, -8)
		line(-5, -8, 5, -8)
		line(5, -8, 10, -2)
		line(10, -2, 0, 9)
		line(0, 9, -10, -2)
		line(-10, -2, 10, -2)
	}
}

func (w *workspace) drawRoom(screen *ebiten.Image) {
	room := &w.room
	layout := w.mapLayout()
	w.drawMapToolbar(screen, layout.toolbar)
	if room.Visual == nil {
		w.label(screen, "Create a 32 × 24 background using the workspace tiles.", ui.PanelPadding, 76, theme.Text)
		w.button(screen, createRoom, "Create map", true)
		return
	}
	graphics, _ := w.tiles.Snapshot()
	defer room.pickerFilter.Draw(screen, w.face.Source, layout.toolbar, graphics)
	if room.redraw || room.preview == nil {
		if room.preview == nil {
			room.preview = ebiten.NewImage(tilemap.Columns*tile.Side, tilemap.Rows*tile.Side)
			room.picker = ebiten.NewImage(pickerColumns*tile.Side, pickerRows*tile.Side)
			room.brush = ebiten.NewImage(tile.Side, tile.Side)
			room.gameplayPreview = ebiten.NewImage(tilemap.Columns*tile.Side, tilemap.Rows*tile.Side)
		}
		room.render(graphics, w.actors.library)
		room.redraw = false
	}
	w.drawRoomViewport(screen)
	w.drawRoomTools(screen, layout)
	ui.FillRect(screen, layout.sidebar, theme.Panel)
	w.drawOverlayOptions(screen, layout)
	defer w.drawRoomMenus(screen, layout)
	if room.tool == selectCells {
		w.drawSelectionContext(screen, layout)
		return
	}
	if room.tool.layer() != 0 {
		w.drawGameplayContext(screen, layout)
		return
	}
	if len(room.pickerSlots) == 0 {
		w.label(screen, "No map patterns in this set.", layout.picker.Min.X, layout.picker.Min.Y, theme.Text)
		return
	}
	w.label(screen, fmt.Sprintf("Tile %d", room.selected), layout.brush.X+layout.brushScale*tile.Side+ui.PanelPadding, layout.brush.Y+18, theme.SecondaryText)
	ui.FillRect(screen, layout.pickerPanel, theme.Background)
	vector.StrokeRect(screen, float32(layout.pickerPanel.Min.X)+.5, float32(layout.pickerPanel.Min.Y)+.5,
		float32(layout.pickerPanel.Dx()-1), float32(layout.pickerPanel.Dy()-1), 1, theme.SecondaryText, false)
	drawScaled(screen, room.picker, layout.picker.Min, float64(layout.pickerCell/tile.Side))
	tilepreview.Grid(screen, layout.picker.Min, layout.pickerCell, pickerColumns, pickerRows, true, mapGridColor)
	drawScaled(screen, room.brush, layout.brush, float64(layout.brushScale))
	vector.StrokeRect(screen, float32(layout.brush.X), float32(layout.brush.Y), float32(tile.Side*layout.brushScale), float32(tile.Side*layout.brushScale), 1, theme.SecondaryText, false)
	selection := slices.Index(room.pickerSlots, room.selected) - room.pickerRow*pickerColumns
	if selection >= 0 && selection < pickerCount {
		x := layout.picker.Min.X + selection%pickerColumns*layout.pickerCell
		y := layout.picker.Min.Y + selection/pickerColumns*layout.pickerCell
		vector.StrokeRect(screen, float32(x)+1, float32(y)+1, float32(layout.pickerCell-2), float32(layout.pickerCell-2), 2, theme.Text, false)
	}
	theme.DrawScrollbar(screen, room.pickerScrollbar(layout, len(room.pickerSlots)))
	w.drawMapTransformButtons(screen, layout.control)
	w.drawPriorityButton(screen, layout.control(4), priorityValue(room.priority))
	w.drawPaletteButton(screen, layout.control(5), int(room.palette), graphics.Palette)
}

func (w *workspace) drawMapTransformButtons(screen *ebiten.Image, bounds func(int) image.Rectangle) {
	for i, transform := range roomTransforms {
		w.drawBrushButton(screen, bounds(i), transform.label, false,
			func(x, y float32, tint color.Color) { drawTransformIcon(screen, x, y, transform.value, tint) })
	}
}

func priorityValue(priority bool) int {
	if priority {
		return 1
	}
	return 0
}

func tileAttributeLabel(name string, value int) string {
	switch value {
	case -2:
		return name
	case -1:
		return name + " ±"
	default:
		return fmt.Sprintf("%s %d", name, value)
	}
}

func (w *workspace) drawPriorityButton(screen *ebiten.Image, rect image.Rectangle, value int) {
	w.drawBrushButton(screen, rect, tileAttributeLabel("Priority", value), value == 1, func(x, y float32, tint color.Color) {
		half := float32(ui.ButtonIconSize) / 2
		vector.StrokeRect(screen, x-half, y-half, half*1.5, half*1.5, ui.ButtonIconStroke, tint, true)
		vector.StrokeLine(screen, x+half, y-half/2, x+half, y+half, ui.ButtonIconStroke, tint, true)
		vector.StrokeLine(screen, x+half, y+half, x-half/2, y+half, ui.ButtonIconStroke, tint, true)
	})
}

func (w *workspace) drawPaletteButton(screen *ebiten.Image, rect image.Rectangle, palette int, colors [tile.Colors]byte) {
	if palette == 1 && w.room.alternatePalette != nil {
		colors = *w.room.alternatePalette
	}
	w.drawBrushButton(screen, rect, tileAttributeLabel("Palette", palette), palette == 1, func(x, y float32, tint color.Color) {
		half := float32(ui.ButtonIconSize) / 2
		for i, index := range [...]int{1, 4, 7, 12} {
			vector.FillRect(screen, x-half+float32(i%2)*half, y-half+float32(i/2)*half, half-1, half-1, tilepreview.Color(colors[index]), false)
		}
		vector.StrokeRect(screen, x-half, y-half, ui.ButtonIconSize-1, ui.ButtonIconSize-1, 1, tint, false)
	})
}

func (w *workspace) drawBrushButton(screen *ebiten.Image, rect image.Rectangle, label string, active bool, icon func(float32, float32, color.Color)) {
	x, y := ebiten.CursorPosition()
	state := ui.ButtonDefault
	switch {
	case active:
		state = ui.ButtonSelected
	case image.Pt(x, y).Sub(w.contentBounds().Min).In(rect):
		state = ui.ButtonHovered
	}
	theme.DrawIconButton(screen, w.face.Source, rect, label, state, icon)
}

func drawTransformIcon(screen *ebiten.Image, cx, cy float32, transform tilemap.Transform, tint color.Color) {
	line := func(x1, y1, x2, y2 float32) {
		const scale = ui.ButtonIconSize / 24.0
		vector.StrokeLine(screen, cx+x1*scale, cy+y1*scale, cx+x2*scale, cy+y2*scale, ui.ButtonIconStroke, tint, true)
	}
	switch transform {
	case tilemap.FlipHorizontal, tilemap.FlipVertical:
		if transform == tilemap.FlipVertical {
			horizontal := line
			line = func(x1, y1, x2, y2 float32) { horizontal(y1, x1, y2, x2) }
		}
		for _, side := range []float32{-1, 1} {
			line(side*5, -11, side*12, -11)
			line(side*12, -11, side*12, 11)
			line(side*12, 11, side*5, 11)
		}
		for _, y := range []float32{-11, -3, 5} {
			line(0, y, 0, y+5)
		}
	case tilemap.Rotate270, tilemap.Rotate90:
		direction := float32(1)
		if transform == tilemap.Rotate270 {
			direction = -1
		}
		var lastX, lastY float32
		for step := range 25 {
			angle := math.Pi/12 + float64(step)*(5*math.Pi/3)/24
			x, y := direction*float32(11*math.Cos(angle)), float32(11*math.Sin(angle))
			if step > 0 {
				line(lastX, lastY, x, y)
			}
			lastX, lastY = x, y
		}
		line(lastX, lastY, lastX-7*direction, lastY)
		line(lastX, lastY, lastX, lastY-7)
	}
}

func (room *roomEditor) render(graphics tile.Project, library actor.Library) {
	alternate := graphics.Palette
	if room.alternatePalette != nil {
		alternate = *room.alternatePalette
	}
	paletteBytes := [2][tile.Colors]byte{graphics.Palette, alternate}
	var palettes [2][tile.Colors]color.RGBA
	for bank, colors := range paletteBytes {
		for i, value := range colors {
			palettes[bank][i] = tilepreview.Color(value)
		}
	}
	preview := image.NewRGBA(room.preview.Bounds())
	var priority [tilemap.Rows * tile.Side][tilemap.Columns * tile.Side]bool
	for row, cells := range room.Visual {
		for column, base := range cells {
			scenery := room.Scenery[row][column]

			pattern, palette, err := tilemap.Composite(base, scenery, graphics.Tiles, paletteBytes)
			if err == nil && (base.Priority || scenery != nil && scenery.Priority) {
				for pixel, value := range pattern {
					priority[row*tile.Side+pixel/tile.Side][column*tile.Side+pixel%tile.Side] = value != 0
				}
			}

			showBase := room.priorityArtworkVisible(base.Priority)
			showScenery := scenery != nil && room.priorityArtworkVisible(scenery.Priority)
			if !showBase && !showScenery {
				continue
			}
			switch {
			case !showBase:
				pattern, palette, err = tilemap.Composite(*scenery, nil, graphics.Tiles, paletteBytes)
			case scenery != nil && !showScenery:
				pattern, palette, err = tilemap.Composite(base, nil, graphics.Tiles, paletteBytes)
			}
			if err != nil {
				// Keep a palette conflict visible until the author resolves it.
				for y := range tile.Side {
					for x := range tile.Side {
						fill := theme.Background
						if (x+y)%2 == 0 {
							fill = theme.Warning
						}
						preview.SetRGBA(column*tile.Side+x, row*tile.Side+y, fill)
					}
				}
				continue
			}
			room.previewPalette[row][column] = palette
			tilepreview.Raster(preview, image.Pt(column, row).Mul(tile.Side), pattern, palettes[palette], !showBase)
		}
	}
	room.preview.WritePixels(preview.Pix)
	room.renderGameplay(graphics, library, palettes[1], priority)
	picker := image.NewRGBA(room.picker.Bounds())
	start := room.pickerRow * pickerColumns
	for index, slot := range room.pickerSlots[start:min(start+pickerCount, len(room.pickerSlots))] {
		tilepreview.Raster(picker, image.Pt(index%pickerColumns, index/pickerColumns).Mul(tile.Side), graphics.Tiles[slot], palettes[room.palette], false)
	}
	room.picker.WritePixels(picker.Pix)
	brush := image.NewRGBA(room.brush.Bounds())
	tilepreview.Raster(brush, image.Pt(0, 0).Mul(tile.Side), room.transform.Apply(graphics.Tiles[room.selected]), palettes[room.palette], false)
	room.brush.WritePixels(brush.Pix)
}

func drawScaled(screen, source *ebiten.Image, origin image.Point, scale float64) {
	var options ebiten.DrawImageOptions
	options.GeoM.Scale(scale, scale)
	options.GeoM.Translate(float64(origin.X), float64(origin.Y))
	screen.DrawImage(source, &options)
}

func (layout mapLayout) entityOption(index int) image.Rectangle {
	button := layout.contextButton(0).Add(image.Pt(0, 234+index*33))
	if index < 0 || button.Max.Y >= layout.sidebar.Max.Y {
		return image.Rectangle{}
	}
	return button
}

// renderGameplay estimates the initial SAT in player-first placement order.
// Background priority masks only nonzero background indices.
func (room *roomEditor) renderGameplay(graphics tile.Project, library actor.Library, palette [tile.Colors]color.RGBA, priority [192][256]bool) {
	surface := image.NewRGBA(room.gameplayPreview.Bounds())
	var scanlines, demand [192]int
	occupied := 0
	room.sceneSprites, room.peakScanline = 0, 0
	for _, kind := range [...]tilemap.Object{tilemap.Spawn, tilemap.Pickup} {
		for _, placement := range room.Placements {
			if placement.Type != kind {
				continue
			}
			id := placement.DefinitionID
			if id == "" {
				id = "default-gem"
				if kind == tilemap.Spawn {
					id = "default-player"
				}
			}
			definition, _ := library.Entity(id)
			sprite, _ := library.Graphic(definition, 0)
			capacity := len(sprite.Parts)
			if animation, ok := library.Animation(definition.Animation); ok {
				for _, frame := range animation.Frames {
					if graphic, ok := library.Sprite(frame.Sprite); ok {
						capacity = max(capacity, len(graphic.Parts))
					}
				}
			}
			if kind == tilemap.Spawn {
				capacity = max(1, capacity)
			}
			room.sceneSprites += capacity
			assigned := occupied+capacity <= 64
			if assigned {
				occupied += capacity
			}
			for _, part := range sprite.Parts {
				x := placement.Column*tile.Side + part.X - sprite.OriginX
				y := placement.Row*tile.Side + part.Y - sprite.OriginY
				if x < 0 || x >= 256 || y < 0 || y >= 192 || part.Tile < 0 || part.Tile >= len(graphics.Tiles) {
					continue
				}
				for dy := 0; dy < tile.Side && y+dy < 192; dy++ {
					py := y + dy
					demand[py]++
					room.peakScanline = max(room.peakScanline, demand[py])
					if !assigned {
						continue
					}
					scanlines[py]++
					if scanlines[py] > 8 {
						continue
					}
					for dx := 0; dx < tile.Side && x+dx < 256; dx++ {
						px := x + dx
						value := graphics.Tiles[part.Tile][dy*tile.Side+dx]
						if value != 0 && !priority[py][px] && surface.RGBAAt(px, py).A == 0 {
							surface.SetRGBA(px, py, palette[value])
						}
					}
				}
			}
		}
	}
	room.gameplayPreview.WritePixels(surface.Pix)
}
