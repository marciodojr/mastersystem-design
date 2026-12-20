package tiles

import (
	"fmt"
	"image"
	"maps"
	"slices"
	"strconv"

	"github.com/marciodojr/mastersystem-design/internal/edit"
	"github.com/marciodojr/mastersystem-design/internal/frontend/interaction"
	"github.com/marciodojr/mastersystem-design/internal/romkit/assetgen"
	"github.com/marciodojr/mastersystem-design/internal/romkit/projectassets"
	"github.com/marciodojr/mastersystem-design/internal/romkit/tile"
)

const maxVariations = 8

var (
	visualRoles      = []string{"Terrain", "Prop", "Pickup", "Hazard"}
	terrainMaterials = assetgen.VisualTypes("Terrain")
	pieceKeys        = []string{"ground_a", "ground_b", "left_edge", "wall", "right_edge", "all_five"}
	draftGrid        = image.Rect(0, 0, 32, 24)
)

type generatorPanel struct {
	open, grid, typing, locked                        bool
	view, tool, seedText                              string
	field                                             interaction.TextInput
	count, role, assetType, material, piece, selected int
	seed, groundSeed                                  uint64
	candidates                                        []tile.Project
	ground                                            tile.Project
	layout                                            [][]int
	chosen                                            [maxVariations]bool
	picked                                            *assetgen.Piece
	draft                                             assetgen.Draft
	conflict                                          *assetgen.PaletteConflict
	stroke                                            edit.Gesture
	previewNavigation
	inspector     generatorInspector
	canvas, ghost draftPicture
}

func (e *editor) openGeneration() {
	p := &e.generation
	if len(p.candidates) == 0 {
		p.count, p.view, p.grid = maxVariations, "single", true
		if !e.generateVisual(0, 0, 0, 42) {
			return
		}
	}
	p.open = true
	e.report("", false)
}
func (e *editor) closeGeneration() {
	e.generation.open = false
	e.report("", false)
}

func (e *editor) generateVisual(role, kind, material int, seed uint64) bool {
	p := &e.generation
	name := visualRoles[role]
	groundSeed := p.groundSeed
	if role == 0 {
		groundSeed = seed
	}
	projects, layout, err := assetgen.VisualCandidates(name, assetgen.VisualTypes(name)[kind], terrainMaterials[material], seed, groundSeed, p.count)
	if err != nil {
		e.report(err.Error(), true)
		return false
	}
	// Object recipes already include the scene ground. Keep it separate
	// from the stamps, including when picking a placed object in Terrain.
	p.ground = projects[0]
	if role == 0 && material != kind {
		ground, err := assetgen.Terrain(terrainMaterials[material], groundSeed, 1)
		if err != nil {
			e.report(err.Error(), true)
			return false
		}
		p.ground = ground[0]
	}
	if p.role != role {
		p.piece = 0
	}
	p.role, p.assetType, p.material = role, kind, material
	p.seed, p.groundSeed = seed, groundSeed
	p.candidates, p.layout = projects, layout
	p.blur()
	p.selectVariation(0, false)
	e.report("", false)
	return true
}

func (p *generatorPanel) blur() {
	p.field.Blur()
	p.typing = false
	p.seedText = strconv.FormatUint(p.seed, 10)
}

func (p *generatorPanel) fixed() bool { return p.role == 0 && p.piece >= 2 && p.piece <= 4 }
func (p *generatorPanel) visible() int {
	if p.fixed() {
		return 1
	}
	return len(p.candidates)
}
func (p *generatorPanel) kind() string { return assetgen.VisualTypes(visualRoles[p.role])[p.assetType] }
func (p *generatorPanel) variation(i int) []assetgen.Piece {
	parts := assetgen.Pieces(p.candidates[i], p.role == 0)
	if p.piece == 5 {
		return append(parts[2:5:5], parts[:2]...)
	}
	return parts[p.piece : p.piece+1]
}
func (p *generatorPanel) selectVariation(i int, toggle bool) {
	if !toggle || p.picked != nil {
		p.chosen = [maxVariations]bool{}
	}
	p.chosen[i] = !p.chosen[i]
	if !p.chosen[i] {
		if j := slices.Index(p.chosen[:], true); j >= 0 {
			i = j
		} else {
			p.chosen[i] = true
		}
	}
	p.selected, p.tool, p.picked = i, "stamp", nil
}

type generatorStamp struct {
	size  image.Point
	tiles []assetgen.Piece
}

func (p *generatorPanel) stamp() generatorStamp {
	if p.tool != "stamp" {
		return generatorStamp{size: image.Pt(1, 1)}
	}
	if p.picked != nil {
		return generatorStamp{image.Pt(1, 1), []assetgen.Piece{*p.picked}}
	}
	var cells []assetgen.Piece
	for i := range p.visible() {
		if p.chosen[i] {
			cells = append(cells, p.variation(i)...)
		}
	}
	size := image.Pt(len(cells), 1)
	if p.piece == 5 {
		size = image.Pt(5, len(cells)/5)
	}
	return generatorStamp{size, cells}
}

func (s generatorStamp) bounds(center image.Point) image.Rectangle {
	origin := center.Sub(s.size.Div(2))
	return image.Rectangle{Min: origin, Max: origin.Add(s.size)}
}

func (s generatorStamp) place(d assetgen.Draft, at image.Point) {
	b := s.bounds(at)
	if !b.In(draftGrid) {
		return
	}
	if len(s.tiles) == 0 {
		delete(d, at)
		return
	}
	for i, t := range s.tiles {
		d[b.Min.Add(image.Pt(i%s.size.X, i/s.size.X))] = t
	}
}

// Completed drafts are immutable. Only an in-flight stroke owns a mutable copy.
func (e *editor) commitDraft(before assetgen.Draft) {
	after := e.generation.draft
	if maps.Equal(before, after) {
		return
	}
	e.generation.conflict = nil
	if e.failed {
		e.report(tileLabels["gen_recovered"], false)
	}
	if e.recordDraft != nil {
		e.recordDraft(func(redo bool) {
			e.selectMode(tileModeGenerator)
			e.generation.conflict = nil
			e.generation.draft = before
			if redo {
				e.generation.draft = after
			}
		})
	}
}

func (e *editor) startStamp(at image.Point) {
	p := &e.generation
	if p.tool == "pick" {
		if t, ok := p.draft[at]; ok {
			p.picked, p.tool = &t, "stamp"
			if e.failed {
				e.report(tileLabels["gen_picked"], false)
			}
		} else {
			e.report("Pick a filled tile.", true)
		}
		return
	}
	stamp := p.stamp()
	if !stamp.bounds(at).In(draftGrid) {
		e.report("Move the entire stamp inside the canvas.", true)
		return
	}
	before := p.draft
	p.draft = maps.Clone(before)
	if p.draft == nil {
		p.draft = make(assetgen.Draft)
	}
	var last image.Point
	p.stroke.Begin(at, func(pt image.Point) {
		delta := pt.Sub(at)
		next := image.Pt(delta.X/stamp.size.X, delta.Y/stamp.size.Y)
		edit.GridLine(last, next, func(offset image.Point) {
			stamp.place(p.draft, at.Add(image.Pt(offset.X*stamp.size.X, offset.Y*stamp.size.Y)))
		})
		last = next
	}, func(commit bool) {
		if commit {
			e.commitDraft(before)
		} else {
			p.draft = before
		}
	})
}

func (e *editor) createGenerated() {
	palettes := e.palettes
	if palettes == nil {
		palettes = projectassets.NewPalettes(e.project.Palette)
	}
	id, err := e.generation.draft.Create(&e.project, palettes)
	if err != nil {
		if conflict, ok := err.(*assetgen.PaletteConflict); ok {
			e.generation.conflict = conflict
			e.generation.fitPreview()
		}
		e.report(err.Error(), true)
		return
	}
	e.generation.conflict = nil
	e.palettes = palettes
	e.generation.draft = nil
	e.generation.fitPreview()
	(&View{e}).RevealImportedSet(id)
	e.markDirty()
	e.report(fmt.Sprintf("Created %s · %s", e.activeSet().Name, generatedSize(e.sheet.layout.Columns, e.sheet.layout.Rows)), false)
}

func (v *View) OnDraftEdit(record func(func(bool))) { v.recordDraft = record }
func (v *View) GeneratorDraft() assetgen.Draft      { return v.generation.draft }
func (v *View) RestoreGenerator(d assetgen.Draft) {
	v.generation.conflict = nil
	v.generation.draft = d
	if len(d) > 0 {
		v.selectMode(tileModeGenerator)
		v.generation.fitPreview()
	} else {
		v.selectMode(tileModeEditor)
	}
}

func generatedSize(w, h int) string {
	if w == 1 && h == 1 {
		return "1 × 1 tile"
	}
	return fmt.Sprintf("%d × %d tiles", w, h)
}
