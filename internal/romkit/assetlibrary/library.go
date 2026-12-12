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

func (library Library) ApproveSound(entry Entry, effect sound.Effect) (bool, error) {
	entry.Kind, entry.License = "sound", "MIT"
	bytes, err := soundContent(effect)
	if err != nil {
		return false, err
	}
	entry.Loop = effect.Loop
	return library.approve(entry, bytes, func(path string) error {
		return (sound.Library{Version: 2, Effects: []sound.Effect{effect}}).Save(path)
	})
}

func soundContent(effect sound.Effect) ([]byte, error) {
	bytes, err := effect.Project().Encode()
	if err != nil {
		return nil, err
	}

	if effect.Loop {
		bytes = append(bytes, 1)
	}
	return bytes, nil
}

// SoundID returns the same content identifier used for approval without writing a file.
func SoundID(role string, effect sound.Effect) (string, error) {
	content, err := soundContent(effect)
	if err != nil {
		return "", err
	}
	return contentID(Entry{Kind: "sound", Role: role}, content), nil
}

func contentID(entry Entry, content []byte) string {
	assetType := entry.AssetType
	if entry.Kind == "sound" {
		assetType = ""
	}
	key := append([]byte(entry.Kind+"\x00"+entry.Role+"\x00"+assetType+"\x00"), content...)
	digest := sha256.Sum256(key)
	return hex.EncodeToString(digest[:])
}

func (library Library) approve(entry Entry, content []byte, save func(string) error) (bool, error) {
	if library.Dir == "" {
		return false, fmt.Errorf("library directory is empty")
	}
	entry.ID = contentID(entry, content)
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

const publishedSounds = "sound-effects"

// Sounds includes manual publications and the original curated catalog.
func (library Library) Sounds() ([]Entry, error) {
	published, err := library.Entries(publishedSounds)
	if err != nil {
		return nil, err
	}
	approved, err := library.Entries("sound")
	if err != nil {
		return nil, err
	}
	return append(published, approved...), nil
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

func (library Library) publishNamed(entry Entry, save func(string) error) error {
	added, err := library.approve(entry, []byte(strings.ToLower(entry.Name)), save)
	if err == nil && !added {
		return fmt.Errorf("a publication named %q already exists", entry.Name)
	}
	return err
}

func (library Library) LoadSound(entry Entry) (sound.Effect, error) {
	if entry.Kind != "sound" && entry.Kind != publishedSounds {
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
		return sound.Effect{}, fmt.Errorf("expected one approved sound effect")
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
