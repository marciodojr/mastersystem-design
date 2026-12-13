// Package assetlibrary stores published, editable ROM kit assets.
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
	"strings"

	"github.com/marciodojr/mastersystem-design/internal/romkit/sound"
)

const DefaultDir = "romkit/library"

type Entry struct {
	ID            string `json:"id"`
	Name          string `json:"name"`
	Kind          string `json:"kind"`
	Role          string `json:"role"`
	AssetType     string `json:"assetType,omitempty"`
	RecipeVersion int    `json:"recipeVersion"`
	Seed          uint64 `json:"seed"`
	Candidate     int    `json:"candidate"`
	License       string `json:"license,omitempty"`
	Loop          bool   `json:"loop,omitempty"`
}

type Library struct{ Dir string }

func (library Library) publishNamed(entry Entry, save func(string) error) error {
	if library.Dir == "" {
		return fmt.Errorf("library directory is empty")
	}
	// Named IDs hash kind, empty role, empty asset type and the folded name.
	// Keep all three separators for compatibility with existing publications.
	digest := sha256.Sum256([]byte(entry.Kind + "\x00\x00\x00" + strings.ToLower(entry.Name)))
	entry.ID = hex.EncodeToString(digest[:])
	return library.publish(entry, save)
}

func (library Library) publish(entry Entry, save func(string) error) error {
	conflict := fmt.Errorf("a publication named %q already exists", entry.Name)
	parent := filepath.Join(library.Dir, entry.Kind)
	if err := os.MkdirAll(parent, 0o755); err != nil {
		return err
	}
	target := filepath.Join(parent, entry.ID)
	if _, err := os.Stat(filepath.Join(target, "entry.json")); err == nil {
		return conflict
	} else if !errors.Is(err, os.ErrNotExist) {
		return err
	}
	stage, err := os.MkdirTemp(parent, ".publish-")
	if err != nil {
		return err
	}
	defer os.RemoveAll(stage)
	if err := save(filepath.Join(stage, "project.json")); err != nil {
		return err
	}
	data, err := json.MarshalIndent(entry, "", "  ")
	if err != nil {
		return err
	}
	if err := os.WriteFile(filepath.Join(stage, "entry.json"), append(data, '\n'), 0o644); err != nil {
		return err
	}
	if err := os.Rename(stage, target); err != nil {
		if _, existingErr := os.Stat(filepath.Join(target, "entry.json")); existingErr == nil {
			return conflict
		}
		return err
	}
	return nil
}

func (library Library) entries(kind string) ([]Entry, error) {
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

const publishedSounds = "sound-effects"

// Sounds lists the named effects published through the Sound Editor.
func (library Library) Sounds() ([]Entry, error) {
	return library.entries(publishedSounds)
}

// PublishSound stores a named snapshot without changing the local effect or its bindings.
func (library Library) PublishSound(name string, effect sound.Effect) error {
	name = strings.TrimSpace(name)
	effect.Name = name
	snapshot := sound.Library{Version: 2, Effects: []sound.Effect{effect}}
	if err := snapshot.Validate(); err != nil {
		return err
	}
	return library.publishNamed(Entry{Kind: publishedSounds, Name: name, Loop: effect.Loop}, snapshot.Save)
}

func (library Library) LoadSound(entry Entry) (sound.Effect, error) {
	if entry.Kind != publishedSounds {
		return sound.Effect{}, fmt.Errorf("invalid sound library entry")
	}
	if err := validateID(entry.ID); err != nil {
		return sound.Effect{}, err
	}
	project, err := sound.LoadLibrary(library.projectPath(entry.Kind, entry.ID))
	if err != nil {
		return sound.Effect{}, err
	}
	if len(project.Effects) != 1 {
		return sound.Effect{}, fmt.Errorf("expected one sound effect")
	}
	return project.Effects[0], nil
}

func (library Library) projectPath(kind, id string) string {
	return filepath.Join(library.Dir, kind, id, "project.json")
}

func validateID(id string) error {
	if len(id) != sha256.Size*2 {
		return fmt.Errorf("invalid library ID")
	}
	if _, err := hex.DecodeString(id); err != nil {
		return fmt.Errorf("invalid library ID")
	}
	return nil
}
