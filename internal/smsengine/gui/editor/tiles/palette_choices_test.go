package tiles

import (
	"encoding/json"
	"image"
	"reflect"
	"testing"

	"github.com/marciodojr/mastersystem-design/internal/romkit/assetlibrary"
	"github.com/marciodojr/mastersystem-design/internal/romkit/tile"
)

func TestSetPreviewPair(t *testing.T) {
	lib := assetlibrary.Library{Dir: t.TempDir()}
	project := tile.NewProject()
	if err := project.CreateSet("Second"); err != nil {
		t.Fatal(err)
	}
	a, b := tile.NewProject(), tile.NewProject()
	a.Palette[3], b.Palette[3] = 9, 42
	a.Palette[4], b.Palette[4] = 9, 42
	for name, art := range map[string]tile.Project{"Autumn": a, "Winter": b} {
		if err := lib.PublishPalette(name, art.Palette); err != nil {
			t.Fatal(err)
		}
	}
	v, err := NewEmbedded(project, nil, lib.Dir, nil)
	if err != nil {
		t.Fatal(err)
	}
	defer v.Dispose()
	choices := v.colors.previews.ids
	if len(choices) != 3 {
		t.Fatal(choices)
	}
	initial := v.CaptureHistory()
	v.assignPreview(0, choices[1])
	v.assignPreview(1, choices[2])
	assigned := v.CaptureHistory()
	if !v.dirty || v.palette() != a.Palette || v.bank(true) != b.Palette || v.previewBank(1, false) != project.Palette {
		t.Fatal("preview selection leaked across sets")
	}
	v.RestoreHistory(initial)
	if v.previewIDs() != [2]string{} {
		t.Fatal("undo left assignments")
	}
	v.RestoreHistory(assigned)
	v.MarkSaved()
	rev := v.EditRevision()
	v.colors.bank = true
	v.setColor(12)
	if v.dirty || v.EditRevision() != rev || !reflect.DeepEqual(v.project, assigned.Project) {
		t.Fatal("switching preview or editing read-only color mutated project")
	}
	for i := range 2 {
		v.selectedColor = byte(3 + i)
		before := v.project.Tiles[0]
		v.colors.bank = i == 1
		if v.project.Tiles[0] != before {
			t.Fatal("toggle changed indices")
		}
		v.startStroke(image.Pt(i, 0), false)
		v.gesture.Release()
	}
	v.chooseSet(v.project.SetForSlot(1).ID)
	v.assignPreview(1, choices[1])
	saved, layout := v.Snapshot()
	data, err := json.Marshal(saved.Catalog)
	if err != nil {
		t.Fatal(err)
	}
	saved.Catalog = nil
	if err := json.Unmarshal(data, &saved.Catalog); err != nil {
		t.Fatal(err)
	}
	if saved.Tiles[0] != (tile.Tile{3, 4}) || saved.Palette != project.Palette {
		t.Fatal("painting stored more than indices")
	}
	reopened, err := NewEmbedded(saved, layout, lib.Dir, nil)
	if err != nil {
		t.Fatal(err)
	}
	defer reopened.Dispose()
	if reopened.colors.bank || reopened.palette() != a.Palette || reopened.bank(true) != b.Palette {
		t.Fatal("did not restore preview pair independently of session")
	}
	reopened.chooseSet(reopened.project.SetForSlot(1).ID)

	if reopened.bank(false) != project.Palette || reopened.bank(true) != a.Palette {
		t.Fatal("partial assignment")
	}
	reopened.chooseSet(reopened.project.SetForSlot(0).ID)
	reopened.tileSets.Dir = t.TempDir()
	reopened.refreshPreviews()
	if reopened.palette() != project.Palette || reopened.colors.previews.label(reopened.previewIDs()[0]) != "Missing" {
		t.Fatal("missing fallback")
	}
	reopened.assignPreview(0, "")
	if reopened.previewIDs() != [2]string{"", choices[2]} {
		t.Fatal("clearing preview affected sibling")
	}
}
