package soundeditor

import (
	"fmt"
	"slices"
	"strings"

	"github.com/marciodojr/mastersystem-design/internal/frontend/ui"
	"github.com/marciodojr/mastersystem-design/internal/romkit/assetlibrary"
	"github.com/marciodojr/mastersystem-design/internal/romkit/sound"
)

type soundCuration struct {
	open, publish    bool
	input            ui.TextInput
	query, name      string
	entries, matches []assetlibrary.Entry
	page, index      int
	pick             *sound.Effect
}

func (e *editor) currentCue() sound.Effect {
	if p := &e.generation.curation; p.open {
		if p.pick == nil {
			return sound.Effect{}
		}
		return *p.pick
	}
	return e.generation.candidates[e.generation.selected]
}

func (e *editor) approveCue() {
	effect := e.currentCue()
	panel := &e.generation
	entry := assetlibrary.Entry{
		Name: fmt.Sprintf("%s · %d", effect.Name, panel.seed), Role: cueRoles[panel.role], AssetType: panel.style,
		Seed: panel.seed, RecipeVersion: panel.recipeVersion, Candidate: panel.selected + 1,
	}
	added, err := e.library.ApproveSound(entry, effect)
	if err != nil {
		e.report("Approval failed: "+err.Error(), true)
		return
	}
	e.report("", false)
	e.refreshSoundLibrary()
	if e.failed {
		return
	}
	if added {
		e.report("Approved "+effect.Name, false)
	} else {
		e.report("This candidate is already approved.", false)
	}
}

func (e *editor) refreshSoundLibrary() {
	panel := &e.generation
	panel.approved = [generationCount]bool{}
	if e.library.Dir == "" {
		return
	}
	entries, err := e.library.Entries("sound")
	if err != nil {
		e.report("Read library failed: "+err.Error(), true)
		return
	}
	ids := make(map[string]bool, len(entries))
	for _, entry := range entries {
		ids[entry.ID] = true
	}
	for i, effect := range panel.candidates {
		id, err := assetlibrary.SoundID(cueRoles[panel.role], effect)
		panel.approved[i] = err == nil && ids[id]
	}
}

func (e *editor) openSoundLibrary() {
	e.generation.open = true
	e.generation.curation = soundCuration{open: true}
	e.loadSounds()
}

func (e *editor) loadSounds() {
	e.report("", false)
	e.stop()
	e.resetCueView()
	p := &e.generation.curation
	p.publish = false
	p.pick = nil
	p.entries = nil
	p.matches = nil
	p.page = 0
	p.index = -1
	entries, err := e.library.Sounds()
	if err != nil {
		e.report("Read sound library failed: "+err.Error(), true)
		return
	}
	p.entries = entries
	e.filterSounds()
}

func libraryStyle(entry assetlibrary.Entry) string {
	if entry.Kind == "sound" && entry.AssetType == "" {
		return defaultCueStyle(entry.Role)
	}
	return entry.AssetType
}

func (e *editor) filterSounds() {
	p := &e.generation.curation
	p.matches = p.matches[:0]
	words := strings.Fields(strings.ToLower(p.query))
	for _, entry := range p.entries {
		text := strings.ToLower(entry.Name + " " + entry.Role + " " + libraryStyle(entry))
		if !slices.ContainsFunc(words, func(word string) bool { return !strings.Contains(text, word) }) {
			p.matches = append(p.matches, entry)
		}
	}
	p.page = 0
	e.selectLibrarySound(0)
}

func (e *editor) startPublishing() {
	p := &e.generation.curation
	p.publish = true
	p.page = e.selectedEffect / libraryRows
	e.selectLibrarySound(e.selectedEffect)
}

func (e *editor) selectLibrarySound(i int) {
	p := &e.generation.curation
	e.stop()
	e.resetCueView()
	p.index = i
	p.pick = nil
	if p.publish {
		effect := e.project.Effects[i]
		p.pick = &effect
		p.name = effect.Name
	} else if i < len(p.matches) {
		effect, err := e.library.LoadSound(p.matches[i])
		if err != nil {
			e.report("Open library sound failed: "+err.Error(), true)
			return
		}
		p.pick = &effect
	}
}

func (e *editor) libraryAction(action string) {
	p := &e.generation.curation
	if p.pick == nil {
		return
	}
	switch action {
	case "preview":
		e.preview(*p.pick)
	case "import":
		if !p.publish {
			e.insertCueCopy()
			e.report("Imported "+e.effect().Name+". Save to keep the copy.", false)
		}
	case "publish":
		if !p.publish {
			return
		}
		e.stop()
		if err := e.library.PublishSound(p.name, *p.pick); err != nil {
			e.report("Publish failed: "+err.Error(), true)
			return
		}
		e.report("Published "+strings.TrimSpace(p.name), false)
	}
}
