package tiles

import (
	"reflect"
	"testing"

	"github.com/marciodojr/mastersystem-design/internal/romkit/tile"
)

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

func TestEmbeddedCandidateAddsTilesWhileDirty(t *testing.T) {
	original := tile.NewProject()
	original.Tiles[0][0] = 1
	editor := editor{project: original, dirty: true}
	editor.openGeneration()

	panel := &editor.generation
	candidate := panel.candidates[panel.selected]
	layout := panel.layout
	savedPattern := original.Tiles[0]
	editor.useTerrainCandidate()
	if editor.sheet == nil || editor.activeSet().Name != "Generated" || len(editor.sheet.layout.Cells) != len(candidate.Tiles) || len(editor.project.Catalog.Sheets) != 2 {
		t.Fatal("generated patterns must have their own sheet")
	}

	if editor.generation.open || !editor.dirty || editor.selectedTile != 1 {
		t.Fatal("adding the candidate did not leave the new tile selected in the unsaved workspace")
	}
	if editor.project.Tiles[0] != savedPattern || editor.project.Palette[1] != original.Palette[1] {
		t.Fatal("adding the candidate changed existing tile artwork")
	}
	if len(editor.project.Tiles) != len(candidate.Tiles)+1 {
		t.Fatal("candidate tiles were not appended")
	}
	for row, cells := range layout {
		for column, index := range cells {
			if editor.previewLayout[row][column] != index+1 {
				t.Fatal("candidate preview did not follow the appended tiles")
			}
		}
	}
	for index, pattern := range candidate.Tiles {
		for pixel, color := range pattern {
			if editor.project.Palette[editor.project.Tiles[index+1][pixel]] != candidate.Palette[color] {
				t.Fatal("candidate color changed despite having free palette entries")
			}
		}
	}
}
