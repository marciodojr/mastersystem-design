package actor

import (
	"encoding/binary"
	"fmt"
	"slices"

	"github.com/marciodojr/mastersystem-design/internal/romkit/tile"
)

func spriteBank(patterns []tile.Tile) map[tile.Tile]byte {
	lowPatterns := map[tile.Tile]byte{}
	for i, pattern := range patterns[:min(len(patterns), 256)] {
		if _, ok := lowPatterns[pattern]; !ok {
			lowPatterns[pattern] = byte(i)
		}
	}
	return lowPatterns
}

// SpriteSlot resolves a project tile to its encoded sprite pattern. Keep
// addressable references intact. Above the bank, use the first exact match.
func SpriteSlot(patterns []tile.Tile, slot int) (byte, bool) {
	if slot < 0 || slot >= len(patterns) {
		return 0, false
	}
	if slot >= 256 {
		slot = slices.Index(patterns[:256], patterns[slot])
		if slot < 0 {
			return 0, false
		}
	}
	return byte(slot), true
}

// Encode emits the entity records, sprite directory, and compact sprite parts.
// Index zero denotes an absent reference in both directories.
func (lib Library) Encode(patterns []tile.Tile) ([]byte, error) {
	if err := lib.Validate(len(patterns)); err != nil {
		return nil, err
	}
	lib, err := lib.alignedRecords()
	if err != nil {
		return nil, err
	}
	spriteIDs := make(map[string]byte)
	for i, sprite := range lib.Sprites {
		spriteIDs[sprite.ID] = byte(i + 1)
	}
	spriteCount := len(lib.Sprites) + len(lib.Animations)
	animationIDs := make(map[string]byte)
	for i, animation := range lib.Animations {
		animationIDs[animation.ID] = byte(len(lib.Sprites) + i + 1)
	}
	data := []byte{byte(len(lib.Entities)), byte(spriteCount), byte(len(lib.Sprites))}
	for _, entity := range lib.Entities {
		effect, value := byte(0), uint16(0)
		if entity.Pickup != nil {
			effect, value = 1, entity.Pickup.Value
			if entity.Pickup.Effect == Coin {
				effect = 2
			}
		}
		graphic := spriteIDs[entity.Sprite]
		if entity.Animation != "" {
			graphic = animationIDs[entity.Animation]
		}
		data = append(data, graphic, effect)
		data = binary.LittleEndian.AppendUint16(data, value)
		hit := entity.Hitbox
		data = append(data, byte(hit.X), byte(hit.Y), byte(hit.Width), byte(hit.Height))
	}
	directory := len(data)
	data = append(data, make([]byte, spriteCount*2)...)
	for i, sprite := range lib.Sprites {
		if len(data) > 65535 {
			return nil, fmt.Errorf("actor library exceeds its 16-bit offset range")
		}
		binary.LittleEndian.PutUint16(data[directory+i*2:], uint16(len(data)))
		data = append(data, byte(len(sprite.Parts)))
		for partIndex, part := range sprite.Parts {
			pattern, ok := SpriteSlot(patterns, part.Tile)
			if !ok {
				return nil, fmt.Errorf("sprite %q part %d references tile %d outside sprite slots 0–255; move its tile into the first 256 patterns", sprite.ID, partIndex, part.Tile)
			}
			data = append(data, byte(part.X-sprite.OriginX), byte(part.Y-sprite.OriginY), pattern)
		}
	}
	for i, animation := range lib.Animations {
		if len(data) > 65535 {
			return nil, fmt.Errorf("actor library exceeds its 16-bit offset range")
		}
		binary.LittleEndian.PutUint16(data[directory+(len(lib.Sprites)+i)*2:], uint16(len(data)))
		capacity := 0
		for _, frame := range animation.Frames {
			capacity = max(capacity, len(lib.Sprites[int(spriteIDs[frame.Sprite])-1].Parts))
		}
		loop := byte(0)
		if animation.Loop {
			loop = 1
		}
		data = append(data, 128|byte(len(animation.Frames)), byte(capacity), loop)
		data = binary.LittleEndian.AppendUint16(data, uint16(animation.Duration()))
		for _, frame := range animation.Frames {
			data = append(data, spriteIDs[frame.Sprite])
			data = binary.LittleEndian.AppendUint16(data, frame.Ticks)
		}
	}
	if len(data) > 65535 {
		return nil, fmt.Errorf("actor library exceeds static ROM address space")
	}
	return data, nil
}

// ValidateEncoding checks the directory and part records of a linked library.
func ValidateEncoding(data []byte) error {
	if len(data) < 3 {
		return fmt.Errorf("actor library is missing its header")
	}
	entityCount, spriteCount := int(data[0]), int(data[1])
	directory := 3 + entityCount*8
	cursor := directory + spriteCount*2
	if len(data) < cursor || int(data[2]) > spriteCount || spriteCount-int(data[2]) > 64 {
		return fmt.Errorf("actor library has a truncated directory")
	}
	for offset := 3; offset < directory; offset += 8 {
		if int(data[offset]) > spriteCount || data[offset+1] > 2 || data[offset+6] == 0 || data[offset+7] == 0 {
			return fmt.Errorf("invalid actor record %d", (offset-3)/8)
		}
	}
	for index := range spriteCount {
		if cursor >= len(data) || int(binary.LittleEndian.Uint16(data[directory+index*2:])) != cursor {
			return fmt.Errorf("invalid sprite directory entry %d", index)
		}
		parts := int(data[cursor])
		if index >= int(data[2]) {
			count := parts & 127
			end := cursor + 5 + count*3
			if parts < 128 || count == 0 || end > len(data) || data[cursor+1] == 0 || data[cursor+1] > 64 || data[cursor+2] > 1 {
				return fmt.Errorf("invalid animation at entry %d", index)
			}
			var total int
			var capacity byte
			for i := cursor + 5; i < end; i += 3 {
				frame := int(data[i])
				duration := int(binary.LittleEndian.Uint16(data[i+1:]))
				if frame < 1 || frame > index || duration == 0 {
					return fmt.Errorf("invalid frame in animation %d", index)
				}
				start := int(binary.LittleEndian.Uint16(data[directory+(frame-1)*2:]))
				if start >= len(data) || data[start] >= 128 {
					return fmt.Errorf("invalid frame sprite in animation %d", index)
				}
				capacity = max(capacity, data[start])
				total += duration
			}
			if total != int(binary.LittleEndian.Uint16(data[cursor+3:])) || capacity != data[cursor+1] {
				return fmt.Errorf("inconsistent animation duration or capacity in entry %d", index)
			}
			cursor = end
			continue
		}
		cursor += 1 + parts*3
		if parts < 1 || parts > 64 || cursor > len(data) {
			return fmt.Errorf("invalid sprite parts at entry %d", index)
		}
	}
	if cursor != len(data) {
		return fmt.Errorf("extra actor library data")
	}
	return nil
}
