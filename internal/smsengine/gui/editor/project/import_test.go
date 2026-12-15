package project

import (
	"bytes"
	"encoding/json"
	"image"
	"image/png"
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
