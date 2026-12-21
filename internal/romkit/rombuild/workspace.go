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

// ValidateWorkspace checks the project manifest and editable assets.
func (m Manifest) ValidateWorkspace() error {
	return m.validateWorkspace(false)
}

// ValidateArtwork permits a valid drawing to be saved before it fits in
// VRAM. Builds and placement checks still use strict hardware encoding.
func (m Manifest) ValidateArtwork() error {
	return m.validateWorkspace(true)
}

func (m Manifest) validateWorkspace(editable bool) error {
	if err := m.validateCartridge(); err != nil {
		return err
	}
	if strings.TrimSpace(m.Name) == "" {
		return errors.New("project manifest requires a name")
	}
	for _, source := range m.Sources {
		path := filepath.ToSlash(filepath.Clean(source))
		if !strings.HasPrefix(path, "cmd/") && !strings.HasPrefix(path, "internal/") {
			return fmt.Errorf("project source %q must be under cmd/ or internal/", source)
		}
	}
	if m.Version != ProjectVersion {
		return fmt.Errorf("expected project version %d", ProjectVersion)
	}
	if m.Sound != nil {
		if err := m.Sound.Validate(); err != nil {
			return fmt.Errorf("project sound: %w", err)
		}
	}
	deferGraphics := false
	if editable && (m.Tilemap != nil || (m.Tiles != nil && len(m.Tiles.Tiles) > tile.MaxTiles)) {
		usage, err := m.BackgroundUsage()
		if err != nil {
			return err
		}
		deferGraphics = usage.Slots > m.PatternLimit()
	}
	_, err := m.prepareAssets("", deferGraphics)
	return err
}

// RoomLayers loads project artwork for both the editor and ROM builds.
func (m Manifest) RoomLayers() (tilemap.Layers, error) {
	if m.Tilemap == nil {
		return tilemap.Layers{}, nil
	}
	var graphics tile.Project
	if m.Tiles != nil {
		graphics = tile.Project{Tiles: m.Tiles.Tiles, Catalog: m.Tiles.Catalog}
	}
	return m.primaryRoom().Layers(graphics)
}

// SetGraphics stores the editor snapshot. The current Tile editor edits slot 0,
// so a shared slot follows that edit while an independent slot stays unchanged.
func (m *Manifest) SetGraphics(g tile.Project) error {
	g.EnsureCatalog()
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
	m.Palettes.BindSets(&g)
	if err := m.Palettes.ValidateSets(g); err != nil {
		return err
	}
	m.Tiles = &tile.Patterns{Tiles: g.Tiles, Catalog: g.Catalog}
	return nil
}

// Graphics resolves the project's only palette source for editing and export.
func (m Manifest) Graphics() (tile.Project, tile.PalettePair, error) {
	var pair tile.PalettePair
	if m.Tiles == nil && m.Palettes == nil {
		return tile.Project{}, pair, nil
	}
	if m.Name == "" || m.Tiles == nil || m.Palettes == nil {
		return tile.Project{}, pair, errors.New("project graphics require both tiles and palettes")
	}
	if m.Tiles.Catalog == nil {
		return tile.Project{}, pair, errors.New("project tiles require a catalog")
	}
	pair, err := m.Palettes.Resolve()
	if err != nil {
		return tile.Project{}, pair, err
	}
	g := tile.Project{Tiles: m.Tiles.Tiles, Catalog: m.Tiles.Catalog, Palette: pair[0]}
	for _, set := range g.Catalog.Sets {
		if set.PaletteIDs == [2]tile.PaletteID{} {
			g = g.Clone()
			m.Palettes.BindSets(&g)
			break
		}
	}
	if err := m.Palettes.ValidateSets(g); err != nil {
		return g, pair, err
	}
	return g, pair, g.Validate()
}

func (m Manifest) buildAssets(root string) ([]gocompile.Asset, error) {
	return m.prepareAssets(root, false)
}

func (m Manifest) prepareAssets(root string, deferGraphics bool) ([]gocompile.Asset, error) {
	graphics, pair, err := m.Graphics()
	if err != nil {
		return nil, err
	}
	if err := m.validateRoomBindings(); err != nil {
		return nil, err
	}
	capacity := headerOffset
	if kib := bankedKiB[m.Cartridge]; kib != 0 {
		capacity += kib*1024 - CartridgeSize
	}
	if m.Name == "" {
		return loadAssets(root, m.Assets, capacity)
	}
	var tiles []byte
	cram := pair.CRAM()
	alternate := pair[1]

	var actorData []byte
	var definitionIDs map[string]byte
	for _, asset := range m.Assets {
		if asset.Type != "actorlib" {
			continue
		}
		if m.ActorLibrary == nil {
			return nil, fmt.Errorf("asset %q requires an actorLibrary", asset.Name)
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
	rooms, err := m.encodeRooms(&graphics, pair, deferGraphics)
	if err != nil {
		return nil, err
	}
	if m.Tiles != nil && !deferGraphics {
		var err error
		tiles, _, err = graphics.Encode()
		if err != nil {
			return nil, err
		}
	}
	paths := make(map[string]bool)
	assets, err := collectAssets(m.Assets, capacity, deferGraphics, func(asset Asset, _ int) ([]byte, error) {
		path := filepath.Clean(asset.Path)
		if filepath.Dir(path) != filepath.Join("build", "assets") || paths[path] {
			return nil, fmt.Errorf("requires a unique file under build/assets")
		}
		paths[path] = true
		room := rooms[asset.Room]
		switch asset.Type {
		case "tiles":
			if m.Tiles == nil {
				return nil, fmt.Errorf("requires project tiles")
			}
			return tiles, nil
		case "palette":
			return cram[:tile.Colors:tile.Colors], nil
		case "palette1":
			if m.Tiles == nil {
				return nil, fmt.Errorf("requires project tiles")
			}
			return cram[tile.Colors:], nil
		case "tilemap":
			if m.Tilemap == nil {
				return nil, fmt.Errorf("requires a tilemap")
			}
			return room.background, nil
		case "base-tilemap":
			return room.base, nil
		case "actorlib":
			return actorData, nil
		case "environment", "entities":
			if m.Tilemap == nil {
				return nil, fmt.Errorf("requires a tilemap")
			}
			if asset.Type == "environment" {
				return room.layers.EncodeEnvironment(), nil
			}
			return room.layers.EncodeEntityReferences(definitionIDs), nil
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
	for i := range assets {
		if assets[i].Kind == "tilemap" && tilemap.UsesPalette1(assets[i].Data) {
			assets[i].TilemapPalette = &alternate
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
			return fmt.Errorf("project output path %q must be a directory", dir)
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
			return fmt.Errorf("project asset %q must be a regular file", path)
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

func validateDefinitions(placements []tilemap.Placement, library *actor.Library) error {
	for _, placement := range placements {
		id := placement.DefinitionID
		kind := actor.Pickup
		if placement.Type == tilemap.Spawn {
			kind = actor.Player
		}
		if id == "" {
			return fmt.Errorf("placement %q at (%d, %d) requires an explicit definition", placement.ID, placement.Row, placement.Column)
		}
		if library != nil {
			if definition, ok := library.Entity(id); ok && definition.Kind == kind {
				continue
			}
		}
		return fmt.Errorf("placement %q at (%d, %d) needs a %s definition; %q is missing or incompatible", placement.ID, placement.Row, placement.Column, kind, id)
	}
	return nil
}
