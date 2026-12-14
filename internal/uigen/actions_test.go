package main

import (
	"strings"
	"testing"
)

func generateToolbar(data []byte) ([]byte, error) {
	return new(themeYAML).generateToolbar(data)
}

func TestToolbarValidatesAllActionsAndParameters(t *testing.T) {
	const base = `version: 1
id: emulator_actions
type: toolbar
orientation: horizontal
alignment: center
format: icon_only
components:
  - id: core
    type: group
    items:
      - {id: build, type: button, label: Build, icon: Build, variant: primary, action: project.build}
      - {id: play, type: button, label: Play, icon: Play, variant: secondary, action: emulator.play, parameters: {reset: false}}
      - {id: run, type: button, label: Run, icon: Play, variant: primary, action: project.build_and_play}
      - {id: restart, type: button, label: Restart, icon: Restart, variant: secondary, action: emulator.restart}
items:
  - {id: controls, type: reference, ref: core}
`
	vertical := []byte(strings.Replace(base, "orientation: horizontal", "orientation: vertical", 1))
	compiled, err := generateToolbar(vertical)
	if err != nil || !strings.Contains(string(compiled), "ui.ToolbarVertical") {
		t.Fatalf("vertical toolbar: %v", err)
	}
	if _, err := generateToolbar([]byte(strings.Replace(string(vertical), "alignment: center", "spacing: 64\nalignment: center", 1))); err == nil {
		t.Fatal("oversized vertical toolbar accepted")
	}
	source, err := generateToolbar([]byte(strings.Replace(base, "reset: false", "reset: true", 1)))
	if err != nil || !strings.Contains(string(source), "Reset: true") {
		t.Fatalf("Play reset: %s %v", source, err)
	}
	for _, tc := range []struct{ from, to, diagnostic string }{
		{"orientation: horizontal", "orientation: diagonal", "layout"},
		{"reset: false", "reset: invalid", "bool"},
		{"reset: false", "missing: false", "missing"},
		{"{reset: false}", "{}", "parameters.reset"},
		{"action: project.build}", "action: project.build, parameters: {reset: false}}", "build"},
		{"action: emulator.restart", "action: project.build", "repeats action"},
		{"components:\n", "components:\n  - id: unused\n    type: group\n    items:\n      - {id: invalid, type: button, label: Play, icon: Play, variant: primary, action: missing}\n", "unused/invalid"},
	} {
		_, err := generateToolbar([]byte(strings.Replace(base, tc.from, tc.to, 1)))
		if err == nil || !strings.Contains(err.Error(), tc.diagnostic) {
			t.Errorf("expected %q for %s, got %v", tc.diagnostic, tc.to, err)
		}
	}
}
