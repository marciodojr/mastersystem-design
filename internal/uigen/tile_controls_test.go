package main

import (
	"testing"

	"gopkg.in/yaml.v3"
)

func TestTileControlSchema(t *testing.T) {
	data, err := compilerInput("tile-controls")
	if err != nil {
		t.Fatal(err)
	}
	for name, mutate := range map[string]func(map[string]any){
		"duplicate": func(c map[string]any) { items := c["groups"].(map[string]any)["history"].([]any); items[0] = items[1] },
		"missing":   func(c map[string]any) { delete(c["groups"].(map[string]any), "views") },
		"unregistered import action": func(c map[string]any) {
			c["groups"].(map[string]any)["importer"].([]any)[0].(map[string]any)["id"] = "unknown"
		},
		"missing replacement prompt": func(c map[string]any) { delete(c["dialogs"].(map[string]any), "replace_import") },
		"invalid format":             func(c map[string]any) { c["toolbar"].(map[string]any)["format"] = "unknown" },
		"unknown key":                func(c map[string]any) { c["extra"] = true },
		"blank label":                func(c map[string]any) { c["labels"].(map[string]any)["swap"] = " " },
		"standalone controls":        func(c map[string]any) { c["groups"].(map[string]any)["project"] = []any{} },
		"unknown icon": func(c map[string]any) {
			c["groups"].(map[string]any)["history"].([]any)[0].(map[string]any)["icon"] = "invalid"
		},
	} {
		t.Run(name, func(t *testing.T) {
			var doc map[string]any
			if err := yaml.Unmarshal(data, &doc); err != nil {
				t.Fatal(err)
			}
			mutate(doc)
			input, err := yaml.Marshal(doc)
			if err != nil {
				t.Fatal(err)
			}
			if _, err := generateTileControls(input); err == nil {
				t.Fatal("invalid config accepted")
			}
		})
	}
}
