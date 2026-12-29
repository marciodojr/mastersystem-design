package rombuild

import (
	"fmt"
	"strings"

	"github.com/marciodojr/mastersystem-design/internal/romkit/tile"
	"github.com/marciodojr/mastersystem-design/internal/romkit/tilemap"
)

// Room contains one additional screen. Assets refer to its ID, never its
// position in the list. The root map retains the original workspace fields.
type Room struct {
	Name        string                      `json:"name,omitempty"`
	ID          string                      `json:"id"`
	Tilemap     [][]tilemap.Cell            `json:"tilemap"`
	Scenery     [][]*tilemap.Cell           `json:"scenery,omitempty"`
	Environment [][]tilemap.EnvironmentCell `json:"environment,omitempty"`
	Placements  []tilemap.Placement         `json:"placements,omitempty"`
}

func (m Manifest) primaryRoom() Room {
	r := Room{ID: m.RoomID, Name: m.RoomName, Scenery: m.Scenery, Environment: m.Environment, Placements: m.Placements}
	if m.Tilemap != nil {
		r.Tilemap = *m.Tilemap
	}
	return r
}

// Layers returns editable artwork with catalog IDs resolved to pattern slots.
func (r Room) Layers(graphics tile.Project) (tilemap.Layers, error) {
	layers, err := tilemap.LoadLayers(r.Tilemap, r.Scenery, r.Environment, r.Placements)
	if err != nil {
		return tilemap.Layers{}, err
	}
	if err = layers.ResolveTileIDs(graphics); err != nil {
		return tilemap.Layers{}, err
	}
	return layers, nil
}

func (m Manifest) validateRoomBindings() error {
	named := m.RoomID != "" || len(m.Rooms) > 0
	if named && (m.Name == "" || m.Tilemap == nil) {
		return fmt.Errorf("named rooms require a project with a primary tilemap")
	}
	var rooms []Room
	bound := map[string]map[string]bool{}
	if named {
		rooms = append([]Room{m.primaryRoom()}, m.Rooms...)
		for _, room := range rooms {
			if room.ID == "" || strings.TrimSpace(room.ID) != room.ID {
				return fmt.Errorf("invalid room ID %q: provide a nonempty roomId and an id for each additional room", room.ID)
			}
			if bound[room.ID] != nil {
				return fmt.Errorf("duplicate room ID %q", room.ID)
			}
			bound[room.ID] = map[string]bool{}
		}
	}
	for _, a := range m.Assets {
		if !named && a.Room == "" && a.Type != "base-tilemap" {
			continue
		}
		switch a.Type {
		case "tilemap", "base-tilemap", "environment", "entities":
			if bound[a.Room] == nil {
				return fmt.Errorf("asset %q needs a declared room, got %q", a.Name, a.Room)
			}
			if bound[a.Room][a.Type] {
				return fmt.Errorf("room %q: duplicate %s binding at asset %q", a.Room, a.Type, a.Name)
			}
			bound[a.Room][a.Type] = true
		default:
			if a.Room != "" {
				return fmt.Errorf("asset %q: shared %s cannot bind room %q", a.Name, a.Type, a.Room)
			}
		}
	}
	for _, room := range rooms {
		for _, kind := range []string{"tilemap", "environment", "entities"} {
			if !bound[room.ID][kind] {
				return fmt.Errorf("room %q: missing %s binding", room.ID, kind)
			}
		}
	}
	return nil
}

type builtRoom struct {
	layers     tilemap.Layers
	background []byte
	base       []byte
}

func (m Manifest) encodeRooms(graphics *tile.Project, pair tile.PalettePair, plan bool) (map[string]builtRoom, error) {
	rooms := map[string]builtRoom{}
	authored := *graphics
	mapping := m.compactSheetPatterns(graphics)
	if m.Tilemap == nil {
		if m.Scenery != nil || m.Environment != nil || m.Placements != nil {
			return nil, fmt.Errorf("environment and entities require a tilemap")
		}
		return rooms, nil
	}
	if !plan && len(graphics.Tiles) > tilemap.PatternLimit {
		return nil, fmt.Errorf("room artwork needs %d background patterns after reuse, limit %d", len(graphics.Tiles), tilemap.PatternLimit)
	}
	// Never append generated patterns into the workspace's backing array.
	graphics.Tiles = graphics.Tiles[:len(graphics.Tiles):len(graphics.Tiles)]
	encode := func(layers tilemap.Layers) ([]byte, error) {
		var data []byte
		var extra []tile.Tile
		var err error
		if plan {
			extra, err = layers.PlanBackground(*graphics, pair)
		} else {
			data, extra, err = layers.EncodeProjectBackground(*graphics, pair)
		}
		if err != nil {
			return nil, err
		}
		graphics.Tiles = append(graphics.Tiles, extra...)
		return data, nil
	}
	for _, r := range append([]Room{m.primaryRoom()}, m.Rooms...) {
		layers, err := r.Layers(authored)
		if err == nil {
			err = validateDefinitions(layers.Placements, m.ActorLibrary)
		}
		var data []byte
		if err == nil {
			if mapping != nil {
				remapSheetLayers(layers, mapping)
			}
			data, err = encode(layers)
		}
		if err != nil {
			if r.ID != "" {
				return nil, fmt.Errorf("room %q: %w", r.ID, err)
			}
			return nil, err
		}
		rooms[r.ID] = builtRoom{layers: layers, background: data}
	}
	// Append any rotations hidden by scenery after the ordinary screens
	// so adding a base map cannot renumber their generated patterns.
	for _, a := range m.Assets {
		if a.Type != "base-tilemap" {
			continue
		}
		room, ok := rooms[a.Room]
		if !ok {
			return nil, fmt.Errorf("base-tilemap %q needs a declared room", a.Name)
		}
		base := room.layers
		base.Scenery = tilemap.NewLayers().Scenery
		var err error
		room.base, err = encode(base)
		if err != nil {
			return nil, fmt.Errorf("room %q base: %w", a.Room, err)
		}
		rooms[a.Room] = room
	}
	return rooms, nil
}

// PatternLimit reserves name table space when the project has rooms.
func (m Manifest) PatternLimit() int {
	if m.Tilemap == nil {
		return tile.MaxTiles
	}
	return tilemap.PatternLimit
}

// BackgroundUsage counts exported authored slots and the additional patterns
// actually allocated by the shared room encoder, including scenery.
type BackgroundUsage struct {
	Editable     int `json:"editable"`
	Generated    int `json:"generated"`
	Slots        int `json:"slots"`
	PatternBytes int `json:"patternBytes"`
	Remaining    int `json:"remaining"`
}

func (m Manifest) BackgroundUsage() (BackgroundUsage, error) {
	graphics, pair, err := m.Graphics()
	if err != nil {
		return BackgroundUsage{}, err
	}

	if _, err := m.encodeRooms(&graphics, pair, true); err != nil {
		return BackgroundUsage{}, err
	}
	editable := 0
	if graphics.Catalog != nil {
		editable = len(graphics.Catalog.Slots)
	}
	slots := len(graphics.Tiles)
	return BackgroundUsage{Editable: editable, Generated: slots - editable, Slots: slots, PatternBytes: slots * 32, Remaining: max(0, m.PatternLimit()-slots)}, nil
}
