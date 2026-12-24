package actor

import (
	"fmt"
	"image"
	"slices"
)

var Anchors = []string{"", "top left", "top center", "center", "bottom left", "bottom center", "custom"}

// Translation is relative to the sprite's stored origin. The default preserves legacy poses.
func (a Animation) Translation(s Sprite, f Frame) image.Point {
	b := s.Bounds()
	var p image.Point
	switch a.Anchor {
	case "top left":
		p = b.Min
	case "top center":
		p = image.Pt(b.Min.X+b.Dx()/2, b.Min.Y)
	case "center":
		p = b.Min.Add(b.Size().Div(2))
	case "bottom left":
		p = image.Pt(b.Min.X, b.Max.Y)
	case "bottom center":
		p = image.Pt(b.Min.X+b.Dx()/2, b.Max.Y)
	case "custom":
		p = image.Pt(int(a.AnchorX), int(a.AnchorY))
	}
	return image.Pt(int(f.X), int(f.Y)).Sub(p)
}

func (a Animation) Aligned(s Sprite, f Frame) Sprite {
	d := a.Translation(s, f)
	s.OriginX -= d.X
	s.OriginY -= d.Y
	return s
}

// Bake translations into additional part lists only at link time. Existing
// entity, sprite and animation records and pattern data keep their format.
func (lib Library) alignedRecords() (Library, error) {
	type key struct {
		id     string
		offset image.Point
	}
	ids := map[key]string{}
	out := lib
	out.Animations = slices.Clone(lib.Animations)
	for i, a := range lib.Animations {
		changed := false
		for j, f := range a.Frames {
			if a.Anchor == "" && f.X == 0 && f.Y == 0 {
				continue
			}
			s, _ := lib.Sprite(f.Sprite)
			d := a.Translation(s, f)
			if d == (image.Point{}) {
				continue
			}
			k := key{s.ID, d}
			id, ok := ids[k]
			if !ok {
				if len(out.Sprites)+len(lib.Animations) >= 255 {
					return lib, fmt.Errorf("animation %q frame %d needs another sprite record for alignment (255 limit)", a.Name, j+1)
				}
				if len(ids) == 0 {
					out.Sprites = slices.Clone(lib.Sprites)
				}
				id = fmt.Sprintf("aligned-%d", len(out.Sprites))
				for {
					if _, taken := out.Sprite(id); !taken {
						break
					}
					id += "-"
				}
				s.ID = id
				s.Parts = slices.Clone(s.Parts)
				for n, p := range s.Parts {
					p.X += d.X - s.OriginX
					p.Y += d.Y - s.OriginY
					if !signedByte(p.X) || !signedByte(p.Y) {
						return lib, fmt.Errorf("animation %q frame %d exceeds signed sprite coordinates", a.Name, j+1)
					}
					s.Parts[n] = p
				}
				s.OriginX, s.OriginY = 0, 0
				out.Sprites = append(out.Sprites, s)
				ids[k] = id
			}
			if !changed {
				out.Animations[i].Frames = slices.Clone(a.Frames)
				changed = true
			}
			out.Animations[i].Frames[j].Sprite = id
		}
	}
	return out, nil
}
