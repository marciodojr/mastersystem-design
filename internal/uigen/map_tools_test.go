package main

import (
	"os"
	"strings"
	"testing"

	"gopkg.in/yaml.v3"
)

func TestMapToolInspectorBindings(t *testing.T) {
	data, err := os.ReadFile("../smsengine/gui/editor/maps/ui/panels/map-inspector.yaml")
	if err != nil {
		t.Fatal(err)
	}
	for _, change := range [][2]string{
		{"id: paste,", "id: cut,"},
		{"icon: inspect", "icon: unknown"},
		{"height: 64", "height: 60"},
		{"selection_label: Scenery", "selection_label: ''"},
		{"binding: entity_search_query", "binding: tile_search_query"},
		{"id: budget", "id: instance"},
		{"id: solid,", "id: hazard,"},
	} {
		if _, err := generatePanel([]byte(strings.Replace(string(data), change[0], change[1], 1))); err == nil {
			t.Errorf("unexpectedly accepted %q", change)
		}
	}
	reordered := strings.Replace(string(data), "label: Place, icon: place", "label: Insert, icon: paint", 1)
	generated, err := generatePanel([]byte(reordered))
	if err != nil || !strings.Contains(string(generated), "Insert") {
		t.Fatalf("lost customized action: %v", err)
	}
}

func TestBrushAllowsCollapsedDefault(t *testing.T) {
	data, err := os.ReadFile("../smsengine/gui/editor/maps/ui/panels/map-inspector.yaml")
	if err != nil {
		t.Fatal(err)
	}
	changed := strings.Replace(string(data), "label: Brush\n    collapsed: false", "label: Brush\n    collapsed: true", 1)
	source, err := generatePanel([]byte(changed))
	if err != nil || !strings.Contains(string(source), `ID: "brush", Label: "Brush", Collapsed: true`) {
		t.Fatalf("collapsed Brush default was lost: %v", err)
	}
}

func TestMapInspectorRequiresSections(t *testing.T) {
	data, err := os.ReadFile("../smsengine/gui/editor/maps/ui/panels/map-inspector.yaml")
	if err != nil {
		t.Fatal(err)
	}
	var config map[string]any
	if err := yaml.Unmarshal(data, &config); err != nil {
		t.Fatal(err)
	}
	sections := config["sections"].([]any)
	for _, tc := range []struct {
		name     string
		sections []any
	}{
		{"missing", nil}, {"empty", []any{}}, {"incomplete", sections[1:]},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if tc.sections == nil {
				delete(config, "sections")
			} else {
				config["sections"] = tc.sections
			}
			input, err := yaml.Marshal(config)
			if err != nil {
				t.Fatal(err)
			}
			if _, err = generatePanel(input); err == nil || !strings.Contains(err.Error(), "Map inspector sections") {
				t.Fatalf("expected sections diagnostic, got %v", err)
			}
		})
	}
}
