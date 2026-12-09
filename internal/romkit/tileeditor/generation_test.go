package tileeditor

import (
	"path/filepath"
	"reflect"
	"testing"

	"github.com/marciodojr/mastersystem-design/internal/romkit/tile"
)

func TestUseTerrainCandidateKeepsOriginalAndLayout(t *testing.T) {
	dir := t.TempDir()
	original := tile.NewProject()
	path := filepath.Join(dir, "original.json")
	if err := original.Save(path); err != nil {
		t.Fatal(err)
	}
	editor := editor{
		project: original, projectPath: path, terrainDir: filepath.Join(dir, "terrain"),
		dirty: true, defaultExport: true,
	}
	editor.openGeneration()
	if !editor.generation.open || len(editor.generation.candidates) != terrainCount {
		t.Fatal("expected an open terrain batch")
	}
	editor.useTerrainCandidate()
	if editor.projectPath != path || !editor.generation.open || !editor.dirty {
		t.Fatal("opening a candidate should preserve unsaved edits")
	}
	editor.dirty = false
	editor.generateVisual(2, 1, 2, 42)
	editor.generation.selected = 5
	editor.useTerrainCandidate()
	if editor.projectPath == path || !editor.showRoom || editor.generation.open {
		t.Fatal("expected a separate project opened in Room view")
	}
	if editor.selectedTile != 5 || editor.previewLayout[2][3] != 5 {
		t.Fatal("expected the generated pickup to be selected and placed in the room")
	}
	if editor.exportDir != filepath.Dir(editor.projectPath) {
		t.Fatal("default exports should follow the candidate project")
	}
	saved, err := tile.Load(editor.projectPath)
	if err != nil || !reflect.DeepEqual(saved, editor.project) {
		t.Fatalf("candidate was not saved: %v", err)
	}
	layout, err := loadPreviewLayout(editor.projectPath + ".layout.json")
	if err != nil || !reflect.DeepEqual(layout, editor.previewLayout) {
		t.Fatalf("candidate layout was not saved: %v", err)
	}
	editor.project.Tiles[0][0] = 0
	if editor.project.Tiles[0][0] == editor.generation.candidates[5].Tiles[0][0] {
		t.Fatal("editing the new project changed the candidate")
	}
	unchanged, err := tile.Load(path)
	if err != nil || !reflect.DeepEqual(unchanged, original) {
		t.Fatalf("opening a candidate changed the original project: %v", err)
	}
}

func TestObjectBatchKeepsPreviewRoomAcrossSeeds(t *testing.T) {
	editor := editor{}
	editor.openGeneration()
	for _, role := range []int{1, 2, 3} {
		if !editor.generateVisual(role, 0, 2, 42) {
			t.Fatal(editor.status)
		}
		before := editor.generation.candidates
		layout := editor.generation.layout
		if !editor.generateVisual(role, 0, 2, 43) {
			t.Fatal(editor.status)
		}
		after := editor.generation.candidates
		if reflect.DeepEqual(before, after) {
			t.Fatalf("reroll did not change the %s candidates", visualRoles[role])
		}
		if !reflect.DeepEqual(layout, editor.generation.layout) {
			t.Fatalf("reroll moved %s tiles in the room", visualRoles[role])
		}
		for index, project := range after {
			objectSlot := len(project.Tiles) - 1
			if !reflect.DeepEqual(before[index].Tiles[:objectSlot], project.Tiles[:objectSlot]) ||
				!reflect.DeepEqual(before[index].Palette[:7], project.Palette[:7]) {
				t.Fatalf("reroll changed the room backdrop for %s", visualRoles[role])
			}
		}
	}
}
