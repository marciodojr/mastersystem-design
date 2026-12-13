package smsengine

import (
	"fmt"
	"image"
	"image/color"
	"math"
	"slices"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/vector"
	"github.com/marciodojr/mastersystem-design/internal/edit"
	"github.com/marciodojr/mastersystem-design/internal/frontend/tilepreview"
	"github.com/marciodojr/mastersystem-design/internal/frontend/ui"
	"github.com/marciodojr/mastersystem-design/internal/romkit/actor"
	"github.com/marciodojr/mastersystem-design/internal/romkit/mapui"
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
	toolbar        ui.EditorToolbar
	rail, sidebar  image.Rectangle
	canvas         ui.CanvasPanel
	panelBounds    image.Rectangle
	panelRegions   ui.PanelRegions
	panelOptions   ui.PanelOptions
	panelState     *ui.PanelState
	panelVisible   bool
	panelCollapsed bool
	picker         image.Rectangle
	pickerPanel    image.Rectangle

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
	canvas := generatedMapWorkspace.Canvas.Layout(columns.Center)
	base := mapLayout{
		toolbar: toolbar, rail: columns.Left, sidebar: sidebar, canvas: canvas,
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
		toolbar, body = ui.LayoutWorkspaceToolbar(body.Size())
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
	resizeBounds.Min.X = layout.canvas.Bounds.Min.X
	if layout.panelState.Update(resizeBounds, layout.panelOptions, cursor, clicked, pressed, wheelY) {
		if layout.panelState.Width != oldWidth {
			w.room.setPanel(w.mapLayout().canvas)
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
	renderedActors uint64
	placement      edit.Gesture
	roomViewport
	hideGrid bool
	tilemap.Layers
	previewPalette      [tilemap.Rows][tilemap.Columns]uint8
	selected, pickerRow int
	inspectorState
	pickerDrag       bool
	pickerGrab       int
	tileCount        int
	pickerFilter     tileeditor.TileSetFilter
	pickerSlots      []int
	transform        tilemap.Transform
	palette          uint8
	priority         bool
	alternatePalette *[tile.Colors]byte
	dirty, redraw    bool
	preview          *ebiten.Image
	picker           *ebiten.Image
	brush            *ebiten.Image
	tool             roomTool
	overlays         [8]bool

	gameplayPreview    *ebiten.Image
	sceneSprites       int
	peakScanline       int
	moveEntity         bool
	definitionOffset   int
	entities           entityBrush
	position           positionInput
	env                environmentBrush
	inspected          image.Point
	hasInspected       bool
	selectedEntity     string
	definition         string
	region             regionState
	selection          map[image.Point]bool
	selectionBefore    map[image.Point]bool
	selectionStart     image.Point
	selectionDragging  bool
	selectionScenery   bool
	selectionAnchor    *image.Point
	selectionDelta     image.Point
	selectionDropValid bool
	history            roomHistory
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

func (room *roomEditor) canSwap(from, to int) bool {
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
	return true
}

// swap preserves artwork in both background layers when tile slots move.
func (room *roomEditor) swap(from, to int) bool {
	if !room.canSwap(from, to) {
		return false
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
	if w.tab != mapTab || w.dialog != noDialog || w.routePlacement(cursor, clicked, pressed) {
		return
	}
	room := &w.room
	if !pressed || clicked {
		if clicked {
			room.env.dragging = false
		}
		room.history.strokeRecorded = false
	}
	layout := w.mapLayout()
	if room.env.dragging && room.tool == paintSolid {
		w.environmentPointer(cursor, clicked, pressed)
		return
	}
	if clicked {
		if action := room.toolbarActionAt(layout.toolbar, cursor); action != "" {
			w.executeMap(action)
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
			room.definitionOffset = min(max(room.definitionOffset-int(math.Copysign(1, wheel)), 0), max(0, len(w.entityChoices())-layout.entityRows()))
		}
	}
	if room.tool == selectCells && w.updateRoomSelection(cursor, layout, clicked, pressed) {
		return
	}
	if clicked {
		for index, control := range generatedMapWorkspace.ToolRail {
			if cursor.In(layout.tool(index)) {
				w.executeMap(control.Action)
				return
			}
		}
	}
	if !pressed || !w.mapFocused() {
		return
	}
	position, ok := room.cellAt(cursor)
	if !ok {
		return
	}
	switch room.tool {
	case paintTiles, paintScenery:
		if clicked && len(room.pickerSlots) > 0 {
			room.beginPlacement(position)
		}
	case paintSolid:
		w.environmentPointer(cursor, clicked, pressed)
	default:
		if clicked {
			w.entityPointer(position)
		}
	}
}

func (w *workspace) selectMapTool(tool roomTool) {
	room := &w.room
	if room.tool.layer() == tool.layer() {
		return
	}
	room.placement.Cancel()
	if room.tool.layer() == 2 {
		room.entityPickupMode = room.tool == placePickup
	}
	room.tool = tool
	if tool == paintSolid && !room.env.visibilityChosen {
		room.overlays[solidOverlay] = true
	}
	if tool == placeSpawn && room.entityPickupMode {
		room.tool = placePickup
	}
	if tool == paintTiles && room.paintSceneryMode {
		room.tool = paintScenery
	}
	if tool == placeSpawn {
		w.chooseBrush()
		if !room.entities.visibilityChosen {
			room.overlays[entityOverlay] = true
		}
	}
	room.searchField.Blur()
	room.entities.field.Blur()
}

func (room *roomEditor) removeSelectedEntity() {
	room.entities.mode = ""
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

func (w *workspace) placeEntity(position image.Point) {
	room := &w.room
	environment := &room.Environment[position.Y][position.X]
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
	if _, ok := w.actors.library.Entity(definitionID); !ok {
		return
	}
	for i, entry := range room.Placements {
		if entry.Type != kind {
			continue
		}
		if entry.Row == position.Y && entry.Column == position.X {
			room.selectedEntity = entry.ID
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
	id := placementID(room.Placements, kind, position)
	room.recordEdit()
	room.Placements = append(room.Placements, tilemap.Placement{ID: id, Type: kind, Row: position.Y, Column: position.X, DefinitionID: definitionID})
	room.selectedEntity = id
}
func placementID(existing []tilemap.Placement, kind tilemap.Object, position image.Point) string {
	prefix := fmt.Sprintf("%s-%d-%d", kind, position.Y, position.X)
	id := prefix
	for ordinal := 2; ; ordinal++ {
		if !slices.ContainsFunc(existing, func(p tilemap.Placement) bool { return p.ID == id }) {
			break
		}
		id = fmt.Sprintf("%s-%d", prefix, ordinal)
	}
	return id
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
		room.entities.mode = ""
		room.moveEntity = false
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
	defer w.roomMenu(screen, image.Point{}, false)
	defer w.mapPaletteMenus(screen, image.Point{}, false)
	if !layout.toolbar.Bounds.Empty() {
		w.mapModule.panels[mapui.Toolbar](screen, layout, tile.Project{})
	}
	if room.Visual == nil {
		empty := generatedMapWorkspace.EmptyMap
		w.label(screen, empty.Message, ui.PanelPadding, layout.toolbar.Bounds.Max.Y+6, theme.Text)
		w.button(screen, layout.createButton(), empty.ButtonLabel, true)
		return
	}
	graphics, _ := w.tiles.Snapshot()
	if room.redraw || room.preview == nil || room.renderedActors != w.actors.editRevision {
		if room.preview == nil {
			room.preview = ebiten.NewImage(tilemap.Columns*tile.Side, tilemap.Rows*tile.Side)
			room.brush = ebiten.NewImage(tile.Side, tile.Side)
			room.gameplayPreview = ebiten.NewImage(tilemap.Columns*tile.Side, tilemap.Rows*tile.Side)
		}
		room.render(graphics, w.actors.library)
		room.renderedActors = w.actors.editRevision
		room.redraw = false
	}
	if room.tool == selectCells {
		room.region.hoverTransform = tilemap.Identity
		s := layout.section("tile_transforms")
		if !s.body.Empty() {
			for i, c := range generatedMapInspector.BrushControls {
				if c.Action < len(roomTransforms) && w.inspectorCursor().In(s.transform(i).Intersect(layout.clip)) {
					room.region.hoverTransform = roomTransforms[c.Action]
				}
			}
		}
	}
	w.mapModule.panels[mapui.Canvas](screen, layout, graphics)
	if !layout.rail.Empty() {
		w.mapModule.panels[mapui.Rail](screen, layout, graphics)
	}
	if layout.panelVisible {
		w.mapModule.panels[mapui.Inspector](screen, layout, graphics)
	}
}

func (w *workspace) drawMapInspector(screen *ebiten.Image, layout mapLayout, graphics tile.Project) {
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
	w.drawInspector(screen, layout, graphics)
}

func priorityValue(priority bool) int {
	if priority {
		return 1
	}
	return 0
}

func (room *roomEditor) mapPalettes(graphics tile.Project) tile.PalettePair {
	alternate := graphics.Palette
	if room.alternatePalette != nil {
		alternate = *room.alternatePalette
	}
	return tile.PalettePair{graphics.Palette, alternate}
}

func previewColors(paletteBytes tile.PalettePair) [2][tile.Colors]color.RGBA {
	var palettes [2][tile.Colors]color.RGBA
	for bank, colors := range paletteBytes {
		for i, value := range colors {
			palettes[bank][i] = tilepreview.Color(value)
		}
	}
	return palettes
}

func (room *roomEditor) render(graphics tile.Project, library actor.Library) {
	preview, sprites := room.rasterScene(graphics, library)
	room.preview.WritePixels(preview.Pix)
	room.gameplayPreview.WritePixels(sprites.Pix)
	room.pickerInvalid = true
	brush := image.NewRGBA(room.brush.Bounds())
	if room.selected >= 0 && room.selected < len(graphics.Tiles) {
		tilepreview.Raster(brush, image.Point{}, room.transform.Apply(graphics.Tiles[room.selected]), previewColors(room.mapPalettes(graphics))[room.palette], false)
	}
	room.brush.WritePixels(brush.Pix)
}

func (room *roomEditor) rasterScene(graphics tile.Project, library actor.Library) (*image.RGBA, *image.RGBA) {
	paletteBytes := room.mapPalettes(graphics)
	palettes := previewColors(paletteBytes)
	bounds := image.Rect(0, 0, tilemap.Columns*tile.Side, tilemap.Rows*tile.Side)
	preview, sprites := image.NewRGBA(bounds), image.NewRGBA(bounds)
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
	room.renderGameplay(sprites, graphics, library, palettes[1], priority)
	return preview, sprites
}

func drawScaled(screen, source *ebiten.Image, origin image.Point, scale float64) {
	var options ebiten.DrawImageOptions
	options.GeoM.Scale(scale, scale)
	options.GeoM.Translate(float64(origin.X), float64(origin.Y))
	screen.DrawImage(source, &options)
}

// renderGameplay estimates the initial SAT in player-first placement order.
// Background priority masks only nonzero background indices.
func (room *roomEditor) renderGameplay(surface *image.RGBA, graphics tile.Project, library actor.Library, palette [tile.Colors]color.RGBA, priority [192][256]bool) {
	var scanlines, demand [192]int
	occupied := 0
	room.sceneSprites, room.peakScanline = 0, 0
	for _, kind := range [...]tilemap.Object{tilemap.Spawn, tilemap.Pickup} {
		for _, placement := range room.Placements {
			if placement.Type != kind {
				continue
			}
			definition, _ := library.Entity(placementDefinition(placement))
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
}
