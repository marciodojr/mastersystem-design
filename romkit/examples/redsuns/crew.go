package redsuns

import (
	"fmt"

	"github.com/marciodojr/mastersystem-design/internal/romkit/actor"
	"github.com/marciodojr/mastersystem-design/internal/romkit/rombuild"
	"github.com/marciodojr/mastersystem-design/internal/romkit/tilemap"
)

// The cartridge can afford a small, fixed set of pose and cargo slots.
// Check the assumptions of its actor reader before creating the copy.
func CheckCrew(m rombuild.Manifest) error {
	lib := m.ActorLibrary
	if lib == nil || len(lib.Animations) != 3 {
		return fmt.Errorf("finish Walk, Patrol and Walk left in Lesson 4 first")
	}
	for i, name := range []string{"Walk", "Patrol", "Walk left"} {
		a := lib.Animations[i]
		if a.Name != name || len(a.Frames) != 2 || !a.Loop {
			return fmt.Errorf("animation %d should be the two-frame %s loop", i+1, name)
		}
		parts, ticks := [][2]int{{-4, -8}, {4, -8}, {-4, 0}, {4, 0}}, 8
		if i == 1 {
			parts, ticks = [][2]int{{0, 0}}, 16
		}
		for _, frame := range a.Frames {
			s, ok := lib.Sprite(frame.Sprite)
			if !ok || len(s.Parts) != len(parts) || int(frame.Ticks) != ticks {
				return fmt.Errorf("%s needs %d parts and %d ticks per frame", name, len(parts), ticks)
			}
			for j, part := range s.Parts {
				if part.X-s.OriginX != parts[j][0] || part.Y-s.OriginY != parts[j][1] || frame.X != 0 || frame.Y != 0 {
					return fmt.Errorf("%s needs the Lesson 4 part order and offsets with no frame shift", s.Name)
				}
			}
		}
	}
	for i, placements := range [][]tilemap.Placement{m.Placements, m.Rooms[0].Placements, m.Rooms[1].Placements} {
		var player, food, air bool
		for _, p := range placements {
			d, ok := lib.Entity(p.DefinitionID)
			if !ok || d.Hitbox != (actor.Hitbox{Width: 8, Height: 8}) {
				return fmt.Errorf("check room %d at (%d,%d): expected the 8 × 8 hitbox at (0,0)", i+1, p.Column, p.Row)
			}
			if d.Kind == actor.Player {
				player = d.Animation == lib.Animations[0].ID
			} else if s, ok := lib.Sprite(d.Sprite); ok && len(s.Parts) == 1 && d.Pickup != nil && d.Pickup.Value == 1 {
				if d.Pickup.Effect == actor.Score {
					food = true
				}
				if d.Pickup.Effect == actor.Coin {
					air = true
				}
			}
		}
		if len(placements) != 3 || !player || !food || !air {
			return fmt.Errorf("room %d needs a player with Walk and two single-tile pickups with Score 1 and Coin 1", i+1)
		}
	}
	return nil
}
