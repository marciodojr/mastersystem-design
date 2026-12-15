package maps

import (
	"fmt"
	"image"
	"image/color"
	"slices"
	"strconv"
	"strings"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/vector"
	"github.com/marciodojr/mastersystem-design/internal/frontend/interaction"
	"github.com/marciodojr/mastersystem-design/internal/frontend/tilepreview"
	"github.com/marciodojr/mastersystem-design/internal/frontend/ui"
	"github.com/marciodojr/mastersystem-design/internal/romkit/tile"
	"github.com/marciodojr/mastersystem-design/internal/romkit/tilemap"
)

const (
	InspectorControl = 28
	inspectorGap     = 8
	brushPixels      = 64
	brushInfoHeight  = 24
)

type inspectorState struct {
	SectionToggles                  map[string]bool
	InspectorScroll                 [4]int
	inspectorDrag                   bool
	inspectorGrab                   int
	entityPickupMode                bool
	paintSceneryMode                bool
	thumbnailZoom                   int
	hideThumbnailGrid, thumbnailIDs bool
	Search                          string
	SearchField                     interaction.TextInput
	filteredSlots                   []int
	RevealPicker, PickerInvalid     bool
	pickerKey                       [4]int
}

type InspectorLayout struct {
	Tools                              []toolBox
	BrushSection, Painting, Visibility image.Rectangle
	Clip, Filter, Search               image.Rectangle
	ScrollLimit                        int
}

func (room *Room) sectionOpen(section mapSection) bool {
	return section.Collapsed == room.SectionToggles[section.ID]
}

func (room *Room) ToggleSection(id string) {
	if room.SectionToggles == nil {
		room.SectionToggles = make(map[string]bool)
	}
	room.SectionToggles[id] = !room.SectionToggles[id]
}

func (w *Editor) layoutInspector(l *Layout) {
	room := &w.Room
	l.Clip = l.Sidebar.Inset(Inspector.Padding)
	l.Clip.Max.X -= 8 // Reserve the inspector scroll track and resize edge.
	visual := room.Tool.Layer() == 0
	var heights [3]int
	for i, section := range Inspector.Sections {
		switch section.ID {
		case "brush":
			if visual {
				heights[i] = InspectorControl
				if room.sectionOpen(section) {
					heights[i] += brushInfoHeight + brushPixels + 4 + InspectorControl
					heights[i] += inspectorGap + ui.DropdownTriggerHeight + InspectorControl + 12 + max(48, tile.Side*room.pickerZoom())
				}
			}
		case "painting":
			if visual {
				heights[i] = InspectorControl
				if room.sectionOpen(section) {
					heights[i] += InspectorControl + 4
				}
			}
		case "visibility":
			heights[i] = InspectorControl
			if room.sectionOpen(section) {
				margin := 0
				if group, ok := MapOverlayCheckboxGroup(); ok {
					margin = group.TitleBottomMargin
				}
				heights[i] += 22 + margin + 3*ui.CheckboxRowHeight + InspectorControl + 4
			}
		}
	}
	contextHeight := 0
	tools := mapInspectors[room.Tool.Layer()]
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
		for i, section := range Inspector.Sections {
			if section.ID == "brush" && room.sectionOpen(section) {
				heights[i] += max(0, l.Clip.Dy()-total)
			}
		}
	}
	l.ScrollLimit = max(0, total-l.Clip.Dy())
	y := l.Clip.Min.Y - min(room.InspectorScroll[room.Tool.Layer()], l.ScrollLimit)
	span := func(height int) image.Rectangle {
		box := image.Rect(l.Clip.Min.X, y, l.Clip.Max.X, y+height)
		y += height + inspectorGap
		return box
	}
	if len(tools) > 0 {
		for i := range tools {
			section := &tools[i]
			box := span(room.toolHeight(section) - inspectorGap)
			header := InspectorHeader(box)
			box.Min.Y = header.Max.Y
			l.Tools = append(l.Tools, toolBox{section, header, box})
		}
	}
	for i, section := range Inspector.Sections {
		if heights[i] == 0 {
			continue
		}
		box := span(heights[i])
		switch section.ID {
		case "brush":
			l.BrushSection = box
		case "painting":
			l.Painting = box
		case "visibility":
			l.Visibility = box
		}
	}
	if !visual || l.BrushSection.Dy() <= InspectorControl {
		return
	}
	l.brush = l.BrushSection.Min.Add(image.Pt(0, InspectorControl+brushInfoHeight))
	l.brushScale = brushPixels / tile.Side
	y = l.TransformButton(0).Max.Y + inspectorGap
	middle := l.BrushSection.Min.X + l.BrushSection.Dx()*3/5
	l.Filter = image.Rect(l.BrushSection.Min.X, y, middle-4, y+ui.DropdownTriggerHeight)
	l.Search = image.Rect(middle, y, l.BrushSection.Max.X, y+ui.DropdownTriggerHeight)
	y += ui.DropdownTriggerHeight + InspectorControl + 12
	l.PickerPanel = image.Rect(l.BrushSection.Min.X, y, l.BrushSection.Max.X, l.BrushSection.Max.Y)
	l.PickerCell = tile.Side * room.pickerZoom()
	l.PickerColumns = max(1, (l.PickerPanel.Dx()-12)/l.PickerCell)
	l.PickerRows = max(1, l.PickerPanel.Dy()/l.PickerCell)
	l.Picker = image.Rectangle{Min: l.PickerPanel.Min, Max: l.PickerPanel.Min.Add(image.Pt(l.PickerColumns*l.PickerCell, l.PickerRows*l.PickerCell))}
}

func (l Layout) entityBrowser() image.Rectangle {
	return l.Section("definitions").items().Intersect(l.Clip)
}

func (l Layout) filterMenu() ui.Dropdown {
	return ui.NewDropdown(l.Filter).WithRowLimit(max(1, (l.Sidebar.Max.Y-l.Filter.Max.Y)/ui.DropdownRowHeight))
}

func (l Layout) inspectorBar(offset int) ui.Scrollbar {
	track := image.Rect(l.Clip.Max.X+2, l.Clip.Min.Y, l.Clip.Max.X+8, l.Clip.Max.Y)
	return ui.LayoutScrollbar(track, true, l.Clip.Dy(), l.ScrollLimit, min(offset, l.ScrollLimit))
}

func (l Layout) pickerLimit(count int) int {
	if l.PickerColumns == 0 {
		return 0
	}
	return max(0, (count+l.PickerColumns-1)/l.PickerColumns-l.PickerRows)
}

func (room *Room) FilterPicker() {
	room.filteredSlots = room.filteredSlots[:0]
	if room.Search != "" {
		query := strings.ToLower(room.Search)
		base := 10
		if strings.HasPrefix(query, "0x") {
			query, base = query[2:], 16
		}
		if id, err := strconv.ParseUint(query, base, 16); err == nil {
			for _, slot := range room.PickerSlots {
				if uint64(slot) == id {
					room.filteredSlots = append(room.filteredSlots, slot)
				}
			}
		}
	}
	room.PickerInvalid = true
}

func (room *Room) VisibleSlots() []int {
	if room.Search != "" {
		return room.filteredSlots
	}
	return room.PickerSlots
}

func (room *Room) clampPicker(l Layout) {
	slots := room.VisibleSlots()
	if room.RevealPicker && l.PickerColumns > 0 {
		if index := slices.Index(slots, room.Selected); index >= 0 {
			row := index / l.PickerColumns
			room.PickerRow = min(max(room.PickerRow, row-l.PickerRows+1), row)
		}
		room.RevealPicker = false
	}
	room.PickerRow = min(max(0, room.PickerRow), l.pickerLimit(len(slots)))
}

func inspectorCell(box image.Rectangle, y, height, index, count int) image.Rectangle {
	width := (box.Dx() + 4) / count
	return image.Rect(box.Min.X+index*width, y, box.Min.X+(index+1)*width-4, y+height)
}

func InspectorHeader(box image.Rectangle) image.Rectangle {
	return image.Rect(box.Min.X, box.Min.Y, box.Max.X, box.Min.Y+InspectorControl)
}

func (l Layout) TransformButton(i int) image.Rectangle {
	if l.BrushSection.Dy() <= InspectorControl {
		return image.Rectangle{}
	}
	return inspectorCell(l.BrushSection, l.brush.Y+brushPixels+4, InspectorControl, i, 5)
}

func (l Layout) BrushField(row, index int) image.Rectangle {
	if l.BrushSection.Dy() <= InspectorControl {
		return image.Rectangle{}
	}
	box := l.BrushSection
	box.Min.X = l.brush.X + brushPixels + inspectorGap
	box.Min.X += box.Dx() * 2 / 3
	return inspectorCell(box, l.brush.Y+row*33, InspectorControl, index, 2)
}

func (room *Room) pickerZoom() int {
	if room.thumbnailZoom == 0 {
		return Workspace.TilePickerZoom
	}
	return room.thumbnailZoom
}

func (w *Editor) updatePickerWheel(cursor image.Point, layout Layout) {
	_, scroll, zoom := w.Events.CanvasWheel()
	if zoom != 0 {
		w.zoomTilePicker(cursor, layout, zoom)
	} else if scroll != 0 {
		w.Room.PickerRow -= int(scroll)
		w.Room.clampPicker(layout)
	}
}

func (w *Editor) zoomTilePicker(cursor image.Point, layout Layout, delta float64) {
	room := &w.Room
	zoom := ui.ZoomByWheel(room.pickerZoom(), delta)
	if zoom == room.pickerZoom() || layout.PickerColumns == 0 {
		return
	}
	room.clampPicker(layout)
	cell := cursor.Sub(layout.Picker.Min).Div(layout.PickerCell)
	cell.X = min(max(0, cell.X), layout.PickerColumns-1)
	cell.Y = min(max(0, cell.Y), layout.PickerRows-1)
	slot := min(max(0, len(room.VisibleSlots())-1), (room.PickerRow+cell.Y)*layout.PickerColumns+cell.X)
	room.thumbnailZoom = zoom
	next := w.Layout()
	if next.PickerColumns > 0 {
		rowAtPointer := min(max(0, (cursor.Y-next.Picker.Min.Y)/next.PickerCell), next.PickerRows-1)
		room.PickerRow = slot/next.PickerColumns - rowAtPointer
		room.clampPicker(next)
	}
}

func (l Layout) PickerOption(i int) image.Rectangle {
	if l.Filter.Empty() {
		return image.Rectangle{}
	}
	box := l.BrushSection
	box.Min.X += box.Dx() / 2
	return inspectorCell(box, l.Filter.Max.Y+4, InspectorControl, i, 2)
}

func (l Layout) PaintTarget(i int) image.Rectangle {
	body := l.Painting
	body.Min.Y += InspectorControl
	if body.Empty() {
		body = l.Section("layers").Body
	}
	if body.Empty() {
		return image.Rectangle{}
	}
	return inspectorCell(body, body.Min.Y+4, InspectorControl, i, len(Inspector.PaintTargets))
}

func (l Layout) PriorityFilter(i int) image.Rectangle {
	box := l.Visibility
	box.Min.X += 78
	return inspectorCell(box, box.Max.Y-InspectorControl, InspectorControl, i, 4)
}

func (w *Editor) StepBrush(direction int, l Layout) {
	room := &w.Room
	slots := room.VisibleSlots()
	if len(slots) < 2 {
		return
	}
	index := slices.Index(slots, room.Selected)
	if index < 0 && direction < 0 {
		index = len(slots)
	}
	w.SetPanelSelection("active_tile", slots[(index+direction+len(slots))%len(slots)])
	room.RevealPicker = true
	room.clampPicker(l)
}

func (w *Editor) updateInspectorControls(cursor image.Point, clicked, pressed bool, l Layout) bool {
	room := &w.Room
	if room.PickerFilter.Open || (!l.Filter.Empty() && clicked && cursor.In(l.Filter.Intersect(l.Clip))) {
		graphics, _ := w.Graphics()
		dropdown := l.filterMenu()
		if clicked && !cursor.In(l.Sidebar) {
			room.PickerFilter.Open = false
			return true
		}
		if clicked && room.PickerFilter.ClickMenu(cursor, dropdown, graphics) {
			room.PickerRow = 0
			room.SyncPicker(graphics)
			room.SelectFilteredTile()
		}
		return true
	}
	if l.Clip.Empty() {
		return false
	}
	if !l.Picker.Empty() {
		room.clampPicker(l)
		if room.updatePickerScroll(cursor, clicked && cursor.In(l.Clip), pressed, room.PickerScrollbar(l, len(room.VisibleSlots()))) {
			return true
		}
	}
	if !clicked || !cursor.In(l.Clip) {
		return false
	}
	if cursor.In(InspectorHeader(l.Visibility)) {
		room.ToggleSection("visibility")
		w.saveVisibilityPreference()
		return true
	}
	if l.Visibility.Dy() > InspectorControl && cursor.In(l.Visibility) {
		if w.ToggleMapOverlayOption(cursor, l) {
			return true
		}
		for i, filter := range Inspector.PriorityFilters {
			if cursor.In(l.PriorityFilter(i)) {
				room.Region.Attributes = [2]string{}
				room.Overlays[NormalArtwork] = filter.Normal
				room.Overlays[HighArtwork] = filter.High
				room.Redraw = true
				room.CancelSelectionMove()
				return true
			}
		}
		return true
	}
	for i, target := range Inspector.PaintTargets {
		if !cursor.In(l.PaintTarget(i)) {
			continue
		}
		if room.Tool == SelectCells {
			room.Region.Attributes = [2]string{}
			room.SelectionScenery = target.Tool == PaintScenery
			room.CancelSelectionMove()
		} else {
			room.Tool, room.paintSceneryMode = target.Tool, target.Tool == PaintScenery
		}
		return true
	}
	if len(l.Tools) > 0 && w.clickToolSection(cursor, l) {
		return true
	}
	if room.Tool.Layer() != 0 {
		return false
	}
	switch {
	case cursor.In(l.Picker):
		cell := cursor.Sub(l.Picker.Min).Div(l.PickerCell)
		index := (room.PickerRow+cell.Y)*l.PickerColumns + cell.X
		if slots := room.VisibleSlots(); index < len(slots) {
			w.SetPanelSelection("active_tile", slots[index])
		}
	case cursor.In(InspectorHeader(l.BrushSection)):
		room.ToggleSection("brush")
	case cursor.In(InspectorHeader(l.Painting)):
		room.ToggleSection("painting")
	default:
		for i, control := range Inspector.TilesetControls {
			if cursor.In(l.PickerOption(i)) {
				switch control.Option {
				case tilesetGrid:
					room.hideThumbnailGrid = !room.hideThumbnailGrid
				case tilesetIDs:
					room.thumbnailIDs = !room.thumbnailIDs
				}
				return true
			}
		}
		if len(room.PickerSlots) == 0 {
			return true
		}
		for row, control := range Inspector.BrushAttributes {
			for value := range control.Choices {
				if !cursor.In(l.BrushField(row, value)) {
					continue
				}
				switch control.Attribute {
				case BrushPalette:
					room.palette = uint8(value)
					room.Redraw = true
				case BrushPriority:
					room.Priority = value == 1
				}
				return true
			}
		}
		for i, control := range Inspector.BrushControls {
			if cursor.In(l.TransformButton(i)) {
				if control.Action == len(RoomTransforms) {
					room.Transform = tilemap.Identity
				} else {
					room.Transform = room.Transform.Then(RoomTransforms[control.Action])
				}
				room.Redraw = true
			}
		}
		for i, step := range Inspector.BrushNavigation {
			if cursor.In(l.BrushNavigation(i)) {
				w.StepBrush(step.Direction, l)
				return true
			}
		}
	}
	return true
}

func (l Layout) BrushNavigation(i int) image.Rectangle {
	if l.BrushSection.Dy() <= InspectorControl {
		return image.Rectangle{}
	}
	box := image.Rect(l.brush.X+brushPixels+inspectorGap, 0, l.BrushField(0, 0).Min.X-64, 0)
	return inspectorCell(box, l.brush.Y+33, InspectorControl, i, 2)
}

func (w *Editor) updatePickerSearch(cursor image.Point, clicked bool, l Layout) bool {
	r := &w.Room
	if r.Tool.Layer() == 2 {
		return w.updateAssetSearch("entity_search", &r.Entities.Field, l.Section("definitions").searchBox().Intersect(l.Clip), cursor, clicked, nil, func() { r.definitionOffset = 0 })
	}
	return w.updateAssetSearch("tile_search", &r.SearchField, l.Search.Intersect(l.Clip), cursor, clicked, func(char rune) bool { return strings.ContainsRune("0123456789abcdefABCDEFxX", char) }, func() { r.FilterPicker(); r.PickerRow = 0 })
}

func (w *Editor) updateAssetSearch(id string, field *interaction.TextInput, bounds image.Rectangle, cursor image.Point, clicked bool, accept func(rune) bool, changed func()) bool {
	child, ok := mapTextInput(id)
	value := w.panelTextInputValue(child.Binding)
	if !ok || value == nil || bounds.Empty() || !w.PanelChildVisible(child) || !w.PanelChildEnabled(child) {
		field.Blur()
		return false
	}
	next, captured := field.Update(w.Events, bounds, cursor, clicked, *value, child.MaxLength, accept)
	if next != *value {
		*value = next
		changed()
	}
	return captured
}

func (w *Editor) drawAssetSearch(screen *ebiten.Image, id string, bounds image.Rectangle, field interaction.TextInput) {
	if child, ok := mapTextInput(id); ok && w.PanelChildVisible(child) {
		if value := w.panelTextInputValue(child.Binding); value != nil {
			theme.DrawTextInput(screen, w.Face.Source, bounds, field, *value, child.Placeholder, w.PanelChildEnabled(child))
		}
	}
}

// Shared by the tile grid and the single-column entity browser.
func assetWindow(row, columns, rows, count int) (int, int) {
	start := max(0, min(row*columns, count))
	return start, min(start+rows*columns, count)
}

func (w *Editor) inspectorCursor() image.Point {
	return w.Events.Cursor.Sub(w.ContentBounds().Min)
}

func (w *Editor) inspectorButton(screen *ebiten.Image, box image.Rectangle, label string, selected, enabled bool) {
	state := ui.SelectionState(selected, w.inspectorCursor().In(box))
	if !enabled {
		state = ui.ButtonDisabled
	}
	theme.DrawCenteredButton(screen, w.Face.Source, box, label, state, 1)
}

func (w *Editor) drawInspector(screen *ebiten.Image, l Layout, graphics tile.Project) {
	if l.Clip.Empty() {
		return
	}
	room := &w.Room
	clipped := screen.SubImage(l.Clip).(*ebiten.Image)
	if len(l.Tools) > 0 {
		w.drawToolSections(clipped, l, graphics)
	} else if !l.PickerPanel.Empty() {
		w.drawBrushInspector(clipped, l, graphics)
	}
	for _, section := range Inspector.Sections {
		box := l.Visibility
		switch section.ID {
		case "brush":
			box = l.BrushSection
		case "painting":
			box = l.Painting
		}
		if box.Empty() {
			continue
		}
		header := InspectorHeader(box)
		ui.Pointer(clipped, header)
		ui.SectionHint(clipped, header, section.Label, !room.sectionOpen(section))
		ui.FillRect(clipped, header, theme.Control)
		marker := "+  "
		if room.sectionOpen(section) {
			marker = "−  "
		}
		label := marker + section.Label
		w.Label(clipped, label, header.Min.X+6, header.Min.Y+4, theme.Text)
	}
	for i, target := range Inspector.PaintTargets {
		box := l.PaintTarget(i)
		if !box.Overlaps(l.Clip) {
			continue
		}
		label, active := target.Label, room.Tool == target.Tool
		if room.Tool == SelectCells {
			label = target.SelectionLabel
			active = room.SelectionScenery == (target.Tool == PaintScenery)
		}
		w.inspectorButton(clipped, box, label, active, true)
	}
	if l.Visibility.Dy() > InspectorControl {
		w.drawVisibility(clipped, l)
	}
	if l.ScrollLimit > 0 {
		theme.DrawScrollbar(screen, l.inspectorBar(room.InspectorScroll[room.Tool.Layer()]))
	}
	if !l.Filter.Empty() {
		target := clipped
		if room.PickerFilter.Open {
			target = screen.SubImage(l.Sidebar).(*ebiten.Image)
		}
		room.PickerFilter.DrawMenu(target, w.Face.Source, l.filterMenu(), graphics)
	}
}

func (w *Editor) drawVisibility(screen *ebiten.Image, l Layout) {
	room := &w.Room
	box := l.Visibility
	for i, label := range [...]string{"Map rendering", "Overlays"} {
		w.Label(screen, label, box.Min.X+i*box.Dx()/2, box.Min.Y+InspectorControl+3, theme.SecondaryText)
	}
	if group, ok := MapOverlayCheckboxGroup(); ok {
		for i, child := range group.Children {
			if value, ok := w.PanelBoolean(child.Binding); ok && w.PanelChildVisible(child) {
				theme.DrawCheckbox(screen, w.Face.Source, l.OverlayOption(i), child.Label, value)
			}
		}
	}
	ui.DrawButtonLabel(screen, w.Face.Source, "Priority art", image.Pt(box.Min.X, box.Max.Y-InspectorControl+6), theme.SecondaryText)
	p0, p1 := room.Overlays[NormalArtwork], room.Overlays[HighArtwork]
	for i, filter := range Inspector.PriorityFilters {
		w.inspectorButton(screen, l.PriorityFilter(i), filter.Label, p0 == filter.Normal && p1 == filter.High, true)
		ui.Hint(screen, l.PriorityFilter(i), "Filter artwork by priority · "+filter.Label)
	}
}

func (w *Editor) brushInfo(l Layout) string {
	cursor := w.inspectorCursor()
	for i, control := range Inspector.BrushControls {
		if cursor.In(l.TransformButton(i).Intersect(l.Clip)) {
			return control.Tooltip
		}
	}
	for _, child := range Inspector.Children {
		if child.ID == "selected_tile_label" && w.PanelChildVisible(child) {
			return fmt.Sprintf("%s  ·  0x%03X", w.PanelChildLabel(child), w.Room.Selected)
		}
	}
	return ""
}

func (w *Editor) drawBrushInspector(screen *ebiten.Image, l Layout, graphics tile.Project) {
	room := &w.Room
	enabled := len(room.PickerSlots) > 0
	if enabled {
		ui.DrawButtonLabel(screen, w.Face.Source, w.Short(w.brushInfo(l), l.BrushSection.Dx()-8), l.brush.Add(image.Pt(4, 3-brushInfoHeight)), theme.SecondaryText)
		DrawScaled(screen, room.brush, l.brush, float64(l.brushScale))
		if summary := brushOrientation(room.Transform); summary != "" {
			ui.DrawButtonLabel(screen, w.Face.Source, summary, l.brush.Add(image.Pt(brushPixels+8, 6)), theme.SecondaryText)
		}
	}
	for i, step := range Inspector.BrushNavigation {
		w.inspectorButton(screen, l.BrushNavigation(i), step.Label, false, len(room.VisibleSlots()) > 1)
	}
	x := l.BrushField(0, 0).Min.X - 57
	for row, control := range Inspector.BrushAttributes {
		labelY := l.BrushField(row, 0).Min.Y + 6
		ui.DrawButtonLabel(screen, w.Face.Source, control.Label, image.Pt(x, labelY), theme.SecondaryText)
		selected := int(room.palette)
		if control.Attribute == BrushPriority {
			selected = priorityValue(room.Priority)
		}
		for value, label := range control.Choices {
			w.inspectorButton(screen, l.BrushField(row, value), label, selected == value, enabled)
			ui.Hint(screen, l.BrushField(row, value), "Set brush "+control.Label+" to "+label)
		}
	}
	for i, control := range Inspector.BrushControls {
		w.transformControl(screen, l.TransformButton(i), control, brushTransformActive(room.Transform, control.Action), enabled)
	}
	w.drawTileBrowser(screen, l, graphics)
}

func (w *Editor) transformControl(screen *ebiten.Image, box image.Rectangle, control mapBrushControl, active, enabled bool) {
	w.inspectorButton(screen, box, control.Label, active, enabled)
	ui.Hint(screen, box, control.Tooltip)
	if control.Icon >= 0 {
		tint := theme.Text
		if !enabled {
			tint = theme.SecondaryText
		}
		tilepreview.DrawTransformIcon(screen, float32(box.Min.X+box.Dx()/2), float32(box.Min.Y+box.Dy()/2), RoomTransforms[control.Icon], tint)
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

func (w *Editor) drawTileBrowser(screen *ebiten.Image, l Layout, graphics tile.Project) {
	room := &w.Room
	room.clampPicker(l)
	w.drawAssetSearch(screen, "tile_search", l.Search, room.SearchField)
	ui.DrawButtonLabel(screen, w.Face.Source, fmt.Sprintf("%d× thumbnails", room.pickerZoom()), image.Pt(l.Filter.Min.X, l.Filter.Max.Y+10), theme.SecondaryText)
	for i, control := range Inspector.TilesetControls {
		active := control.Option == tilesetGrid && !room.hideThumbnailGrid ||
			control.Option == tilesetIDs && room.thumbnailIDs
		w.inspectorButton(screen, l.PickerOption(i), control.Label, active, true)
		ui.Hint(screen, l.PickerOption(i), "Toggle "+control.Label+" in the tile browser")
	}

	slots := room.VisibleSlots()
	if len(slots) == 0 {
		w.Label(screen, "No matching tiles", l.Picker.Min.X, l.Picker.Min.Y, theme.SecondaryText)
		return
	}
	ui.FillRect(screen, l.PickerPanel, theme.Background)
	start, end := assetWindow(room.PickerRow, l.PickerColumns, l.PickerRows, len(slots))
	key := [4]int{start, end, l.PickerColumns, l.PickerRows}
	size := image.Pt(l.PickerColumns, l.PickerRows).Mul(tile.Side)
	if room.picker == nil || room.picker.Bounds().Size() != size {
		if room.picker != nil {
			room.picker.Deallocate()
		}
		room.picker = ebiten.NewImage(size.X, size.Y)
		room.PickerInvalid = true
	}
	if room.PickerInvalid || key != room.pickerKey {
		colors := Colors(room.MapPalettes(graphics))[room.palette]
		pixels := image.NewRGBA(room.picker.Bounds())
		for i, slot := range slots[start:end] {
			tilepreview.Raster(pixels, image.Pt(i%l.PickerColumns, i/l.PickerColumns).Mul(tile.Side), graphics.Tiles[slot], colors, false)
		}
		room.picker.WritePixels(pixels.Pix)
		room.pickerKey, room.PickerInvalid = key, false
	}
	DrawScaled(screen, room.picker, l.Picker.Min, float64(l.PickerCell/tile.Side))
	if !room.hideThumbnailGrid {
		tilepreview.Grid(screen, l.Picker.Min, l.PickerCell, l.PickerColumns, l.PickerRows, true, Workspace.GridColor)
	}
	for i, slot := range slots[start:end] {
		origin := l.Picker.Min.Add(image.Pt(i%l.PickerColumns, i/l.PickerColumns).Mul(l.PickerCell))
		box := image.Rectangle{Min: origin, Max: origin.Add(image.Pt(l.PickerCell, l.PickerCell))}
		ui.Pointer(screen, box)
		if ui.Hovered(screen, box) {
			ui.Hint(screen, box, fmt.Sprintf("Use tile #%d for the brush", slot))
		}
		if slot == room.Selected {
			outlineTile(screen, box, color.Black, 3)
			outlineTile(screen, box.Inset(1), theme.Text, 1)
			outlineTile(screen, box.Inset(2), theme.Accent, 1)
		} else if w.inspectorCursor().In(box.Intersect(l.Clip)) {
			outlineTile(screen, box, theme.Text, 1)
		}
		if room.thumbnailIDs {
			id := box
			id.Min.Y = id.Max.Y - 14
			ui.FillRect(screen, id, theme.Background)
			ui.DrawButtonLabel(screen.SubImage(id).(*ebiten.Image), w.Face.Source, strconv.Itoa(slot), id.Min, theme.Text)
		}
	}
	theme.DrawScrollbar(screen, room.PickerScrollbar(l, len(slots)))
}

func outlineTile(screen *ebiten.Image, box image.Rectangle, tint color.Color, width float32) {
	vector.StrokeRect(screen, float32(box.Min.X)+1, float32(box.Min.Y)+1, float32(box.Dx()-2), float32(box.Dy()-2), width, tint, false)
}
