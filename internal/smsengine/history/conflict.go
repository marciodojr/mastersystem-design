package history

import (
	"reflect"
	"slices"

	"github.com/marciodojr/mastersystem-design/internal/edit"
)

// StructuralChange reports whether tile references must be restored too.
func (c Checkpoint) StructuralChange(other Checkpoint) bool {
	if c.Tiles.Project.Catalog == nil || other.Tiles.Project.Catalog == nil {
		return c.Tiles.Project.Catalog != other.Tiles.Project.Catalog
	}
	return !slices.Equal(c.Tiles.Project.Catalog.Slots, other.Tiles.Project.Catalog.Slots)
}

// ChangesReferences includes placement of a previously imported sheet whose slots stay fixed.
func (c Checkpoint) ChangesReferences(other Checkpoint) bool {
	return c.StructuralChange(other) || !MatchesRooms(c.Rooms, other.Rooms)
}

func MatchesRooms(current, expected []RoomState) bool {
	return slices.EqualFunc(current, expected, func(a, b RoomState) bool { return reflect.DeepEqual(a.Layers, b.Layers) })
}

// Check every affected asset before moving the cursor or writing any data.
func (s *Session) checkRestore(k Kind, target *Checkpoint, expected Checkpoint) error {
	if k == Sound {
		if err := target.Sound.Validate(); err != nil {
			return err
		}
		if !reflect.DeepEqual(s.Bindings, expected.bindings) {
			return edit.ErrHistoryConflict
		}
		return nil
	}
	current := s.Source.Capture(k)
	if current == nil {
		return edit.ErrHistoryConflict
	}
	switch k {
	case Palettes:
		// A color edit must preserve a later Map slot assignment.
		if slices.Equal(target.Palettes.Slots, expected.Palettes.Slots) {
			target.Palettes.Slots = current.Palettes.Slots
			expected.Palettes.Slots = current.Palettes.Slots
		}
		if _, err := target.Palettes.Resolve(); err != nil || !reflect.DeepEqual(current.Palettes, expected.Palettes) {
			return edit.ErrHistoryConflict
		}
	case Tiles:
		project := current.Tiles.Project
		if target.Tiles.Project.Palette == expected.Tiles.Project.Palette {
			target.Tiles.Project.Palette = project.Palette
		} else if project.Palette != expected.Tiles.Project.Palette || expected.PrimaryID != 0 && current.PrimaryID != expected.PrimaryID {
			return edit.ErrHistoryConflict
		}
		if expected.StructuralChange(*current) {
			return edit.ErrHistoryConflict
		}
		if target.ChangesReferences(expected) && (len(target.Rooms) != len(expected.Rooms) ||
			!MatchesRooms(current.Rooms, expected.Rooms) || !reflect.DeepEqual(current.Actors, expected.Actors)) {
			return edit.ErrHistoryConflict
		}
	case Sprites, Entities:
		if !reflect.DeepEqual(current.Actors, expected.Actors) {
			return edit.ErrHistoryConflict
		}
		for _, room := range s.Source.RoomSnapshots() {
			for _, p := range room.Layers.Placements {
				if _, ok := target.Actors.Entity(p.DefinitionID); p.DefinitionID != "" && !ok {
					return edit.ErrHistoryConflict
				}
			}
		}
	default:
		return edit.ErrHistoryConflict
	}
	return nil
}
