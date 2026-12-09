// Package assetlibrary stores approved, editable ROM kit assets.
package assetlibrary

import (
	"cmp"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"slices"

	"github.com/marciodojr/mastersystem-design/internal/romkit/sound"
	"github.com/marciodojr/mastersystem-design/internal/romkit/tile"
)

const DefaultDir = "romkit/library"

type Entry struct {
	ID            string  `json:"id"`
	Name          string  `json:"name"`
	Kind          string  `json:"kind"`
	Role          string  `json:"role"`
	AssetType     string  `json:"assetType,omitempty"`
	RoomMaterial  string  `json:"roomMaterial,omitempty"`
	RoomSeed      *uint64 `json:"roomSeed,omitempty"`
	RecipeVersion int     `json:"recipeVersion"`
	Seed          uint64  `json:"seed"`
	Candidate     int     `json:"candidate"`
	Layout        [][]int `json:"layout,omitempty"`
	License       string  `json:"license"`
	Loop          bool    `json:"loop,omitempty"`
}

type Library struct{ Dir string }

func (library Library) ApproveTile(entry Entry, project tile.Project) (bool, error) {
	entry.Kind = "tiles"
	if len(project.Tiles) == 0 {
		return false, fmt.Errorf("visual entry has no tiles")
	}
	for _, pattern := range project.Tiles {
		for _, color := range pattern {
			if color >= tile.Colors {
				return false, fmt.Errorf("visual entry contains invalid palette index %d", color)
			}
		}
	}
	// Normalize object art to rendered colors, ignoring the floor and the
	// other room tiles. An object should count once across preview materials.
	var content []byte
	if entry.Role == "Terrain" {
		for _, pattern := range project.Tiles {
			for _, color := range pattern {
				content = append(content, project.Palette[color])
			}
		}
	} else {
		pattern := project.Tiles[len(project.Tiles)-1]
		for _, color := range pattern {
			if color == 2 {
				content = append(content, 0xff)
			} else {
				content = append(content, project.Palette[color])
			}
		}
	}
	return library.approve(entry, content, project.Save)
}

func (library Library) ApproveSound(entry Entry, effect sound.Effect) (bool, error) {
	entry.Kind = "sound"
	bytes, err := effect.Project().Encode()
	if err != nil {
		return false, err
	}
	entry.Loop = effect.Loop
	if effect.Loop {
		bytes = append(bytes, 1)
	}
	return library.approve(entry, bytes, func(path string) error {
		return (sound.Library{Version: 2, Effects: []sound.Effect{effect}}).Save(path)
	})
}

func (library Library) approve(entry Entry, content []byte, save func(string) error) (bool, error) {
	if library.Dir == "" {
		return false, fmt.Errorf("library directory is empty")
	}
	assetType := entry.AssetType
	if entry.Kind == "sound" {
		assetType = ""
	}
	key := append([]byte(entry.Kind+"\x00"+entry.Role+"\x00"+assetType+"\x00"), content...)
	digest := sha256.Sum256(key)
	entry.ID = hex.EncodeToString(digest[:])
	entry.License = "MIT"
	parent := filepath.Join(library.Dir, entry.Kind)
	if err := os.MkdirAll(parent, 0o755); err != nil {
		return false, err
	}
	target := filepath.Join(parent, entry.ID)
	if _, err := os.Stat(filepath.Join(target, "entry.json")); err == nil {
		return false, nil
	} else if !errors.Is(err, os.ErrNotExist) {
		return false, err
	}
	stage, err := os.MkdirTemp(parent, ".approve-")
	if err != nil {
		return false, err
	}
	defer os.RemoveAll(stage)
	if err := save(filepath.Join(stage, "project.json")); err != nil {
		return false, err
	}
	data, err := json.MarshalIndent(entry, "", "  ")
	if err != nil {
		return false, err
	}
	if err := os.WriteFile(filepath.Join(stage, "entry.json"), append(data, '\n'), 0o644); err != nil {
		return false, err
	}
	if err := os.Rename(stage, target); err != nil {
		if _, existingErr := os.Stat(filepath.Join(target, "entry.json")); existingErr == nil {
			return false, nil
		}
		return false, err
	}
	return true, nil
}

func (library Library) Entries(kind string) ([]Entry, error) {
	if library.Dir == "" {
		return nil, nil
	}
	root := filepath.Join(library.Dir, kind)
	items, err := os.ReadDir(root)
	if errors.Is(err, os.ErrNotExist) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	var entries []Entry
	for _, item := range items {
		id := item.Name()
		if !item.IsDir() || len(id) != sha256.Size*2 {
			continue
		}
		data, err := os.ReadFile(filepath.Join(root, id, "entry.json"))
		if err != nil {
			return nil, err
		}
		var entry Entry
		if err := json.Unmarshal(data, &entry); err != nil {
			return nil, fmt.Errorf("%s: %w", id, err)
		}
		if entry.ID != id || entry.Kind != kind {
			return nil, fmt.Errorf("library entry %s has mismatched ID or kind", id)
		}
		entries = append(entries, entry)
	}
	slices.SortFunc(entries, func(a, b Entry) int {
		if order := cmp.Compare(a.Name, b.Name); order != 0 {
			return order
		}
		return cmp.Compare(a.ID, b.ID)
	})
	return entries, nil
}

func (library Library) LoadTile(entry Entry) (tile.Project, error) {
	return tile.Load(library.projectPath("tiles", entry.ID))
}

func (library Library) LoadSound(entry Entry) (sound.Effect, error) {
	project, err := sound.LoadLibrary(library.projectPath("sound", entry.ID))
	if err != nil {
		return sound.Effect{}, err
	}
	if len(project.Effects) != 1 {
		return sound.Effect{}, fmt.Errorf("expected one approved sound effect")
	}
	return project.Effects[0], nil
}

func (library Library) projectPath(kind, id string) string {
	return filepath.Join(library.Dir, kind, id, "project.json")
}
