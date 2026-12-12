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

var (
	roomTransforms = [...]tilemap.Transform{
		tilemap.FlipHorizontal, tilemap.FlipVertical, tilemap.Rotate270, tilemap.Rotate90,
	}
)

type mapLayout struct {
	toolbar                                           ui.EditorToolbar
	rail, sidebar, viewport                           image.Rectangle
	panelBounds                                       image.Rectangle
	panelRegions                                      ui.PanelRegions
	panelOptions                                      ui.PanelOptions
	panelState                                        *ui.PanelState
	panelVisible                                      bool
	panelCollapsed                                    bool
	picker                                            image.Rectangle
	pickerPanel                                       image.Rectangle
	context                                           image.Point
	pickerCell, pickerColumns, pickerRows, brushScale int
	inspectorLayout
	brush image.Point
}

func (w *workspace) mapLayout() mapLayout {
	initialWidth := min(generatedMapInspector.MaxWidth, max(generatedMapInspector.MinWidth, generatedMapBodyLayout.fixedSize("inspector")))
	panelState := w.panelState("map", generatedMapInspector, initialWidth)
	if !panelState.Resized {
		panelState.Width = initialWidth
	}
	panelOptions := generatedMapInspector.interactionOptions(0, 0)
	if !panelOptions.Collapsible {
		panelOptions.HeaderHeight = 0
	}
	rightWidth := 0
	panelVisible := generatedMapWorkspace.regionEnabled("right_inspector") && panelState.Visible
	if panelVisible {
		rightWidth = panelState.Width
	}
	toolbar, columns := w.mapWorkspaceColumns(rightWidth)
	panelBounds := columns.Right
	panelRegions := ui.PanelRegions{}
	if panelVisible {
		panelRegions = panelState.Layout(panelBounds, panelOptions)
	}
	sidebar := panelRegions.Header.Union(panelRegions.Body)
	viewport := columns.Center
	viewport.Max.Y = max(viewport.Min.Y, viewport.Max.Y-generatedMapBodyLayout.ScrollbarGutter.Y)
	viewport.Max.X = max(viewport.Min.X, viewport.Max.X-generatedMapBodyLayout.ScrollbarGutter.X)
	rail := columns.Left
	rail.Min.Y = viewport.Min.Y
	base := mapLayout{
		toolbar: toolbar, rail: rail, sidebar: sidebar, viewport: viewport,
		panelBounds: panelBounds, panelRegions: panelRegions, panelOptions: panelOptions,
		panelState: panelState, panelVisible: panelVisible, panelCollapsed: panelVisible && panelState.Collapsed,
	}
	if !panelVisible || panelState.Collapsed {
		return base
	}
	w.layoutInspector(&base)
	return base
}

// mapWorkspaceColumns applies the generated Map body region order and gap,
// while workspace state supplies the live inspector width.
func (w *workspace) mapWorkspaceColumns(rightWidth int) (ui.EditorToolbar, ui.Columns) {
	body := image.Rectangle{Max: w.contentBounds().Size()}
	var toolbar ui.EditorToolbar
	if generatedMapWorkspace.regionEnabled("workspace_toolbar") {
		toolbar, body = ui.LayoutEditorToolbar(body.Size())
	}
	regions := make([]layoutRegionConfig, 0, len(generatedMapBodyLayout.Regions))
	ids := make([]string, 0, len(generatedMapBodyLayout.Regions))
	for _, configured := range generatedMapBodyLayout.Regions {
		switch configured.ID {
		case "rail":
			if !generatedMapWorkspace.regionEnabled("left_rail") {
				continue
			}
		case "inspector":
			if !generatedMapWorkspace.regionEnabled("right_inspector") || rightWidth <= 0 {
				continue
			}
			configured.Fixed = rightWidth
		}
		regions = append(regions, configured)
		ids = append(ids, configured.ID)
	}
	placed := generatedMapBodyLayout
	placed.Regions = regions
	bounds := placed.bounds(ui.WorkspaceBody(body))
	columns := ui.Columns{}
	for index, id := range ids {
		switch id {
		case "rail":
			columns.Left = bounds[index]
		case "canvas":
			columns.Center = bounds[index]
		case "inspector":
			columns.Right = bounds[index]
		}
	}
	return toolbar, columns
}

func (layout mapLayout) createButton() image.Rectangle {
	return image.Rect(12, 38, 154, 70).Add(image.Pt(0, layout.toolbar.Bounds.Max.Y))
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
	// YAML orders the rendering choices first, then the overlays.
	column, row := index/3, index%3
	box := layout.visibility
	top := box.Min.Y + inspectorControl + 22
	if group, ok := mapOverlayCheckboxGroup(); ok {
		top += group.TitleBottomMargin
	}
	width := box.Dx() / 2
	return image.Rect(box.Min.X+column*width, top+row*ui.CheckboxRowHeight,
		box.Min.X+(column+1)*width, top+(row+1)*ui.CheckboxRowHeight)
}

func (w *workspace) toggleMapOverlayOption(cursor image.Point, layout mapLayout) bool {
	for _, group := range generatedMapInspector.Children {
		if group.Type != "checkbox_group" || !w.panelChildVisible(group) {
			continue
		}
		for index, child := range panelCheckboxChildren(group.Children) {
			if !w.panelChildVisible(child) {
				continue
			}
			if !cursor.In(layout.overlayOption(index)) {
				continue
			}
			if value, ok := w.panelBoolean(child.Binding); ok && w.setPanelBoolean(child.Binding, !value) {
				w.room.redraw = true
			}
			return true
		}
	}
	return false
}

func (room *roomEditor) toolbarActionAt(toolbar ui.EditorToolbar, cursor image.Point) string {
	if !cursor.In(toolbar.Bounds) {
		return ""
	}
	if room.Visual == nil {
		undo, redo := room.historyButtons(toolbar)
		if cursor.In(undo) {
			return generatedMapToolbar.controlAction("undo")
		}
		if cursor.In(redo) {
			return generatedMapToolbar.controlAction("redo")
		}
		return ""
	}
	for _, control := range generatedMapToolbar.Controls {
		if cursor.In(generatedMapToolbar.controlBounds(toolbar, control.ID)) {
			return control.Action
		}
	}
	return ""
}

func (w *workspace) updateMapInspector(cursor image.Point, clicked, pressed bool, wheelY float64, layout mapLayout) bool {
	if !layout.panelVisible || layout.panelState == nil {
		return false
	}
	oldWidth := layout.panelState.Width
	resizeBounds := layout.panelBounds
	resizeBounds.Min.X = layout.viewport.Min.X
	if layout.panelState.Update(resizeBounds, layout.panelOptions, cursor, clicked, pressed, wheelY) {
		if layout.panelState.Width != oldWidth {
			w.room.setBounds(w.mapLayout().viewport)
		}
		if layout.panelState.Collapsed {
			w.room.menu = noRoomMenu
		}
		return true
	}
	room := &w.room
	offset := &room.inspectorScroll[room.tool.layer()]
	bar := layout.inspectorBar(*offset)
	if !pressed || bar.Thumb.Empty() {
		room.inspectorDrag = false
	}
	if clicked && !bar.Thumb.Empty() && cursor.In(bar.Track) {
		room.inspectorDrag = true
		room.inspectorGrab = bar.Grab(cursor)
	}
	if room.inspectorDrag {
		*offset = bar.OffsetAt(cursor, room.inspectorGrab)
		return true
	}
	return layout.panelCollapsed && cursor.In(layout.panelBounds)
}

type roomEditor struct {
	roomViewport
	hideGrid bool
	tilemap.Layers
	previewPalette      [tilemap.Rows][tilemap.Columns]uint8
	selected, pickerRow int
	inspectorState
	pickerDrag         bool
	pickerGrab         int
	tileCount          int
	pickerFilter       tileeditor.TileSetFilter
	pickerSlots        []int
	transform          tilemap.Transform
	palette            uint8
	priority           bool
	alternatePalette   *[tile.Colors]byte
	dirty, redraw      bool
	preview            *ebiten.Image
	picker             *ebiten.Image
	brush              *ebiten.Image
	tool               roomTool
	overlays           [8]bool
	menu               roomMenu
	gameplayPreview    *ebiten.Image
	sceneSprites       int
	peakScanline       int
	moveEntity         bool
	definitionOffset   int
	inspectEnvironment bool
	inspected          image.Point
	hasInspected       bool
	selectedEntity     string
	definition         string
	selection          map[image.Point]bool
	selectionBefore    map[image.Point]bool
	selectionStart     image.Point
	selectionDragging  bool
	selectionScenery   bool
	selectionAnchor    *image.Point
	selectionDelta     image.Point
	selectionDropValid bool
	history            roomHistory
	solidStroke        bool
	solidVisited       [tilemap.Rows][tilemap.Columns]bool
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
	if layout.rail.Empty() {
		return image.Rectangle{}
	}
	return ui.ToolButtonBounds(layout.rail, index)
}

func (room *roomEditor) markDirty() {
	room.dirty, room.redraw = true, true
}

func (room *roomEditor) syncPicker(project tile.Project) {
	room.pickerSlots = project.AppendSetSlots(room.pickerSlots[:0], room.pickerFilter.Set, tilemap.PatternLimit)
	room.filterPicker()
	room.redraw = true
}

func (room *roomEditor) selectFilteredTile() {
	if len(room.pickerSlots) > 0 && !slices.Contains(room.pickerSlots, room.selected) {
		room.selected = room.pickerSlots[0]
		room.transform = tilemap.Identity
	}
	room.revealPicker = true
}

func (room *roomEditor) pickerScrollbar(layout mapLayout, count int) ui.Scrollbar {
	track := image.Rect(layout.pickerPanel.Max.X-10, layout.picker.Min.Y, layout.pickerPanel.Max.X, layout.picker.Max.Y)
	return ui.LayoutScrollbar(track, true, layout.pickerRows, layout.pickerLimit(count), room.pickerRow)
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
		room.pickerRow = row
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
	if clicked {
		switch room.toolbarActionAt(layout.toolbar, cursor) {
		case "map.undo":
			room.restoreHistory(false)
			return
		case "map.redo":
			room.restoreHistory(true)
			return
		case "map.toggle_grid":
			room.hideGrid = !room.hideGrid
			return
		}
	}

	if room.Visual == nil {
		if clicked && cursor.In(layout.createButton()) {
			room.recordEdit()
			room.Layers = tilemap.NewLayers()
		}
		return
	}

	if w.updateInspectorControls(cursor, clicked, pressed, layout) {
		return
	}
	if room.updateViewport(cursor, clicked, pressed) {
		return
	}
	if room.tool.layer() == 2 && cursor.In(layout.entityBrowser()) && !ebiten.IsKeyPressed(ebiten.KeyShift) {
		_, wheel := ebiten.Wheel()
		if wheel != 0 {
			room.definitionOffset = min(max(room.definitionOffset-int(math.Copysign(1, wheel)), 0), max(0, len(w.actors.library.Entities)-1))
		}
	}
	if room.tool == selectCells && w.updateRoomSelection(cursor, layout, clicked, pressed) {
		return
	}
	if clicked {
		for index, control := range generatedMapWorkspace.ToolRail {
			if cursor.In(layout.tool(index)) {
				tool := control.Tool
				if room.tool.layer() != tool.layer() {
					if room.tool.layer() == 2 {
						room.entityPickupMode = room.tool == placePickup
					}
					room.tool = tool
					if tool == placeSpawn && room.entityPickupMode {
						room.tool = placePickup
					}
					if tool == paintTiles && room.paintSceneryMode {
						room.tool = paintScenery
					}
					room.searchField.Blur()
				}
				return
			}
		}
		if cursor.In(layout.clip) && w.updateRoomContext(cursor, layout) {
			return
		}
	}
	switch {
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

	}
}

func (room *roomEditor) contextControls() []mapContextControl {
	switch room.tool.layer() {
	case 1:
		return generatedMapInspector.EnvironmentControls
	case 2:
		return generatedMapInspector.EntityControls
	default:
		return nil
	}
}

func (w *workspace) updateRoomContext(cursor image.Point, layout mapLayout) bool {
	room := &w.room
	if room.tool.layer() == 2 {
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
	}
	for i, control := range room.contextControls() {
		if !cursor.In(layout.contextButton(i)) {
			continue
		}
		switch control.Action {
		case mapSolidBrush:
			room.inspectEnvironment = false
		case mapInspectCell:
			room.inspectEnvironment = true
		case mapClearProperties:
			if room.hasInspected {
				cell := &room.Environment[room.inspected.Y][room.inspected.X]
				if cell.Properties != 0 {
					room.recordEdit()
					cell.Properties = 0
				}
			}
		case mapPlayerSpawn:
			room.moveEntity = false
			room.tool = placeSpawn
			room.definition = "default-player"
		case mapPickup:
			room.moveEntity = false
			room.tool = placePickup
			room.definition = "default-gem"
		}
		return true
	}
	return room.tool == selectCells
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
	room.search = ""
	room.filterPicker()
	room.revealPicker = true
	room.redraw = true
}

func (w *workspace) drawRoomTools(screen *ebiten.Image, layout mapLayout) {
	if layout.rail.Empty() {
		return
	}
	ui.FillRect(screen, layout.rail, theme.Panel)
	cursor := w.drawCursor(screen)
	for index, control := range generatedMapWorkspace.ToolRail {
		tool := control.Tool
		bounds := layout.tool(index)
		state := ui.ButtonDefault
		switch {
		case tool.layer() == w.room.tool.layer():
			state = ui.ButtonSelected
		case cursor.In(bounds):
			state = ui.ButtonHovered
		}
		theme.DrawIconButton(screen, w.face.Source, bounds, control.Label, state,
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
	if !layout.toolbar.Bounds.Empty() {
		w.drawMapToolbar(screen, layout.toolbar)
	}
	if room.Visual == nil {
		empty := generatedMapWorkspace.EmptyMap
		w.label(screen, empty.Message, ui.PanelPadding, layout.toolbar.Bounds.Max.Y+6, theme.Text)
		w.button(screen, layout.createButton(), empty.ButtonLabel, true)
		return
	}
	graphics, _ := w.tiles.Snapshot()
	if room.redraw || room.preview == nil {
		if room.preview == nil {
			room.preview = ebiten.NewImage(tilemap.Columns*tile.Side, tilemap.Rows*tile.Side)
			room.brush = ebiten.NewImage(tile.Side, tile.Side)
			room.gameplayPreview = ebiten.NewImage(tilemap.Columns*tile.Side, tilemap.Rows*tile.Side)
		}
		room.render(graphics, w.actors.library)
		room.redraw = false
	}
	w.drawRoomViewport(screen)
	w.drawRoomTools(screen, layout)
	if layout.panelVisible {
		background := theme.Panel
		switch generatedMapInspector.Background {
		case "background":
			background = theme.Background
		case "control":
			background = theme.Control
		}
		var border color.Color
		if generatedMapInspector.Border == "subtle" {
			border = theme.Border
		}
		ui.DrawPanelSurface(screen, layout.panelRegions, background, border)
		if !layout.panelRegions.Resize.Empty() {
			x := float32(layout.panelRegions.Resize.Min.X + layout.panelRegions.Resize.Dx()/2)
			center := float32(layout.panelRegions.Resize.Min.Y + layout.panelRegions.Resize.Dy()/2)
			for offset := range 3 {
				y := center + float32(offset-1)*4
				vector.StrokeLine(screen, x-1, y, x+1, y, 1, theme.SecondaryText, false)
			}
		}
	}
	if layout.panelVisible {
		w.drawInspector(screen, layout, graphics)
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

func (w *workspace) drawPriorityButton(screen *ebiten.Image, rect image.Rectangle, label string, value int) {
	w.drawBrushButton(screen, rect, tileAttributeLabel(label, value), value == 1, func(x, y float32, tint color.Color) {
		half := float32(ui.ButtonIconSize) / 2
		vector.StrokeRect(screen, x-half, y-half, half*1.5, half*1.5, ui.ButtonIconStroke, tint, true)
		vector.StrokeLine(screen, x+half, y-half/2, x+half, y+half, ui.ButtonIconStroke, tint, true)
		vector.StrokeLine(screen, x+half, y+half, x-half/2, y+half, ui.ButtonIconStroke, tint, true)
	})
}

func (w *workspace) drawPaletteButton(screen *ebiten.Image, rect image.Rectangle, label string, palette int, colors [tile.Colors]byte) {
	if palette == 1 && w.room.alternatePalette != nil {
		colors = *w.room.alternatePalette
	}
	w.drawBrushButton(screen, rect, tileAttributeLabel(label, palette), palette == 1, func(x, y float32, tint color.Color) {
		half := float32(ui.ButtonIconSize) / 2
		for i, index := range [...]int{1, 4, 7, 12} {
			vector.FillRect(screen, x-half+float32(i%2)*half, y-half+float32(i/2)*half, half-1, half-1, tilepreview.Color(colors[index]), false)
		}
		vector.StrokeRect(screen, x-half, y-half, ui.ButtonIconSize-1, ui.ButtonIconSize-1, 1, tint, false)
	})
}

func (w *workspace) drawBrushButton(screen *ebiten.Image, rect image.Rectangle, label string, active bool, icon func(float32, float32, color.Color)) {
	state := workspaceButtonState(active, w.drawCursor(screen).In(rect))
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
	room.pickerInvalid = true
	brush := image.NewRGBA(room.brush.Bounds())
	if room.selected >= 0 && room.selected < len(graphics.Tiles) {
		tilepreview.Raster(brush, image.Point{}, room.transform.Apply(graphics.Tiles[room.selected]), palettes[room.palette], false)
	}
	room.brush.WritePixels(brush.Pix)
}

func drawScaled(screen, source *ebiten.Image, origin image.Point, scale float64) {
	var options ebiten.DrawImageOptions
	options.GeoM.Scale(scale, scale)
	options.GeoM.Translate(float64(origin.X), float64(origin.Y))
	screen.DrawImage(source, &options)
}

func (layout mapLayout) entityOption(index int) image.Rectangle {
	button := layout.contextButton(0).Add(image.Pt(0, entityListTop+index*33))
	if index < 0 || button.Max.Y > layout.contextBottom {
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
