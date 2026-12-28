// Package actor defines immutable sprite and gameplay assets authored in a workspace.
package actor

import (
	"fmt"
	"image"
	"slices"
	"strings"

	"github.com/marciodojr/mastersystem-design/internal/romkit/tile"
)

const (
	Player = "player"
	Pickup = "pickup"
	Score  = "score"
	Coin   = "coin"
)

type Part struct {
	Tile int `json:"tile"`
	X    int `json:"x"`
	Y    int `json:"y"`
}

type Sprite struct {
	ID      string `json:"id"`
	Name    string `json:"name"`
	OriginX int    `json:"originX,omitempty"`
	OriginY int    `json:"originY,omitempty"`
	Parts   []Part `json:"parts"`
}

func (sprite Sprite) Bounds() image.Rectangle {
	var bounds image.Rectangle
	for _, part := range sprite.Parts {
		x, y := part.X-sprite.OriginX, part.Y-sprite.OriginY
		bounds = bounds.Union(image.Rect(x, y, x+tile.Side, y+tile.Side))
	}
	return bounds
}

type Hitbox struct {
	X      int `json:"x"`
	Y      int `json:"y"`
	Width  int `json:"width"`
	Height int `json:"height"`
}

// Valid reports whether all four components fit the actor record.
func (h Hitbox) Valid() bool {
	return signedByte(h.X) && signedByte(h.Y) && h.Width >= 1 && h.Width <= 255 && h.Height >= 1 && h.Height <= 255
}

type Collection struct {
	Effect string `json:"effect"`
	Value  uint16 `json:"value"`
}

type Definition struct {
	ID        string      `json:"id"`
	Name      string      `json:"name"`
	Kind      string      `json:"kind"`
	Sprite    string      `json:"sprite,omitempty"`
	Animation string      `json:"animation,omitempty"`
	Hitbox    Hitbox      `json:"hitbox"`
	Pickup    *Collection `json:"pickup,omitempty"`
}

type Library struct {
	Sets       []string     `json:"animationSets,omitempty"`
	Templates  []Template   `json:"animationTemplates,omitempty"`
	Sprites    []Sprite     `json:"sprites,omitempty"`
	Animations []Animation  `json:"animations,omitempty"`
	Entities   []Definition `json:"entities,omitempty"`
}

func (lib Library) Sprite(id string) (Sprite, bool) {
	index := slices.IndexFunc(lib.Sprites, func(sprite Sprite) bool { return sprite.ID == id })
	if index < 0 {
		return Sprite{}, false
	}
	return lib.Sprites[index], true
}

func (lib Library) Entity(id string) (Definition, bool) {
	index := slices.IndexFunc(lib.Entities, func(entity Definition) bool { return entity.ID == id })
	if index < 0 {
		return Definition{}, false
	}
	return lib.Entities[index], true
}

func (lib Library) Validate(patterns int) error {
	if err := lib.CheckCollections(); err != nil {
		return err
	}
	if len(lib.Animations) > 64 {
		return fmt.Errorf("the workspace supports up to 64 animation definitions")
	}
	if len(lib.Entities) > 255 || len(lib.Sprites)+len(lib.Animations) > 255 {
		return fmt.Errorf("the workspace supports up to 255 sprite and animation definitions combined, and 255 entity definitions")
	}
	sprites := make(map[string]bool)
	for _, sprite := range lib.Sprites {
		if sprite.ID == "" || strings.TrimSpace(sprite.Name) == "" || sprites[sprite.ID] {
			return fmt.Errorf("sprite has missing or duplicate identity %q", sprite.ID)
		}
		sprites[sprite.ID] = true
		if len(sprite.Parts) == 0 || len(sprite.Parts) > MaxParts {
			return fmt.Errorf("sprite %q needs 1–64 parts", sprite.ID)
		}
		if !signedByte(sprite.OriginX) || !signedByte(sprite.OriginY) {
			return fmt.Errorf("sprite %q origin must use signed byte coordinates", sprite.ID)
		}
		for i, part := range sprite.Parts {
			if part.Tile < 0 || part.Tile >= patterns {
				return fmt.Errorf("sprite %q part %d references missing tile %d", sprite.ID, i, part.Tile)
			}
			if !signedByte(part.X) || !signedByte(part.Y) || !signedByte(part.X-sprite.OriginX) || !signedByte(part.Y-sprite.OriginY) {
				return fmt.Errorf("sprite %q part %d exceeds the signed pixel offset range", sprite.ID, i)
			}
		}
	}
	animations := make(map[string]bool)
	for _, animation := range lib.Animations {
		if animation.ID == "" || strings.TrimSpace(animation.Name) == "" || animations[animation.ID] {
			return fmt.Errorf("animation has missing or duplicate identity %q", animation.ID)
		}
		animations[animation.ID] = true
		if err := checkEvents(animation.Events, len(animation.Frames), int(animation.Duration())); err != nil {
			return err
		}
		if !slices.Contains(Anchors, animation.Anchor) {
			return fmt.Errorf("invalid anchor for animation %q", animation.ID)
		}
		if len(animation.Frames) < 1 || len(animation.Frames) > 127 || animation.Duration() > 65535 {
			return fmt.Errorf("animation %q needs 1–127 frames with a total duration up to 65535 ticks", animation.ID)
		}
		for i, frame := range animation.Frames {
			if frame.Ticks == 0 || !sprites[frame.Sprite] {
				return fmt.Errorf("animation %q frame %d needs an existing sprite and nonzero duration", animation.ID, i)
			}
		}
	}
	entities := make(map[string]bool)
	for _, entity := range lib.Entities {
		if entity.ID == "" || strings.TrimSpace(entity.Name) == "" || entities[entity.ID] {
			return fmt.Errorf("entity has missing or duplicate identity %q", entity.ID)
		}
		entities[entity.ID] = true
		if entity.Sprite != "" && entity.Animation != "" {
			return fmt.Errorf("entity %q must choose a sprite or an animation", entity.ID)
		}
		if entity.Sprite != "" && !sprites[entity.Sprite] {
			return fmt.Errorf("entity %q references missing sprite %q", entity.ID, entity.Sprite)
		}
		if entity.Animation != "" && !animations[entity.Animation] {
			return fmt.Errorf("entity %q references missing animation %q", entity.ID, entity.Animation)
		}
		if !entity.Hitbox.Valid() {
			return fmt.Errorf("entity %q has an invalid hitbox", entity.ID)
		}
		switch entity.Kind {
		case Player:
			if entity.Pickup != nil {
				return fmt.Errorf("player %q cannot define a pickup effect", entity.ID)
			}
		case Pickup:
			if entity.Pickup == nil || (entity.Pickup.Effect != Score && entity.Pickup.Effect != Coin) {
				return fmt.Errorf("pickup %q requires a supported score or coin effect", entity.ID)
			}
		default:
			return fmt.Errorf("entity %q has unsupported kind %q", entity.ID, entity.Kind)
		}
	}
	return nil
}

func signedByte(value int) bool { return value >= -128 && value <= 127 }

func (lib *Library) RemoveSprite(id string) error {
	for _, animation := range lib.Animations {
		for _, frame := range animation.Frames {
			if frame.Sprite == id {
				return fmt.Errorf("sprite %q is used by animation %q", id, animation.ID)
			}
		}
	}
	for _, entity := range lib.Entities {
		if entity.Sprite == id {
			return fmt.Errorf("sprite %q is used by entity %q", id, entity.ID)
		}
	}
	lib.Sprites = slices.DeleteFunc(lib.Sprites, func(sprite Sprite) bool { return sprite.ID == id })
	return nil
}

// Defaults supplies stable names for the original Pickup Room artwork.
func Defaults(patterns int) Library {
	var lib Library
	for _, entry := range []struct {
		id, name, kind string
		tile           int
	}{
		{"default-player", "Player", Player, 3},
		{"default-gem", "Gem", Pickup, 1},
	} {
		entity := Definition{ID: entry.id, Name: entry.name, Kind: entry.kind, Hitbox: Hitbox{Width: 8, Height: 8}}
		if entry.tile < patterns {
			entity.Sprite = entry.id
			lib.Sprites = append(lib.Sprites, Sprite{ID: entry.id, Name: entry.name, Parts: []Part{{Tile: entry.tile}}})
		}
		if entry.kind == Pickup {
			entity.Pickup = &Collection{Effect: Coin, Value: 1}
		}
		lib.Entities = append(lib.Entities, entity)
	}
	return lib
}
