package project

import (
	"bytes"
	"errors"
	"os"
	"path/filepath"
	"reflect"
	"testing"

	"github.com/marciodojr/mastersystem-design/internal/romkit/actor"
)

func TestSaveEntityDependencies(t *testing.T) {
	root := t.TempDir()
	if err := os.CopyFS(root, os.DirFS(filepath.Join("../../../../../romkit/examples", "gopickuproom"))); err != nil {
		t.Fatal(err)
	}
	p, err := Open(root)
	if err != nil {
		t.Fatal(err)
	}
	cfg, err := p.ReadConfig()
	if err != nil {
		t.Fatal(err)
	}
	g, pair, err := cfg.Graphics()
	if err != nil {
		t.Fatal(err)
	}
	live := cfg.ActorLibrary
	read := func() []byte {
		b, err := os.ReadFile(p.Manifest)
		if err != nil {
			t.Fatal(err)
		}
		return b
	}
	base := read()
	blocked := func(index int) {
		t.Helper()
		_, err := p.SaveEntity(*live, index, g, pair)
		var required ProjectSaveRequired
		if !errors.As(err, &required) || !bytes.Equal(read(), base) {
			t.Fatalf("expected a whole-project save request without writing anything, got %v", err)
		}
	}
	// A placement still on disk can require a definition's original kind.
	player := &live.Entities[0]
	player.Kind, player.Pickup = actor.Pickup, &actor.Collection{Effect: actor.Coin, Value: 1}
	blocked(0)
	player.Kind, player.Pickup = actor.Player, nil
	spin := &live.Entities[3]
	spin.Name = "Turn"
	frames := live.Animations[0].Frames
	frames[0].Ticks++
	blocked(3)
	frames[0].Ticks--
	edge, ok := live.Sprite(frames[1].Sprite)
	if !ok {
		t.Fatal("missing second pose")
	}
	edge.Parts[0].X++
	blocked(3)
	edge.Parts[0].X--
	tile := edge.Parts[0].Tile
	g.Tiles[tile][0] ^= 1
	blocked(3)
	g.Tiles[tile][0] ^= 1
	pair[1][4] ^= 1
	blocked(3)
	pair[1][4] ^= 1
	// Unrelated edits are not silently included.
	player.Name = "Pilot"
	pair[0][4] ^= 1
	spin.Pickup.Value = 42
	saved, err := p.SaveEntity(*live, 3, g, pair)
	if err != nil {
		t.Fatal(err)
	}
	spin.Pickup.Value = 100
	disk, err := p.ReadConfig()
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(saved, *disk.ActorLibrary) || saved.Entities[0].Name == "Pilot" || saved.Entities[3].Name != "Turn" || saved.Entities[3].Pickup.Value != 42 {
		t.Fatal("wrong save scope or shared pickup pointer")
	}
	_, diskPair, err := disk.Graphics()
	if err != nil || diskPair[0] == pair[0] {
		t.Fatal("unrelated palette saved", err)
	}

	// Removing artwork locally must not invalidate unrelated sprites on disk.
	player.Sprite, player.Animation = "", ""
	g.Tiles = nil
	live.Sprites, live.Animations = nil, nil
	saved, err = p.SaveEntity(*live, 0, g, pair)
	if err != nil || saved.Entities[0].Name != "Pilot" || !reflect.DeepEqual(saved.Sprites, disk.ActorLibrary.Sprites) {
		t.Fatal("saved sprites should use the patterns on disk", err)
	}
}

func TestSaveEntityInsertionAndRejection(t *testing.T) {
	p, err := Create(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	cfg, err := p.ReadConfig()
	if err != nil {
		t.Fatal(err)
	}
	g, pair, err := cfg.Graphics()
	if err != nil {
		t.Fatal(err)
	}
	var live actor.Library
	if cfg.ActorLibrary != nil {
		live = *cfg.ActorLibrary
	}
	start := len(live.Entities)
	for _, id := range []string{"alpha", "beta", "gamma"} {
		live.Entities = append(live.Entities, actor.Definition{ID: id, Name: id, Kind: actor.Player, Hitbox: actor.Hitbox{Width: 8, Height: 8}})
	}
	for n, i := range []int{2, 0, 1} {
		saved, err := p.SaveEntity(live, start+i, g, pair)
		if err != nil || len(saved.Entities) != start+n+1 {
			t.Fatalf("save %d: %v", i, err)
		}
		if n == 2 && !reflect.DeepEqual(live.Entities, saved.Entities) {
			t.Fatal("new entries reordered")
		}
	}
	b, _ := os.ReadFile(p.Manifest)
	live.Entities[start].Hitbox.Width = 0
	for _, i := range []int{-1, start, len(live.Entities)} {
		if _, err := p.SaveEntity(live, i, g, pair); err == nil {
			t.Fatal("accepted invalid entity", i)
		}
	}
	if after, err := os.ReadFile(p.Manifest); err != nil || !bytes.Equal(b, after) {
		t.Fatal("rejection touched disk", err)
	}
}
