package smsengine

//go:generate go run ../uigen toolbar ui/emulator-toolbar.yaml ui_config_gen.go
//go:generate go run ../uigen shell ui/shell.yaml shell_config_gen.go
//go:generate go run ../uigen workspace ui/workspaces/map.yaml workspace_config_gen.go
//go:generate go run ../uigen map-toolbar ui/toolbars/map.yaml map_toolbar_config_gen.go
//go:generate go run ../uigen panel ui/panels/map-inspector.yaml panel_config_gen.go
//go:generate go run ../uigen layout ui/layouts/map-body.yaml layout_config_gen.go

import (
	"fmt"
	"image"
	"image/color"
	"slices"

	"github.com/marciodojr/mastersystem-design/internal/frontend/ui"
	"github.com/marciodojr/mastersystem-design/internal/romkit/tilemap"
)

type toolbarConfig struct {
	Alignment                 string
	Spacing, Padding          int
	ButtonWidth, ButtonHeight int
	Items                     []toolbarItemConfig
}

type toolbarItemConfig struct {
	ID, Type, Label, Icon, Variant, Action string
	Width, MinWidth                        int
}

type navigationItem struct {
	Label string
	Tab   tab
}
type applicationAction struct{ Label, Icon, Action string }

type workspaceRegion struct {
	ID, Type, Placement string
	Enabled, Required   bool
}

type workspaceDefinition struct {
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
	Tool  roomTool
	Label string
}

type mapToolbarDefinition struct {
	Title      string
	TitleInset image.Point
	Controls   []mapToolbarControl
}

type mapToolbarControl struct{ ID, Action string }

type panelChild struct {
	ID, Type, Label, Binding               string
	TitleFontSize, TitleBottomMargin       int
	VisibleWhen, EnabledWhen, SelectedWhen string
	Placeholder                            string
	MaxLength                              int
	Children                               []panelChild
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

type panelDefinition struct {
	BrushAttributes             []mapBrushAttributeRow
	BrushNavigation             []mapBrushStep
	ClearSelectionLabel         string
	SelectionLayers             []mapSelectionLayer
	SelectionControls           []mapContextControl
	EnvironmentControls         []mapContextControl
	EntityControls              []mapContextControl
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
	Children                    []panelChild
	Bindings                    []panelBinding
}

type mapBrushAttribute uint8

const (
	brushPalette mapBrushAttribute = iota
	brushPriority
)

type mapBrushAttributeRow struct {
	Attribute mapBrushAttribute
	Label     string
	Choices   [2]string
}

type mapBrushStep struct {
	Direction int
	Label     string
}
type mapContextAction uint8

const (
	mapSolidBrush mapContextAction = iota
	mapInspectCell
	mapClearProperties
	mapPlayerSpawn
	mapPickup
	mapSelectionFlipHorizontal
	mapSelectionFlipVertical
	mapSelectionRotateLeft
	mapSelectionRotateRight
	mapSelectionPriority
	mapSelectionPalette
)

type mapSelectionLayer struct {
	Scenery bool
	Label   string
}

type mapContextControl struct {
	Action mapContextAction
	Label  string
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
	Tool  roomTool
	Label string
}

type mapPriorityFilter struct {
	Normal, High bool
	Label        string
}

func (definition panelDefinition) interactionOptions(contentExtent, viewportExtent int) ui.PanelOptions {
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

func (definition layoutDefinition) fixedSize(id string) int {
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

func panelBindingByID(id string) (panelBinding, bool) {
	for _, binding := range generatedMapInspector.Bindings {
		if binding.ID == id {
			return binding, true
		}
	}
	return panelBinding{}, false
}

func panelCheckboxChildren(children []panelChild) []panelChild {
	var checkboxes []panelChild
	for _, child := range children {
		if child.Type == "checkbox" {
			checkboxes = append(checkboxes, child)
		} else {
			checkboxes = append(checkboxes, panelCheckboxChildren(child.Children)...)
		}
	}
	return checkboxes
}

func mapTileSearchInput() (panelChild, bool) {
	for _, child := range generatedMapInspector.Children {
		if child.ID == "tile_search" && child.Type == "text_input" {
			return child, true
		}
	}
	return panelChild{}, false
}

func (w *workspace) panelTextInputValue(id string) *string {
	binding, ok := panelBindingByID(id)
	if ok && binding.Kind == "value" && binding.Access == "editable" && binding.ValueType == "string" && binding.Path == "room.tiles.search" {
		return &w.room.search
	}
	return nil
}

func mapOverlayCheckboxGroup() (panelChild, bool) {
	for _, child := range generatedMapInspector.Children {
		if child.Type == "checkbox_group" {
			return child, true
		}
	}
	return panelChild{}, false
}

func (w *workspace) panelState(instanceID string, definition panelDefinition, width int) *ui.PanelState {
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

func mapOverlayBindingIndex(binding panelBinding) (int, bool) {
	switch binding.Path {
	case "room.overlays.artwork":
		return artOverlay, true
	case "room.overlays.collision":
		return solidOverlay, true
	case "room.overlays.entities":
		return entityOverlay, true
	case "room.overlays.priority":
		return priorityOverlay, true
	case "room.overlays.palette":
		return paletteOverlay, true
	case "room.overlays.sprite_preview":
		return gameplayOverlay, true
	default:
		return 0, false
	}
}

func (w *workspace) panelBoolean(id string) (bool, bool) {
	binding, ok := panelBindingByID(id)
	if !ok || binding.Kind != "value" || binding.ValueType != "boolean" || binding.Access != "editable" {
		return false, false
	}
	index, ok := mapOverlayBindingIndex(binding)
	if !ok {
		return false, false
	}
	return w.room.overlays[index], true
}

func (w *workspace) setPanelBoolean(id string, value bool) bool {
	binding, ok := panelBindingByID(id)
	if !ok || binding.Kind != "value" || binding.ValueType != "boolean" || binding.Access != "editable" {
		return false
	}
	index, ok := mapOverlayBindingIndex(binding)
	if !ok {
		return false
	}
	w.room.overlays[index] = value
	return true
}

func (w *workspace) panelReadOnlyValue(id string) (any, bool) {
	binding, ok := panelBindingByID(id)
	if !ok || binding.Kind != "value" || binding.Access != "read_only" {
		return nil, false
	}
	switch binding.Path {
	case "room.selection.tile":
		if binding.ValueType != "integer" {
			return nil, false
		}
		return w.room.selected, true
	case "room.selection.transform":
		if binding.ValueType != "string" {
			return nil, false
		}
		return string(w.room.transform), true
	default:
		return nil, false
	}
}

func (w *workspace) panelPredicate(id string) (bool, bool) {
	binding, ok := panelBindingByID(id)
	if !ok || binding.Kind != "predicate" || binding.ValueType != "boolean" || binding.Access != "read_only" {
		return false, false
	}
	switch binding.Path {
	case "room.selection.has_tiles":
		return len(w.room.pickerSlots) > 0, true
	default:
		return false, false
	}
}

func (w *workspace) panelCollection(id string) ([]int, bool) {
	binding, ok := panelBindingByID(id)
	if !ok || binding.Kind != "collection" || binding.ValueType != "integer" || binding.Access != "read_only" {
		return nil, false
	}
	switch binding.Path {
	case "room.tiles.available":
		return slices.Clone(w.room.pickerSlots), true
	default:
		return nil, false
	}
}

func (w *workspace) panelSelection(id string) (int, bool) {
	binding, ok := panelBindingByID(id)
	if !ok || binding.Kind != "selection" || binding.ValueType != "integer" || binding.Access != "editable" {
		return 0, false
	}
	if _, ok := w.panelCollection(binding.Options); !ok || binding.Path != "room.selection.tile" {
		return 0, false
	}
	return w.room.selected, true
}

func (w *workspace) setPanelSelection(id string, value int) bool {
	selected, ok := w.panelSelection(id)
	if !ok {
		return false
	}
	binding, _ := panelBindingByID(id)
	options, _ := w.panelCollection(binding.Options)
	if !slices.Contains(options, value) || selected == value && w.room.transform == tilemap.Identity {
		return false
	}
	w.room.selected = value
	w.room.transform = tilemap.Identity
	w.room.redraw = true
	return true
}

func (w *workspace) panelChildVisible(child panelChild) bool {
	return w.panelChildCondition(child.VisibleWhen, true)
}

func (w *workspace) panelChildEnabled(child panelChild) bool {
	return w.panelChildCondition(child.EnabledWhen, true)
}

func (w *workspace) panelChildSelected(child panelChild) bool {
	return w.panelChildCondition(child.SelectedWhen, false)
}

func (w *workspace) panelChildCondition(bindingID string, emptyValue bool) bool {
	if bindingID == "" {
		return emptyValue
	}
	value, ok := w.panelPredicate(bindingID)
	return ok && value
}

func (w *workspace) panelChildLabel(child panelChild) string {
	if child.Binding == "" {
		return child.Label
	}
	value, ok := w.panelReadOnlyValue(child.Binding)
	if !ok {
		return child.Label
	}
	return fmt.Sprintf("%s: %v", child.Label, value)
}

func (definition workspaceDefinition) regionEnabled(id string) bool {
	for _, region := range definition.Regions {
		if region.ID == id {
			return region.Enabled
		}
	}
	return false
}

func (definition mapToolbarDefinition) controlBounds(toolbar ui.EditorToolbar, id string) image.Rectangle {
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

func workspaceInspectorWidth(width int) int {
	return min(generatedMapInspector.MaxWidth, max(generatedMapInspector.MinWidth, width/3))
}

func applicationToolbar(width int) ui.Toolbar {
	return ui.Toolbar{Bounds: image.Rect(0, 0, width, ui.ApplicationToolbarHeight), Orientation: ui.ToolbarHorizontal}
}
func navRect(width, index int) image.Rectangle {
	return applicationToolbar(width).Button(ui.PanelPadding + index*ui.ToolbarButtonStride)
}
func actionRects(width int) []image.Rectangle {
	toolbar := applicationToolbar(width)
	bounds := make([]image.Rectangle, len(generatedActions))
	start := width - ui.PanelPadding - ui.ToolbarGroupWidth(len(bounds))
	for index := range bounds {
		bounds[index] = toolbar.Button(start + index*ui.ToolbarButtonStride)
	}
	return bounds
}

func emulatorToolbarLayout(cfg toolbarConfig, toolbar ui.EditorToolbar) []image.Rectangle {
	widths := make([]int, len(cfg.Items))
	spacers := 0
	total := max(0, len(cfg.Items)-1) * cfg.Spacing
	for i, item := range cfg.Items {
		switch item.Type {
		case "button":
			widths[i] = cfg.ButtonWidth
		case "separator":
			widths[i] = item.Width
		case "spacer":
			widths[i] = item.MinWidth
			spacers++
		}
		total += widths[i]
	}
	available := toolbar.Bounds.Inset(cfg.Padding)
	free := max(0, available.Dx()-total)
	if spacers > 0 {
		share, extra := free/spacers, free%spacers
		for i := range cfg.Items {
			if cfg.Items[i].Type == "spacer" {
				widths[i] += share
				if extra > 0 {
					widths[i]++
					extra--
				}
			}
		}
	}
	occupied := total
	if spacers > 0 {
		occupied = available.Dx()
	}
	start := available.Min.X
	switch cfg.Alignment {
	case "center":
		start += (available.Dx() - occupied) / 2
	case "end":
		start += available.Dx() - occupied
	}
	bounds := make([]image.Rectangle, len(cfg.Items))
	position := start
	for i := range bounds {
		height := cfg.ButtonHeight
		if cfg.Items[i].Type == "separator" {
			height = min(20, toolbar.Bounds.Dy())
		} else if cfg.Items[i].Type == "spacer" {
			height = toolbar.Bounds.Dy()
		}
		bounds[i] = image.Rect(position, toolbar.Bounds.Min.Y+(toolbar.Bounds.Dy()-height)/2,
			position+widths[i], toolbar.Bounds.Min.Y+(toolbar.Bounds.Dy()+height)/2)
		position += widths[i] + cfg.Spacing
	}
	return bounds
}

func emulatorToolbarButtonCount(cfg toolbarConfig) int {
	count := 0
	for _, item := range cfg.Items {
		if item.Type == "button" {
			count++
		}
	}
	return count
}
