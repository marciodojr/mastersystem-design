package history

import (
	"errors"
	"slices"

	"github.com/marciodojr/mastersystem-design/internal/romkit/actor"
	"github.com/marciodojr/mastersystem-design/internal/romkit/projectassets"
	"github.com/marciodojr/mastersystem-design/internal/romkit/sound"
	"github.com/marciodojr/mastersystem-design/internal/romkit/tile"
	"github.com/marciodojr/mastersystem-design/internal/romkit/tilemap"
)

type Checkpoint struct {
	// ImportedSet identifies the result of an artwork import, only on its after checkpoint.
	ImportedSet tile.SetID
	// ImportQuery restores the view filter cleared by revealing an imported sheet.
	ImportQuery   string
	Revision      uint64
	Palettes      projectassets.Palettes
	PaletteIndex  int
	PrimaryID     projectassets.PaletteID
	Tiles         TileState
	Sound         SoundState
	bindings      map[string]string
	Actors        actor.Library
	ActorPosition uint64
	Rooms         []RoomState
}

type RoomState struct {
	Layers   tilemap.Layers
	Revision uint64
}

func CloneActors(library actor.Library) actor.Library {
	library.Sprites = slices.Clone(library.Sprites)
	for i := range library.Sprites {
		library.Sprites[i].Parts = slices.Clone(library.Sprites[i].Parts)
	}
	library.Animations = slices.Clone(library.Animations)
	for i := range library.Animations {
		library.Animations[i].Frames = slices.Clone(library.Animations[i].Frames)
	}
	library.Entities = slices.Clone(library.Entities)
	for i := range library.Entities {
		if pickup := library.Entities[i].Pickup; pickup != nil {
			copy := *pickup
			library.Entities[i].Pickup = &copy
		}
	}
	return library
}

type TileState struct {
	Project  tile.Project
	Layout   [][]int
	Selected int
}

func (state TileState) Clone() TileState {
	project := state.Project.Clone()
	layout := slices.Clone(state.Layout)
	for i := range layout {
		layout[i] = slices.Clone(layout[i])
	}
	return TileState{project, layout, state.Selected}
}

type SoundState struct {
	Library      sound.Library
	Effect, Step int
}

func (state SoundState) Clone() SoundState {
	return SoundState{CloneLibrary(state.Library), state.Effect, state.Step}
}

func CloneLibrary(library sound.Library) sound.Library {
	library.Effects = slices.Clone(library.Effects)
	for i := range library.Effects {
		effect := &library.Effects[i]
		effect.Steps = slices.Clone(effect.Steps)
		for j := range effect.Steps {
			effect.Steps[j].Updates = slices.Clone(effect.Steps[j].Updates)
		}
	}
	return library
}

// Validate checks a history target before moving the project cursor.
func (state SoundState) Validate() error {
	if err := state.Library.Validate(); err != nil {
		return err
	}
	if state.Effect < 0 || state.Effect >= len(state.Library.Effects) || state.Step < 0 || state.Step >= len(state.Library.Effects[state.Effect].Steps) {
		return errors.New("invalid sound history selection")
	}
	return nil
}
