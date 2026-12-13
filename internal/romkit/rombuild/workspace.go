package rombuild

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/marciodojr/mastersystem-design/internal/romkit/actor"
	"github.com/marciodojr/mastersystem-design/internal/romkit/projectassets"
	"github.com/marciodojr/mastersystem-design/internal/romkit/rombuild/gocompile"
	"github.com/marciodojr/mastersystem-design/internal/romkit/tile"
	"github.com/marciodojr/mastersystem-design/internal/romkit/tilemap"
)

// ValidateWorkspace checks the single-file workspace format and editable assets.
func (m Manifest) ValidateWorkspace() error {
	if strings.TrimSpace(m.Name) == "" {
		return errors.New("workspace manifest requires a name")
	}
	for _, source := range m.Sources {
		path := filepath.ToSlash(filepath.Clean(source))
		if !strings.HasPrefix(path, "cmd/") && !strings.HasPrefix(path, "internal/") {
			return fmt.Errorf("workspace source %q must be under cmd/ or internal/", source)
		}
	}
	if m.Version != ProjectVersion {
		return fmt.Errorf("expected project version %d", ProjectVersion)
	}
	if m.Sound != nil {
		if err := m.Sound.Validate(); err != nil {
			return fmt.Errorf("workspace sound: %w", err)
		}
	}
	_, err := m.buildAssets("")
	return err
}

// RoomLayers loads workspace artwork for both the editor and ROM builds.
func (m Manifest) RoomLayers() (tilemap.Layers, error) {
	if m.Tilemap == nil {
		return tilemap.Layers{}, nil
	}
	layers, err := tilemap.LoadLayers(*m.Tilemap, m.Scenery, m.Environment, m.Entities, m.Placements)
	if err != nil {
		return tilemap.Layers{}, err
	}
	var graphics tile.Project
	if m.Tiles != nil {
		graphics = tile.Project{Tiles: m.Tiles.Tiles, Catalog: m.Tiles.Catalog}
	}
	if err := layers.ResolveTileIDs(graphics); err != nil {
		return tilemap.Layers{}, err
	}
	return layers, nil
}

// SetGraphics stores the editor snapshot. The current Tile editor edits slot 0,
// so a shared slot follows that edit while an independent slot stays unchanged.
func (m *Manifest) SetGraphics(g tile.Project) error {
	if err := g.Validate(); err != nil {
		return err
	}
	if m.Palettes == nil {
		m.Palettes = projectassets.NewPalettes(g.Palette)
	} else {
		if _, err := m.Palettes.Resolve(); err != nil {
			return err
		}
		for i, a := range m.Palettes.Assets {
			if a.ID == m.Palettes.Slots[0] {
				m.Palettes.Assets[i].Colors = g.Palette
				break
			}
		}
	}
	m.Tiles = &tile.Patterns{Tiles: g.Tiles, Catalog: g.Catalog}
	return nil
}

// Graphics resolves the workspace's only palette source for editing and export.
func (m Manifest) Graphics() (tile.Project, tile.PalettePair, error) {
	var pair tile.PalettePair
	if m.Tiles == nil && m.Palettes == nil {
		return tile.Project{}, pair, nil
	}
	if m.Name == "" || m.Tiles == nil || m.Palettes == nil {
		return tile.Project{}, pair, errors.New("workspace graphics require both tiles and palettes")
	}
	pair, err := m.Palettes.Resolve()
	if err != nil {
		return tile.Project{}, pair, err
	}
	g := tile.Project{Tiles: m.Tiles.Tiles, Catalog: m.Tiles.Catalog, Palette: pair[0]}
	return g, pair, g.Validate()
}

func (m Manifest) buildAssets(root string) ([]gocompile.Asset, error) {
	graphics, pair, err := m.Graphics()
	if err != nil {
		return nil, err
	}
	if m.Name == "" {
		return loadAssets(root, m.Assets)
	}
	var tiles, room []byte
	cram := pair.CRAM()
	alternate := pair[1]
	var layers tilemap.Layers
	var actorData []byte
	var definitionIDs map[string]byte
	for _, asset := range m.Assets {
		if asset.Type != "actorlib" {
			continue
		}
		if m.ActorLibrary == nil {
			defaults := actor.Defaults(len(graphics.Tiles))
			m.ActorLibrary = &defaults
		}
		definitionIDs = make(map[string]byte)
		break
	}
	if m.ActorLibrary != nil {
		actorData, err = m.ActorLibrary.Encode(graphics.Tiles)
		if err != nil {
			return nil, err
		}
		for index, entity := range m.ActorLibrary.Entities {
			if definitionIDs != nil {
				definitionIDs[entity.ID] = byte(index + 1)
			}
		}
	}
	if m.Tilemap != nil {
		layers, err = m.RoomLayers()
		if err != nil {
			return nil, err
		}
		if err := resolveDefinitions(&layers, m.ActorLibrary, definitionIDs != nil); err != nil {
			return nil, err
		}
		encoded, generated, err := layers.EncodeBackground(graphics.Tiles, pair)
		if err != nil {
			return nil, err
		}
		room = encoded
		if len(generated) != 0 {
			graphics.Tiles = append(append([]tile.Tile(nil), graphics.Tiles...), generated...)
		}
	} else if m.Scenery != nil || m.Environment != nil || m.Entities != nil || m.Placements != nil {
		return nil, fmt.Errorf("environment and entities require a tilemap")
	}
	if m.Tiles != nil {
		var err error
		tiles, _, err = graphics.Encode()
		if err != nil {
			return nil, err
		}
	}
	paths := make(map[string]bool)
	assets, err := collectAssets(m.Assets, func(asset Asset, _ int) ([]byte, error) {
		path := filepath.Clean(asset.Path)
		if filepath.Dir(path) != filepath.Join("build", "assets") || paths[path] {
			return nil, fmt.Errorf("requires a unique file under build/assets")
		}
		paths[path] = true
		switch asset.Type {
		case "tiles":
			return tiles, nil
		case "palette":
			return cram[:tile.Colors:tile.Colors], nil
		case "palette1":
			if m.Tiles == nil {
				return nil, fmt.Errorf("requires workspace tiles")
			}
			return cram[tile.Colors:], nil
		case "tilemap":
			if m.Tilemap == nil {
				return nil, fmt.Errorf("requires a tilemap")
			}
			return room, nil
		case "actorlib":
			return actorData, nil
		case "roomdata":
			if m.Tilemap == nil {
				return nil, fmt.Errorf("requires a tilemap")
			}
			return layers.EncodeRoomData()
		case "environment", "entities":
			if m.Tilemap == nil {
				return nil, fmt.Errorf("requires a tilemap")
			}
			if asset.Type == "environment" {
				return layers.EncodeEnvironment(), nil
			}
			return layers.EncodeEntityReferences(definitionIDs), nil
		case "psg":
			name := m.Effects[asset.Name]
			if m.Sound != nil && name != "" {
				for _, effect := range m.Sound.Effects {
					if effect.Name == name {
						return effect.Project().Encode()
					}
				}
			}
			return nil, fmt.Errorf("requires an existing named PSG effect (got %q)", name)
		default:
			return nil, fmt.Errorf("unsupported asset type %q", asset.Type)
		}
	})
	if err != nil {
		return nil, err
	}
	if tilemap.UsesPalette1(room) {
		for i := range assets {
			if assets[i].Kind == "tilemap" {
				assets[i].TilemapPalette = &alternate
			}
		}
	}
	return assets, nil
}

func writeWorkspaceAssets(root string, exports []Asset, assets []gocompile.Asset) error {
	if len(exports) == 0 {
		return nil
	}
	dir := root
	for _, part := range []string{"build", "assets"} {
		dir = filepath.Join(dir, part)
		if err := os.Mkdir(dir, 0755); err != nil && !errors.Is(err, os.ErrExist) {
			return err
		}
		info, err := os.Lstat(dir)
		if err != nil {
			return err
		}
		if !info.IsDir() {
			return fmt.Errorf("workspace output path %q must be a directory", dir)
		}
	}
	// Catch blocked destinations before replacing any part of the previous export.
	for _, export := range exports {
		path := filepath.Join(dir, filepath.Base(export.Path))
		info, err := os.Lstat(path)
		if errors.Is(err, os.ErrNotExist) {
			continue
		}
		if err != nil {
			return err
		}
		if !info.Mode().IsRegular() {
			return fmt.Errorf("workspace asset %q must be a regular file", path)
		}
	}
	staging, err := os.MkdirTemp(dir, ".smsengine-")
	if err != nil {
		return err
	}
	defer os.RemoveAll(staging)
	for i, export := range exports {
		if err := os.WriteFile(filepath.Join(staging, filepath.Base(export.Path)), assets[i].Data, 0644); err != nil {
			return err
		}
	}
	for _, export := range exports {
		name := filepath.Base(export.Path)
		if err := os.Rename(filepath.Join(staging, name), filepath.Join(dir, name)); err != nil {
			return err
		}
	}
	return nil
}

func resolveDefinitions(layers *tilemap.Layers, library *actor.Library, required bool) error {
	for i, placement := range layers.Placements {
		id := placement.DefinitionID
		kind := actor.Pickup
		if placement.Type == tilemap.Spawn {
			kind = actor.Player
		}
		if id == "" && required {
			id = "default-gem"
			if kind == actor.Player {
				id = "default-player"
			}
		}
		if id == "" {
			continue
		}
		if library != nil {
			if definition, ok := library.Entity(id); ok && definition.Kind == kind {
				layers.Placements[i].DefinitionID = id
				continue
			}
		}
		return fmt.Errorf("placement %q at (%d, %d) needs a %s definition; %q is missing or incompatible", placement.ID, placement.Row, placement.Column, kind, id)
	}
	return nil
}
