package soundeditor

import (
	"fmt"
	"image"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/marciodojr/mastersystem-design/internal/frontend/ui"
	"github.com/marciodojr/mastersystem-design/internal/romkit/assetlibrary"
	"github.com/marciodojr/mastersystem-design/internal/romkit/sound"
)

var (
	soundLibraryButton = image.Rect(817, 74, 938, 108)
	approveCueButton   = image.Rect(42, 610, 182, 647)
)

type soundCuration struct {
	open    bool
	total   int
	roles   map[string]int
	entries []assetlibrary.Entry
	page    int
	pick    *sound.Effect
	id      string
}

func (e *editor) currentCue() sound.Effect {
	if effect := e.generation.curation.pick; effect != nil {
		return *effect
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
	library := &panel.curation
	if e.library.Dir == "" {
		return
	}
	entries, err := e.library.Entries("sound")
	if err != nil {
		e.report("Read library failed: "+err.Error(), true)
		return
	}
	library.total = 0
	library.page = 0
	library.pick = nil
	library.entries = nil
	library.roles = make(map[string]int)
	for _, entry := range entries {
		library.roles[entry.Role]++
		if group := cueGroupFor(entry.Role); group >= 0 && cueGroups[group].core && !entry.Loop {
			library.total++
		}
		style := entry.AssetType
		if style == "" {
			style = defaultCueStyle(entry.Role)
		}
		if entry.Role == cueRoles[panel.role] && style == panel.style {
			library.entries = append(library.entries, entry)
		}
	}
}

func (e *editor) drawBatchSidebar(screen *ebiten.Image) {
	panel := &e.generation
	library := &panel.curation
	if library.open {
		e.button(screen, soundLibraryButton, "Saved batches", true)
		role := cueRoles[panel.role]
		title := fmt.Sprintf("%d of 160 approved effects · %d %s", library.total, len(library.entries), panel.style)
		if !cueGroups[cueGroupFor(role)].core {
			title = fmt.Sprintf("%d approved · %s", len(library.entries), panel.style)
		}
		e.label(screen, title, 554, 211, ui.BodyFontSize, buttonTheme.Text)
		start := library.page * generationCount
		for index, entry := range library.entries[start:min(start+generationCount, len(library.entries))] {
			e.button(screen, savedBatchRow(index), entry.Name, library.pick != nil && entry.ID == library.id)
		}
		if len(library.entries) == 0 {
			e.label(screen, "Approve a cue to see it here.", 554, 248, ui.CompactFontSize, buttonTheme.SecondaryText)
		}
		e.moveButton(screen, batchPrevious, "<", library.page > 0)
		e.moveButton(screen, batchNext, ">", start+generationCount < len(library.entries))
		return
	}
	e.button(screen, soundLibraryButton, "Library", false)
	e.label(screen, "Saved batches", 554, 211, ui.HeadingFontSize, buttonTheme.Text)
	start := panel.savedPage * generationCount
	for index, name := range panel.saved[start:min(start+generationCount, len(panel.saved))] {
		e.button(screen, savedBatchRow(index), name, false)
	}
	if len(panel.saved) == 0 {
		e.label(screen, "Saved batches appear here.", 554, 248, ui.CompactFontSize, buttonTheme.SecondaryText)
	}
	e.button(screen, generationSave, "Save batch", false)
	e.moveButton(screen, batchPrevious, "<", panel.savedPage > 0)
	e.moveButton(screen, batchNext, ">", start+generationCount < len(panel.saved))
}

func (e *editor) clickBatchSidebar(cursor image.Point) bool {
	panel := &e.generation
	library := &panel.curation
	if cursor.In(soundLibraryButton) {
		e.stop()
		library.open = !library.open
		e.report("", false)
		e.refreshSoundLibrary()
		return true
	}
	if library.open {
		return e.clickSoundLibrary(cursor)
	}
	switch {
	case cursor.In(generationSave):
		e.saveBatch()
	case cursor.In(batchPrevious) && panel.savedPage > 0:
		panel.savedPage--
	case cursor.In(batchNext) && (panel.savedPage+1)*generationCount < len(panel.saved):
		panel.savedPage++
	default:
		start := panel.savedPage * generationCount
		for index, name := range panel.saved[start:min(start+generationCount, len(panel.saved))] {
			if cursor.In(savedBatchRow(index)) {
				e.openBatch(name)
				return true
			}
		}
		return false
	}
	return true
}

func (e *editor) clickSoundLibrary(cursor image.Point) bool {
	library := &e.generation.curation
	start := library.page * generationCount
	switch {
	case cursor.In(batchPrevious) && library.page > 0:
		library.page--
	case cursor.In(batchNext) && start+generationCount < len(library.entries):
		library.page++
	default:
		for index, entry := range library.entries[start:min(start+generationCount, len(library.entries))] {
			if cursor.In(savedBatchRow(index)) {
				e.selectApprovedCue(entry)
				return true
			}
		}
		return false
	}
	return true
}

func (e *editor) selectApprovedCue(entry assetlibrary.Entry) {
	effect, err := e.library.LoadSound(entry)
	if err != nil {
		e.report("Open approved cue failed: "+err.Error(), true)
		return
	}
	e.stop()
	e.generation.curation.pick = &effect
	e.generation.curation.id = entry.ID
	e.report("Selected "+entry.Name+" from the library.", false)
}
