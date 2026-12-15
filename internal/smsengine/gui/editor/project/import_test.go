package project

import (
	"bytes"
	"encoding/json"
	"image"
	"image/color"
	"image/png"
	"path/filepath"
	"reflect"
	"testing"

	"github.com/marciodojr/mastersystem-design/internal/romkit/artwork"
	"github.com/marciodojr/mastersystem-design/internal/romkit/rombuild"
)

func TestArtworkReview(t *testing.T) {
	cfg, err := rombuild.ReadProject("../../../../../romkit/examples/gopickuproom/smsengine.json")
	if err != nil {
		t.Fatal(err)
	}
	before, err := json.Marshal(cfg)
	if err != nil {
		t.Fatal(err)
	}
	img := image.NewGray(image.Rect(0, 0, 8, 8))
	img.Pix[0] = 255
	var source bytes.Buffer
	if err := png.Encode(&source, img); err != nil {
		t.Fatal(err)
	}
	req := ArtworkImport{Recipe: artwork.Recipe{Name: "Corner", Columns: 1, Rows: 1, Slot: 1}, Layer: "base"}
	r, err := ReviewArtwork(cfg, source.Bytes(), req)
	if err != nil {
		t.Fatal(err)
	}
	if r.Result.Recipe.Palette != r.Palettes[1] || len(r.Plan.Changes) != 1 {
		t.Fatal("preview did not use the selected palette and placement")
	}
	// Room layers use editable slots. Plans use stable IDs.
	cell := r.Layers.Visual[0][0]
	if r.Graphics.Catalog.Slots[cell.Tile].ID != r.Plan.Changes[0].After.TileID || cell.Palette != 1 {
		t.Fatal("room preview disagrees with the planned cell")
	}
	fresh, err := ReviewArtwork(cfg, source.Bytes(), req)
	if err != nil || !r.Matches(fresh) {
		t.Fatal("identical review rejected", err)
	}
	img.Pix[0] = 254 // Same SMS color, different source bytes.
	var changed bytes.Buffer
	if err := png.Encode(&changed, img); err != nil {
		t.Fatal(err)
	}
	updated, err := ReviewArtwork(cfg, changed.Bytes(), req)
	if err != nil || !bytes.Equal(r.Grid.Pix, updated.Grid.Pix) || r.Matches(updated) {
		t.Fatal("an identical preview must not hide a source change", err)
	}
	req.X++
	moved, err := ReviewArtwork(cfg, source.Bytes(), req)
	if err != nil || r.Matches(moved) {
		t.Fatal("placement change escaped revalidation", err)
	}
	req.X = -1
	rejected, err := ReviewArtwork(cfg, source.Bytes(), req)
	if err == nil || rejected == nil || rejected.Plan.SetID != 0 || r.Matches(rejected) || rejected.Grid == nil {
		t.Fatal("bad placement should keep the editable grid without a commit", err)
	}
	original, err := cfg.RoomLayers()
	if err != nil || !reflect.DeepEqual(original, rejected.Layers) {
		t.Fatal("bad placement changed the preview room", err)
	}
	req.Layer = ""
	if repeat, err := ReviewArtwork(r.Plan.Manifest, source.Bytes(), req); err == nil || repeat == nil || repeat.Plan.SetID != 0 {
		t.Fatal("repeated set-only import must not record an empty edit")
	}
	if invalid, err := ReviewArtwork(cfg, []byte("invalid"), req); err == nil || invalid != nil {
		t.Fatal("broken input yielded a review")
	}
	req.Recipe.Corrections = []artwork.Correction{{Pixel: artwork.Pixel{Index: 2}, Scope: "local"}}
	corrected, err := ReviewArtwork(cfg, source.Bytes(), req)
	if err != nil {
		t.Fatal(err)
	}
	req.Recipe.Corrections[0].Index = 3
	if corrected.Result.Recipe.Corrections[0].Index != 2 {
		t.Fatal("review still shares the draft's corrections")
	}
	req.Room = len(cfg.Rooms) + 1
	if invalid, err := ReviewArtwork(cfg, source.Bytes(), req); err == nil || invalid != nil {
		t.Fatal("unknown room yielded a review")
	}
	req.Room, req.Recipe.Slot = 0, 2
	if invalid, err := ReviewArtwork(cfg, source.Bytes(), req); err == nil || invalid != nil {
		t.Fatal("unknown palette yielded a review")
	}
	after, err := json.Marshal(cfg)
	if err != nil || !bytes.Equal(before, after) {
		t.Fatal("review modified the live project", err)
	}
}

func TestBackdropSheetRoundTrip(t *testing.T) {
	cfg, err := rombuild.ReadProject("../../../../../romkit/examples/gopickuproom/smsengine.json")
	if err != nil {
		t.Fatal(err)
	}
	img := image.NewNRGBA(image.Rect(0, 0, 9, 9))
	for y := 1; y <= 4; y++ {
		for x := 1; x <= 5; x++ {
			img.Set(x, y, color.White)
		}
	}
	img.Set(8, 8, color.White)
	var source bytes.Buffer
	if err := png.Encode(&source, img); err != nil {
		t.Fatal(err)
	}
	for slot := range byte(2) {
		t.Run([]string{"primary", "alternate"}[slot], func(t *testing.T) {
			bg := byte(4)
			req := ArtworkImport{Recipe: artwork.Recipe{
				Name: "mark", Native: true, Columns: 2, Rows: 2, Slot: slot, Background: &bg, Optimize: true,
				Corrections: []artwork.Correction{{Pixel: artwork.Pixel{X: 2, Y: 2, Index: 11}, Scope: "local"}},
			}}
			r, err := ReviewArtwork(cfg, source.Bytes(), req)
			if err != nil {
				t.Fatal(err)
			}
			root := t.TempDir()
			project := Project{Root: root, Manifest: filepath.Join(root, ManifestName)}
			if err := project.SaveConfig(r.Plan.Manifest); err != nil {
				t.Fatal(err)
			}
			saved, err := project.ReadConfig()
			if err != nil {
				t.Fatal(err)
			}
			graphics, _, err := saved.Graphics()
			if err != nil {
				t.Fatal(err)
			}
			sheet, ok := graphics.SheetFor(r.Plan.SetID)
			if !ok || sheet.Columns != 2 || sheet.Rows != 2 || len(sheet.Cells) != 4 {
				t.Fatal("missing saved 2 × 2 sheet")
			}
			for i, c := range sheet.Cells {
				if c.Palette != slot {
					t.Fatalf("cell %d uses palette %d, want %d", i, c.Palette, slot)
				}
			}
			cells, err := graphics.SheetPixels(sheet.Set)
			if err != nil {
				t.Fatal(err)
			}
			for y := range 16 {
				for x := range 16 {
					want := byte(4)
					switch {
					case x == 2 && y == 2:
						want = 11
					case (x >= 1 && x <= 5 && y >= 1 && y <= 4) || (x == 8 && y == 8):
						want = 1
					}
					if got := cells[y/8*2+x/8][y%8*8+x%8]; got != want {
						t.Fatalf("saved pixel (%d,%d) = %d, want %d", x, y, got, want)
					}
				}
			}
		})
	}
}
