package project

import (
	"os"
	"reflect"
	"slices"
	"strings"
	"testing"

	"github.com/marciodojr/mastersystem-design/internal/romkit/actor"
)

func TestSaveSpriteKeepsDiskAssets(t *testing.T) {
	p, err := Create(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	cfg, err := p.ReadConfig()
	if err != nil {
		t.Fatal(err)
	}
	g, _, err := cfg.Graphics()
	if err != nil {
		t.Fatal(err)
	}
	// Start without an actor library. Unrelated tile edits can stay pending.
	cfg.ActorLibrary = nil
	if err := p.SaveConfig(cfg); err != nil {
		t.Fatal(err)
	}
	g = g.Clone()
	g.Tiles = append(g.Tiles, g.Tiles[0])
	g.Tiles[len(g.Tiles)-1][0] ^= 1
	pose := actor.Sprite{ID: "hero", Name: "Hero", Parts: []actor.Part{{Tile: 0}}}
	sprites := []actor.Sprite{pose, {ID: "other", Name: "Other", Parts: []actor.Part{{Tile: len(g.Tiles) - 1}}}}
	saved, err := p.SaveSprite(sprites, 0, g)
	if err != nil {
		t.Fatal(err)
	}
	want := actor.Library{Sprites: []actor.Sprite{pose}}
	cfg.ActorLibrary = &want
	disk, err := p.ReadConfig()
	if err != nil || !reflect.DeepEqual(cfg, disk) || !reflect.DeepEqual(saved, want) {
		t.Fatal("saved more than the active pose", err)
	}
	before, err := os.ReadFile(p.Manifest)
	if err != nil {
		t.Fatal(err)
	}
	for _, i := range []int{-1, len(sprites), 1, 0} {
		if i == 0 {
			g.Tiles[0][0] ^= 1
		}
		_, err := p.SaveSprite(sprites, i, g)
		if err == nil || i >= 0 && i < len(sprites) && !strings.Contains(err.Error(), "unsaved artwork") {
			t.Fatalf("index %d: expected a save refusal, got %v", i, err)
		}
	}
	after, err := os.ReadFile(p.Manifest)
	if err != nil || !slices.Equal(before, after) {
		t.Fatal("failed save changed the manifest")
	}
}
