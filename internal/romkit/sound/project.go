// Package sound authors and encodes short SMS PSG effects.
package sound

import (
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"slices"
)

// Update supplies a complete period or noise control value and attenuation
// for one channel. Channels 0–2 are tone and channel 3 is noise.
type Update struct {
	Channel     int `json:"channel"`
	Value       int `json:"value"`
	Attenuation int `json:"attenuation"`
}

type Step struct {
	Frames  uint16   `json:"frames"`
	Updates []Update `json:"updates"`
}

type Project struct {
	Version int    `json:"version"`
	Steps   []Step `json:"steps"`
}

func NewProject() Project {
	return Project{Version: 1, Steps: []Step{
		{Frames: 30, Updates: []Update{{Channel: 0, Value: 254, Attenuation: 4}}},
	}}
}

func Load(path string) (Project, error) {
	file, err := os.Open(path)
	if err != nil {
		return Project{}, err
	}
	defer file.Close()
	decoder := json.NewDecoder(file)
	decoder.DisallowUnknownFields()
	var project Project
	if err := decoder.Decode(&project); err != nil {
		return Project{}, err
	}
	if err := decoder.Decode(new(any)); err != io.EOF {
		return Project{}, fmt.Errorf("unexpected data after sound project")
	}
	return project, project.validate()
}

// Save replaces the project file only after writing the complete document.
func (project Project) Save(path string) error {
	if err := project.validate(); err != nil {
		return err
	}
	return saveJSON(path, project)
}

func saveJSON(path string, value any) error {
	dir := filepath.Dir(path)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return err
	}
	file, err := os.CreateTemp(dir, ".sound-project-")
	if err != nil {
		return err
	}
	defer os.Remove(file.Name())
	encoder := json.NewEncoder(file)
	encoder.SetIndent("", "  ")
	if err := encoder.Encode(value); err != nil {
		file.Close()
		return err
	}
	if err := file.Close(); err != nil {
		return err
	}
	return os.Rename(file.Name(), path)
}

// Export creates a new effect snapshot in dir and returns its file path.
func (project Project) Export(dir string) (string, error) {
	data, err := project.Encode()
	if err != nil {
		return "", err
	}
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return "", err
	}
	file, err := os.CreateTemp(dir, ".effect-")
	if err != nil {
		return "", err
	}
	defer os.Remove(file.Name())
	if _, err := file.Write(data); err != nil {
		file.Close()
		return "", err
	}
	if err := file.Close(); err != nil {
		return "", err
	}
	output := filepath.Join(dir, filepath.Base(file.Name())[1:]+".psg")
	if err := os.Rename(file.Name(), output); err != nil {
		return "", err
	}
	return output, nil
}

func (project Project) validate() error {
	if project.Version != 1 || len(project.Steps) == 0 {
		return fmt.Errorf("sound project must use version 1 and contain at least one step")
	}
	for index, step := range project.Steps {
		if step.Frames == 0 {
			return fmt.Errorf("step %d must last at least one frame", index+1)
		}
		var seen [4]bool
		for _, update := range step.Updates {
			channel := update.Channel
			if channel < 0 || channel >= len(seen) || seen[channel] {
				return fmt.Errorf("step %d has an invalid or duplicate channel %d", index+1, channel+1)
			}
			seen[channel] = true
			if update.Attenuation < 0 || update.Attenuation > 15 {
				return fmt.Errorf("step %d channel %d attenuation must be 0–15", index+1, channel+1)
			}
			low, high := 1, 1023
			if channel == 3 {
				low, high = 0, 7
			}
			if update.Value < low || update.Value > high {
				return fmt.Errorf("step %d channel %d value must be %d–%d", index+1, channel+1, low, high)
			}
		}
	}
	return nil
}

// Encode produces frame records for the kit's PSG player.
func (project Project) Encode() ([]byte, error) {
	if err := project.validate(); err != nil {
		return nil, err
	}
	var data []byte
	for _, step := range project.Steps {
		ordered := slices.Clone(step.Updates)
		slices.SortFunc(ordered, func(a, b Update) int { return a.Channel - b.Channel })
		var writes []byte
		for _, update := range ordered {
			latch := byte(0x80 | update.Channel<<5)
			writes = append(writes, latch|byte(update.Value&15))
			if update.Channel != 3 {
				writes = append(writes, byte(update.Value>>4))
			}
			writes = append(writes, latch|0x10|byte(update.Attenuation))
		}
		frames := int(step.Frames)
		data = append(data, byte(min(frames, 255)), byte(len(writes)))
		data = append(data, writes...)
		for frames -= 255; frames > 0; frames -= 255 {
			data = append(data, byte(min(frames, 255)), 0)
		}
	}
	return append(data, 0), nil
}
