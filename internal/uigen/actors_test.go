package main

import (
	"os"
	"strings"
	"testing"
)

func TestActorWorkspaceConfig(t *testing.T) {
	data, err := os.ReadFile("../smsengine/gui/editor/actorview/ui/workspaces/actors.yaml")
	if err != nil {
		t.Fatal(err)
	}
	for _, change := range [][2]string{
		{"action: copy", "action: create"},
		{"action: loop", "action: delete"},
		{"action: hitbox", "action: invalid"},
		{"active_label: Pause", "active_label: ''"},
		{"content: sprite_canvas", "content: entity_canvas"},
		{"component: editor_canvas", "component: unknown"},
		{"label: Snap", "label: ''"},
		{"label: Snap", "label: Snap, typo: true"},
	} {
		bad := strings.Replace(string(data), change[0], change[1], 1)
		if _, err := generateActors([]byte(bad)); err == nil {
			t.Errorf("accepted %v", change)
		}
	}
}
