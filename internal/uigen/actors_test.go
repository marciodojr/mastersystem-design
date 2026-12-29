package main

import (
	"strings"
	"testing"
)

func TestActorWorkspaceConfig(t *testing.T) {
	data, err := compilerInput("actors")
	if err != nil {
		t.Fatal(err)
	}
	for _, change := range [][2]string{
		{"action: copy", "action: create"},
		{"icon: Duplicate", "icon: ''"},
		{"mode_hint: Assemble sprite parts", "mode_hint: ''"},
		{"empty_library: No sprites yet", "empty_library: ''"},
		{"no_matches: No matching animations · Clear search", "no_matches: No animations yet"},
		{"group_search: Find group", "group_search: ''"},
		{"group_search: Find group", "tile_search: Find tile"},
		{"action: groups", "action: invalid"},
		{"action: template", "action: unknown"},
		{"action: make_set", "action: invalid"},
		{"action: event_name", "action: binding"},
		{"action: generate", "action: invalid"},
		{"icon: ChevronDown", "icon: ''"},
		{"action: sets", "action: templates"},
		{"hint: \"Show each hardware sprite boundary\"", "hint: ''"},
		{"action: duration", "action: replace_frame"},
		{"action: loop", "action: delete"},
		{"action: save_entity", "action: save_sprite"},
		{"action: width", "action: height"},
		{"icon: Eye", "icon: ''"},
		{"group_search: Find sprite or animation", "group_search: ''"},
		{"action: hitbox", "action: invalid"},
		{"action: close_timeline", "action: invalid"},
		{"icon: Close", "icon: ''"},
		{"icon: First", "icon: ''"},
		{"active_icon: Pause", "active_icon: ''"},
		{"hint: Cycle preview speed", "hint: ''"},
		{"active_label: Pause", "active_label: ''"},
		{"content: sprite_canvas", "content: entity_canvas"},
		{"component: editor_canvas", "component: unknown"},
		{"label: Snap", "label: ''"},
		{"icon: TileSelection", "icon: ''"},
		{"icon: Magnet", "icon: ''"},
		{"action: move_pose", "action: set_origin"},
		{"action: save_sprite", "action: save_all"},
		{"icon: Save", "icon: ''"},
		{"sections: [Sprite details]", "sections: [Placement, Sprite details]"},
		{"label: Snap", "label: Snap, typo: true"},
	} {
		bad := strings.Replace(string(data), change[0], change[1], 1)
		if _, err := generateActors([]byte(bad)); err == nil {
			t.Errorf("accepted %v", change)
		}
	}
}
