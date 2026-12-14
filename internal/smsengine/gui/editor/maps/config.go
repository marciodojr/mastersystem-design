package maps

import (
	"fmt"
	"image"
	"image/color"
	"slices"

	"github.com/marciodojr/mastersystem-design/internal/frontend/ui"
	"github.com/marciodojr/mastersystem-design/internal/romkit/tilemap"
)

type workspaceRegion struct {
	ID, Type, Placement string
	Enabled, Required   bool
}

type workspaceDefinition struct {
	Canvas         ui.CanvasDefinition
	EmptyMap       mapEmptyState
	ID             string
	GridColor      color.NRGBA
	DefaultZoom    int
	TilePickerZoom int
	Regions        []workspaceRegion
	ToolRail       []mapRailControl
}

type mapEmptyState struct {
	Message, ButtonLabel string
}

type mapRailControl struct {
	Action                string
	Tool                  RoomTool
	Label, SelectionLabel string
}

type mapToolbarDefinition struct {
	Title      string
	TitleInset image.Point
	Controls   []mapToolbarControl
}

type mapToolbarControl struct{ ID, Action string }
type PanelChild struct {
	ID, Type, Label, Binding               string
	TitleFontSize, TitleBottomMargin       int
	VisibleWhen, EnabledWhen, SelectedWhen string
	Placeholder                            string
	MaxLength                              int
	Children                               []PanelChild
}

type panelBinding struct{ ID, Kind, ValueType, Access, Path, Options string }
type mapSection struct {
	ID, Label string
	Collapsed bool
}

type mapBrushControl struct {
	Action, Icon   int
	Label, Tooltip string
}

type PanelDefinition struct {
	BrushAttributes []mapBrushAttributeRow
	BrushNavigation []mapBrushStep

	TilesetControls             []mapTilesetControl
	PaintTargets                []mapPaintTarget
	PriorityFilters             []mapPriorityFilter
	BrushControls               []mapBrushControl
	Sections                    []mapSection
	ID                          string
	MinWidth, MaxWidth, Padding int
	Spacing                     int
	Background, Border          string
	Scrollable, Resizable       bool
	Collapsible, Visible        bool
	Children                    []PanelChild
	Bindings                    []panelBinding
}

type MapBrushAttribute uint8

const (
	BrushPalette MapBrushAttribute = iota
	BrushPriority
)

type mapBrushAttributeRow struct {
	Attribute MapBrushAttribute
	Label     string
	Choices   [2]string
}

type mapBrushStep struct {
	Direction int
	Label     string
}

type mapTilesetOption uint8

const (
	tilesetGrid mapTilesetOption = iota
	tilesetIDs
)

type mapTilesetControl struct {
	Option mapTilesetOption
	Label  string
}

type mapPaintTarget struct {
	Tool                  RoomTool
	Label, SelectionLabel string
}

type mapPriorityFilter struct {
	Normal, High bool
	Label        string
}

func (definition PanelDefinition) InteractionOptions(contentExtent, viewportExtent int) ui.PanelOptions {
	return ui.PanelOptions{
		MinimumWidth: definition.MinWidth, MaximumWidth: definition.MaxWidth, HeaderHeight: ui.PanelHeaderHeight,
		ContentExtent: contentExtent, ViewportExtent: viewportExtent,
		Scrollable: definition.Scrollable, Resizable: definition.Resizable, Collapsible: definition.Collapsible,
	}
}

type layoutRegionConfig struct {
	ID, Type                string
	Fixed, Minimum, Maximum int
}

type layoutDefinition struct {
	ID, Type, Axis     string
	Gap, Columns, Rows int
	ScrollbarGutter    image.Point
	Scrollable         bool
	Regions            []layoutRegionConfig
}

func (definition layoutDefinition) FixedSize(id string) int {
	for _, region := range definition.Regions {
		if region.ID == id {
			return region.Fixed
		}
	}
	return 0
}

func (definition layoutDefinition) bounds(bounds image.Rectangle) []image.Rectangle {
	if definition.Type == "grid" {
		return ui.LayoutGrid(bounds, definition.Columns, definition.Rows, definition.Gap)
	}
	orientation := ui.Horizontal
	if definition.Axis == "vertical" {
		orientation = ui.Vertical
	}
	sizes := make([]ui.RegionSize, len(definition.Regions))
	for i, region := range definition.Regions {
		sizes[i] = ui.RegionSize{Fixed: region.Fixed, Minimum: region.Minimum, Maximum: region.Maximum, Flexible: region.Type == "flexible"}
	}
	return ui.LayoutStack(bounds, orientation, definition.Gap, sizes)
}

func PanelBindingByID(id string) (panelBinding, bool) {
	for _, binding := range Inspector.Bindings {
		if binding.ID == id {
			return binding, true
		}
	}
	return panelBinding{}, false
}

func PanelCheckboxChildren(children []PanelChild) []PanelChild {
	var checkboxes []PanelChild
	for _, child := range children {
		if child.Type == "checkbox" {
			checkboxes = append(checkboxes, child)
		} else {
			checkboxes = append(checkboxes, PanelCheckboxChildren(child.Children)...)
		}
	}
	return checkboxes
}

func mapTextInput(id string) (PanelChild, bool) {
	for _, child := range Inspector.Children {
		if child.ID == id && child.Type == "text_input" {
			return child, true
		}
	}
	return PanelChild{}, false
}

func (w *Editor) panelTextInputValue(id string) *string {
	binding, ok := PanelBindingByID(id)
	if ok && binding.Kind == "value" && binding.Access == "editable" && binding.ValueType == "string" {
		switch binding.Path {
		case "room.tiles.search":
			return &w.Room.Search
		case "room.position.x":
			return &w.Room.Position.values[0]
		case "room.position.y":
			return &w.Room.Position.values[1]
		case "room.entities.search":
			return &w.Room.Entities.Query
		}
	}
	return nil
}

func MapOverlayCheckboxGroup() (PanelChild, bool) {
	for _, child := range Inspector.Children {
		if child.Type == "checkbox_group" {
			return child, true
		}
	}
	return PanelChild{}, false
}

func (w *Editor) PanelState(instanceID string, definition PanelDefinition, width int) *ui.PanelState {
	if w.panelStates == nil {
		w.panelStates = make(map[string]*ui.PanelState)
	}
	key := instanceID + "/" + definition.ID
	state := w.panelStates[key]
	if state == nil {
		initial := ui.NewPanelState(definition.Visible, width)
		state = &initial
		w.panelStates[key] = state
	}
	return state
}

func MapOverlayBindingIndex(binding panelBinding) (int, bool) {
	switch binding.Path {
	case "room.overlays.artwork":
		return ArtOverlay, true
	case "room.overlays.collision":
		return SolidOverlay, true
	case "room.overlays.entities":
		return EntityOverlay, true
	case "room.overlays.priority":
		return priorityOverlay, true
	case "room.overlays.palette":
		return paletteOverlay, true
	case "room.overlays.sprite_preview":
		return GameplayOverlay, true
	default:
		return 0, false
	}
}

func (w *Editor) PanelBoolean(id string) (bool, bool) {
	binding, ok := PanelBindingByID(id)
	if !ok || binding.Kind != "value" || binding.ValueType != "boolean" || binding.Access != "editable" {
		return false, false
	}
	index, ok := MapOverlayBindingIndex(binding)
	if !ok {
		return false, false
	}
	return w.Room.Overlays[index], true
}

func (w *Editor) SetPanelBoolean(id string, value bool) bool {
	binding, ok := PanelBindingByID(id)
	if !ok || binding.Kind != "value" || binding.ValueType != "boolean" || binding.Access != "editable" {
		return false
	}
	index, ok := MapOverlayBindingIndex(binding)
	if !ok {
		return false
	}
	if index == SolidOverlay {
		w.Room.Env.visibilityChosen = true
	}
	if index == EntityOverlay {
		w.Room.Entities.visibilityChosen = true
	}
	w.Room.Overlays[index] = value
	return true
}

func (w *Editor) PanelReadOnlyValue(id string) (any, bool) {
	binding, ok := PanelBindingByID(id)
	if !ok || binding.Kind != "value" || binding.Access != "read_only" {
		return nil, false
	}
	switch binding.Path {
	case "room.selection.tile":
		if binding.ValueType != "integer" {
			return nil, false
		}
		return w.Room.Selected, true
	case "room.selection.transform":
		if binding.ValueType != "string" {
			return nil, false
		}
		return string(w.Room.Transform), true
	default:
		return nil, false
	}
}

func (w *Editor) PanelPredicate(id string) (bool, bool) {
	binding, ok := PanelBindingByID(id)
	if !ok || binding.Kind != "predicate" || binding.ValueType != "boolean" || binding.Access != "read_only" {
		return false, false
	}
	switch binding.Path {
	case "room.selection.has_tiles":
		return len(w.Room.PickerSlots) > 0, true
	default:
		return false, false
	}
}

func (w *Editor) PanelCollection(id string) ([]int, bool) {
	binding, ok := PanelBindingByID(id)
	if !ok || binding.Kind != "collection" || binding.ValueType != "integer" || binding.Access != "read_only" {
		return nil, false
	}
	switch binding.Path {
	case "room.tiles.available":
		return slices.Clone(w.Room.PickerSlots), true
	default:
		return nil, false
	}
}

func (w *Editor) PanelSelection(id string) (int, bool) {
	binding, ok := PanelBindingByID(id)
	if !ok || binding.Kind != "selection" || binding.ValueType != "integer" || binding.Access != "editable" {
		return 0, false
	}
	if _, ok := w.PanelCollection(binding.Options); !ok || binding.Path != "room.selection.tile" {
		return 0, false
	}
	return w.Room.Selected, true
}

func (w *Editor) SetPanelSelection(id string, value int) bool {
	selected, ok := w.PanelSelection(id)
	if !ok {
		return false
	}
	binding, _ := PanelBindingByID(id)
	options, _ := w.PanelCollection(binding.Options)
	if !slices.Contains(options, value) || selected == value && w.Room.Transform == tilemap.Identity {
		return false
	}
	w.Room.Selected = value
	w.Room.Transform = tilemap.Identity
	w.Room.Redraw = true
	return true
}

func (w *Editor) PanelChildVisible(child PanelChild) bool {
	return w.panelChildCondition(child.VisibleWhen, true)
}

func (w *Editor) PanelChildEnabled(child PanelChild) bool {
	return w.panelChildCondition(child.EnabledWhen, true)
}

func (w *Editor) PanelChildSelected(child PanelChild) bool {
	return w.panelChildCondition(child.SelectedWhen, false)
}

func (w *Editor) panelChildCondition(bindingID string, emptyValue bool) bool {
	if bindingID == "" {
		return emptyValue
	}
	value, ok := w.PanelPredicate(bindingID)
	return ok && value
}

func (w *Editor) PanelChildLabel(child PanelChild) string {
	if child.Binding == "" {
		return child.Label
	}
	value, ok := w.PanelReadOnlyValue(child.Binding)
	if !ok {
		return child.Label
	}
	return fmt.Sprintf("%s: %v", child.Label, value)
}

func (definition workspaceDefinition) RegionEnabled(id string) bool {
	for _, region := range definition.Regions {
		if region.ID == id {
			return region.Enabled
		}
	}
	return false
}

func (definition mapToolbarDefinition) ControlBounds(toolbar ui.EditorToolbar, id string) image.Rectangle {
	for index, control := range definition.Controls {
		if control.ID == id {
			return toolbar.CenteredButton(index, len(definition.Controls))
		}
	}
	return image.Rectangle{}
}

func (definition mapToolbarDefinition) controlAction(id string) string {
	for _, control := range definition.Controls {
		if control.ID == id {
			return control.Action
		}
	}
	return ""
}

func InspectorWidth(width int) int {
	return min(Inspector.MaxWidth, max(Inspector.MinWidth, width/3))
}
