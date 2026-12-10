package soundeditor

import (
	"fmt"
	"image"
	"slices"
	"strings"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/inpututil"
	"github.com/marciodojr/mastersystem-design/internal/romkit/assetgen"
	"github.com/marciodojr/mastersystem-design/internal/romkit/sound"
)

const generationCount = 8

var (
	cueGroups = []struct {
		name  string
		roles []string
		core  bool
	}{
		{"Gameplay", []string{"Error", "Pickup", "Confirm", "Damage", "Attack"}, true},
		{"Movement", []string{"Jump", "Landing"}, true},
		{"Music & Events", []string{"Ambience", "Boss Battle", "Boss Victory", "Player Death", "Map Complete", "Power-up"}, false},
	}
	cueRoles         = slices.Concat(cueGroups[0].roles, cueGroups[1].roles, cueGroups[2].roles)
	generateButton   = image.Rect(396, 28, 498, 66)
	generationClose  = image.Rect(820, 29, 953, 66)
	generationNext   = image.Rect(42, 560, 182, 597)
	generationPlay   = image.Rect(196, 560, 336, 597)
	generationInsert = image.Rect(350, 560, 515, 597)
	generationSave   = image.Rect(554, 560, 684, 597)
	batchPrevious    = image.Rect(813, 560, 870, 597)
	batchNext        = image.Rect(881, 560, 938, 597)
)

type generationPanel struct {
	open          bool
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
	e.generation.open = true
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
	e.generation.selected = 0
	e.report("", false)
	return true
}

func generationRow(index int) image.Rectangle {
	y := 241 + index*39
	return image.Rect(42, y, 515, y+33)
}

func groupButton(index int) image.Rectangle {
	return image.Rect(144, 74, 277, 108).Add(image.Pt(index*143, 0))
}

func roleButton(index int) image.Rectangle {
	return image.Rect(144, 117, 267, 151).Add(image.Pt(index*132, 0))
}

func styleButton(index int) image.Rectangle {
	return image.Rect(144, 160, 277, 194).Add(image.Pt(index*143, 0))
}

func cueGroupFor(role string) int {
	for index, group := range cueGroups {
		if slices.Contains(group.roles, role) {
			return index
		}
	}
	return -1
}

func savedBatchRow(index int) image.Rectangle {
	row := generationRow(index)
	return image.Rect(554, row.Min.Y, 938, row.Max.Y)
}

func (e *editor) drawGeneration(screen *ebiten.Image) {
	e.label(screen, "Generate audio", 24, 19, 30, ink)
	e.button(screen, generationClose, "Back to editor", false)
	e.label(screen, "Audio role is the in-game use. Style is how it sounds.", 42, 55, 14, dim)
	role := cueRoles[e.generation.role]
	groupIndex := cueGroupFor(role)
	e.label(screen, "Group", 42, 83, 15, dim)
	for index, group := range cueGroups {
		e.button(screen, groupButton(index), group.name, index == groupIndex)
	}
	e.label(screen, "Audio role", 42, 126, 15, dim)
	for index, option := range cueGroups[groupIndex].roles {
		label := option
		if e.generation.curation.open {
			label = fmt.Sprintf("%s (%d)", option, e.generation.curation.roles[option])
		}
		e.button(screen, roleButton(index), label, option == role)
	}
	e.label(screen, "Style", 42, 169, 15, dim)
	for index, style := range assetgen.CueStyles(role) {
		e.button(screen, styleButton(index), style, style == e.generation.style)
	}
	e.label(screen, fmt.Sprintf("%s batch · seed %d", e.generation.style, e.generation.seed), 42, 209, 21, ink)
	e.drawBatchSidebar(screen)
	for index, effect := range e.generation.candidates {
		e.button(screen, generationRow(index), effect.Name, index == e.generation.selected && e.generation.curation.pick == nil)
	}
	play := "Preview"
	if e.player != nil {
		play = "Stop"
	}
	e.button(screen, generationNext, "New batch", false)
	if e.player == nil && e.currentCue().Loop {
		play = "Preview loop"
	}
	e.button(screen, generationPlay, play, e.player != nil)
	e.button(screen, generationInsert, "Add to project", true)
	if e.generation.curation.pick == nil {
		e.button(screen, approveCueButton, "Approve", false)
	}
	messageColor := dim
	if e.failed {
		messageColor = errorColor
	}
	if !e.embedded {
		e.label(screen, e.status, 42, 672, 15, messageColor)
	}
}

func (e *editor) updateGeneration(cursor image.Point) {
	if inpututil.IsKeyJustPressed(ebiten.KeyEscape) {
		e.closeGeneration()
		return
	}
	if inpututil.IsKeyJustPressed(ebiten.KeySpace) {
		e.preview(e.currentCue())
		return
	}
	if !inpututil.IsMouseButtonJustPressed(ebiten.MouseButtonLeft) {
		return
	}
	switch {
	case cursor.In(generationClose):
		e.closeGeneration()
	case cursor.In(generationNext):
		e.generateStyle(e.generation.role, e.generation.style, e.generation.seed+1)
	case cursor.In(generationPlay):
		e.preview(e.currentCue())
	case cursor.In(generationInsert):
		e.insertGeneratedEffect()
	case cursor.In(approveCueButton) && e.generation.curation.pick == nil:
		e.approveCue()
	default:
		if e.clickBatchSidebar(cursor) {
			return
		}
		role := cueRoles[e.generation.role]
		groupIndex := cueGroupFor(role)
		for index, group := range cueGroups {
			if cursor.In(groupButton(index)) {
				if index != groupIndex {
					e.selectGenerationRole(group.roles[0])
				}
				return
			}
		}
		for index, option := range cueGroups[groupIndex].roles {
			if cursor.In(roleButton(index)) {
				if option != role {
					e.selectGenerationRole(option)
				}
				return
			}
		}
		for index, style := range assetgen.CueStyles(cueRoles[e.generation.role]) {
			if cursor.In(styleButton(index)) {
				if style != e.generation.style {
					e.generateStyle(e.generation.role, style, e.generation.seed)
					e.refreshSoundLibrary()
				}
				return
			}
		}
		for index := range e.generation.candidates {
			if cursor.In(generationRow(index)) {
				e.stop()
				e.generation.selected = index
				e.generation.curation.pick = nil
				e.report("", false)
				break
			}
		}
	}
}

func (e *editor) selectGenerationRole(role string) {
	if e.generateCues(slices.Index(cueRoles, role), e.generation.seed) {
		e.refreshSoundLibrary()
	}
}

func (e *editor) closeGeneration() {
	e.stop()
	e.generation.open = false
	e.report("", false)
}

func (e *editor) insertGeneratedEffect() {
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
	e.report("Added "+candidate.Name, false)
}
