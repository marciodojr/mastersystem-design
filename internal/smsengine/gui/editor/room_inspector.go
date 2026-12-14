package editor

import (
	"fmt"
	"image"
	"image/color"
	"slices"
	"strconv"
	"strings"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/vector"
	"github.com/marciodojr/mastersystem-design/internal/frontend/tilepreview"
	"github.com/marciodojr/mastersystem-design/internal/frontend/ui"
	"github.com/marciodojr/mastersystem-design/internal/romkit/tile"
	"github.com/marciodojr/mastersystem-design/internal/romkit/tilemap"
	mapeditor "github.com/marciodojr/mastersystem-design/internal/smsengine/gui/editor/maps"
)

const (
	inspectorControl = 28
	inspectorGap     = 8
	brushPixels      = 64
	brushInfoHeight  = 24
)

type inspectorState struct {
	sectionToggles                  map[string]bool
	inspectorScroll                 [4]int
	inspectorDrag                   bool
	inspectorGrab                   int
	entityPickupMode                bool
	paintSceneryMode                bool
	thumbnailZoom                   int
	hideThumbnailGrid, thumbnailIDs bool
	search                          string
	searchField                     ui.TextInput
	filteredSlots                   []int
	revealPicker, pickerInvalid     bool
	pickerKey                       [4]int
}

type inspectorLayout struct {
	tools                              []toolBox
	brushSection, painting, visibility image.Rectangle
	clip, filter, search               image.Rectangle
	scrollLimit                        int
}

func (room *roomEditor) sectionOpen(section mapSection) bool {
	return section.Collapsed == room.sectionToggles[section.ID]
}

func (room *roomEditor) toggleSection(id string) {
	if room.sectionToggles == nil {
		room.sectionToggles = make(map[string]bool)
	}
	room.sectionToggles[id] = !room.sectionToggles[id]
}

func (w *workspace) layoutInspector(l *mapLayout) {
	room := &w.room
	l.clip = l.sidebar.Inset(generatedMapInspector.Padding)
	l.clip.Max.X -= 8 // Reserve the inspector scroll track and resize edge.
	visual := room.tool.layer() == 0
	var heights [3]int
	for i, section := range generatedMapInspector.Sections {
		switch section.ID {
		case "brush":
			if visual {
				heights[i] = inspectorControl
				if room.sectionOpen(section) {
					heights[i] += brushInfoHeight + brushPixels + 4 + inspectorControl
					heights[i] += inspectorGap + ui.DropdownTriggerHeight + inspectorControl + 12 + max(48, tile.Side*room.pickerZoom())
				}
			}
		case "painting":
			if visual {
				heights[i] = inspectorControl
				if room.sectionOpen(section) {
					heights[i] += inspectorControl + 4
				}
			}
		case "visibility":
			heights[i] = inspectorControl
			if room.sectionOpen(section) {
				margin := 0
				if group, ok := mapOverlayCheckboxGroup(); ok {
					margin = group.TitleBottomMargin
				}
				heights[i] += 22 + margin + 3*ui.CheckboxRowHeight + inspectorControl + 4
			}
		}
	}
	contextHeight := 0
	tools := mapInspectors[room.tool.layer()]
	if len(tools) > 0 {
		for i := range tools {
			contextHeight += room.toolHeight(&tools[i])
		}
	}
	total := contextHeight
	for _, h := range heights {
		if h > 0 {
			total += h + inspectorGap
		}
	}
	if visual {
		for i, section := range generatedMapInspector.Sections {
			if section.ID == "brush" && room.sectionOpen(section) {
				heights[i] += max(0, l.clip.Dy()-total)
			}
		}
	}
	l.scrollLimit = max(0, total-l.clip.Dy())
	y := l.clip.Min.Y - min(room.inspectorScroll[room.tool.layer()], l.scrollLimit)
	span := func(height int) image.Rectangle {
		box := image.Rect(l.clip.Min.X, y, l.clip.Max.X, y+height)
		y += height + inspectorGap
		return box
	}
	if len(tools) > 0 {
		for i := range tools {
			section := &tools[i]
			box := span(room.toolHeight(section) - inspectorGap)
			header := inspectorHeader(box)
			box.Min.Y = header.Max.Y
			l.tools = append(l.tools, toolBox{section, header, box})
		}
	}
	for i, section := range generatedMapInspector.Sections {
		if heights[i] == 0 {
			continue
		}
		box := span(heights[i])
		switch section.ID {
		case "brush":
			l.brushSection = box
		case "painting":
			l.painting = box
		case "visibility":
			l.visibility = box
		}
	}
	if !visual || l.brushSection.Dy() <= inspectorControl {
		return
	}
	l.brush = l.brushSection.Min.Add(image.Pt(0, inspectorControl+brushInfoHeight))
	l.brushScale = brushPixels / tile.Side
	y = l.transformButton(0).Max.Y + inspectorGap
	middle := l.brushSection.Min.X + l.brushSection.Dx()*3/5
	l.filter = image.Rect(l.brushSection.Min.X, y, middle-4, y+ui.DropdownTriggerHeight)
	l.search = image.Rect(middle, y, l.brushSection.Max.X, y+ui.DropdownTriggerHeight)
	y += ui.DropdownTriggerHeight + inspectorControl + 12
	l.pickerPanel = image.Rect(l.brushSection.Min.X, y, l.brushSection.Max.X, l.brushSection.Max.Y)
	l.pickerCell = tile.Side * room.pickerZoom()
	l.pickerColumns = max(1, (l.pickerPanel.Dx()-12)/l.pickerCell)
	l.pickerRows = max(1, l.pickerPanel.Dy()/l.pickerCell)
	l.picker = image.Rectangle{Min: l.pickerPanel.Min, Max: l.pickerPanel.Min.Add(image.Pt(l.pickerColumns*l.pickerCell, l.pickerRows*l.pickerCell))}
}

func (l mapLayout) entityBrowser() image.Rectangle {
	return l.section("definitions").items().Intersect(l.clip)
}

func (l mapLayout) filterMenu() ui.Dropdown {
	return ui.NewDropdown(l.filter).WithRowLimit(max(1, (l.sidebar.Max.Y-l.filter.Max.Y)/ui.DropdownRowHeight))
}

func (l mapLayout) inspectorBar(offset int) ui.Scrollbar {
	track := image.Rect(l.clip.Max.X+2, l.clip.Min.Y, l.clip.Max.X+8, l.clip.Max.Y)
	return ui.LayoutScrollbar(track, true, l.clip.Dy(), l.scrollLimit, min(offset, l.scrollLimit))
}

func (l mapLayout) pickerLimit(count int) int {
	if l.pickerColumns == 0 {
		return 0
	}
	return max(0, (count+l.pickerColumns-1)/l.pickerColumns-l.pickerRows)
}

func (room *roomEditor) filterPicker() {
	room.filteredSlots = room.filteredSlots[:0]
	if room.search != "" {
		query := strings.ToLower(room.search)
		base := 10
		if strings.HasPrefix(query, "0x") {
			query, base = query[2:], 16
		}
		if id, err := strconv.ParseUint(query, base, 16); err == nil {
			for _, slot := range room.pickerSlots {
				if uint64(slot) == id {
					room.filteredSlots = append(room.filteredSlots, slot)
				}
			}
		}
	}
	room.pickerInvalid = true
}

func (room *roomEditor) visibleSlots() []int {
	if room.search != "" {
		return room.filteredSlots
	}
	return room.pickerSlots
}

func (room *roomEditor) clampPicker(l mapLayout) {
	slots := room.visibleSlots()
	if room.revealPicker && l.pickerColumns > 0 {
		if index := slices.Index(slots, room.selected); index >= 0 {
			row := index / l.pickerColumns
			room.pickerRow = min(max(room.pickerRow, row-l.pickerRows+1), row)
		}
		room.revealPicker = false
	}
	room.pickerRow = min(max(0, room.pickerRow), l.pickerLimit(len(slots)))
}

func inspectorCell(box image.Rectangle, y, height, index, count int) image.Rectangle {
	width := (box.Dx() + 4) / count
	return image.Rect(box.Min.X+index*width, y, box.Min.X+(index+1)*width-4, y+height)
}

func inspectorHeader(box image.Rectangle) image.Rectangle {
	return image.Rect(box.Min.X, box.Min.Y, box.Max.X, box.Min.Y+inspectorControl)
}

func (l mapLayout) transformButton(i int) image.Rectangle {
	if l.brushSection.Dy() <= inspectorControl {
		return image.Rectangle{}
	}
	return inspectorCell(l.brushSection, l.brush.Y+brushPixels+4, inspectorControl, i, 5)
}

func (l mapLayout) brushField(row, index int) image.Rectangle {
	if l.brushSection.Dy() <= inspectorControl {
		return image.Rectangle{}
	}
	box := l.brushSection
	box.Min.X = l.brush.X + brushPixels + inspectorGap
	box.Min.X += box.Dx() * 2 / 3
	return inspectorCell(box, l.brush.Y+row*33, inspectorControl, index, 2)
}

func (room *roomEditor) pickerZoom() int {
	if room.thumbnailZoom == 0 {
		return generatedMapWorkspace.TilePickerZoom
	}
	return room.thumbnailZoom
}

func (w *workspace) updatePickerWheel(cursor image.Point, layout mapLayout) {
	_, scroll, zoom := ui.CanvasWheel()
	if zoom != 0 {
		w.zoomTilePicker(cursor, layout, zoom)
	} else if scroll != 0 {
		w.room.pickerRow -= int(scroll)
		w.room.clampPicker(layout)
	}
}

func (w *workspace) zoomTilePicker(cursor image.Point, layout mapLayout, delta float64) {
	room := &w.room
	zoom := ui.ZoomByWheel(room.pickerZoom(), delta)
	if zoom == room.pickerZoom() || layout.pickerColumns == 0 {
		return
	}
	room.clampPicker(layout)
	cell := cursor.Sub(layout.picker.Min).Div(layout.pickerCell)
	cell.X = min(max(0, cell.X), layout.pickerColumns-1)
	cell.Y = min(max(0, cell.Y), layout.pickerRows-1)
	slot := min(max(0, len(room.visibleSlots())-1), (room.pickerRow+cell.Y)*layout.pickerColumns+cell.X)
	room.thumbnailZoom = zoom
	next := w.mapLayout()
	if next.pickerColumns > 0 {
		rowAtPointer := min(max(0, (cursor.Y-next.picker.Min.Y)/next.pickerCell), next.pickerRows-1)
		room.pickerRow = slot/next.pickerColumns - rowAtPointer
		room.clampPicker(next)
	}
}

func (l mapLayout) pickerOption(i int) image.Rectangle {
	if l.filter.Empty() {
		return image.Rectangle{}
	}
	box := l.brushSection
	box.Min.X += box.Dx() / 2
	return inspectorCell(box, l.filter.Max.Y+4, inspectorControl, i, 2)
}

func (l mapLayout) paintTarget(i int) image.Rectangle {
	body := l.painting
	body.Min.Y += inspectorControl
	if body.Empty() {
		body = l.section("layers").body
	}
	if body.Empty() {
		return image.Rectangle{}
	}
	return inspectorCell(body, body.Min.Y+4, inspectorControl, i, len(generatedMapInspector.PaintTargets))
}

func (l mapLayout) priorityFilter(i int) image.Rectangle {
	box := l.visibility
	box.Min.X += 78
	return inspectorCell(box, box.Max.Y-inspectorControl, inspectorControl, i, 4)
}

func (w *workspace) stepBrush(direction int, l mapLayout) {
	room := &w.room
	slots := room.visibleSlots()
	if len(slots) < 2 {
		return
	}
	index := slices.Index(slots, room.selected)
	if index < 0 && direction < 0 {
		index = len(slots)
	}
	w.setPanelSelection("active_tile", slots[(index+direction+len(slots))%len(slots)])
	room.revealPicker = true
	room.clampPicker(l)
}

func (w *workspace) updateInspectorControls(cursor image.Point, clicked, pressed bool, l mapLayout) bool {
	room := &w.room
	if room.pickerFilter.Open || (!l.filter.Empty() && clicked && cursor.In(l.filter.Intersect(l.clip))) {
		graphics, _ := w.tiles.Snapshot()
		dropdown := l.filterMenu()
		if clicked && !cursor.In(l.sidebar) {
			room.pickerFilter.Open = false
			return true
		}
		if clicked && room.pickerFilter.ClickMenu(cursor, dropdown, graphics) {
			room.pickerRow = 0
			room.syncPicker(graphics)
			room.selectFilteredTile()
		}
		return true
	}
	if l.clip.Empty() {
		return false
	}
	if !l.picker.Empty() {
		room.clampPicker(l)
		if room.updatePickerScroll(cursor, clicked && cursor.In(l.clip), pressed, room.pickerScrollbar(l, len(room.visibleSlots()))) {
			return true
		}
	}
	if !clicked || !cursor.In(l.clip) {
		return false
	}
	if cursor.In(inspectorHeader(l.visibility)) {
		room.toggleSection("visibility")
		w.saveVisibilityPreference()
		return true
	}
	if l.visibility.Dy() > inspectorControl && cursor.In(l.visibility) {
		if w.toggleMapOverlayOption(cursor, l) {
			return true
		}
		for i, filter := range generatedMapInspector.PriorityFilters {
			if cursor.In(l.priorityFilter(i)) {
				room.region.attributes = [2]string{}
				room.overlays[normalArtwork] = filter.Normal
				room.overlays[highArtwork] = filter.High
				room.redraw = true
				room.cancelSelectionMove()
				return true
			}
		}
		return true
	}
	for i, target := range generatedMapInspector.PaintTargets {
		if !cursor.In(l.paintTarget(i)) {
			continue
		}
		if room.tool == selectCells {
			room.region.attributes = [2]string{}
			room.selectionScenery = target.Tool == paintScenery
			room.cancelSelectionMove()
		} else {
			room.tool, room.paintSceneryMode = target.Tool, target.Tool == paintScenery
		}
		return true
	}
	if len(l.tools) > 0 && w.clickToolSection(cursor, l) {
		return true
	}
	if room.tool.layer() != 0 {
		return false
	}
	switch {
	case cursor.In(l.picker):
		cell := cursor.Sub(l.picker.Min).Div(l.pickerCell)
		index := (room.pickerRow+cell.Y)*l.pickerColumns + cell.X
		if slots := room.visibleSlots(); index < len(slots) {
			w.setPanelSelection("active_tile", slots[index])
		}
	case cursor.In(inspectorHeader(l.brushSection)):
		room.toggleSection("brush")
	case cursor.In(inspectorHeader(l.painting)):
		room.toggleSection("painting")
	default:
		for i, control := range generatedMapInspector.TilesetControls {
			if cursor.In(l.pickerOption(i)) {
				switch control.Option {
				case tilesetGrid:
					room.hideThumbnailGrid = !room.hideThumbnailGrid
				case tilesetIDs:
					room.thumbnailIDs = !room.thumbnailIDs
				}
				return true
			}
		}
		if len(room.pickerSlots) == 0 {
			return true
		}
		for row, control := range generatedMapInspector.BrushAttributes {
			for value := range control.Choices {
				if !cursor.In(l.brushField(row, value)) {
					continue
				}
				switch control.Attribute {
				case brushPalette:
					room.palette = uint8(value)
					room.redraw = true
				case brushPriority:
					room.priority = value == 1
				}
				return true
			}
		}
		for i, control := range generatedMapInspector.BrushControls {
			if cursor.In(l.transformButton(i)) {
				if control.Action == len(roomTransforms) {
					room.transform = tilemap.Identity
				} else {
					room.transform = room.transform.Then(roomTransforms[control.Action])
				}
				room.redraw = true
			}
		}
		for i, step := range generatedMapInspector.BrushNavigation {
			if cursor.In(l.brushNavigation(i)) {
				w.stepBrush(step.Direction, l)
				return true
			}
		}
	}
	return true
}

func (l mapLayout) brushNavigation(i int) image.Rectangle {
	if l.brushSection.Dy() <= inspectorControl {
		return image.Rectangle{}
	}
	box := image.Rect(l.brush.X+brushPixels+inspectorGap, 0, l.brushField(0, 0).Min.X-64, 0)
	return inspectorCell(box, l.brush.Y+33, inspectorControl, i, 2)
}

func (w *workspace) updatePickerSearch(cursor image.Point, clicked bool, l mapLayout) bool {
	r := &w.room
	if r.tool.layer() == 2 {
		return w.updateAssetSearch("entity_search", &r.entities.field, l.section("definitions").searchBox().Intersect(l.clip), cursor, clicked, nil, func() { r.definitionOffset = 0 })
	}
	return w.updateAssetSearch("tile_search", &r.searchField, l.search.Intersect(l.clip), cursor, clicked, func(char rune) bool { return strings.ContainsRune("0123456789abcdefABCDEFxX", char) }, func() { r.filterPicker(); r.pickerRow = 0 })
}
func (w *workspace) updateAssetSearch(id string, field *ui.TextInput, bounds image.Rectangle, cursor image.Point, clicked bool, accept func(rune) bool, changed func()) bool {
	child, ok := mapTextInput(id)
	value := w.panelTextInputValue(child.Binding)
	if !ok || value == nil || bounds.Empty() || !w.panelChildVisible(child) || !w.panelChildEnabled(child) {
		field.Blur()
		return false
	}
	next, captured := field.Update(bounds, cursor, clicked, *value, child.MaxLength, accept)
	if next != *value {
		*value = next
		changed()
	}
	return captured
}
func (w *workspace) drawAssetSearch(screen *ebiten.Image, id string, bounds image.Rectangle, field ui.TextInput) {
	if child, ok := mapTextInput(id); ok && w.panelChildVisible(child) {
		if value := w.panelTextInputValue(child.Binding); value != nil {
			theme.DrawTextInput(screen, w.face.Source, bounds, field, *value, child.Placeholder, w.panelChildEnabled(child))
		}
	}
}

// Shared by the tile grid and the single-column entity browser.
func assetWindow(row, columns, rows, count int) (int, int) {
	start := max(0, min(row*columns, count))
	return start, min(start+rows*columns, count)
}

func (w *workspace) inspectorCursor() image.Point {
	x, y := ebiten.CursorPosition()
	return image.Pt(x, y).Sub(w.contentBounds().Min)
}

func (w *workspace) inspectorButton(screen *ebiten.Image, box image.Rectangle, label string, selected, enabled bool) {
	state := ui.SelectionState(selected, w.inspectorCursor().In(box))
	if !enabled {
		state = ui.ButtonDisabled
	}
	theme.DrawCenteredButton(screen, w.face.Source, box, label, state, 1)
}

func (w *workspace) drawInspector(screen *ebiten.Image, l mapLayout, graphics tile.Project) {
	if l.clip.Empty() {
		return
	}
	room := &w.room
	clipped := screen.SubImage(l.clip).(*ebiten.Image)
	if len(l.tools) > 0 {
		w.drawToolSections(clipped, l, graphics)
	} else if !l.pickerPanel.Empty() {
		w.drawBrushInspector(clipped, l, graphics)
	}
	for _, section := range generatedMapInspector.Sections {
		box := l.visibility
		switch section.ID {
		case "brush":
			box = l.brushSection
		case "painting":
			box = l.painting
		}
		if box.Empty() {
			continue
		}
		header := inspectorHeader(box)
		ui.Pointer(clipped, header)
		ui.FillRect(clipped, header, theme.Control)
		marker := "+  "
		if room.sectionOpen(section) {
			marker = "−  "
		}
		label := marker + section.Label
		w.label(clipped, label, header.Min.X+6, header.Min.Y+4, theme.Text)
	}
	for i, target := range generatedMapInspector.PaintTargets {
		box := l.paintTarget(i)
		if !box.Overlaps(l.clip) {
			continue
		}
		label, active := target.Label, room.tool == target.Tool
		if room.tool == selectCells {
			label = target.SelectionLabel
			active = room.selectionScenery == (target.Tool == paintScenery)
		}
		w.inspectorButton(clipped, box, label, active, true)
	}
	if l.visibility.Dy() > inspectorControl {
		w.drawVisibility(clipped, l)
	}
	if l.scrollLimit > 0 {
		theme.DrawScrollbar(screen, l.inspectorBar(room.inspectorScroll[room.tool.layer()]))
	}
	if !l.filter.Empty() {
		target := clipped
		if room.pickerFilter.Open {
			target = screen.SubImage(l.sidebar).(*ebiten.Image)
		}
		room.pickerFilter.DrawMenu(target, w.face.Source, l.filterMenu(), graphics)
	}
}

func (w *workspace) drawVisibility(screen *ebiten.Image, l mapLayout) {
	room := &w.room
	box := l.visibility
	for i, label := range [...]string{"Map rendering", "Overlays"} {
		w.label(screen, label, box.Min.X+i*box.Dx()/2, box.Min.Y+inspectorControl+3, theme.SecondaryText)
	}
	if group, ok := mapOverlayCheckboxGroup(); ok {
		for i, child := range group.Children {
			if value, ok := w.panelBoolean(child.Binding); ok && w.panelChildVisible(child) {
				theme.DrawCheckbox(screen, w.face.Source, l.overlayOption(i), child.Label, value)
			}
		}
	}
	ui.DrawButtonLabel(screen, w.face.Source, "Priority art", image.Pt(box.Min.X, box.Max.Y-inspectorControl+6), theme.SecondaryText)
	p0, p1 := room.overlays[normalArtwork], room.overlays[highArtwork]
	for i, filter := range generatedMapInspector.PriorityFilters {
		w.inspectorButton(screen, l.priorityFilter(i), filter.Label, p0 == filter.Normal && p1 == filter.High, true)
	}
}

func (w *workspace) brushInfo(l mapLayout) string {
	cursor := w.inspectorCursor()
	for i, control := range generatedMapInspector.BrushControls {
		if cursor.In(l.transformButton(i).Intersect(l.clip)) {
			return control.Tooltip
		}
	}
	for _, child := range generatedMapInspector.Children {
		if child.ID == "selected_tile_label" && w.panelChildVisible(child) {
			return fmt.Sprintf("%s  ·  0x%03X", w.panelChildLabel(child), w.room.selected)
		}
	}
	return ""
}

func (w *workspace) drawBrushInspector(screen *ebiten.Image, l mapLayout, graphics tile.Project) {
	room := &w.room
	enabled := len(room.pickerSlots) > 0
	if enabled {
		ui.DrawButtonLabel(screen, w.face.Source, w.short(w.brushInfo(l), l.brushSection.Dx()-8), l.brush.Add(image.Pt(4, 3-brushInfoHeight)), theme.SecondaryText)
		drawScaled(screen, room.brush, l.brush, float64(l.brushScale))
		if summary := brushOrientation(room.transform); summary != "" {
			ui.DrawButtonLabel(screen, w.face.Source, summary, l.brush.Add(image.Pt(brushPixels+8, 6)), theme.SecondaryText)
		}
	}
	for i, step := range generatedMapInspector.BrushNavigation {
		w.inspectorButton(screen, l.brushNavigation(i), step.Label, false, len(room.visibleSlots()) > 1)
	}
	x := l.brushField(0, 0).Min.X - 57
	for row, control := range generatedMapInspector.BrushAttributes {
		labelY := l.brushField(row, 0).Min.Y + 6
		ui.DrawButtonLabel(screen, w.face.Source, control.Label, image.Pt(x, labelY), theme.SecondaryText)
		selected := int(room.palette)
		if control.Attribute == brushPriority {
			selected = priorityValue(room.priority)
		}
		for value, label := range control.Choices {
			w.inspectorButton(screen, l.brushField(row, value), label, selected == value, enabled)
		}
	}
	for i, control := range generatedMapInspector.BrushControls {
		w.transformControl(screen, l.transformButton(i), control, brushTransformActive(room.transform, control.Action), enabled)
	}
	w.drawTileBrowser(screen, l, graphics)
}

func (w *workspace) transformControl(screen *ebiten.Image, box image.Rectangle, control mapBrushControl, active, enabled bool) {
	w.inspectorButton(screen, box, control.Label, active, enabled)
	if control.Icon >= 0 {
		tint := theme.Text
		if !enabled {
			tint = theme.SecondaryText
		}
		tilepreview.DrawTransformIcon(screen, float32(box.Min.X+box.Dx()/2), float32(box.Min.Y+box.Dy()/2), roomTransforms[control.Icon], tint)
	}
}

func brushOrientation(transform tilemap.Transform) string {
	switch transform {
	case tilemap.Identity:
		return ""
	case tilemap.FlipHorizontal:
		return "Flip H"
	case tilemap.FlipVertical:
		return "Flip V"
	case tilemap.Rotate90:
		return "90°"
	case tilemap.Rotate180:
		return "180°"
	case tilemap.Rotate270:
		return "270°"
	case tilemap.FlipDiagonal:
		return "90° + flip V"
	case tilemap.FlipAntidiagonal:
		return "90° + flip H"
	}
	return ""
}

func brushTransformActive(transform tilemap.Transform, i int) bool {
	switch i {
	case 0:
		return transform == tilemap.FlipHorizontal || transform == tilemap.FlipDiagonal
	case 1:
		return transform == tilemap.FlipVertical || transform == tilemap.FlipAntidiagonal
	case 2:
		return transform == tilemap.Rotate270 || transform == tilemap.Rotate180
	case 3:
		return transform == tilemap.Rotate90 || transform == tilemap.Rotate180
	default:
		return false
	}
}

func (w *workspace) drawTileBrowser(screen *ebiten.Image, l mapLayout, graphics tile.Project) {
	room := &w.room
	room.clampPicker(l)
	w.drawAssetSearch(screen, "tile_search", l.search, room.searchField)
	ui.DrawButtonLabel(screen, w.face.Source, fmt.Sprintf("%d× thumbnails", room.pickerZoom()), image.Pt(l.filter.Min.X, l.filter.Max.Y+10), theme.SecondaryText)
	for i, control := range generatedMapInspector.TilesetControls {
		active := control.Option == tilesetGrid && !room.hideThumbnailGrid ||
			control.Option == tilesetIDs && room.thumbnailIDs
		w.inspectorButton(screen, l.pickerOption(i), control.Label, active, true)
	}

	slots := room.visibleSlots()
	if len(slots) == 0 {
		w.label(screen, "No matching tiles", l.picker.Min.X, l.picker.Min.Y, theme.SecondaryText)
		return
	}
	ui.FillRect(screen, l.pickerPanel, theme.Background)
	start, end := assetWindow(room.pickerRow, l.pickerColumns, l.pickerRows, len(slots))
	key := [4]int{start, end, l.pickerColumns, l.pickerRows}
	size := image.Pt(l.pickerColumns, l.pickerRows).Mul(tile.Side)
	if room.picker == nil || room.picker.Bounds().Size() != size {
		if room.picker != nil {
			room.picker.Deallocate()
		}
		room.picker = ebiten.NewImage(size.X, size.Y)
		room.pickerInvalid = true
	}
	if room.pickerInvalid || key != room.pickerKey {
		colors := mapeditor.Colors(room.mapPalettes(graphics))[room.palette]
		pixels := image.NewRGBA(room.picker.Bounds())
		for i, slot := range slots[start:end] {
			tilepreview.Raster(pixels, image.Pt(i%l.pickerColumns, i/l.pickerColumns).Mul(tile.Side), graphics.Tiles[slot], colors, false)
		}
		room.picker.WritePixels(pixels.Pix)
		room.pickerKey, room.pickerInvalid = key, false
	}
	drawScaled(screen, room.picker, l.picker.Min, float64(l.pickerCell/tile.Side))
	if !room.hideThumbnailGrid {
		tilepreview.Grid(screen, l.picker.Min, l.pickerCell, l.pickerColumns, l.pickerRows, true, generatedMapWorkspace.GridColor)
	}
	for i, slot := range slots[start:end] {
		origin := l.picker.Min.Add(image.Pt(i%l.pickerColumns, i/l.pickerColumns).Mul(l.pickerCell))
		box := image.Rectangle{Min: origin, Max: origin.Add(image.Pt(l.pickerCell, l.pickerCell))}
		ui.Pointer(screen, box)
		if slot == room.selected {
			outlineTile(screen, box, color.Black, 3)
			outlineTile(screen, box.Inset(1), theme.Text, 1)
			outlineTile(screen, box.Inset(2), theme.Accent, 1)
		} else if w.inspectorCursor().In(box.Intersect(l.clip)) {
			outlineTile(screen, box, theme.Text, 1)
		}
		if room.thumbnailIDs {
			id := box
			id.Min.Y = id.Max.Y - 14
			ui.FillRect(screen, id, theme.Background)
			ui.DrawButtonLabel(screen.SubImage(id).(*ebiten.Image), w.face.Source, strconv.Itoa(slot), id.Min, theme.Text)
		}
	}
	theme.DrawScrollbar(screen, room.pickerScrollbar(l, len(slots)))
}

func outlineTile(screen *ebiten.Image, box image.Rectangle, tint color.Color, width float32) {
	vector.StrokeRect(screen, float32(box.Min.X)+1, float32(box.Min.Y)+1, float32(box.Dx()-2), float32(box.Dy()-2), width, tint, false)
}
