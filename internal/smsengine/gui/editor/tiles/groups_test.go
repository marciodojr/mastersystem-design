package tiles

import (
	"github.com/marciodojr/mastersystem-design/internal/frontend/interaction"
	"github.com/marciodojr/mastersystem-design/internal/romkit/tile"
	"image"
	"reflect"
	"testing"
)

func TestGroupFillAndBounds(t *testing.T) {
	p := tile.NewProject()
	p.EnsureCatalog()
	p.Tiles[0][1] = 3
	s := tile.Sheet{Set: 1, Columns: 2, Rows: 1, Cells: []tile.SheetCell{{TileID: 1}, {TileID: 1, Transform: tile.FlipHorizontal}}}
	s.Groups = []tile.SheetGroup{{ID: 1, Name: "Left", Width: 1, Height: 1}, {ID: 2, Name: "Right", X: 1, Width: 1, Height: 1}}
	p.Catalog.Sheets = []tile.Sheet{s}
	v, err := NewEmbedded(p, nil, t.TempDir(), nil)
	if err != nil {
		t.Fatal(err)
	}
	defer v.Dispose()
	v.RevealImportedSet(1)
	initial := v.CaptureHistory()
	v.selectedColor = 7
	for _, size := range []int{2, 8} {
		v.art.selection = image.Rect(0, 0, size, size)
		v.applyPixels("fill")
		after := v.CaptureHistory()
		if v.confirmDialog.Open || v.sheet.pixels[1] != tile.FlipHorizontal.Apply(p.Tiles[0]) {
			t.Fatal("fill leaked across shared pattern")
		}
		for i, ink := range v.sheet.pixels[0] {
			want := p.Tiles[0][i]
			if i%8 < size && i/8 < size {
				want = 7
			}
			if ink != want {
				t.Fatal(i, ink, want)
			}
		}
		v.RestoreHistory(initial)
		if !reflect.DeepEqual(v.project, initial.Project) {
			t.Fatal("undo")
		}
		v.RestoreHistory(after)
		if !reflect.DeepEqual(v.project, after.Project) {
			t.Fatal("redo")
		}
		v.RestoreHistory(initial)
	}
	v.art.selection = image.Rect(0, 0, 8, 8)
	v.groupAction("frame", 0)
	if v.confirmDialog.Open || !reflect.DeepEqual(v.project, initial.Project) {
		t.Fatal("crop dropped group")
	}
	v.groupAction("removeGroup", 1)
	v.Events = interaction.Input{Keys: []string{"Enter"}}
	v.UpdateAt(-1, -1)
	v.groupAction("frame", 0)
	v.Events = interaction.Input{Keys: []string{"Escape"}}
	v.UpdateAt(-1, -1)
	if v.sheet.layout.Columns != 2 {
		t.Fatal("cancel changed bounds")
	}
	v.groupAction("frame", 0)
	v.Events = interaction.Input{Keys: []string{"Enter"}}
	v.UpdateAt(-1, -1)
	if v.sheet.layout.Columns != 1 || len(v.sheet.layout.Groups) != 1 {
		t.Fatal(v.sheet.layout)
	}
}

func TestSheetGrowthHistory(t *testing.T) {
	p := tile.NewProject()
	id, err := p.SizeSheet(0, "Sketch", 1, 1, 0)
	if err != nil {
		t.Fatal(err)
	}
	v, err := NewEmbedded(p, nil, t.TempDir(), nil)
	if err != nil {
		t.Fatal(err)
	}
	defer v.Dispose()
	v.RevealImportedSet(id)
	v.tool = "pencil"
	v.selectedColor = 1
	v.startStroke(image.Pt(0, 0), false)
	v.gesture.Release()
	originalID := v.sheet.layout.Cells[0].TileID
	before := v.CaptureHistory()
	v.startStroke(image.Pt(-16, -8), false)
	v.gesture.Release()
	after := v.CaptureHistory()
	if v.sheet.layout.Columns != 3 || v.sheet.layout.Rows != 2 {
		t.Fatal("growth", v.sheet.layout)
	}
	v.RestoreHistory(before)
	if len(v.sheet.pixels) != 1 || v.sheet.pixels[0][0] != 1 {
		t.Fatal("undo growth")
	}
	v.RestoreHistory(after)
	if len(v.sheet.pixels) != 6 || v.sheet.pixels[5][0] != 1 || v.sheet.pixels[0][0] != 1 {
		t.Fatal("redo growth")
	}
	checkBorder := func(stage string, ink byte) {
		t.Helper()
		sheet := v.sheet.layout
		if sheet.Columns != 3 || sheet.Rows != 2 || len(sheet.Cells) != 6 || sheet.Cells[5].TileID != originalID || sheet.Padding != 0 {
			t.Fatalf("%s: changed sheet bounds or original tile ID: %+v", stage, sheet)
		}
		if v.sheet.pixels[0] != (tile.Tile{ink}) || v.sheet.pixels[5] != (tile.Tile{1}) {
			t.Fatalf("%s: unexpected corner pixels", stage)
		}
		if got := v.sheetTitleHint("Sketch"); got != "Save includes all 6 tiles, even blank ones · Sketch" {
			t.Fatalf("%s: %s", stage, got)
		}
	}
	v.tool = "erase"
	v.startStroke(image.Pt(0, 0), false)
	v.gesture.Release()
	checkBorder("erase", 0)
	erased := v.CaptureHistory()
	v.RestoreHistory(after)
	checkBorder("undo erase", 1)
	v.RestoreHistory(erased)
	checkBorder("redo erase", 0)
}
