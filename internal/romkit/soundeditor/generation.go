package soundeditor

import (
	"fmt"
	"slices"
	"strings"

	"github.com/marciodojr/mastersystem-design/internal/romkit/assetgen"
	"github.com/marciodojr/mastersystem-design/internal/romkit/sound"
)

const generationCount = 8

var (
	cueGroups = []struct {
		name  string
		roles []string
	}{
		{"Gameplay", []string{"Error", "Pickup", "Confirm", "Damage", "Attack"}},
		{"Movement", []string{"Jump", "Landing"}},
		{"Music & Events", []string{"Ambience", "Boss Battle", "Boss Victory", "Player Death", "Map Complete", "Power-up"}},
	}
	cueRoles = slices.Concat(cueGroups[0].roles, cueGroups[1].roles, cueGroups[2].roles)
)

type generationPanel struct {
	fields        []cueOptions
	open          bool
	first, step   int
	menu          string
	timeline      timelineState
	approved      [generationCount]bool
	role          int
	style         string
	saved         []string
	savedPage     int
	seed          uint64
	recipeVersion int
	candidates    []sound.Effect
	selected      int
	curation      soundCuration
}

func (e *editor) openGeneration() {
	e.stop()
	if len(e.generation.candidates) == 0 && !e.generateCues(0, 42) {
		return
	}
	e.generation.curation.open = false
	e.generation.open = true
	e.resetCueView()
	e.report("", false)
	e.refreshBatches()
	e.refreshSoundLibrary()
}

func defaultCueStyle(role string) string {
	styles := assetgen.CueStyles(role)
	if len(styles) == 0 {
		return ""
	}
	return styles[0]
}

func (e *editor) generateCues(role int, seed uint64) bool {
	return e.generateStyle(role, defaultCueStyle(cueRoles[role]), seed)
}

func (e *editor) generateStyle(role int, style string, seed uint64) bool {
	library, err := assetgen.StyledCues(cueRoles[role], style, seed, generationCount)
	if err != nil {
		e.report("Generation failed: "+err.Error(), true)
		return false
	}
	e.stop()
	e.generation.curation.pick = nil
	e.generation.role = role
	e.generation.style = style
	e.generation.seed = seed
	e.generation.recipeVersion = assetgen.RecipeVersion
	e.generation.candidates = library.Effects
	e.generation.selected, e.generation.first = 0, 0
	e.resetCueView()
	e.report(fmt.Sprintf("%d sound candidates generated", len(library.Effects)), false)
	return true
}

func cueGroupFor(role string) int {
	for index, group := range cueGroups {
		if slices.Contains(group.roles, role) {
			return index
		}
	}
	return -1
}

func (e *editor) selectGenerationRole(role string) {
	if e.generateCues(slices.Index(cueRoles, role), e.generation.seed) {
		e.refreshSoundLibrary()
	}
}

func (e *editor) closeGeneration() {
	e.stop()
	e.generation.curation = soundCuration{}
	e.generation.open = false
	e.resetCueView()
	e.report("", false)
}

func (e *editor) insertGeneratedEffect() {
	e.insertCueCopy()
	e.report("Added "+e.effect().Name, false)
}

func (e *editor) insertCueCopy() {
	candidate := e.currentCue()
	name := candidate.Name
	for suffix := 2; e.project.CheckName(candidate.Name, -1) != nil; suffix++ {
		ending := fmt.Sprintf(" %d", suffix)
		candidate.Name = strings.TrimRight(name[:min(len(name), 24-len(ending))], " ") + ending
	}
	candidate.Steps = slices.Clone(candidate.Steps)
	for index := range candidate.Steps {
		candidate.Steps[index].Updates = slices.Clone(candidate.Steps[index].Updates)
	}
	e.closeGeneration()
	e.project.Effects = append(e.project.Effects, candidate)
	e.selectEffect(len(e.project.Effects) - 1)
	e.changed()
}
