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
	ID          string                      `json:"id"`
	Tilemap     [][]tilemap.Cell            `json:"tilemap"`
	Scenery     [][]*tilemap.Cell           `json:"scenery,omitempty"`
	Environment [][]tilemap.EnvironmentCell `json:"environment,omitempty"`
	Placements  []tilemap.Placement         `json:"placements,omitempty"`
}

func (m Manifest) primaryRoom() Room {
	r := Room{ID: m.RoomID, Scenery: m.Scenery, Environment: m.Environment, Placements: m.Placements}
	if m.Tilemap != nil {
		r.Tilemap = *m.Tilemap
	}
	return r
}

func (r Room) layers(graphics tile.Project, legacy [][]tilemap.EntityCell) (tilemap.Layers, error) {
	layers, err := tilemap.LoadLayers(r.Tilemap, r.Scenery, r.Environment, legacy, r.Placements)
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
		return fmt.Errorf("named rooms require a workspace with a primary tilemap")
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
		if !named && a.Room == "" {
			continue
		}
		switch a.Type {
		case "tilemap", "environment", "entities":
			if bound[a.Room] == nil {
				return fmt.Errorf("asset %q needs a declared room, got %q", a.Name, a.Room)
			}
			if bound[a.Room][a.Type] {
				return fmt.Errorf("room %q: duplicate %s binding at asset %q", a.Room, a.Type, a.Name)
			}
			bound[a.Room][a.Type] = true
		case "roomdata":
			return fmt.Errorf("asset %q: use separate environment and entities bindings for named rooms", a.Name)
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
}

func (m Manifest) encodeRooms(graphics *tile.Project, pair tile.PalettePair, requireDefinitions bool) (map[string]builtRoom, error) {
	rooms := map[string]builtRoom{}
	if m.Tilemap == nil {
		if m.Scenery != nil || m.Environment != nil || m.Entities != nil || m.Placements != nil {
			return nil, fmt.Errorf("environment and entities require a tilemap")
		}
		return rooms, nil
	}
	authored := *graphics
	// Never append generated patterns into the workspace's backing array.
	graphics.Tiles = graphics.Tiles[:len(graphics.Tiles):len(graphics.Tiles)]
	for i, r := range append([]Room{m.primaryRoom()}, m.Rooms...) {
		var legacy [][]tilemap.EntityCell
		if i == 0 {
			legacy = m.Entities
		}
		layers, err := r.layers(authored, legacy)
		if err == nil {
			err = resolveDefinitions(&layers, m.ActorLibrary, requireDefinitions)
		}
		var data []byte
		var extra []tile.Tile
		if err == nil {
			data, extra, err = layers.EncodeSharedBackground(graphics.Tiles, len(authored.Tiles), pair)
		}
		if err != nil {
			if r.ID != "" {
				return nil, fmt.Errorf("room %q: %w", r.ID, err)
			}
			return nil, err
		}
		graphics.Tiles = append(graphics.Tiles, extra...)
		rooms[r.ID] = builtRoom{layers: layers, background: data}
	}
	return rooms, nil
}
