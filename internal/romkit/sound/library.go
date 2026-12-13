package sound

import (
	"bytes"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
)

// Effect is a named sequence of PSG steps in a sound library.
type Effect struct {
	Name  string `json:"name"`
	Loop  bool   `json:"loop,omitempty"`
	Steps []Step `json:"steps"`
}

// InsertStepAfter adds a step with the source duration. A duplicate owns its
// channel updates. A blank step holds the previous PSG state.
func (effect *Effect) InsertStepAfter(index int, duplicate bool) error {
	if index < 0 || index >= len(effect.Steps) {
		return fmt.Errorf("invalid sound step %d", index)
	}
	source := effect.Steps[index]
	next := Step{Frames: source.Frames}
	if duplicate {
		next.Updates = slices.Clone(source.Updates)
	}
	effect.Steps = slices.Insert(effect.Steps, index+1, next)
	return nil
}

// Project returns the single-effect representation used by the PSG encoder.
func (effect Effect) Project() Project {
	return Project{Version: 1, Steps: effect.Steps}
}

// Library is the editable collection of effects opened by the sound editor.
type Library struct {
	Version int      `json:"version"`
	Effects []Effect `json:"effects"`
}

func NewLibrary() Library {
	return Library{Version: 2, Effects: []Effect{{Name: "Effect 1", Steps: NewProject().Steps}}}
}

// LoadLibrary opens a named collection or wraps a legacy single effect.
func LoadLibrary(path string) (Library, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return Library{}, err
	}
	var header struct{ Version int }
	if err := json.Unmarshal(data, &header); err != nil {
		return Library{}, err
	}
	decoder := json.NewDecoder(bytes.NewReader(data))
	decoder.DisallowUnknownFields()
	if header.Version == 1 {
		var project Project
		if err := decoder.Decode(&project); err != nil {
			return Library{}, err
		}
		return Library{Version: 2, Effects: []Effect{{Name: "Effect 1", Steps: project.Steps}}}, project.validate()
	}
	var library Library
	if err := decoder.Decode(&library); err != nil {
		return Library{}, err
	}
	return library, library.Validate()
}

// CheckName validates an effect name against the library, excluding the selected index.
func (library Library) CheckName(name string, selected int) error {
	if len(name) == 0 || len(name) > 24 || strings.TrimSpace(name) != name {
		return fmt.Errorf("enter a name from 1 to 24 characters")
	}
	for _, char := range name {
		if !(char >= 'a' && char <= 'z' || char >= 'A' && char <= 'Z' ||
			char >= '0' && char <= '9' || char == ' ' || char == '-' || char == '_') {
			return fmt.Errorf("use only letters, numbers, spaces, hyphens, or underscores")
		}
	}
	for index, effect := range library.Effects {
		if index != selected && strings.EqualFold(effect.Name, name) {
			return fmt.Errorf("an effect already uses that name")
		}
	}
	return nil
}

// Validate checks the editable effects and their names.
func (library Library) Validate() error {
	if library.Version != 2 || len(library.Effects) == 0 {
		return fmt.Errorf("sound library must use version 2 and contain at least one effect")
	}
	for index, effect := range library.Effects {
		if err := library.CheckName(effect.Name, index); err != nil {
			return fmt.Errorf("effect %d: %w", index+1, err)
		}
		if err := effect.Project().validate(); err != nil {
			return fmt.Errorf("effect %q: %w", effect.Name, err)
		}
	}
	return nil
}

// Save writes the complete library before replacing the project file.
func (library Library) Save(path string) error {
	if err := library.Validate(); err != nil {
		return err
	}
	return saveJSON(path, library)
}

// Export publishes a snapshot directory with one independent PSG stream per effect.
func (library Library) Export(dir string) (string, error) {
	if err := library.Validate(); err != nil {
		return "", err
	}
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return "", err
	}
	staging, err := os.MkdirTemp(dir, ".effects-")
	if err != nil {
		return "", err
	}
	defer os.RemoveAll(staging)
	for index, effect := range library.Effects {
		data, err := effect.Project().Encode()
		if err != nil {
			return "", err
		}
		name := fmt.Sprintf("%02d-%s.psg", index+1, effect.Name)
		if err := os.WriteFile(filepath.Join(staging, name), data, 0o644); err != nil {
			return "", err
		}
	}
	output := filepath.Join(dir, strings.TrimPrefix(filepath.Base(staging), "."))
	if err := os.Rename(staging, output); err != nil {
		return "", err
	}
	return output, nil
}
