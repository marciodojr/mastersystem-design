package actor

import (
	"bytes"
	"encoding/json"
	"image"
	"strings"
	"testing"

	"github.com/marciodojr/mastersystem-design/internal/romkit/tile"
)

func TestLibraryRoundTripAndDependencies(t *testing.T) {
	lib := Defaults(4)
	lib.Sprites[1].OriginX = 4
	lib.Sprites[1].Parts = append(lib.Sprites[1].Parts, Part{Tile: 1, X: 8, Y: -3})
	if err := lib.Validate(4); err != nil {
		t.Fatal(err)
	}
	data, err := json.Marshal(lib)
	if err != nil {
		t.Fatal(err)
	}
	var reopened Library
	if err := json.Unmarshal(data, &reopened); err != nil {
		t.Fatal(err)
	}
	if got := reopened.Sprites[1].Bounds(); got != image.Rect(-4, -3, 12, 8) {
		t.Fatalf("bounds = %v", got)
	}
	reopened.Sprites[1].Name = "Renamed"
	if err := reopened.Validate(4); err != nil {
		t.Fatal(err)
	}
	if err := reopened.RemoveSprite("default-gem"); err == nil || !strings.Contains(err.Error(), "default-gem") {
		t.Fatal("referenced sprite could be removed")
	}
	reopened.Sprites[1].Parts[1].Tile = 4
	if err := reopened.Validate(4); err == nil {
		t.Fatal("missing pattern accepted")
	}
}

func TestEncodeSharedPatternsInLowSpriteBank(t *testing.T) {
	lib := Defaults(300)
	lib.Sprites[1].Parts = []Part{{Tile: 299}, {Tile: 3, X: 8}}
	patterns := make([]tile.Tile, 300)
	patterns[299][0] = 1
	if _, err := lib.Encode(patterns); err == nil {
		t.Fatal("a pattern outside the configured sprite bank was accepted")
	}
	patterns[2] = patterns[299]
	data, err := lib.Encode(patterns)
	if err != nil {
		t.Fatal(err)
	}
	if err := ValidateEncoding(data); err != nil {
		t.Fatal(err)
	}
	if !bytes.Contains(data, []byte{2, 0, 0, 2, 8, 0, 3}) {
		t.Fatalf("metasprite parts did not resolve to shared hardware slots: %v", data)
	}
}

func TestAnimationTimingAndReferences(t *testing.T) {
	lib := Defaults(4)
	lib.Animations = []Animation{{ID: "spin", Name: "Spin", Loop: true, Frames: []Frame{
		{Sprite: "default-gem", Ticks: 3}, {Sprite: "default-player", Ticks: 5},
	}}}
	lib.Entities[1].Sprite = ""
	lib.Entities[1].Animation = "spin"
	encoded, err := json.Marshal(lib)
	if err != nil {
		t.Fatal(err)
	}
	var reopened Library
	if err := json.Unmarshal(encoded, &reopened); err != nil {
		t.Fatal(err)
	}
	spin := reopened.Animations[0]
	for _, sample := range []struct {
		tick uint32
		want string
	}{{0, "default-gem"}, {2, "default-gem"}, {3, "default-player"}, {7, "default-player"}, {8, "default-gem"}} {
		if got := spin.FrameAt(sample.tick); got != sample.want {
			t.Errorf("frame at %d = %q, want %q", sample.tick, got, sample.want)
		}
	}
	spin.Loop = false
	if got := spin.FrameAt(16); got != "default-player" {
		t.Errorf("one-shot final frame = %q", got)
	}
	if err := reopened.RemoveAnimation("spin"); err == nil {
		t.Fatal("removed an animation referenced by an entity")
	}
	if err := reopened.RemoveSprite("default-gem"); err == nil {
		t.Fatal("removed a sprite referenced by an animation")
	}
	raw, err := reopened.Encode(make([]tile.Tile, 4))
	if err != nil {
		t.Fatal(err)
	}
	if err := ValidateEncoding(raw); err != nil {
		t.Fatal(err)
	}
	reopened.Animations[0].Frames[0].Sprite = "missing"
	if _, err := reopened.Encode(make([]tile.Tile, 4)); err == nil {
		t.Fatal("compiled an animation with a missing sprite")
	}
}
