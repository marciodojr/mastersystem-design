package actor

import (
	"image"

	"github.com/marciodojr/mastersystem-design/internal/romkit/tile"
)

const (
	MaxParts     = 64
	PartsPerLine = 8
	PatternBytes = tile.Side * 4
)

type Budget struct {
	Parts, Peak, Patterns, Reused int
	Size                          image.Point
	FirstLine, LastLine           int
	BadPattern, BadPosition       bool
}

func (b Budget) Warn() bool {
	return b.Peak > PartsPerLine || b.Parts > MaxParts || b.BadPattern || b.BadPosition
}

type Usage struct {
	Frames                                           []Budget
	Peak, MaxParts, Patterns, Warnings, FirstWarning int
}

// Usage assumes the kit's normal 8x8 parts and exact sprite-bank mapping.
// The scanline range is local to the animation origin, before scene placement.
func (lib Library) Usage(a Animation, patterns []tile.Tile) Usage {
	var u Usage
	var previous, all [256]bool
	if a.Loop && len(a.Frames) > 0 {
		last, _ := lib.Sprite(a.Frames[len(a.Frames)-1].Sprite)
		for _, p := range last.Parts {
			if slot, ok := SpriteSlot(patterns, p.Tile); ok {
				previous[slot] = true
			}
		}
	}
	for i, f := range a.Frames {
		s, _ := lib.Sprite(f.Sprite)
		s = a.Aligned(s, f)
		b := Budget{Parts: len(s.Parts), Size: s.Bounds().Size(), Peak: PeakParts(s.Parts)}
		var current [256]bool
		var lines [256 + tile.Side]int
		for _, p := range s.Parts {
			if !signedByte(p.X-s.OriginX) || !signedByte(p.Y-s.OriginY) {
				b.BadPosition = true
			}
			if b.Peak > PartsPerLine {
				for y := p.Y + 128; y < p.Y+128+tile.Side; y++ {
					if y >= 0 && y < len(lines) {
						lines[y]++
					}
				}
			}
			slot, ok := SpriteSlot(patterns, p.Tile)
			if !ok {
				b.BadPattern = true
				continue
			}
			if !current[slot] {
				b.Patterns++
				if previous[slot] {
					b.Reused++
				}
				current[slot] = true
			}
			if !all[slot] {
				all[slot] = true
				u.Patterns++
			}
		}
		if b.Peak > PartsPerLine {
			found := false
			for y, n := range lines {
				if n > PartsPerLine {
					if !found {
						b.FirstLine = y - 128 - s.OriginY
						found = true
					}
					b.LastLine = y - 128 - s.OriginY
				} else if found {
					break
				}
			}
		}
		if b.Warn() {
			if u.Warnings == 0 {
				u.FirstWarning = i
			}
			u.Warnings++
		}
		previous = current
		u.Frames = append(u.Frames, b)
		u.MaxParts = max(b.Parts, u.MaxParts)
		u.Peak = max(b.Peak, u.Peak)
	}
	return u
}
