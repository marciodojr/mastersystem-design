package maps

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
	"github.com/marciodojr/mastersystem-design/internal/romkit/tilemap"
	"github.com/marciodojr/mastersystem-design/internal/smsengine/gui/editor/shell"
	editorview "github.com/marciodojr/mastersystem-design/internal/smsengine/gui/editor/view"
)

var (
	RoomTransforms = [...]tilemap.Transform{
		tilemap.FlipHorizontal, tilemap.FlipVertical, tilemap.Rotate270, tilemap.Rotate90,
	}
)

type Layout struct {
	Toolbar        ui.EditorToolbar
	Rail, Sidebar  image.Rectangle
	Canvas         ui.CanvasPanel
	panelBounds    image.Rectangle
	PanelRegions   ui.PanelRegions
	PanelOptions   ui.PanelOptions
	PanelState     *ui.PanelState
	PanelVisible   bool
	panelCollapsed bool
	Picker         image.Rectangle
	PickerPanel    image.Rectangle

	PickerCell, PickerColumns, PickerRows, brushScale int
	InspectorLayout
	brush image.Point
}

func (w *Editor) Layout() Layout {
	initialWidth := min(Inspector.MaxWidth, max(Inspector.MinWidth, BodyLayout.FixedSize("inspector")))
	panelState := w.PanelState("map", Inspector, initialWidth)
	if !panelState.Resized {
		panelState.Width = initialWidth
	}
	panelOptions := Inspector.InteractionOptions(0, 0)
	if !panelOptions.Collapsible {
		panelOptions.HeaderHeight = 0
	}
	rightWidth := 0
	panelVisible := Workspace.RegionEnabled("right_inspector") && panelState.Visible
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
	canvas := Workspace.Canvas.Layout(columns.Center)
	base := Layout{
		Toolbar: toolbar, Rail: columns.Left, Sidebar: sidebar, Canvas: canvas,
		panelBounds: panelBounds, PanelRegions: panelRegions, PanelOptions: panelOptions,
		PanelState: panelState, PanelVisible: panelVisible, panelCollapsed: panelVisible && panelState.Collapsed,
	}
	if !panelVisible || panelState.Collapsed {
		return base
	}
	w.layoutInspector(&base)
	return base
}

// mapWorkspaceColumns applies the generated Map body region order and gap,
// while workspace state supplies the live inspector width.
func (w *Editor) mapWorkspaceColumns(rightWidth int) (ui.EditorToolbar, ui.Columns) {
	body := image.Rectangle{Max: w.ContentBounds().Size()}
	var toolbar ui.EditorToolbar
	if Workspace.RegionEnabled("workspace_toolbar") {
		toolbar, body = ui.LayoutWorkspaceToolbar(body.Size())
	}
	regions := make([]layoutRegionConfig, 0, len(BodyLayout.Regions))
	ids := make([]string, 0, len(BodyLayout.Regions))
	for _, configured := range BodyLayout.Regions {
		switch configured.ID {
		case "rail":
			if !Workspace.RegionEnabled("left_rail") {
				continue
			}
		case "inspector":
			if !Workspace.RegionEnabled("right_inspector") || rightWidth <= 0 {
				continue
			}
			configured.Fixed = rightWidth
		}
		regions = append(regions, configured)
		ids = append(ids, configured.ID)
	}
	placed := BodyLayout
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

func (layout Layout) CreateButton() image.Rectangle {
	return image.Rect(12, 38, 154, 70).Add(image.Pt(0, layout.Toolbar.Bounds.Max.Y))
}

func (layout Layout) OverlayOption(index int) image.Rectangle {
	// YAML orders the rendering choices first, then the overlays.
	column, row := index/3, index%3
	box := layout.Visibility
	top := box.Min.Y + InspectorControl + 22
	if group, ok := MapOverlayCheckboxGroup(); ok {
		top += group.TitleBottomMargin
	}
	width := box.Dx() / 2
	return image.Rect(box.Min.X+column*width, top+row*ui.CheckboxRowHeight,
		box.Min.X+(column+1)*width, top+(row+1)*ui.CheckboxRowHeight)
}

func (w *Editor) ToggleMapOverlayOption(cursor image.Point, layout Layout) bool {
	for _, group := range Inspector.Children {
		if group.Type != "checkbox_group" || !w.PanelChildVisible(group) {
			continue
		}
		for index, child := range PanelCheckboxChildren(group.Children) {
			if !w.PanelChildVisible(child) {
				continue
			}
			if !cursor.In(layout.OverlayOption(index)) {
				continue
			}
			if value, ok := w.PanelBoolean(child.Binding); ok && w.SetPanelBoolean(child.Binding, !value) {
				w.Room.Redraw = true
			}
			return true
		}
	}
	return false
}

func (room *Room) ToolbarActionAt(toolbar ui.EditorToolbar, cursor image.Point) string {
	if !cursor.In(toolbar.Bounds) {
		return ""
	}
	if room.Visual == nil {
		undo, redo := room.HistoryButtons(toolbar)
		if cursor.In(undo) {
			return Toolbar.controlAction("undo")
		}
		if cursor.In(redo) {
			return Toolbar.controlAction("redo")
		}
		return ""
	}
	for _, control := range Toolbar.Controls {
		if cursor.In(Toolbar.ControlBounds(toolbar, control.ID)) {
			return control.Action
		}
	}
	return ""
}

func (w *Editor) UpdateMapInspector(cursor image.Point, clicked, pressed bool, wheelY float64, layout Layout) bool {
	if !layout.PanelVisible || layout.PanelState == nil {
		return false
	}
	oldWidth := layout.PanelState.Width
	resizeBounds := layout.panelBounds
	resizeBounds.Min.X = layout.Canvas.Bounds.Min.X
	if layout.PanelState.Update(resizeBounds, layout.PanelOptions, cursor, clicked, pressed, wheelY) {
		if layout.PanelState.Width != oldWidth {
			w.Room.SetPanel(w.Layout().Canvas)
		}
		return true
	}
	room := &w.Room
	offset := &room.InspectorScroll[room.Tool.Layer()]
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

type Room struct {
	renderedActors uint64
	Placement      edit.Gesture
	Viewport
	HideGrid bool
	tilemap.Layers
	Preview
	Selected, PickerRow int
	inspectorState
	pickerDrag       bool
	pickerGrab       int
	TileCount        int
	PickerFilter     editorview.TileSetFilter
	PickerSlots      []int
	Transform        tilemap.Transform
	palette          uint8
	Priority         bool
	AlternatePalette *[tile.Colors]byte
	Dirty, Redraw    bool
	preview          *ebiten.Image
	picker           *ebiten.Image
	brush            *ebiten.Image
	Tool             RoomTool
	Overlays         [8]bool

	gameplayPreview    *ebiten.Image
	MoveEntity         bool
	definitionOffset   int
	Entities           entityBrush
	Position           positionInput
	Env                EnvironmentBrush
	inspected          image.Point
	hasInspected       bool
	SelectedEntity     string
	definition         string
	Region             regionState
	Selection          map[image.Point]bool
	selectionBefore    map[image.Point]bool
	SelectionStart     image.Point
	selectionDragging  bool
	SelectionScenery   bool
	selectionAnchor    *image.Point
	dragLeftAnchor     bool
	selectionDelta     image.Point
	selectionDropValid bool
	History            roomHistory
}

type RoomTool int

const (
	PaintTiles RoomTool = iota
	PaintScenery
	PaintSolid
	PlaceSpawn
	placePickup
	SelectCells
)

func (tool RoomTool) Layer() int {
	switch tool {
	case SelectCells:
		return 3
	case PaintSolid:
		return 1
	case PlaceSpawn, placePickup:
		return 2
	default:
		return 0
	}
}

func (layout Layout) Tool(index int) image.Rectangle {
	if layout.Rail.Empty() {
		return image.Rectangle{}
	}
	return ui.ToolButtonBounds(layout.Rail, index)
}

func (room *Room) MarkDirty() {
	room.Dirty, room.Redraw = true, true
}

func (room *Room) SyncPicker(project tile.Project) {
	room.PickerSlots = project.AppendSetSlots(room.PickerSlots[:0], room.PickerFilter.Set, tilemap.PatternLimit)
	room.FilterPicker()
	room.Redraw = true
}

func (room *Room) SelectFilteredTile() {
	if len(room.PickerSlots) > 0 && !slices.Contains(room.PickerSlots, room.Selected) {
		room.Selected = room.PickerSlots[0]
		room.Transform = tilemap.Identity
	}
	room.RevealPicker = true
}

func (room *Room) PickerScrollbar(layout Layout, count int) ui.Scrollbar {
	track := image.Rect(layout.PickerPanel.Max.X-10, layout.Picker.Min.Y, layout.PickerPanel.Max.X, layout.Picker.Max.Y)
	return ui.LayoutScrollbar(track, true, layout.PickerRows, layout.pickerLimit(count), room.PickerRow)
}

func (room *Room) updatePickerScroll(cursor image.Point, clicked, pressed bool, bar ui.Scrollbar) bool {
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
	if row := bar.OffsetAt(cursor, room.pickerGrab); row != room.PickerRow {
		room.PickerRow = row
	}
	return true
}

func (room *Room) CanSwap(from, to int) bool {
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
func (room *Room) Swap(from, to int) bool {
	if !room.CanSwap(from, to) {
		return false
	}
	room.ClearHistory()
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
		room.NewRevision()
	}
	return true
}

func (w *Editor) UpdateRoom(cursor image.Point, clicked, pressed bool) {
	if w.Tab != shell.MapTab || w.Dialog != shell.NoDialog || w.routePlacement(cursor, clicked, pressed) {
		return
	}
	room := &w.Room
	if !pressed || clicked {
		if clicked {
			room.Env.Dragging = false
		}
		room.History.StrokeRecorded = false
	}
	layout := w.Layout()
	if room.Env.Dragging && room.Tool == PaintSolid {
		w.environmentPointer(cursor, clicked, pressed)
		return
	}
	if clicked {
		if action := room.ToolbarActionAt(layout.Toolbar, cursor); action != "" {
			w.ExecuteMap(action)
			return
		}
	}

	if room.Visual == nil {
		if clicked && cursor.In(layout.CreateButton()) {
			room.RecordEdit()
			room.Layers = tilemap.NewLayers()
		}
		return
	}

	if w.updateInspectorControls(cursor, clicked, pressed, layout) {
		return
	}
	if room.UpdateViewport(cursor, clicked, pressed) {
		return
	}
	if room.Tool.Layer() == 2 && cursor.In(layout.entityBrowser()) && !w.Events.Held("map.scroll_inspector") {
		wheel := w.Events.WheelY
		if wheel != 0 {
			room.definitionOffset = min(max(room.definitionOffset-int(math.Copysign(1, wheel)), 0), max(0, len(w.EntityChoices())-layout.entityRows()))
		}
	}
	if room.Tool == SelectCells && w.updateRoomSelection(cursor, layout, clicked, pressed) {
		return
	}
	if clicked {
		for index, control := range Workspace.ToolRail {
			if cursor.In(layout.Tool(index)) {
				w.ExecuteMap(control.Action)
				return
			}
		}
	}
	if !pressed || !w.mapFocused() {
		return
	}
	position, ok := room.CellAt(cursor)
	if !ok {
		return
	}
	switch room.Tool {
	case PaintTiles, PaintScenery:
		if clicked && len(room.PickerSlots) > 0 {
			room.beginPlacement(position)
		}
	case PaintSolid:
		w.environmentPointer(cursor, clicked, pressed)
	default:
		if clicked {
			w.EntityPointer(position)
		}
	}
}

func (w *Editor) selectMapTool(tool RoomTool) {
	room := &w.Room
	if room.Tool.Layer() == tool.Layer() {
		return
	}
	room.Placement.Cancel()
	if room.Tool.Layer() == 2 {
		room.entityPickupMode = room.Tool == placePickup
	}
	room.Tool = tool
	if tool == PaintSolid && !room.Env.visibilityChosen {
		room.Overlays[SolidOverlay] = true
	}
	if tool == PlaceSpawn && room.entityPickupMode {
		room.Tool = placePickup
	}
	if tool == PaintTiles && room.paintSceneryMode {
		room.Tool = PaintScenery
	}
	if tool == PlaceSpawn {
		w.chooseBrush()
		if !room.Entities.visibilityChosen {
			room.Overlays[EntityOverlay] = true
		}
	}
	room.SearchField.Blur()
	room.Entities.Field.Blur()
}

func (room *Room) RemoveSelectedEntity() {
	room.Entities.mode = ""
	room.MoveEntity = false
	for i, entry := range room.Placements {
		if entry.ID == room.SelectedEntity {
			room.RecordEdit()
			room.Placements = slices.Delete(room.Placements, i, i+1)
			room.SelectedEntity = ""
			return
		}
	}
}

func (w *Editor) placeEntity(position image.Point) {
	room := &w.Room
	environment := &room.Environment[position.Y][position.X]
	if environment.Properties&tilemap.Solid != 0 {
		w.Warn(fmt.Errorf("clear Solid on this cell before placing an entity"))
		return
	}
	if room.MoveEntity {
		for i, entry := range room.Placements {
			if entry.ID != room.SelectedEntity {
				continue
			}
			for _, other := range room.Placements {
				if other.ID != entry.ID && other.Type == entry.Type && other.Row == position.Y && other.Column == position.X {
					w.Warn(fmt.Errorf("this cell already contains a %s", entry.Type))
					return
				}
			}
			if entry.Row != position.Y || entry.Column != position.X {
				room.RecordEdit()
				room.Placements[i].Row, room.Placements[i].Column = position.Y, position.X
			}
			break
		}
		room.MoveEntity = false
		return
	}
	kind := tilemap.Pickup
	if room.Tool == PlaceSpawn {
		kind = tilemap.Spawn
	}
	definitionID := room.definition
	if _, ok := w.Actors.Library.Entity(definitionID); !ok {
		return
	}
	for i, entry := range room.Placements {
		if entry.Type != kind {
			continue
		}
		if entry.Row == position.Y && entry.Column == position.X {
			room.SelectedEntity = entry.ID
			return
		}
		if kind == tilemap.Spawn {
			room.RecordEdit()
			room.Placements[i].Row, room.Placements[i].Column = position.Y, position.X
			if definitionID != "" {
				room.Placements[i].DefinitionID = definitionID
			}
			room.SelectedEntity = entry.ID
			return
		}
	}
	id := placementID(room.Placements, kind, position)
	room.RecordEdit()
	room.Placements = append(room.Placements, tilemap.Placement{ID: id, Type: kind, Row: position.Y, Column: position.X, DefinitionID: definitionID})
	room.SelectedEntity = id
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

func (room *Room) RightClick(cursor image.Point, graphics tile.Project) {
	position, ok := room.CellAt(cursor)
	if room.Visual == nil || !ok {
		return
	}
	switch room.Tool {
	case SelectCells:
		room.ClearSelection()
	case PaintTiles:
		room.pickCell(cursor, graphics)
	case PaintScenery:
		cell := &room.Scenery[position.Y][position.X]
		if *cell != nil {
			room.RecordEdit()
			*cell = nil
		}
	case PaintSolid:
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
			if entry.ID != room.SelectedEntity {
				next = entry.ID
				break
			}
		}
		room.SelectedEntity = next
		room.Entities.mode = ""
		room.MoveEntity = false
	}
}

func (room *Room) pickCell(cursor image.Point, graphics tile.Project) {
	position, ok := room.CellAt(cursor)
	if room.Visual == nil || !ok {
		return
	}
	cell := room.Visual[position.Y][position.X]
	room.Selected, room.Transform = cell.Tile, cell.Transform
	room.palette, room.Priority = cell.Palette, cell.Priority
	if !slices.Contains(room.PickerSlots, room.Selected) {
		room.PickerFilter.Set = 0
		room.SyncPicker(graphics)
	}
	room.Search = ""
	room.FilterPicker()
	room.RevealPicker = true
	room.Redraw = true
}

func (w *Editor) drawRoomTools(screen *ebiten.Image, layout Layout) {
	if layout.Rail.Empty() {
		return
	}
	ui.FillRect(screen, layout.Rail, theme.Panel)
	cursor := w.DrawCursor(screen)
	for index, control := range Workspace.ToolRail {
		tool := control.Tool
		bounds := layout.Tool(index)
		state := ui.ButtonDefault
		switch {
		case tool.Layer() == w.Room.Tool.Layer():
			state = ui.ButtonSelected
		case cursor.In(bounds):
			state = ui.ButtonHovered
		}
		theme.DrawIconButton(screen, w.Face.Source, bounds, control.Label, state,
			func(x, y float32, tint color.Color) { drawRoomToolIcon(screen, tool, x, y, tint) })
		ui.Hint(screen, bounds, [...]string{"Paint room artwork and scenery", "Edit collision and environment properties", "Place and edit entities in this room", "Select map cells to move, copy or transform"}[tool.Layer()])
	}
}

func drawRoomToolIcon(screen *ebiten.Image, tool RoomTool, x, y float32, tint color.Color) {
	line := func(x1, y1, x2, y2 float32) {
		const scale = ui.ButtonIconSize / 20.0
		vector.StrokeLine(screen, x+x1*scale, y+y1*scale, x+x2*scale, y+y2*scale, ui.ButtonIconStroke, tint, true)
	}
	switch tool {
	case SelectCells:
		for _, sx := range []float32{-1, 1} {
			for _, sy := range []float32{-1, 1} {
				line(sx*9, sy*4, sx*9, sy*9)
				line(sx*9, sy*9, sx*4, sy*9)
			}
		}
	case PaintTiles:
		vector.StrokeRect(screen, x-ui.ButtonIconSize/2, y-ui.ButtonIconSize/2, ui.ButtonIconSize, ui.ButtonIconSize, ui.ButtonIconStroke, tint, true)
		line(0, -9, 0, 9)
		line(-9, 0, 9, 0)
	case PaintScenery:
		line(-10, 1, -4, -7)
		line(-4, -7, 0, -2)
		line(0, -2, 5, -9)
		line(5, -9, 10, 1)
		line(-10, 6, 10, 6)
	case PaintSolid:
		vector.StrokeRect(screen, x-ui.ButtonIconSize/2, y-7, ui.ButtonIconSize, 14, ui.ButtonIconStroke, tint, true)
		line(-10, 0, 10, 0)
		line(-3, -7, -3, 0)
		line(3, 0, 3, 7)
	case PlaceSpawn:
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

func (w *Editor) DrawRoom(screen *ebiten.Image) {
	room := &w.Room
	layout := w.Layout()
	defer w.roomMenu(screen, image.Point{}, false)
	defer w.mapPaletteMenus(screen, image.Point{}, false)
	if !layout.Toolbar.Bounds.Empty() {
		w.Module.Panels[mapui.Toolbar](screen, layout, tile.Project{})
	}
	if room.Visual == nil {
		empty := Workspace.EmptyMap
		w.Label(screen, empty.Message, ui.PanelPadding, layout.Toolbar.Bounds.Max.Y+6, theme.Text)
		w.Button(screen, layout.CreateButton(), empty.ButtonLabel, true)
		ui.Hint(screen, layout.CreateButton(), "Create a map for this room")
		return
	}
	graphics, _ := w.Graphics()
	if room.Redraw || room.preview == nil || room.renderedActors != w.Actors.EditRevision {
		if room.preview == nil {
			room.preview = ebiten.NewImage(tilemap.Columns*tile.Side, tilemap.Rows*tile.Side)
			room.brush = ebiten.NewImage(tile.Side, tile.Side)
			room.gameplayPreview = ebiten.NewImage(tilemap.Columns*tile.Side, tilemap.Rows*tile.Side)
		}
		room.render(graphics, w.Actors.Library)
		room.renderedActors = w.Actors.EditRevision
		room.Redraw = false
	}
	w.Module.Panels[mapui.Canvas](screen, layout, graphics)
	if !layout.Rail.Empty() {
		w.Module.Panels[mapui.Rail](screen, layout, graphics)
	}
	if layout.PanelVisible {
		w.Module.Panels[mapui.Inspector](screen, layout, graphics)
	}
}

func (w *Editor) drawMapInspector(screen *ebiten.Image, layout Layout, graphics tile.Project) {
	background := theme.Panel
	switch Inspector.Background {
	case "background":
		background = theme.Background
	case "control":
		background = theme.Control
	}
	var border color.Color
	if Inspector.Border == "subtle" {
		border = theme.Border
	}
	ui.DrawPanelSurface(screen, layout.PanelRegions, background, border)
	if !layout.PanelRegions.Resize.Empty() {
		x := float32(layout.PanelRegions.Resize.Min.X + layout.PanelRegions.Resize.Dx()/2)
		center := float32(layout.PanelRegions.Resize.Min.Y + layout.PanelRegions.Resize.Dy()/2)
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

func (room *Room) MapPalettes(graphics tile.Project) tile.PalettePair {
	alternate := graphics.Palette
	if room.AlternatePalette != nil {
		alternate = *room.AlternatePalette
	}
	return tile.PalettePair{graphics.Palette, alternate}
}

func (room *Room) render(graphics tile.Project, library actor.Library) {
	preview, sprites := room.RasterScene(graphics, library)
	room.preview.WritePixels(preview.Pix)
	room.gameplayPreview.WritePixels(sprites.Pix)
	room.PickerInvalid = true
	brush := image.NewRGBA(room.brush.Bounds())
	if room.Selected >= 0 && room.Selected < len(graphics.Tiles) {
		tilepreview.Raster(brush, image.Point{}, room.Transform.Apply(graphics.Tiles[room.Selected]), Colors(room.MapPalettes(graphics))[room.palette], false)
	}
	room.brush.WritePixels(brush.Pix)
}

func (room *Room) RasterScene(graphics tile.Project, library actor.Library) (*image.RGBA, *image.RGBA) {
	return room.Preview.Raster(room.Layers, graphics, library, room.MapPalettes(graphics), room.priorityArtworkVisible)
}

func DrawScaled(screen, source *ebiten.Image, origin image.Point, scale float64) {
	var options ebiten.DrawImageOptions
	options.GeoM.Scale(scale, scale)
	options.GeoM.Translate(float64(origin.X), float64(origin.Y))
	screen.DrawImage(source, &options)
}
