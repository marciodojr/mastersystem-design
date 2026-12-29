package rombuild

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"

	"github.com/marciodojr/mastersystem-design/internal/romkit/actor"
	"github.com/marciodojr/mastersystem-design/internal/romkit/projectassets"
	"github.com/marciodojr/mastersystem-design/internal/romkit/rombuild/gocompile"
	"github.com/marciodojr/mastersystem-design/internal/romkit/sound"
	"github.com/marciodojr/mastersystem-design/internal/romkit/tile"
	"github.com/marciodojr/mastersystem-design/internal/romkit/tilemap"
)

const ProjectVersion = 3

// Only explicit targets can opt into the Sega mapper. An omitted setting
// leaves the fixed compiler and its 32 KiB image unchanged.
var bankedKiB = map[string]int{
	"sega-64k": 64, "sega-128k": 128, "sega-256k": 256,
	"sega-512k": 512, "sega-1024k": 1024,
}

type Manifest struct {
	Cartridge    string                      `json:"cartridge,omitempty"`
	RoomName     string                      `json:"roomName,omitempty"`
	RoomID       string                      `json:"roomId,omitempty"`
	Rooms        []Room                      `json:"rooms,omitempty"`
	Palettes     *projectassets.Palettes     `json:"palettes,omitempty"`
	ActorLibrary *actor.Library              `json:"actorLibrary,omitempty"`
	Version      int                         `json:"version"`
	Sources      []string                    `json:"sources"`
	Assets       []Asset                     `json:"assets,omitempty"`
	Name         string                      `json:"name,omitempty"`
	Tiles        *tile.Patterns              `json:"tiles,omitempty"`
	Tilemap      *[][]tilemap.Cell           `json:"tilemap,omitempty"`
	Environment  [][]tilemap.EnvironmentCell `json:"environment,omitempty"`
	Scenery      [][]*tilemap.Cell           `json:"scenery,omitempty"`
	Placements   []tilemap.Placement         `json:"placements,omitempty"`
	Sound        *sound.Library              `json:"sound,omitempty"`
	Effects      map[string]string           `json:"effects,omitempty"`
}

type Asset struct {
	Room string `json:"room,omitempty"`
	Name string `json:"name"`
	Type string `json:"type"`
	Path string `json:"path"`
}

// A base map is a second view of a workspace room. Both views use
// the same Tilemap handle, hardware encoding and banked readers.
func (a Asset) kind() string {
	if a.Type == "base-tilemap" {
		return "tilemap"
	}
	return a.Type
}

// GoAssetDeclarations describes a version 3 project's assets without reading the exports.
func GoAssetDeclarations(manifestPath string) ([]byte, error) {
	manifest, err := ReadProject(manifestPath)
	if err != nil {
		return nil, err
	}
	if err := manifest.validateRoomBindings(); err != nil {
		return nil, err
	}
	assets := make([]gocompile.Asset, 0, len(manifest.Assets))
	for _, entry := range manifest.Assets {
		assets = append(assets, gocompile.Asset{Name: entry.Name, Kind: entry.kind()})
	}
	return gocompile.AssetDeclarations(assets)
}

// ReadProject parses a version 3 manifest without reading sources or assets.
func ReadProject(path string) (Manifest, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return Manifest{}, err
	}
	return ParseProject(data)
}

// ParseProject validates the exact bytes reviewed by an asset operation.
func ParseProject(data []byte) (Manifest, error) {
	var manifest Manifest
	decoder := json.NewDecoder(bytes.NewReader(data))
	decoder.DisallowUnknownFields()
	// Older version 3 files stored the Generator sample scene. Accept it
	// only on input so the next save drops it without touching playable rooms.
	input := struct {
		*Manifest
		RetiredLayout [][]int `json:"tileLayout"`
	}{Manifest: &manifest}
	if err := decoder.Decode(&input); err != nil {
		return manifest, fmt.Errorf("read project manifest: %w", err)
	}
	if err := decoder.Decode(new(any)); err != io.EOF {
		return manifest, fmt.Errorf("unexpected data after project manifest")
	}
	if manifest.Version != ProjectVersion || len(manifest.Sources) == 0 {
		return manifest, fmt.Errorf("project must use version %d and list at least one Go source", ProjectVersion)
	}
	if err := manifest.validateCartridge(); err != nil {
		return manifest, err
	}
	if _, _, err := manifest.Graphics(); err != nil {
		return manifest, err
	}
	return manifest, nil
}

func (manifest Manifest) validateCartridge() error {
	if manifest.Cartridge != "" && bankedKiB[manifest.Cartridge] == 0 {
		return fmt.Errorf("unsupported cartridge %q (omit for fixed 32 KiB or use sega-64k, sega-128k, sega-256k, sega-512k or sega-1024k)", manifest.Cartridge)
	}
	return nil
}

func resolveSources(root string, names []string) ([]string, error) {
	var sources []string
	seen := make(map[string]bool)
	for _, name := range names {
		if filepath.Ext(name) != ".go" {
			return nil, fmt.Errorf("version 3 projects require Go source files: %q", name)
		}
		path, err := projectFile(root, name)
		if err != nil {
			return nil, err
		}
		if seen[path] {
			return nil, fmt.Errorf("duplicate source %q", name)
		}
		seen[path] = true
		sources = append(sources, path)
	}
	return sources, nil
}

func projectFile(root, name string) (string, error) {
	if !filepath.IsLocal(name) {
		return "", fmt.Errorf("expected a project-relative file path, got %q", name)
	}
	canonicalRoot, err := filepath.EvalSymlinks(root)
	if err != nil {
		return "", err
	}
	path, err := filepath.EvalSymlinks(filepath.Join(canonicalRoot, name))
	if err != nil {
		return "", err
	}
	relative, err := filepath.Rel(canonicalRoot, path)
	if err != nil || !filepath.IsLocal(relative) {
		return "", fmt.Errorf("file %q resolves outside the project", name)
	}
	info, err := os.Stat(path)
	if err != nil {
		return "", err
	}
	if !info.Mode().IsRegular() {
		return "", fmt.Errorf("%q must be a regular file", name)
	}
	return path, nil
}
