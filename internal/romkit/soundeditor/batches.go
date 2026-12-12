package soundeditor

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"github.com/marciodojr/mastersystem-design/internal/romkit/assetgen"
	"github.com/marciodojr/mastersystem-design/internal/romkit/sound"
)

type batchMetadata struct {
	Role          string `json:"role"`
	Style         string `json:"style,omitempty"`
	Seed          uint64 `json:"seed"`
	RecipeVersion int    `json:"recipeVersion"`
}

func (e *editor) refreshBatches() {
	if e.batchDir == "" {
		return
	}
	entries, err := os.ReadDir(e.batchDir)
	if err != nil && !errors.Is(err, os.ErrNotExist) {
		e.report("Read batches failed: "+err.Error(), true)
		return
	}
	e.generation.saved = nil
	for _, entry := range entries {
		if !entry.IsDir() || strings.HasPrefix(entry.Name(), ".") {
			continue
		}
		path := filepath.Join(e.batchDir, entry.Name(), "batch.json")
		if _, err := os.Stat(path); err == nil {
			e.generation.saved = append(e.generation.saved, entry.Name())
		}
	}
	e.generation.savedPage = min(e.generation.savedPage, max(0, (len(e.generation.saved)-1)/batchRows))
}

func (e *editor) saveBatch() {
	if err := os.MkdirAll(e.batchDir, 0o755); err != nil {
		e.report("Save batch failed: "+err.Error(), true)
		return
	}
	role := cueRoles[e.generation.role]
	name := role
	if e.generation.style != "" {
		name = e.generation.style
	}
	prefix := fmt.Sprintf("%s-%d-", strings.ReplaceAll(strings.ToLower(name), " ", "-"), e.generation.seed)
	dir, err := os.MkdirTemp(e.batchDir, "."+prefix)
	if err != nil {
		e.report("Save batch failed: "+err.Error(), true)
		return
	}
	defer os.RemoveAll(dir)
	library := sound.Library{Version: 2, Effects: e.generation.candidates}
	if err := library.Save(filepath.Join(dir, "effects.json")); err != nil {
		e.report("Save batch failed: "+err.Error(), true)
		return
	}
	data, err := json.MarshalIndent(batchMetadata{role, e.generation.style, e.generation.seed, e.generation.recipeVersion}, "", "  ")
	if err != nil {
		e.report("Save batch failed: "+err.Error(), true)
		return
	}
	if err := os.WriteFile(filepath.Join(dir, "batch.json"), append(data, '\n'), 0o644); err != nil {
		e.report("Save batch failed: "+err.Error(), true)
		return
	}
	name = strings.TrimPrefix(filepath.Base(dir), ".")
	target := filepath.Join(e.batchDir, name)
	if err := os.Rename(dir, target); err != nil {
		e.report("Save batch failed: "+err.Error(), true)
		return
	}
	e.report("Saved "+name, false)
	e.refreshBatches()
	index := slices.Index(e.generation.saved, name)
	if index >= 0 {
		e.generation.savedPage = index / batchRows
	}
}

func (e *editor) openBatch(name string) {
	dir := filepath.Join(e.batchDir, name)
	data, err := os.ReadFile(filepath.Join(dir, "batch.json"))
	if err != nil {
		e.report("Open batch failed: "+err.Error(), true)
		return
	}
	var metadata batchMetadata
	if err := json.Unmarshal(data, &metadata); err != nil {
		e.report("Open batch failed: "+err.Error(), true)
		return
	}
	role := slices.Index(cueRoles, metadata.Role)
	if role < 0 {
		e.report("Open batch failed: unknown cue role "+metadata.Role, true)
		return
	}
	style := metadata.Style
	if style == "" {
		style = defaultCueStyle(metadata.Role)
	} else if !slices.Contains(assetgen.CueStyles(metadata.Role), style) {
		e.report("Open batch failed: unknown audio style "+style, true)
		return
	}
	library, err := sound.LoadLibrary(filepath.Join(dir, "effects.json"))
	if err != nil {
		e.report("Open batch failed: "+err.Error(), true)
		return
	}
	if len(library.Effects) > generationCount {
		e.report("Open batch failed: too many effects for the batch panel.", true)
		return
	}
	e.stop()
	e.generation.curation.pick = nil
	e.generation.role = role
	e.generation.style = style
	e.generation.seed = metadata.Seed
	e.generation.recipeVersion = metadata.RecipeVersion
	e.generation.candidates = library.Effects
	e.generation.selected, e.generation.first = 0, 0
	e.resetCueView()
	e.report("", false)
	e.refreshSoundLibrary()
	if !e.failed {
		e.report("Opened "+name, false)
	}
}
