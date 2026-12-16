package maps

import (
	"image"
	"image/color"
	"slices"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/vector"
	"github.com/marciodojr/mastersystem-design/internal/frontend/interaction"
	"github.com/marciodojr/mastersystem-design/internal/frontend/tilepreview"
	"github.com/marciodojr/mastersystem-design/internal/frontend/ui"
	"github.com/marciodojr/mastersystem-design/internal/romkit/tile"
	"github.com/marciodojr/mastersystem-design/internal/romkit/tilemap"
)

const (
	InspectorControl   = 28
	inspectorGap       = 8
	brushPreviewHeight = 76
)

type inspectorState struct {
	SectionToggles                map[string]bool
	InspectorScroll               [4]int
	inspectorDrag                 bool
	inspectorGrab                 int
	entityPickupMode              bool
	paintSceneryMode              bool
	thumbnailZoom                 int
	hideThumbnailGrid, skipBlanks bool
	Search                        string
	SearchField                   interaction.TextInput
	filteredGroups                []int
	RevealPicker, PickerInvalid   bool
	pickerKey                     [4]int
}

type InspectorLayout struct {
	Tools                    []toolBox
	BrushSection, Visibility image.Rectangle
	Clip, Filter, Search     image.Rectangle
	ScrollLimit              int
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
	heights := make([]int, len(Inspector.Sections))
	for i, section := range Inspector.Sections {
		switch section.ID {
		case "brush":
			if visual {
				heights[i] = InspectorControl
				if room.sectionOpen(section) {
					heights[i] += brushPreviewHeight + 2*inspectorGap + 2*ui.IconOnlyButtonSize + ui.ToolbarButtonGap
					heights[i] += 2*(inspectorGap+ui.DropdownTriggerHeight) + InspectorControl + 12 + max(48, groupCell(room.pickerZoom()))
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
		case "visibility":
			l.Visibility = box
		}
	}
	if !visual || l.BrushSection.Dy() <= InspectorControl {
		return
	}
	preview := l.BrushSection
	preview.Min.Y += InspectorControl + inspectorGap
	preview.Max.Y = preview.Min.Y + brushPreviewHeight + min(36, max(0, l.BrushSection.Dy()-400))
	l.BrushPreview, l.BrushInfo = preview, preview
	l.BrushPreview.Max.X = preview.Min.X + preview.Dx()/2
	l.BrushInfo.Min.X = l.BrushPreview.Max.X
	y = l.PlacementColors().Trigger().Max.Y + inspectorGap
	middle := l.BrushSection.Min.X + l.BrushSection.Dx()*3/5
	l.Filter = image.Rect(l.BrushSection.Min.X, y, middle-4, y+ui.DropdownTriggerHeight)
	l.Search = image.Rect(middle, y, l.BrushSection.Max.X, y+ui.DropdownTriggerHeight)
	y += ui.DropdownTriggerHeight + InspectorControl + 12
	l.PickerPanel = image.Rect(l.BrushSection.Min.X, y, l.BrushSection.Max.X, l.BrushSection.Max.Y)
	l.PickerCell = groupCell(room.pickerZoom())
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

func (room *Room) clampPicker(l Layout) {
	slots := room.filteredGroups
	if room.RevealPicker && l.PickerColumns > 0 {
		if index := slices.Index(slots, room.groupIndex()); index >= 0 {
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

func iconRow(bounds image.Rectangle, y, index, count int) image.Rectangle {
	if bounds.Empty() {
		return image.Rectangle{}
	}
	bounds.Min.Y = y
	bounds.Max.Y = y + ui.IconOnlyButtonSize
	bar := ui.EditorToolbar{Toolbar: ui.Toolbar{Bounds: bounds}, Format: ui.IconOnly}
	return bar.CenteredButton(index, count)
}

func (l Layout) TransformButton(i int) image.Rectangle {
	return iconRow(l.BrushPreview.Union(l.BrushInfo), l.BrushPreview.Max.Y+inspectorGap+ui.IconOnlyButtonSize+ui.ToolbarButtonGap, i, len(Inspector.BrushControls))
}

// Palette shortcuts open the editor. Only PlacementColors overrides the group.
func (l Layout) PlacementColors() ui.Dropdown {
	if l.BrushPreview.Empty() {
		return ui.Dropdown{}
	}
	y := l.TransformButton(0).Max.Y + inspectorGap
	b := image.Rect(l.BrushSection.Min.X, y, l.BrushSection.Max.X-ui.IconOnlyButtonSize-ui.ToolbarButtonGap, y+ui.DropdownTriggerHeight)
	menu := ui.NewDropdown(b)
	if l.Clip.Max.Y-b.Max.Y < 3*ui.DropdownRowHeight {
		return menu.Above()
	}
	return menu
}

func (l Layout) PaletteShortcut() image.Rectangle {
	if l.BrushPreview.Empty() {
		return image.Rectangle{}
	}
	b := l.PlacementColors().Trigger()
	b.Min.X, b.Max.X = l.BrushSection.Max.X-ui.IconOnlyButtonSize, l.BrushSection.Max.X
	return b
}

func (l Layout) brushChoice(index int) image.Rectangle {
	return iconRow(l.BrushPreview.Union(l.BrushInfo), l.BrushPreview.Max.Y+inspectorGap, index, len(Inspector.PaintTargets)+2)
}

func (l Layout) PriorityButton(index int) image.Rectangle {
	return l.brushChoice(len(Inspector.PaintTargets) + index)
}

func (room *Room) pickerZoom() int {
	if room.thumbnailZoom == 0 {
		return Workspace.TilePickerZoom
	}
	return room.thumbnailZoom
}

func (w *Editor) updatePickerWheel(cursor image.Point, layout Layout) {
	_, scroll, zoom := w.Events.CanvasWheelAt(cursor, layout.PickerPanel.Intersect(layout.Clip))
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
	slot := min(max(0, len(room.filteredGroups)-1), (room.PickerRow+cell.Y)*layout.PickerColumns+cell.X)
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
	return inspectorCell(box, l.Filter.Max.Y+4, InspectorControl, i, 2)
}

func (l Layout) PaintTarget(i int) image.Rectangle {
	if !l.BrushPreview.Empty() {
		return l.brushChoice(i)
	}
	body := l.Section("layers").Body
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
	slots := room.filteredGroups
	if len(slots) == 0 {
		return
	}
	index := slices.Index(slots, room.groupIndex())
	if index < 0 && direction < 0 {
		index = len(slots)
	}
	room.useGroup(slots[(index+direction+len(slots))%len(slots)])
	room.RevealPicker = true
	room.clampPicker(l)
}

func (w *Editor) updateInspectorControls(cursor image.Point, clicked, pressed bool, l Layout) bool {
	room := &w.Room
	if room.placementMenu {
		w.choosePlacementColors(l, cursor, clicked)
		return true
	}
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
			room.clearBrush()
		}
		return true
	}
	if l.Clip.Empty() {
		return false
	}
	if !l.Picker.Empty() {
		room.clampPicker(l)
		if room.updatePickerScroll(cursor, clicked && cursor.In(l.Clip), pressed, room.PickerScrollbar(l, len(room.filteredGroups))) {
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
	case cursor.In(l.PaletteShortcut()):
		if w.OpenPalette != nil {
			w.OpenPalette(max(0, room.paletteChoice()), 0)
		}
	case cursor.In(l.PlacementColors().Trigger()):
		if room.group.set != 0 {
			room.SearchField.Blur()
			room.placementMenu = true
		}
	case cursor.In(l.Picker):
		cell := cursor.Sub(l.Picker.Min).Div(l.PickerCell)
		index := (room.PickerRow+cell.Y)*l.PickerColumns + cell.X
		if slots := room.filteredGroups; index < len(slots) {
			room.useGroup(slots[index])
		}
	case cursor.In(InspectorHeader(l.BrushSection)):
		room.ToggleSection("brush")
	default:
		for i, control := range Inspector.TilesetControls {
			if cursor.In(l.PickerOption(i)) {
				switch control.Option {
				case tilesetGrid:
					room.hideThumbnailGrid = !room.hideThumbnailGrid
				case tilesetSkip:
					room.skipBlanks = !room.skipBlanks
				}
				return true
			}
		}
		if len(room.groups) == 0 {
			return true
		}
		for i := range 2 {
			if cursor.In(l.PriorityButton(i)) {
				room.Priority = i == 1
				return true
			}
		}
		for i, control := range Inspector.BrushControls {
			if cursor.In(l.TransformButton(i)) {
				if control.Action == len(RoomTransforms) {
					room.overridePalette = false
					room.Transform = tilemap.Identity
				} else {
					room.Transform = room.Transform.Then(RoomTransforms[control.Action])
				}
				room.Redraw = true
			}
		}

	}
	return true
}

func (w *Editor) updatePickerSearch(cursor image.Point, clicked bool, l Layout) bool {
	r := &w.Room
	if r.Tool.Layer() == 2 {
		return w.updateAssetSearch("entity_search", &r.Entities.Field, l.Section("definitions").searchBox().Intersect(l.Clip), cursor, clicked, nil, func() { r.definitionOffset = 0 })
	}
	return w.updateAssetSearch("tile_search", &r.SearchField, l.Search.Intersect(l.Clip), cursor, clicked, nil, func() { r.FilterPicker(); r.PickerRow = 0 })
}

func (w *Editor) updateAssetSearch(id string, field *interaction.TextInput, bounds image.Rectangle, cursor image.Point, clicked bool, accept func(rune) bool, changed func()) bool {
	child, ok := mapTextInput(id)
	value := w.panelTextInputValue(child.Binding)
	if !ok || value == nil || bounds.Empty() || !w.PanelChildVisible(child) || !w.PanelChildEnabled(child) {
		field.Blur()
		return false
	}
	next, captured := ui.EditTextInput(w.Face.Source, field, w.Events, bounds, cursor, clicked, *value, child.MaxLength, accept)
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
	if room.Tool == SelectCells {
		for i, target := range Inspector.PaintTargets {
			box := l.PaintTarget(i)
			if !box.Overlaps(l.Clip) {
				continue
			}
			active := room.SelectionScenery == (target.Tool == PaintScenery)
			w.inspectorButton(clipped, box, target.SelectionLabel, active, true)
		}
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
		w.drawPlacementColors(clipped, l)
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

func (w *Editor) drawBrushInspector(screen *ebiten.Image, l Layout, graphics tile.Project) {
	room := &w.Room
	enabled := room.group.set != 0
	w.drawActiveGroup(screen, l, graphics)
	w.drawBrushChoices(screen, l, enabled)
	for i, control := range Inspector.BrushControls {
		w.transformControl(screen, l.TransformButton(i), control, brushTransformActive(room.Transform, control.Action), enabled)
	}
	w.drawGroupBrowser(screen, l, graphics)
}

func (w *Editor) transformControl(screen *ebiten.Image, box image.Rectangle, control mapBrushControl, active, enabled bool) {
	hint := control.Tooltip
	if w.Room.Tool == SelectCells {
		hint = control.SelectionTooltip
	}
	w.brushButton(screen, box, hint, active, enabled, func(x, y float32, ink color.Color) {
		if control.Action < len(RoomTransforms) {
			tilepreview.DrawTransformIcon(screen, x, y, RoomTransforms[control.Action], ink)
		} else {
			drawResetIcon(screen, x, y, ink)
		}
	})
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

func outlineTile(screen *ebiten.Image, box image.Rectangle, tint color.Color, width float32) {
	vector.StrokeRect(screen, float32(box.Min.X)+1, float32(box.Min.Y)+1, float32(box.Dx()-2), float32(box.Dy()-2), width, tint, false)
}
