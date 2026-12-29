package project

import (
	"bytes"
	"errors"
	"os"
	"testing"

	"github.com/marciodojr/mastersystem-design/internal/romkit/tilemap"
)

func TestSaveMapSharedEdits(t *testing.T) {
	p, err := Create(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	cfg, err := p.ReadConfig()
	if err != nil {
		t.Fatal(err)
	}
	g, colors, err := cfg.Graphics()
	if err != nil {
		t.Fatal(err)
	}
	d := MapDraft{ID: "main", Layers: tilemap.NewLayers()}
	if err := d.Apply(&cfg, g, true); err != nil {
		t.Fatal(err)
	}
	if err := p.SaveConfig(cfg); err != nil {
		t.Fatal(err)
	}
	read := func() []byte {
		b, err := os.ReadFile(p.Manifest)
		if err != nil {
			t.Fatal(err)
		}
		return b
	}
	original := read()
	d.Name = "Cinder"
	checkBlocked := func() {
		t.Helper()
		var reason ProjectSaveRequired
		if err := p.SaveMap(d, g, colors, *cfg.ActorLibrary); !errors.As(err, &reason) || !bytes.Equal(original, read()) {
			t.Fatalf("expected a request to save the project and no disk changes, got %v", err)
		}
	}
	g.Tiles[0][0] ^= 1
	checkBlocked()
	g.Tiles[0][0] ^= 1
	colors[0][0] ^= 1
	checkBlocked()
	colors[0][0] ^= 1
	colors[1][0] ^= 1
	d.Layers.Scenery[0][1] = &tilemap.Cell{Palette: 1}
	checkBlocked()
	// The unused palette can remain unsaved.
	d.Layers.Scenery[0][1] = nil
	if err := p.SaveMap(d, g, colors, *cfg.ActorLibrary); err != nil {
		t.Fatal(err)
	}
	saved, err := p.ReadConfig()
	if err != nil {
		t.Fatal(err)
	}
	_, pair, err := saved.Graphics()
	if err != nil || saved.RoomName != "Cinder" || saved.RoomID != "" || pair[1] == colors[1] {
		t.Fatalf("save changed unrelated data or identity: %v", err)
	}
}
