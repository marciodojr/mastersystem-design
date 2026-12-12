package main

import (
	"os"
	"strings"
	"testing"
)

func TestGeneratedUIIsCurrent(t *testing.T) {
	for _, entry := range []struct{ kind, input, output string }{
		{"theme", "../frontend/ui/theme.yaml", "../frontend/ui/theme_gen.go"},
		{"toolbar", "../smsengine/ui/emulator-toolbar.yaml", "../smsengine/ui_config_gen.go"},
		{"map-toolbar", "../smsengine/ui/toolbars/map.yaml", "../smsengine/map_toolbar_config_gen.go"},
		{"shell", "../smsengine/ui/shell.yaml", "../smsengine/shell_config_gen.go"},
		{"workspace", "../smsengine/ui/workspaces/map.yaml", "../smsengine/workspace_config_gen.go"},
		{"panel", "../smsengine/ui/panels/map-inspector.yaml", "../smsengine/panel_config_gen.go"},
		{"layout", "../smsengine/ui/layouts/map-body.yaml", "../smsengine/layout_config_gen.go"},
		{"tile-modes", "../romkit/tileeditor/ui/modes.yaml", "../romkit/tileeditor/modes_gen.go"},
	} {
		t.Run(entry.kind, func(t *testing.T) {
			if err := run(true, entry.kind, entry.input, entry.output); err != nil {
				t.Fatal(err)
			}
		})
	}
}

func TestWorkspaceValidatesMapRegionRoles(t *testing.T) {
	data, err := os.ReadFile("../smsengine/ui/workspaces/map.yaml")
	if err != nil {
		t.Fatal(err)
	}
	source := string(data)
	for _, test := range []struct{ old, replacement, diagnostic string }{
		{"enabled: true\n    required: true", "enabled: false\n    required: true", "enabled, required canvas"},
		{"id: right_inspector", "id: left_rail", "duplicated"},
		{"placement: right", "placement: left", "unsupported type or placement"},
		{"enabled: false", "enabled: true", "no bottom_panel component"},
		{"type: status\n    placement: bottom\n    enabled: true", "type: status\n    placement: bottom\n    enabled: false", "shared shell"},
	} {
		if _, err := generateWorkspace([]byte(strings.Replace(source, test.old, test.replacement, 1))); err == nil || !strings.Contains(err.Error(), test.diagnostic) {
			t.Errorf("expected %q, got %v", test.diagnostic, err)
		}
	}
}

func TestWorkspaceGeneratesMapProperties(t *testing.T) {
	data, err := os.ReadFile("../smsengine/ui/workspaces/map.yaml")
	if err != nil {
		t.Fatal(err)
	}
	source, err := generateWorkspace(data)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(source), `GridColor: color.NRGBA{R: 125, G: 145, B: 165, A: 85}`) ||
		!strings.Contains(string(source), `DefaultZoom: 4`) ||
		!strings.Contains(string(source), `TilePickerZoom: 3`) {
		t.Fatalf("generated workspace omitted its Map properties:\n%s", source)
	}
	invalidColor := strings.Replace(string(data), `"#7D91A555"`, `"#123456"`, 1)
	if _, err := generateWorkspace([]byte(invalidColor)); err == nil {
		t.Fatal("workspace generator accepted an invalid grid color")
	}
	invalidZoom := strings.Replace(string(data), "default_zoom: 4", "default_zoom: 9", 1)
	if _, err := generateWorkspace([]byte(invalidZoom)); err == nil {
		t.Fatal("workspace generator accepted a zoom outside the supported range")
	}
	invalidPickerZoom := strings.Replace(string(data), "tile_picker_zoom: 3", "tile_picker_zoom: 0", 1)
	if _, err := generateWorkspace([]byte(invalidPickerZoom)); err == nil {
		t.Fatal("workspace generator accepted a tile picker zoom outside the supported range")
	}
	emptyButtonLabel := strings.Replace(string(data), "button_label: Create map", "button_label: ''", 1)
	if _, err := generateWorkspace([]byte(emptyButtonLabel)); err == nil || !strings.Contains(err.Error(), "empty_map") {
		t.Fatalf("expected an empty_map validation error, got %v", err)
	}
}

func TestMapBrushDefinitionsRejectInvalidChoices(t *testing.T) {
	data, err := os.ReadFile("../smsengine/ui/panels/map-inspector.yaml")
	if err != nil {
		t.Fatal(err)
	}
	for _, test := range []struct{ old, replacement, diagnostic string }{
		{`choices: ["0", "1"]`, `choices: ["0"]`, "brush_attributes"},
		{"- id: next\n", "- id: previous\n", "brush_navigation"},
	} {
		invalid := strings.Replace(string(data), test.old, test.replacement, 1)
		if _, err := generatePanel([]byte(invalid)); err == nil || !strings.Contains(err.Error(), test.diagnostic) {
			t.Errorf("expected %q, got %v", test.diagnostic, err)
		}
	}
}

func TestWorkspaceRejectsDuplicateMapRailMode(t *testing.T) {
	data, err := os.ReadFile("../smsengine/ui/workspaces/map.yaml")
	if err != nil {
		t.Fatal(err)
	}
	invalid := strings.Replace(string(data), "  - id: selection\n", "  - id: visual\n", 1)
	if _, err := generateWorkspace([]byte(invalid)); err == nil || !strings.Contains(err.Error(), "tool_rail") {
		t.Fatalf("duplicate rail mode should fail tool_rail validation, got %v", err)
	}
}

func TestMapToolbarGeneratorValidatesAndPreservesControlOrder(t *testing.T) {
	data, err := os.ReadFile("../smsengine/ui/toolbars/map.yaml")
	if err != nil {
		t.Fatal(err)
	}
	source, err := generateMapToolbar(data)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(source), `Title: "Map"`) || !strings.Contains(string(source), `TitleInset: image.Pt(12, 10)`) || !strings.Contains(string(source), `Action: "map.toggle_grid"`) {
		t.Fatalf("Map toolbar definition was not generated:\n%s", source)
	}
	reordered := strings.Replace(string(data), "  - id: undo\n    action: map.undo\n  - id: redo\n    action: map.redo\n  - id: grid\n    action: map.toggle_grid", "  - id: grid\n    action: map.toggle_grid\n  - id: undo\n    action: map.undo\n  - id: redo\n    action: map.redo", 1)
	generated, err := generateMapToolbar([]byte(reordered))
	if err != nil {
		t.Fatal(err)
	}
	if strings.Index(string(generated), `ID: "grid"`) > strings.Index(string(generated), `ID: "undo"`) {
		t.Fatalf("Map toolbar generator did not preserve order:\n%s", generated)
	}
	for _, invalid := range []string{
		strings.Replace(string(data), "action: map.toggle_grid", "action: map.unknown", 1),
		strings.Replace(string(data), "id: redo", "id: undo", 1),
		strings.Replace(string(data), "action: map.redo", "action: map.undo", 1),
		strings.Replace(string(data), "  top: 10", "  top: 65", 1),
		strings.Replace(string(data), "title: Map", "unexpected: true", 1),
	} {
		if _, err := generateMapToolbar([]byte(invalid)); err == nil {
			t.Fatalf("invalid Map toolbar definition was accepted:\n%s", invalid)
		}
	}
}

func TestToolbarAcceptsSeparatorsAndFlexibleSpacers(t *testing.T) {
	data, err := os.ReadFile("../smsengine/ui/emulator-toolbar.yaml")
	if err != nil {
		t.Fatal(err)
	}
	withLayoutItems := strings.Replace(string(data), "      - id: play\n", "      - id: build_divider\n        type: separator\n        width: 2\n      - id: build_spacer\n        type: spacer\n        min_width: 8\n      - id: play\n", 1)
	withLayoutItems = strings.Replace(withLayoutItems, "  - id: actions\n    type: reference\n    ref: core_actions", "  - id: actions\n    type: reference\n    ref: core_actions", 1)
	if _, err := generateToolbar([]byte(withLayoutItems)); err != nil {
		t.Fatalf("valid separator and spacer were rejected: %v", err)
	}
	tooWide := strings.Replace(string(data), "button_width: 76", "button_width: 4096", 1)
	if _, err := generateToolbar([]byte(tooWide)); err == nil {
		t.Fatal("toolbar wider than the minimum supported window was accepted")
	}
}

func TestToolbarResolvesInlineGroupsAndRejectsBrokenReferences(t *testing.T) {
	data, err := os.ReadFile("../smsengine/ui/emulator-toolbar.yaml")
	if err != nil {
		t.Fatal(err)
	}
	inline := strings.Replace(string(data), "  - id: actions\n    type: reference\n    ref: core_actions", "  - id: actions\n    type: group\n    items:\n      - id: nested\n        type: reference\n        ref: core_actions", 1)
	if _, err := generateToolbar([]byte(inline)); err != nil {
		t.Fatalf("inline group with a reference was rejected: %v", err)
	}
	missing := strings.Replace(string(data), "ref: core_actions", "ref: missing_actions", 1)
	if _, err := generateToolbar([]byte(missing)); err == nil {
		t.Fatal("missing toolbar reference was accepted")
	}
	cyclic := strings.Replace(string(data), "\nitems:\n  - id: actions", "\n  - id: loop_a\n    type: group\n    items:\n      - id: to_b\n        type: reference\n        ref: loop_b\n  - id: loop_b\n    type: group\n    items:\n      - id: to_a\n        type: reference\n        ref: loop_a\nitems:\n  - id: actions", 1)
	cyclic = strings.Replace(cyclic, "ref: core_actions", "ref: loop_a", 1)
	if _, err := generateToolbar([]byte(cyclic)); err == nil {
		t.Fatal("cyclic toolbar references were accepted")
	}
}

func TestPanelGeneratorSupportsNestedChildren(t *testing.T) {
	data := []byte(`version: 1
id: map_inspector
type: panel
width:
  minimum: inspector_min_width
  maximum: inspector_max_width
padding: panel_padding
spacing: 4
background: panel
border: subtle
visible: true
bindings:
  - id: show_grid
    kind: value
    value_type: boolean
    access: editable
    path: editor.grid.visible
children:
  - id: display
    type: group
    children:
      - id: title
        type: label
        label: Display
      - id: grid
        type: checkbox
        label: Show grid
        binding: show_grid
  - id: diagnostics
    type: group
    children:
      - id: grid
        type: label
        label: Grid status
`)
	source, err := generatePanel(data)
	if err != nil {
		t.Fatalf("valid nested panel children were rejected: %v", err)
	}
	if !strings.Contains(string(source), `Type: "group"`) || !strings.Contains(string(source), `Label: "Show grid"`) {
		t.Fatalf("nested panel children were not generated: %s", source)
	}
	duplicate := strings.Replace(string(data), "id: grid", "id: title", 1)
	if _, err := generatePanel([]byte(duplicate)); err == nil {
		t.Fatal("duplicate child IDs in a group were accepted")
	}
}

func TestPanelGeneratorKeepsCheckboxGroupTitleWithChildren(t *testing.T) {
	data, err := os.ReadFile("../smsengine/ui/panels/map-inspector.yaml")
	if err != nil {
		t.Fatal(err)
	}
	generated, err := generatePanel(data)
	if err != nil {
		t.Fatalf("checkbox group definition was rejected: %v", err)
	}
	for _, expected := range []string{`Type: "checkbox_group"`, `Label: "Visibility"`, `TitleFontSize: ui.HeadingFontSize`, `TitleBottomMargin: 6`, `ID: "artwork"`} {
		if !strings.Contains(string(generated), expected) {
			t.Fatalf("generated panel omitted %s: %s", expected, generated)
		}
	}
	invalid := strings.Replace(string(data), "id: artwork\n        type: checkbox", "id: artwork\n        type: label", 1)
	if _, err := generatePanel([]byte(invalid)); err == nil {
		t.Fatal("non-checkbox child was accepted in a checkbox group")
	}
	invalidFont := strings.Replace(string(data), "title_font_size: heading", "title_font_size: unknown", 1)
	if _, err := generatePanel([]byte(invalidFont)); err == nil {
		t.Fatal("unknown checkbox group title font token was accepted")
	}
	invalidMargin := strings.Replace(string(data), "title_bottom_margin: 6", "title_bottom_margin: 65", 1)
	if _, err := generatePanel([]byte(invalidMargin)); err == nil {
		t.Fatal("out-of-range checkbox group title margin was accepted")
	}
}

func TestPanelBindingsRejectExpressionsAndMissingReferences(t *testing.T) {
	data, err := os.ReadFile("../smsengine/ui/panels/map-inspector.yaml")
	if err != nil {
		t.Fatal(err)
	}
	expression := strings.Replace(string(data), "room.overlays.artwork", "room.overlays.artwork()", 1)
	if _, err := generatePanel([]byte(expression)); err == nil {
		t.Fatal("binding expression was accepted")
	}
	missing := strings.Replace(string(data), "binding: show_artwork", "binding: missing_binding", 1)
	if _, err := generatePanel([]byte(missing)); err == nil {
		t.Fatal("checkbox with missing binding was accepted")
	}
	readOnly := strings.Replace(string(data), "access: editable", "access: read_only", 1)
	if _, err := generatePanel([]byte(readOnly)); err == nil {
		t.Fatal("checkbox with read-only value binding was accepted")
	}
}

func TestLayoutGeneratorSupportsStackGridSplitAndScrollableRegions(t *testing.T) {
	valid := []string{
		"version: 1\nid: example_body\ntype: stack\naxis: horizontal\ngap: 12\nscrollable: true\nscrollbar_gutter:\n  right: 12\n  bottom: 16\nregions:\n  - id: inspector\n    type: fixed\n    fixed: 294\n  - id: canvas\n    type: flexible\n    minimum: 1\n    maximum: 4096\n",
		"version: 1\nid: inspector_split\ntype: split\naxis: vertical\ngap: 8\nregions:\n  - id: header\n    type: fixed\n    fixed: 48\n    minimum: 32\n  - id: content\n    type: flexible\n    minimum: 64\n",
		"version: 1\nid: asset_grid\ntype: grid\ncolumns: 7\nrows: 9\ngap: 4\nscrollable: true\n",
	}
	for _, data := range valid {
		generated, err := generateLayout([]byte(data))
		if err != nil {
			t.Fatalf("valid layout definition was rejected: %v", err)
		}
		if strings.Contains(data, "scrollable: true") && !strings.Contains(string(generated), "Scrollable: true") {
			t.Fatalf("scrollable setting was not generated: %s", generated)
		}
		if strings.Contains(data, "scrollbar_gutter:") && !strings.Contains(string(generated), "ScrollbarGutter: image.Pt(12, 16)") {
			t.Fatalf("scrollbar gutter was not generated: %s", generated)
		}
	}
}

func TestLayoutGeneratorRejectsInvalidGridAndSplitConstraints(t *testing.T) {
	invalid := []string{
		"version: 1\nid: bad_grid\ntype: grid\ncolumns: 0\nrows: 2\ngap: 0\n",
		"version: 1\nid: bad_split\ntype: split\naxis: horizontal\ngap: 4\nregions:\n  - id: a\n    type: fixed\n    fixed: 20\n  - id: b\n    type: fixed\n    fixed: 30\n",
		"version: 1\nid: bad_stack\ntype: stack\naxis: horizontal\ngap: 4\nregions:\n  - id: a\n    type: flexible\n    minimum: 80\n    maximum: 40\n",
		"version: 1\nid: bad_gutter\ntype: stack\naxis: horizontal\ngap: 4\nscrollbar_gutter:\n  right: 129\n  bottom: 0\nregions:\n  - id: canvas\n    type: flexible\n",
	}
	for _, data := range invalid {
		if _, err := generateLayout([]byte(data)); err == nil {
			t.Fatalf("invalid layout definition was accepted: %s", data)
		}
	}
}

func TestPanelGeneratorValidatesPredicateConditionsAndReadOnlyLabels(t *testing.T) {
	data, err := os.ReadFile("../smsengine/ui/panels/map-inspector.yaml")
	if err != nil {
		t.Fatal(err)
	}
	definition := string(data)
	definition = strings.Replace(definition,
		"    path: room.selection.has_tiles\nchildren:",
		"    path: room.selection.has_tiles\nchildren:", 1)
	definition = strings.Replace(definition,
		"        binding: show_palette",
		"        binding: show_palette\n  - id: test_selected_tile_label\n    type: label\n    label: Selected tile\n    binding: selected_tile\n    visible_when: has_tiles\n    enabled_when: has_tiles\n    selected_when: has_tiles", 1)
	generated, err := generatePanel([]byte(definition))
	if err != nil {
		t.Fatalf("valid predicate conditions and read-only label were rejected: %v", err)
	}
	for _, field := range []string{"VisibleWhen: \"has_tiles\"", "EnabledWhen: \"has_tiles\"", "SelectedWhen: \"has_tiles\""} {
		if !strings.Contains(string(generated), field) {
			t.Fatalf("generated panel omitted %s: %s", field, generated)
		}
	}
	invalid := strings.Replace(definition, "kind: predicate\n    value_type: boolean\n    access: read_only\n    path: room.selection.has_tiles", "kind: value\n    value_type: boolean\n    access: editable\n    path: room.selection.has_tiles", 1)
	if _, err := generatePanel([]byte(invalid)); err == nil {
		t.Fatal("non-predicate condition binding was accepted")
	}
	invalidLabel := strings.Replace(definition, "binding: selected_tile", "binding: show_artwork", 1)
	if _, err := generatePanel([]byte(invalidLabel)); err == nil {
		t.Fatal("editable boolean label binding was accepted")
	}
}

func TestPanelGeneratorValidatesCollectionAndSelectionBindings(t *testing.T) {
	data, err := os.ReadFile("../smsengine/ui/panels/map-inspector.yaml")
	if err != nil {
		t.Fatal(err)
	}
	generated, err := generatePanel(data)
	if err != nil {
		t.Fatalf("collection and selection definition was rejected: %v", err)
	}
	for _, expected := range []string{`Kind: "collection"`, `Options: "tile_options"`, `Kind: "selection"`} {
		if !strings.Contains(string(generated), expected) {
			t.Fatalf("generated panel omitted %s: %s", expected, generated)
		}
	}
	invalidOptions := strings.Replace(string(data), "options: tile_options", "options: has_tiles", 1)
	if _, err := generatePanel([]byte(invalidOptions)); err == nil {
		t.Fatal("selection binding referencing a predicate was accepted")
	}
	invalidAccess := strings.Replace(string(data), "id: active_tile\n    kind: selection\n    value_type: integer\n    access: editable", "id: active_tile\n    kind: selection\n    value_type: integer\n    access: read_only", 1)
	if _, err := generatePanel([]byte(invalidAccess)); err == nil {
		t.Fatal("read-only selection binding was accepted")
	}
}
