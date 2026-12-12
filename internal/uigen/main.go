// Command uigen compiles frontend YAML into checked-in Go source.
package main

import (
	"bytes"
	"encoding/hex"
	"errors"
	"flag"
	"fmt"
	"go/format"
	"io"
	"os"
	"strings"

	"gopkg.in/yaml.v3"
)

func main() {
	check := flag.Bool("check", false, "verify that the generated file is current")
	flag.Parse()
	if flag.NArg() != 3 {
		fmt.Fprintln(os.Stderr, "usage: uigen [-check] theme|toolbar|map-toolbar|shell|workspace|panel|layout|tile-modes input.yaml output.go")
		os.Exit(2)
	}
	if err := run(*check, flag.Arg(0), flag.Arg(1), flag.Arg(2)); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func run(check bool, kind, input, output string) error {
	data, err := os.ReadFile(input)
	if err != nil {
		return err
	}
	var source []byte
	switch kind {
	case "theme":
		source, err = generateTheme(data)
	case "toolbar":
		source, err = generateToolbar(data)
	case "map-toolbar":
		source, err = generateMapToolbar(data)
	case "shell":
		source, err = generateShell(data)
	case "workspace":
		source, err = generateWorkspace(data)
	case "panel":
		source, err = generatePanel(data)
	case "layout":
		source, err = generateLayout(data)
	case "tile-modes":
		source, err = generateTileModes(data)
	default:
		return fmt.Errorf("unknown configuration kind %q", kind)
	}
	if err != nil {
		return fmt.Errorf("%s: %w", input, err)
	}
	if check {
		current, err := os.ReadFile(output)
		if err != nil {
			return err
		}
		if !bytes.Equal(current, source) {
			return fmt.Errorf("%s is out of date. Run go generate ./internal/frontend/ui ./internal/smsengine ./internal/romkit/tileeditor", output)
		}
		return nil
	}
	return os.WriteFile(output, source, 0644)
}

func generateShell(data []byte) ([]byte, error) {
	var config struct {
		Version    int
		Navigation []struct{ ID, Label, Tab string }
		Actions    []struct{ ID, Label, Icon, Action, Placement string }
	}
	if err := decode(data, &config); err != nil {
		return nil, err
	}
	if config.Version != 1 || len(config.Navigation) != 7 || len(config.Actions) != 2 {
		return nil, errors.New("shell requires version 1, seven navigation items, and two actions")
	}
	var source bytes.Buffer
	fmt.Fprintf(&source, "%spackage smsengine\n\nvar generatedNavigation = []navigationItem{\n", header)
	validTabs := map[string]bool{"tilesTab": true, "spritesTab": true, "entitiesTab": true, "soundTab": true, "mapTab": true, "playTab": true, "logTab": true}
	for _, item := range config.Navigation {
		if item.ID == "" || item.Label == "" || !validTabs[item.Tab] {
			return nil, fmt.Errorf("invalid shell navigation item %q", item.ID)
		}
		fmt.Fprintf(&source, "{Label:%q, Tab:%s},\n", item.Label, item.Tab)
	}
	fmt.Fprint(&source, "}\nvar generatedActions = []applicationAction{\n")
	for _, item := range config.Actions {
		if item.ID == "" || item.Label == "" || item.Icon == "" || item.Placement != "right" {
			return nil, fmt.Errorf("invalid shell action %q", item.ID)
		}
		switch item.Action {
		case "project.save", "project.open_folder", "emulator.restart":
		default:
			return nil, fmt.Errorf("unknown shell action %q", item.Action)
		}
		fmt.Fprintf(&source, "{Label:%q, Icon:%q, Action:%q},\n", item.Label, item.Icon, item.Action)
	}
	fmt.Fprint(&source, "}\n")
	return format.Source(source.Bytes())
}

func generateWorkspace(data []byte) ([]byte, error) {
	var config struct {
		Version        int
		ID             string
		Type           string
		GridColor      string `yaml:"grid_color"`
		DefaultZoom    int    `yaml:"default_zoom"`
		TilePickerZoom int    `yaml:"tile_picker_zoom"`
		EmptyMap       struct {
			Message     string
			ButtonLabel string `yaml:"button_label"`
		} `yaml:"empty_map"`
		ToolRail []struct{ ID, Label string } `yaml:"tool_rail"`
		Regions  []struct {
			ID        string
			Type      string
			Placement string
			Enabled   bool
			Required  bool
		}
	}
	if err := decode(data, &config); err != nil {
		return nil, err
	}
	if config.Version != 1 || config.ID != "map_workspace" || config.Type != "workspace" {
		return nil, errors.New("workspace requires version 1, ID map_workspace, and type workspace")
	}
	gridColor := strings.TrimPrefix(config.GridColor, "#")
	gridChannels, err := hex.DecodeString(gridColor)
	if !strings.HasPrefix(config.GridColor, "#") || err != nil || len(gridChannels) != 4 || gridChannels[3] == 0 {
		return nil, errors.New("workspace grid_color must be #RRGGBBAA with nonzero alpha")
	}
	if config.DefaultZoom < 1 || config.DefaultZoom > 8 {
		return nil, errors.New("workspace default_zoom must be between 1 and 8")
	}
	if config.TilePickerZoom < 1 || config.TilePickerZoom > 8 {
		return nil, errors.New("workspace tile_picker_zoom must be between 1 and 8")
	}
	if strings.TrimSpace(config.EmptyMap.Message) == "" || strings.TrimSpace(config.EmptyMap.ButtonLabel) == "" {
		return nil, errors.New("Map workspace empty_map requires a message and button_label")
	}
	regionRoles := map[string][2]string{
		"application_toolbar": {"toolbar", "top"}, "workspace_toolbar": {"toolbar", "top"},
		"left_rail": {"panel", "left"}, "center": {"canvas", "center"},
		"right_inspector": {"panel", "right"}, "bottom_panel": {"panel", "bottom"},
		"status_bar": {"status", "bottom"},
	}
	seen := make(map[string]bool)
	var source bytes.Buffer
	fmt.Fprintf(&source, "%spackage smsengine\n\nimport \"image/color\"\n\nvar generatedMapWorkspace = workspaceDefinition{ID:%q, GridColor: color.NRGBA{R:%d,G:%d,B:%d,A:%d}, DefaultZoom:%d, TilePickerZoom:%d, EmptyMap:mapEmptyState{Message:%q,ButtonLabel:%q}, Regions: []workspaceRegion{\n", header, config.ID, gridChannels[0], gridChannels[1], gridChannels[2], gridChannels[3], config.DefaultZoom, config.TilePickerZoom, config.EmptyMap.Message, config.EmptyMap.ButtonLabel)
	for _, region := range config.Regions {
		if strings.TrimSpace(region.ID) == "" || seen[region.ID] {
			return nil, fmt.Errorf("workspace region ID %q is empty or duplicated", region.ID)
		}
		seen[region.ID] = true
		role, ok := regionRoles[region.ID]
		if !ok || region.Type != role[0] || region.Placement != role[1] {
			return nil, fmt.Errorf("Map workspace region %q has an unsupported type or placement", region.ID)
		}
		if region.ID == "center" {
			if !region.Required || !region.Enabled {
				return nil, errors.New("workspace center must be an enabled, required canvas")
			}
		} else if region.Required {
			return nil, fmt.Errorf("workspace region %q must be optional", region.ID)
		}
		switch region.ID {
		case "application_toolbar", "status_bar":
			if !region.Enabled {
				return nil, fmt.Errorf("Map workspace region %q is supplied by the shared shell and must be enabled", region.ID)
			}
		case "bottom_panel":
			if region.Enabled {
				return nil, errors.New("Map workspace has no bottom_panel component")
			}
		}
		fmt.Fprintf(&source, "{ID:%q, Type:%q, Placement:%q, Enabled:%t, Required:%t},\n", region.ID, region.Type, region.Placement, region.Enabled, region.Required)
	}
	if !seen["center"] || !seen["application_toolbar"] || !seen["status_bar"] {
		return nil, errors.New("Map workspace requires center, application_toolbar, and status_bar regions")
	}
	fmt.Fprint(&source, "}, ToolRail: []mapRailControl{\n")
	tools := map[string]string{
		"visual": "paintTiles", "environment": "paintSolid",
		"entities": "placeSpawn", "selection": "selectCells",
	}
	if len(config.ToolRail) != len(tools) {
		return nil, errors.New("workspace tool_rail requires visual, environment, entities, and selection")
	}
	for _, control := range config.ToolRail {
		tool, ok := tools[control.ID]
		if !ok || strings.TrimSpace(control.Label) == "" {
			return nil, fmt.Errorf("workspace tool_rail control %q requires a known, unique ID and a label", control.ID)
		}
		delete(tools, control.ID)
		fmt.Fprintf(&source, "{Tool:%s, Label:%q},\n", tool, control.Label)
	}
	fmt.Fprint(&source, "}}\n")
	return format.Source(source.Bytes())
}

func generateMapToolbar(data []byte) ([]byte, error) {
	var config struct {
		Version    int
		ID         string
		Type       string
		Title      string
		TitleInset struct {
			Left int
			Top  int
		} `yaml:"title_inset"`
		Controls []struct {
			ID     string
			Action string
		}
	}
	if err := decode(data, &config); err != nil {
		return nil, err
	}
	if config.Version != 1 || config.ID != "map_toolbar" || config.Type != "toolbar" || strings.TrimSpace(config.Title) == "" {
		return nil, errors.New("Map toolbar requires version 1, ID map_toolbar, type toolbar, and title")
	}
	if config.TitleInset.Left < 0 || config.TitleInset.Left > 128 || config.TitleInset.Top < 0 || config.TitleInset.Top > 64 {
		return nil, errors.New("Map toolbar title_inset left must be 0 to 128 and top 0 to 64")
	}
	seenIDs := make(map[string]bool, len(config.Controls))
	seenActions := make(map[string]bool, len(config.Controls))
	for _, control := range config.Controls {
		if strings.TrimSpace(control.ID) == "" || seenIDs[control.ID] {
			return nil, fmt.Errorf("Map toolbar has empty or duplicate control ID %q", control.ID)
		}
		seenIDs[control.ID] = true
		switch control.ID + ":" + control.Action {
		case "undo:map.undo", "redo:map.redo", "grid:map.toggle_grid":
		default:
			return nil, fmt.Errorf("Map toolbar control %q has unknown action %q", control.ID, control.Action)
		}
		if seenActions[control.Action] {
			return nil, fmt.Errorf("Map toolbar has duplicate action %q", control.Action)
		}
		seenActions[control.Action] = true
	}
	if len(seenIDs) != 3 || len(seenActions) != 3 {
		return nil, errors.New("Map toolbar requires undo, redo, and grid controls")
	}
	var source bytes.Buffer
	fmt.Fprintf(&source, "%spackage smsengine\n\nimport \"image\"\n\nvar generatedMapToolbar = mapToolbarDefinition{Title:%q, TitleInset:image.Pt(%d,%d), Controls: []mapToolbarControl{", header, config.Title, config.TitleInset.Left, config.TitleInset.Top)
	for _, control := range config.Controls {
		fmt.Fprintf(&source, "{ID:%q, Action:%q},", control.ID, control.Action)
	}
	fmt.Fprint(&source, "}}\n")
	return format.Source(source.Bytes())
}

type panelYAMLChild struct {
	ID, Type, Label   string
	TitleFontSize     string `yaml:"title_font_size"`
	TitleBottomMargin int    `yaml:"title_bottom_margin"`
	Placeholder       string
	MaxLength         int              `yaml:"max_length"`
	Binding           string           `yaml:"binding"`
	VisibleWhen       string           `yaml:"visible_when"`
	EnabledWhen       string           `yaml:"enabled_when"`
	SelectedWhen      string           `yaml:"selected_when"`
	Children          []panelYAMLChild `yaml:"children"`
}

type panelYAMLChoice struct{ ID, Label string }

type panelYAMLBinding struct {
	ID, Kind, Access, Path string
	ValueType              string `yaml:"value_type"`
	Options                string `yaml:"options"`
}

func validBindingPath(path string) bool {
	if path == "" {
		return false
	}
	for _, part := range strings.Split(path, ".") {
		if part == "" {
			return false
		}
		for i, char := range part {
			if !(char == '_' || char >= 'a' && char <= 'z' || char >= 'A' && char <= 'Z' || i > 0 && char >= '0' && char <= '9') {
				return false
			}
		}
	}
	return true
}

func writePanelChildren(source *bytes.Buffer, children []panelYAMLChild, bindings map[string]panelYAMLBinding, typographyNames map[string]string) error {
	seen := make(map[string]bool, len(children))
	for _, child := range children {
		if child.ID == "" || seen[child.ID] {
			return fmt.Errorf("panel child ID %q is empty or duplicated", child.ID)
		}
		seen[child.ID] = true
		if child.Type != "text_input" && (child.Placeholder != "" || child.MaxLength != 0) {
			return fmt.Errorf("panel child %q can only use placeholder and max_length on text_input", child.ID)
		}
		if child.Type == "group" || child.Type == "checkbox_group" {
			invalidGroup := child.Binding != "" || child.VisibleWhen != "" || child.EnabledWhen != "" || child.SelectedWhen != "" || len(child.Children) == 0
			if child.Type == "group" && (child.Label != "" || child.TitleFontSize != "" || child.TitleBottomMargin != 0) || child.Type == "checkbox_group" && strings.TrimSpace(child.Label) == "" || invalidGroup {
				return fmt.Errorf("invalid nested panel group %q", child.ID)
			}
			titleFont := ""
			if child.Type == "checkbox_group" {
				var ok bool
				titleFont, ok = typographyNames[child.TitleFontSize]
				if !ok || child.TitleBottomMargin < 0 || child.TitleBottomMargin > 64 {
					return fmt.Errorf("checkbox group %q requires a typography token and title bottom margin from 0 to 64", child.ID)
				}
				for _, item := range child.Children {
					if item.Type != "checkbox" {
						return fmt.Errorf("checkbox group %q can contain only checkboxes", child.ID)
					}
				}
			}
			if child.Type == "checkbox_group" {
				fmt.Fprintf(source, "{ID:%q, Type:%q, Label:%q, TitleFontSize:ui.%s, TitleBottomMargin:%d, Children: []panelChild{\n", child.ID, child.Type, child.Label, titleFont, child.TitleBottomMargin)
			} else {
				fmt.Fprintf(source, "{ID:%q, Type:%q, Children: []panelChild{\n", child.ID, child.Type)
			}
			if err := writePanelChildren(source, child.Children, bindings, typographyNames); err != nil {
				return err
			}
			fmt.Fprint(source, "}},\n")
			continue
		}
		if child.Type != "checkbox" && child.Type != "label" && child.Type != "text_input" {
			return fmt.Errorf("panel child %q has unknown type %q", child.ID, child.Type)
		}
		if strings.TrimSpace(child.Label) == "" || len(child.Children) != 0 {
			return fmt.Errorf("invalid panel child %q", child.ID)
		}
		if child.Type == "text_input" && (child.MaxLength < 1 || child.MaxLength > 4096 || child.SelectedWhen != "") {
			return fmt.Errorf("text input %q needs max_length from 1 to 4096 and cannot use selected_when", child.ID)
		}
		if child.Binding != "" {
			binding, ok := bindings[child.Binding]
			if !ok {
				return fmt.Errorf("panel child %q refers to missing binding %q", child.ID, child.Binding)
			}
			if child.Type == "checkbox" && (binding.Kind != "value" || binding.ValueType != "boolean" || binding.Access != "editable") {
				return fmt.Errorf("checkbox %q requires an editable boolean value binding", child.ID)
			}
			if child.Type == "text_input" && (binding.Kind != "value" || binding.ValueType != "string" || binding.Access != "editable") {
				return fmt.Errorf("text input %q requires an editable string value binding", child.ID)
			}
			if child.Type == "label" && (binding.Kind != "value" || binding.Access != "read_only" || binding.ValueType == "boolean") {
				return fmt.Errorf("label %q requires a read-only string or numeric value binding", child.ID)
			}
		} else if child.Type == "checkbox" || child.Type == "text_input" {
			return fmt.Errorf("%s %q requires a value binding", child.Type, child.ID)
		}
		for _, condition := range []struct{ property, id string }{
			{"visible_when", child.VisibleWhen}, {"enabled_when", child.EnabledWhen}, {"selected_when", child.SelectedWhen},
		} {
			property, id := condition.property, condition.id
			if id == "" {
				continue
			}
			binding, ok := bindings[id]
			if !ok || binding.Kind != "predicate" || binding.ValueType != "boolean" || binding.Access != "read_only" {
				return fmt.Errorf("panel child %q %s must reference a read-only boolean predicate", child.ID, property)
			}
		}
		fmt.Fprintf(source, "{ID:%q, Type:%q, Label:%q, Binding:%q, VisibleWhen:%q, EnabledWhen:%q, SelectedWhen:%q, Placeholder:%q, MaxLength:%d},\n", child.ID, child.Type, child.Label, child.Binding, child.VisibleWhen, child.EnabledWhen, child.SelectedWhen, child.Placeholder, child.MaxLength)
	}
	return nil
}

func generatePanel(data []byte) ([]byte, error) {
	var config struct {
		Version int
		ID      string
		Type    string
		Width   struct {
			Minimum string
			Maximum string
		}
		Padding  string
		Sections []struct {
			ID, Label string
			Collapsed bool
		}
		BrushControls   []struct{ ID, Icon, Label, Tooltip string } `yaml:"brush_controls"`
		BrushAttributes []struct {
			ID, Label string
			Choices   []string
		} `yaml:"brush_attributes"`
		BrushNavigation     []panelYAMLChoice `yaml:"brush_navigation"`
		PaintTargets        []panelYAMLChoice `yaml:"paint_targets"`
		TilesetControls     []panelYAMLChoice `yaml:"tileset_controls"`
		PriorityFilters     []panelYAMLChoice `yaml:"priority_filters"`
		EnvironmentControls []panelYAMLChoice `yaml:"environment_controls"`
		EntityControls      []panelYAMLChoice `yaml:"entity_controls"`
		SelectionControls   []panelYAMLChoice `yaml:"selection_controls"`
		SelectionLayers     []panelYAMLChoice `yaml:"selection_layers"`
		ClearSelectionLabel string            `yaml:"clear_selection_label"`
		Spacing             int
		Background          string
		Border              string
		Scrollable          bool
		Resizable           bool
		Collapsible         bool
		Visible             bool
		Bindings            []panelYAMLBinding `yaml:"bindings"`
		Children            []panelYAMLChild   `yaml:"children"`
	}
	if err := decode(data, &config); err != nil {
		return nil, err
	}
	if config.Version != 1 || config.ID != "map_inspector" || config.Type != "panel" {
		return nil, errors.New("panel requires version 1, ID map_inspector, and type panel")
	}
	dimensionNames := make(map[string]string, len(dimensions))
	for _, token := range dimensions {
		dimensionNames[token.key] = token.name
	}
	minimum, minOK := dimensionNames[config.Width.Minimum]
	maximum, maxOK := dimensionNames[config.Width.Maximum]
	padding, paddingOK := dimensionNames[config.Padding]
	if !minOK || !maxOK || !paddingOK || config.Width.Minimum != "inspector_min_width" || config.Width.Maximum != "inspector_max_width" || config.Spacing < 0 || config.Spacing > 4096 {
		return nil, errors.New("panel width and padding must use valid theme dimension tokens")
	}
	if config.Background != "panel" && config.Background != "background" && config.Background != "control" {
		return nil, errors.New("panel background must be panel, background, or control")
	}
	if config.Border != "none" && config.Border != "subtle" {
		return nil, errors.New("panel border must be none or subtle")
	}
	if len(config.Children) == 0 {
		return nil, errors.New("panel requires ordered children")
	}
	bindings := make(map[string]panelYAMLBinding, len(config.Bindings))
	for _, binding := range config.Bindings {
		if binding.ID == "" || bindings[binding.ID].ID != "" || !validBindingPath(binding.Path) {
			return nil, fmt.Errorf("invalid panel binding %q or path %q", binding.ID, binding.Path)
		}
		switch binding.Kind {
		case "value", "predicate", "collection", "selection":
		default:
			return nil, fmt.Errorf("binding %q has unknown kind %q", binding.ID, binding.Kind)
		}
		switch binding.ValueType {
		case "boolean", "string", "integer", "number":
		default:
			return nil, fmt.Errorf("binding %q has unknown value type %q", binding.ID, binding.ValueType)
		}
		if binding.Access != "read_only" && binding.Access != "editable" {
			return nil, fmt.Errorf("binding %q has unknown access mode %q", binding.ID, binding.Access)
		}
		if binding.Kind == "predicate" && (binding.ValueType != "boolean" || binding.Access != "read_only") {
			return nil, fmt.Errorf("predicate binding %q must be a read-only boolean", binding.ID)
		}
		if binding.Kind == "collection" && binding.Access != "read_only" {
			return nil, fmt.Errorf("collection binding %q must be read-only", binding.ID)
		}
		if binding.Kind == "collection" && binding.ValueType != "integer" {
			return nil, fmt.Errorf("collection binding %q must contain integer values", binding.ID)
		}
		if binding.Kind == "selection" && binding.ValueType != "integer" {
			return nil, fmt.Errorf("selection binding %q must use integer values", binding.ID)
		}
		if binding.Kind == "selection" && (binding.Access != "editable" || binding.Options == "") {
			return nil, fmt.Errorf("selection binding %q requires editable access and a collection reference", binding.ID)
		}
		if binding.Kind != "selection" && binding.Options != "" {
			return nil, fmt.Errorf("non-selection binding %q cannot declare options", binding.ID)
		}
		bindings[binding.ID] = binding
	}
	for _, binding := range config.Bindings {
		if binding.Kind != "selection" {
			continue
		}
		options, ok := bindings[binding.Options]
		if !ok || options.Kind != "collection" || options.Access != "read_only" || options.ValueType != binding.ValueType {
			return nil, fmt.Errorf("selection binding %q must reference a read-only collection of matching values", binding.ID)
		}
	}
	if len(bindings) == 0 {
		return nil, errors.New("panel requires typed bindings")
	}
	typographyNames := make(map[string]string, len(typography))
	for _, token := range typography {
		typographyNames[token.key] = token.name
	}
	var source bytes.Buffer
	fmt.Fprintf(&source, "%spackage smsengine\n\nimport \"github.com/marciodojr/mastersystem-design/internal/frontend/ui\"\n\nvar generatedMapInspector = panelDefinition{ID:%q, MinWidth:ui.%s, MaxWidth:ui.%s, Padding:ui.%s, Spacing:%d, Background:%q, Border:%q, Scrollable:%t, Resizable:%t, Collapsible:%t, Visible:%t, Bindings: []panelBinding{\n",
		header, config.ID, minimum, maximum, padding, config.Spacing, config.Background, config.Border,
		config.Scrollable, config.Resizable, config.Collapsible, config.Visible)
	for _, binding := range config.Bindings {
		fmt.Fprintf(&source, "{ID:%q, Kind:%q, ValueType:%q, Access:%q, Path:%q, Options:%q},\n", binding.ID, binding.Kind, binding.ValueType, binding.Access, binding.Path, binding.Options)
	}
	fmt.Fprint(&source, "}, Sections: []mapSection{\n")
	seenSections := map[string]bool{}
	for _, section := range config.Sections {
		switch section.ID {
		case "brush", "tileset", "painting", "visibility":
		default:
			return nil, fmt.Errorf("unknown Map inspector section %q", section.ID)
		}
		if seenSections[section.ID] || strings.TrimSpace(section.Label) == "" ||
			(section.Collapsed && (section.ID == "brush" || section.ID == "tileset")) {
			return nil, fmt.Errorf("invalid Map inspector section %q", section.ID)
		}
		seenSections[section.ID] = true
		fmt.Fprintf(&source, "{ID:%q, Label:%q, Collapsed:%t},\n", section.ID, section.Label, section.Collapsed)
	}
	if len(config.Sections) != 0 && len(seenSections) != 4 {
		return nil, errors.New("Map inspector requires four sections")
	}
	fmt.Fprint(&source, "}, BrushControls: []mapBrushControl{\n")
	brushActions := map[string]int{"flip_horizontal": 0, "flip_vertical": 1, "rotate_left": 2, "rotate_right": 3, "reset": 4}
	seenControls := map[string]bool{}
	for _, control := range config.BrushControls {
		action, known := brushActions[control.ID]
		icon, knownIcon := brushActions[control.Icon]
		if !known || seenControls[control.ID] || strings.TrimSpace(control.Tooltip) == "" ||
			(control.Icon == "" && strings.TrimSpace(control.Label) == "") ||
			(control.Icon != "" && (!knownIcon || icon == 4 || control.Label != "")) {
			return nil, fmt.Errorf("invalid Map brush control %q", control.ID)
		}
		if control.Icon == "" {
			icon = -1
		}
		seenControls[control.ID] = true
		fmt.Fprintf(&source, "{Action:%d, Icon:%d, Label:%q, Tooltip:%q},\n", action, icon, control.Label, control.Tooltip)
	}
	if len(config.Sections) > 0 && len(seenControls) != len(brushActions) {
		return nil, errors.New("Map inspector requires five brush controls")
	}
	fmt.Fprint(&source, "}, BrushAttributes: []mapBrushAttributeRow{\n")
	attributes := map[string]string{"palette": "brushPalette", "priority": "brushPriority"}
	if len(config.Sections) > 0 && len(config.BrushAttributes) != len(attributes) {
		return nil, errors.New("Map inspector brush_attributes requires palette and priority")
	}
	for _, row := range config.BrushAttributes {
		attribute, ok := attributes[row.ID]
		if !ok || strings.TrimSpace(row.Label) == "" || len(row.Choices) != 2 ||
			strings.TrimSpace(row.Choices[0]) == "" || strings.TrimSpace(row.Choices[1]) == "" {
			return nil, fmt.Errorf("brush_attributes row %q requires a unique known ID, a label, and two choice labels", row.ID)
		}
		delete(attributes, row.ID)
		fmt.Fprintf(&source, "{Attribute:%s, Label:%q, Choices:[2]string{%q,%q}},\n", attribute, row.Label, row.Choices[0], row.Choices[1])
	}
	fmt.Fprint(&source, "}, BrushNavigation: []mapBrushStep{\n")
	steps := map[string]int{"previous": -1, "next": 1}
	if len(config.Sections) > 0 && len(config.BrushNavigation) != len(steps) {
		return nil, errors.New("Map inspector brush_navigation requires previous and next")
	}
	for _, choice := range config.BrushNavigation {
		direction, ok := steps[choice.ID]
		if !ok || strings.TrimSpace(choice.Label) == "" {
			return nil, fmt.Errorf("invalid or duplicate brush_navigation choice %q", choice.ID)
		}
		delete(steps, choice.ID)
		fmt.Fprintf(&source, "{Direction:%d, Label:%q},\n", direction, choice.Label)
	}
	fmt.Fprint(&source, "}, TilesetControls: []mapTilesetControl{\n")
	options := map[string]string{"grid": "tilesetGrid", "ids": "tilesetIDs"}
	if len(config.Sections) > 0 && len(config.TilesetControls) != len(options) {
		return nil, errors.New("Map inspector tileset_controls requires grid and ids")
	}
	for _, choice := range config.TilesetControls {
		option, ok := options[choice.ID]
		if !ok || strings.TrimSpace(choice.Label) == "" {
			return nil, fmt.Errorf("invalid or duplicate tileset_controls choice %q", choice.ID)
		}
		delete(options, choice.ID)
		fmt.Fprintf(&source, "{Option:%s, Label:%q},\n", option, choice.Label)
	}
	fmt.Fprint(&source, "}, PaintTargets: []mapPaintTarget{\n")
	targets := map[string]string{"base": "paintTiles", "scenery": "paintScenery"}
	if len(config.Sections) > 0 && len(config.PaintTargets) != len(targets) {
		return nil, errors.New("Map inspector paint_targets requires base and scenery")
	}
	for _, choice := range config.PaintTargets {
		tool, ok := targets[choice.ID]
		if !ok || strings.TrimSpace(choice.Label) == "" {
			return nil, fmt.Errorf("invalid or duplicate paint_targets choice %q", choice.ID)
		}
		delete(targets, choice.ID)
		fmt.Fprintf(&source, "{Tool:%s, Label:%q},\n", tool, choice.Label)
	}
	fmt.Fprint(&source, "}, PriorityFilters: []mapPriorityFilter{\n")
	filters := map[string][2]bool{"all": {true, true}, "normal": {true, false}, "high": {false, true}, "none": {false, false}}
	if len(config.Sections) > 0 && len(config.PriorityFilters) != len(filters) {
		return nil, errors.New("Map inspector priority_filters requires all, normal, high, and none")
	}
	for _, choice := range config.PriorityFilters {
		layers, ok := filters[choice.ID]
		if !ok || strings.TrimSpace(choice.Label) == "" {
			return nil, fmt.Errorf("invalid or duplicate priority_filters choice %q", choice.ID)
		}
		delete(filters, choice.ID)
		fmt.Fprintf(&source, "{Normal:%t, High:%t, Label:%q},\n", layers[0], layers[1], choice.Label)
	}
	for _, group := range []struct {
		field, property string
		choices         []panelYAMLChoice
		actions         map[string]string
	}{
		{"EnvironmentControls", "environment_controls", config.EnvironmentControls, map[string]string{
			"solid_brush": "mapSolidBrush", "inspect_cell": "mapInspectCell", "clear_properties": "mapClearProperties",
		}},
		{"EntityControls", "entity_controls", config.EntityControls, map[string]string{
			"player_spawn": "mapPlayerSpawn", "pickup": "mapPickup",
		}},
		{"SelectionControls", "selection_controls", config.SelectionControls, map[string]string{
			"flip_horizontal": "mapSelectionFlipHorizontal", "flip_vertical": "mapSelectionFlipVertical",
			"rotate_left": "mapSelectionRotateLeft", "rotate_right": "mapSelectionRotateRight",
			"priority": "mapSelectionPriority", "palette": "mapSelectionPalette",
		}},
	} {
		if len(config.Sections) > 0 && len(group.choices) != len(group.actions) {
			return nil, fmt.Errorf("Map inspector %s requires %d choices", group.property, len(group.actions))
		}
		fmt.Fprintf(&source, "}, %s: []mapContextControl{\n", group.field)
		for _, choice := range group.choices {
			action, ok := group.actions[choice.ID]
			if !ok || strings.TrimSpace(choice.Label) == "" {
				return nil, fmt.Errorf("invalid or duplicate %s choice %q", group.property, choice.ID)
			}
			delete(group.actions, choice.ID)
			fmt.Fprintf(&source, "{Action:%s, Label:%q},\n", action, choice.Label)
		}
	}
	if len(config.Sections) > 0 && strings.TrimSpace(config.ClearSelectionLabel) == "" {
		return nil, errors.New("Map inspector requires clear_selection_label")
	}
	fmt.Fprintf(&source, "}, ClearSelectionLabel:%q, SelectionLayers: []mapSelectionLayer{\n", config.ClearSelectionLabel)
	layers := map[string]bool{"base": false, "scenery": true}
	if len(config.Sections) > 0 && len(config.SelectionLayers) != len(layers) {
		return nil, errors.New("Map inspector selection_layers requires base and scenery")
	}
	for _, choice := range config.SelectionLayers {
		scenery, ok := layers[choice.ID]
		if !ok || strings.TrimSpace(choice.Label) == "" {
			return nil, fmt.Errorf("invalid or duplicate selection_layers choice %q", choice.ID)
		}
		delete(layers, choice.ID)
		fmt.Fprintf(&source, "{Scenery:%t, Label:%q},\n", scenery, choice.Label)
	}
	fmt.Fprint(&source, "}, Children: []panelChild{\n")
	if err := writePanelChildren(&source, config.Children, bindings, typographyNames); err != nil {
		return nil, err
	}
	fmt.Fprint(&source, "}}\n")
	return format.Source(source.Bytes())
}

func generateLayout(data []byte) ([]byte, error) {
	var config struct {
		Version         int
		ID              string
		Type            string
		Axis            string
		Gap             int
		Columns         int
		Rows            int
		Scrollable      bool
		ScrollbarGutter struct {
			Right  int
			Bottom int
		} `yaml:"scrollbar_gutter"`
		Regions []struct {
			ID      string
			Type    string
			Fixed   int
			Minimum int
			Maximum int
		}
	}
	if err := decode(data, &config); err != nil {
		return nil, err
	}
	if config.Version != 1 || !validLayoutID(config.ID) || config.Gap < 0 || config.Gap > 4096 {
		return nil, errors.New("layout requires version 1, an ID, and a gap from 0 to 4096")
	}
	if config.ScrollbarGutter.Right < 0 || config.ScrollbarGutter.Right > 128 || config.ScrollbarGutter.Bottom < 0 || config.ScrollbarGutter.Bottom > 128 {
		return nil, errors.New("layout scrollbar_gutter dimensions must be from 0 to 128")
	}
	if config.Type != "stack" && config.Type != "split" && config.Type != "grid" {
		return nil, fmt.Errorf("layout %q has unknown type %q", config.ID, config.Type)
	}
	if config.Type == "grid" {
		if config.Columns < 1 || config.Rows < 1 || config.Columns > 128 || config.Rows > 128 || len(config.Regions) != 0 || config.Axis != "" {
			return nil, errors.New("grid layout requires columns and rows from 1 to 128 and no axis or regions")
		}
	} else {
		if config.Axis != "horizontal" && config.Axis != "vertical" || config.Columns != 0 || config.Rows != 0 || len(config.Regions) == 0 {
			return nil, errors.New("stack and split layouts require an axis and regions, and cannot set grid dimensions")
		}
		if config.Type == "split" && len(config.Regions) != 2 {
			return nil, errors.New("split layout requires exactly two regions")
		}
	}
	seen := make(map[string]bool)
	flexible := 0
	var source bytes.Buffer
	name := "generatedMapBodyLayout"
	if config.ID == "map_workspace_body" {
		if config.Type != "stack" || config.Axis != "horizontal" || config.Scrollable ||
			len(config.Regions) != 3 || config.Regions[2].ID != "inspector" {
			return nil, errors.New("Map body requires a horizontal stack of rail, canvas and a trailing inspector")
		}
		for _, region := range config.Regions {
			switch region.ID {
			case "rail", "inspector":
				if region.Type != "fixed" || region.Fixed <= 0 || region.Minimum != 0 || region.Maximum != 0 {
					return nil, fmt.Errorf("Map body region %q requires a positive fixed width", region.ID)
				}
			case "canvas":
				if region.Type != "flexible" || region.Minimum < 1 {
					return nil, errors.New("Map body canvas requires a flexible region with a positive minimum")
				}
			default:
				return nil, fmt.Errorf("Map body has unknown region %q", region.ID)
			}
		}
	} else {
		name = "generatedLayout_" + strings.ReplaceAll(config.ID, "-", "_")
	}
	fmt.Fprintf(&source, "%spackage smsengine\n\nimport \"image\"\n\nvar %s = layoutDefinition{ID:%q, Type:%q, Axis:%q, Gap:%d, Columns:%d, Rows:%d, Scrollable:%t, ScrollbarGutter:image.Pt(%d,%d), Regions: []layoutRegionConfig{\n", header, name, config.ID, config.Type, config.Axis, config.Gap, config.Columns, config.Rows, config.Scrollable, config.ScrollbarGutter.Right, config.ScrollbarGutter.Bottom)
	for _, region := range config.Regions {
		if !validLayoutID(region.ID) || seen[region.ID] {
			return nil, fmt.Errorf("layout region %q is empty or duplicated", region.ID)
		}
		seen[region.ID] = true
		if region.Type != "fixed" && region.Type != "flexible" {
			return nil, fmt.Errorf("layout region %q must be fixed or flexible", region.ID)
		}
		if region.Fixed < 0 || region.Fixed > 4096 || region.Minimum < 0 || region.Minimum > 4096 || region.Maximum < 0 || region.Maximum > 4096 || region.Minimum > region.Maximum && region.Maximum > 0 {
			return nil, fmt.Errorf("layout region %q has invalid size constraints", region.ID)
		}
		if region.Type == "flexible" {
			flexible++
			if region.Fixed != 0 {
				return nil, fmt.Errorf("flexible layout region %q has fixed-only properties", region.ID)
			}
		}
		fmt.Fprintf(&source, "{ID:%q, Type:%q, Fixed:%d, Minimum:%d, Maximum:%d},\n", region.ID, region.Type, region.Fixed, region.Minimum, region.Maximum)
	}
	if config.Type == "split" && flexible != 1 || config.Type == "stack" && flexible == 0 {
		return nil, errors.New("stack requires a flexible region and split requires exactly one flexible region")
	}
	fmt.Fprint(&source, "}}\n")
	return format.Source(source.Bytes())
}

func validLayoutID(id string) bool {
	if id == "" {
		return false
	}
	for i, r := range id {
		if (r >= 'a' && r <= 'z') || (r >= 'A' && r <= 'Z') || r == '_' || i > 0 && r >= '0' && r <= '9' || i > 0 && r == '-' {
			continue
		}
		return false
	}
	return true
}

func decode(data []byte, config any) error {
	decoder := yaml.NewDecoder(bytes.NewReader(data))
	decoder.KnownFields(true)
	if err := decoder.Decode(config); err != nil {
		return err
	}
	if err := decoder.Decode(new(yaml.Node)); !errors.Is(err, io.EOF) {
		if err != nil {
			return err
		}
		return errors.New("expected exactly one YAML document")
	}
	return nil
}

type token struct{ key, name string }

var colors = []token{
	{"background", "Background"}, {"panel", "Panel"}, {"control", "Control"},
	{"hover", "Hover"}, {"border", "Border"}, {"focus", "Focus"},
	{"accent", "Accent"}, {"text", "Text"}, {"text_secondary", "SecondaryText"},
	{"success", "Success"}, {"caution", "Caution"}, {"warning", "Warning"},
	{"canvas", "Canvas"},
}

var dimensions = []token{
	{"button_width", "ButtonWidth"}, {"button_height", "ButtonHeight"},
	{"button_gap", "ButtonMargin"},
	{"panel_padding", "PanelPadding"}, {"panel_button_height", "PanelButtonHeight"},
	{"panel_button_gap", "PanelButtonGap"}, {"workspace_margin", "WorkspaceMargin"},
	{"workspace_panel_gap", "WorkspacePanelGap"}, {"tool_rail_width", "ToolRailWidth"},
	{"tool_rail_top_padding", "ToolRailTopPadding"}, {"status_bar_height", "StatusBarHeight"},
	{"application_toolbar_height", "ApplicationToolbarHeight"}, {"editor_toolbar_height", "EditorToolbarHeight"},
	{"asset_list_width", "AssetListWidth"}, {"inspector_min_width", "InspectorMinWidth"},
	{"inspector_max_width", "InspectorMaxWidth"}, {"zoom_slider_width", "ToolbarZoomWidth"},
	{"workspace_status_gap", "WorkspaceStatusGap"},
	{"workspace_bottom_height", "WorkspaceBottomHeight"},
}

var typography = []token{
	{"button", "ButtonFontSize"}, {"checkbox", "CheckboxFontSize"},
	{"dropdown", "DropdownFontSize"}, {"compact", "CompactFontSize"},
	{"body", "BodyFontSize"}, {"heading", "HeadingFontSize"},
	{"title", "TitleFontSize"}, {"log", "LogFontSize"},
}

func checkKeys[T any](section string, values map[string]T, tokens []token) error {
	for _, token := range tokens {
		if _, ok := values[token.key]; !ok {
			return fmt.Errorf("missing %s token %q", section, token.key)
		}
	}
	if len(values) != len(tokens) {
		return fmt.Errorf("%s contains unknown tokens", section)
	}
	return nil
}

const header = "// Code generated by uigen. DO NOT EDIT.\n\n"

func generateTheme(data []byte) ([]byte, error) {
	var config struct {
		Version    int
		Colors     map[string]string
		Dimensions map[string]int
		Typography map[string]int
	}
	if err := decode(data, &config); err != nil {
		return nil, err
	}
	if config.Version != 1 {
		return nil, fmt.Errorf("unsupported theme version %d", config.Version)
	}
	var source bytes.Buffer
	fmt.Fprint(&source, header, "package ui\n\nimport \"image/color\"\n\nconst (\n")
	for _, group := range []struct {
		name   string
		values map[string]int
		tokens []token
	}{
		{"dimensions", config.Dimensions, dimensions},
		{"typography", config.Typography, typography},
	} {
		if err := checkKeys(group.name, group.values, group.tokens); err != nil {
			return nil, err
		}
		for _, token := range group.tokens {
			value := group.values[token.key]
			if value <= 0 || value > 4096 {
				return nil, fmt.Errorf("%s token %q must be between 1 and 4096", group.name, token.key)
			}
			fmt.Fprintf(&source, "%s = %d\n", token.name, value)
		}
	}
	if config.Dimensions["editor_toolbar_height"] < config.Dimensions["button_height"] ||
		config.Dimensions["application_toolbar_height"] < config.Dimensions["button_height"] ||
		config.Dimensions["inspector_max_width"] < config.Dimensions["inspector_min_width"] ||
		config.Dimensions["editor_toolbar_height"] != config.Dimensions["application_toolbar_height"] {
		return nil, errors.New("toolbar, editor, or inspector dimensions conflict")
	}
	fmt.Fprint(&source, ")\n\n// DefaultTheme returns the compiled application palette.\nfunc DefaultTheme() Theme {\nreturn Theme{\n")
	if err := checkKeys("colors", config.Colors, colors); err != nil {
		return nil, err
	}
	for _, token := range colors {
		value := config.Colors[token.key]
		channels, err := hex.DecodeString(strings.TrimPrefix(value, "#"))
		if !strings.HasPrefix(value, "#") || err != nil || len(channels) != 4 || channels[3] != 255 {
			return nil, fmt.Errorf("color %q must be #RRGGBBFF", token.key)
		}
		fmt.Fprintf(&source, "%s: color.RGBA{R: %d, G: %d, B: %d, A: %d},\n",
			token.name, channels[0], channels[1], channels[2], channels[3])
	}
	fmt.Fprint(&source, "}\n}\n")
	return format.Source(source.Bytes())
}

type toolbarYAMLItem struct {
	ID, Type, Label, Icon, Variant, Action string
	Ref                                    string            `yaml:"ref"`
	Width                                  int               `yaml:"width"`
	MinWidth                               int               `yaml:"min_width"`
	Items                                  []toolbarYAMLItem `yaml:"items"`
}

type toolbarYAMLComponent struct {
	ID, Type string
	Items    []toolbarYAMLItem `yaml:"items"`
}

type toolbarYAML struct {
	Version                          int
	ID, Type, Orientation, Alignment string
	Spacing, Padding                 int
	ButtonWidth                      int                    `yaml:"button_width"`
	ButtonHeight                     int                    `yaml:"button_height"`
	Components                       []toolbarYAMLComponent `yaml:"components"`
	Items                            []toolbarYAMLItem      `yaml:"items"`
}

func expandToolbarItems(items []toolbarYAMLItem, components map[string]toolbarYAMLComponent, prefix string, stack map[string]bool) ([]toolbarYAMLItem, error) {
	var expanded []toolbarYAMLItem
	for _, item := range items {
		if strings.TrimSpace(item.ID) == "" {
			return nil, errors.New("toolbar item ID cannot be empty")
		}
		switch item.Type {
		case "group":
			if item.Ref != "" || len(item.Items) == 0 || item.Label != "" || item.Icon != "" || item.Variant != "" || item.Action != "" || item.Width != 0 || item.MinWidth != 0 {
				return nil, fmt.Errorf("invalid inline toolbar group %q", item.ID)
			}
			children, err := expandToolbarItems(item.Items, components, prefix+item.ID+"/", stack)
			if err != nil {
				return nil, err
			}
			expanded = append(expanded, children...)
		case "reference":
			if item.Ref == "" || len(item.Items) != 0 || item.Label != "" || item.Icon != "" || item.Variant != "" || item.Action != "" || item.Width != 0 || item.MinWidth != 0 {
				return nil, fmt.Errorf("invalid toolbar reference %q", item.ID)
			}
			component, ok := components[item.Ref]
			if !ok {
				return nil, fmt.Errorf("toolbar reference %q points to missing component %q", item.ID, item.Ref)
			}
			if stack[item.Ref] {
				return nil, fmt.Errorf("cyclic toolbar reference to %q", item.Ref)
			}
			stack[item.Ref] = true
			children, err := expandToolbarItems(component.Items, components, prefix+item.ID+"/", stack)
			delete(stack, item.Ref)
			if err != nil {
				return nil, err
			}
			expanded = append(expanded, children...)
		default:
			if len(item.Items) != 0 || item.Ref != "" {
				return nil, fmt.Errorf("toolbar item %q cannot contain children or a reference", item.ID)
			}
			item.ID = prefix + item.ID
			expanded = append(expanded, item)
		}
	}
	return expanded, nil
}

func generateToolbar(data []byte) ([]byte, error) {
	var config toolbarYAML
	if err := decode(data, &config); err != nil {
		return nil, err
	}
	if config.Version != 1 || config.ID != "emulator_actions" || config.Type != "toolbar" ||
		config.Orientation != "horizontal" ||
		(config.Alignment != "start" && config.Alignment != "center" && config.Alignment != "end") ||
		config.Spacing < 0 || config.Spacing > 64 || config.Padding < 0 || config.Padding > 64 ||
		config.ButtonWidth <= 0 || config.ButtonWidth > 4096 || config.ButtonHeight <= 0 || config.ButtonHeight > 4096 {
		return nil, errors.New("invalid Emulator toolbar version, ID, type, layout, or item count")
	}
	components := make(map[string]toolbarYAMLComponent, len(config.Components))
	for _, component := range config.Components {
		if component.ID == "" || component.Type != "group" || len(component.Items) == 0 {
			return nil, fmt.Errorf("invalid toolbar component %q", component.ID)
		}
		if _, exists := components[component.ID]; exists {
			return nil, fmt.Errorf("duplicate toolbar component %q", component.ID)
		}
		components[component.ID] = component
	}
	for id, component := range components {
		stack := map[string]bool{id: true}
		items, err := expandToolbarItems(component.Items, components, id+"/", stack)
		if err != nil {
			return nil, err
		}
		seenItems := make(map[string]bool, len(items))
		for _, item := range items {
			if seenItems[item.ID] {
				return nil, fmt.Errorf("toolbar component %q has duplicate expanded item ID %q", id, item.ID)
			}
			seenItems[item.ID] = true
		}
	}
	items, err := expandToolbarItems(config.Items, components, "", make(map[string]bool))
	if err != nil {
		return nil, err
	}
	var source bytes.Buffer
	fmt.Fprintf(&source, "%spackage smsengine\n\nvar emulatorToolbar = toolbarConfig{Alignment:%q, Spacing:%d, Padding:%d, ButtonWidth:%d, ButtonHeight:%d, Items: []toolbarItemConfig{\n",
		header, config.Alignment, config.Spacing, config.Padding, config.ButtonWidth, config.ButtonHeight)
	seen := make(map[string]bool)
	buttons := 0
	minimumWidth := 2 * config.Padding
	for _, item := range items {
		if strings.TrimSpace(item.ID) == "" || seen[item.ID] {
			return nil, fmt.Errorf("invalid or duplicate toolbar item %q", item.ID)
		}
		switch item.Type {
		case "button":
			buttons++
			minimumWidth += config.ButtonWidth
			if strings.TrimSpace(item.Label) == "" || item.Width != 0 || item.MinWidth != 0 {
				return nil, fmt.Errorf("invalid button %q", item.ID)
			}
			switch item.Icon {
			case "Build", "Play", "Build & Play", "Restart":
			default:
				return nil, fmt.Errorf("button %q has unknown icon %q", item.ID, item.Icon)
			}
			if item.Variant != "primary" && item.Variant != "secondary" {
				return nil, fmt.Errorf("button %q has unknown variant %q", item.ID, item.Variant)
			}
			switch item.Action {
			case "project.build", "emulator.play", "project.build_and_play", "emulator.restart":
			default:
				return nil, fmt.Errorf("button %q has unknown action %q", item.ID, item.Action)
			}
		case "separator":
			if item.Width < 1 || item.Width > 8 || item.MinWidth != 0 || item.Label != "" || item.Icon != "" || item.Variant != "" || item.Action != "" {
				return nil, fmt.Errorf("invalid separator %q", item.ID)
			}
			minimumWidth += item.Width
		case "spacer":
			if item.MinWidth < 0 || item.MinWidth > 1024 || item.Width != 0 || item.Label != "" || item.Icon != "" || item.Variant != "" || item.Action != "" {
				return nil, fmt.Errorf("invalid spacer %q", item.ID)
			}
			minimumWidth += item.MinWidth
		default:
			return nil, fmt.Errorf("toolbar item %q has unknown type %q", item.ID, item.Type)
		}
		seen[item.ID] = true
		if len(seen) > 1 {
			minimumWidth += config.Spacing
		}
		fmt.Fprintf(&source, "{ID:%q, Type:%q, Label:%q, Icon:%q, Variant:%q, Action:%q, Width:%d, MinWidth:%d},\n",
			item.ID, item.Type, item.Label, item.Icon, item.Variant, item.Action, item.Width, item.MinWidth)
	}
	if buttons != 4 {
		return nil, fmt.Errorf("Emulator toolbar requires four buttons; found %d", buttons)
	}
	if minimumWidth > 848 {
		return nil, fmt.Errorf("Emulator toolbar minimum width %d exceeds the minimum window width", minimumWidth)
	}
	fmt.Fprint(&source, "}}\n")
	return format.Source(source.Bytes())
}
