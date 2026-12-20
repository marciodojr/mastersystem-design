package tiles

import (
	"image"
	"maps"
	"reflect"
	"testing"

	"github.com/marciodojr/mastersystem-design/internal/frontend/interaction"
	"github.com/marciodojr/mastersystem-design/internal/frontend/ui"
	"github.com/marciodojr/mastersystem-design/internal/romkit/assetgen"
)

func TestObjectBatchKeepsPreviewRoomAcrossSeeds(t *testing.T) {
	editor := editor{}
	editor.openGeneration()
	for _, role := range []int{1, 2, 3} {
		if !editor.generateVisual(role, 0, 2, 42) {
			t.Fatal(editor.status)
		}
		before := editor.generation.candidates
		layout := editor.generation.layout
		if !editor.generateVisual(role, 0, 2, 43) {
			t.Fatal(editor.status)
		}
		after := editor.generation.candidates
		if reflect.DeepEqual(before, after) {
			t.Fatalf("reroll did not change the %s candidates", visualRoles[role])
		}
		if !reflect.DeepEqual(layout, editor.generation.layout) {
			t.Fatalf("reroll moved %s tiles in the room", visualRoles[role])
		}
		for index, project := range after {
			objectSlot := len(project.Tiles) - 1
			if !reflect.DeepEqual(before[index].Tiles[:objectSlot], project.Tiles[:objectSlot]) ||
				!reflect.DeepEqual(before[index].Palette[:7], project.Palette[:7]) {
				t.Fatalf("reroll changed the room backdrop for %s", visualRoles[role])
			}
		}
	}
}

func TestGeneratedSheetKeepsPendingDrawing(t *testing.T) {
	e := commandView(t)
	e.project.Tiles[0][0] = 1
	original := e.project.Clone()
	e.dirty = true
	e.selectMode(tileModeGenerator)
	p := &e.generation
	p.piece = 5
	sample := p.variation(0)
	e.startStamp(image.Pt(8, 2))
	p.stroke.Release()
	e.createGenerated()
	if p.open || !e.dirty || e.activeSet().Name != "Tile set 01" || len(e.sheet.layout.Cells) != 5 {
		t.Fatal(e.status)
	}
	if !reflect.DeepEqual(e.project.Tiles, original.Tiles) || e.project.Palette != original.Palette {
		t.Fatal("existing pixels or game palette changed")
	}
	for i, piece := range sample {
		palette := e.sheetPalette(i)
		for j, ink := range piece.Pixels {
			if palette[e.sheet.pixels[i][j]] != piece.Palette[ink] {
				t.Fatalf("changed color at %d,%d", i, j)
			}
		}
	}
}

func TestGeneratorStripsAndGestures(t *testing.T) {
	e := commandView(t)
	e.selectMode(tileModeGenerator)
	p := &e.generation
	l := e.layout()
	var edits []func(bool)
	e.recordDraft = func(f func(bool)) { edits = append(edits, f) }
	click := generatorClick(t, e)
	click(fieldBounds(p.layoutInspector(l.inspector).piece), false)
	click(p.inspector.menu.Row(5), false)
	// Select in reverse order. Rows follow card order, independent of click order.
	click(l.candidate(2, 8), false)
	click(l.candidate(0, 8), true)
	stamp := p.stamp()
	if stamp.size != image.Pt(5, 2) || len(stamp.tiles) != 10 {
		t.Fatal("expected two complete strips", stamp.size)
	}
	for row, variation := range []int{0, 2} {
		for col, recipeSlot := range []int{3, 2, 4, 0, 1} {
			if stamp.tiles[row*5+col].Pixels != p.candidates[variation].Tiles[recipeSlot] {
				t.Fatalf("wrong strip order at column %d row %d", col, row)
			}
		}
	}
	e.startStamp(image.Pt(0, 0))
	if !e.failed || p.stroke.Active() || len(p.draft) != 0 {
		t.Fatal("clipped edge stamp")
	}
	start := image.Pt(4, 3)
	e.startStamp(start)
	p.stroke.Route(true, true, start.Add(image.Pt(11, 0)), true)
	p.stroke.Release()
	if e.failed || e.status != tileLabels["gen_recovered"] {
		t.Fatal("successful placement kept the edge rejection", e.status)
	}
	if len(edits) != 1 || len(p.draft) != 30 || p.draft.Bounds().Size() != image.Pt(15, 2) {
		t.Fatal("drag did not interpolate three complete stamps")
	}
	e.startStamp(start)
	p.stroke.Release()
	if len(edits) != 1 {
		t.Fatal("repeating an identical strip added an undo step")
	}
	placed := maps.Clone(p.draft)
	e.dispatch("pick", l)
	e.startStamp(image.Pt(31, 23))
	if !e.failed || p.tool != "pick" {
		t.Fatal("empty pick should allow retry")
	}
	e.startStamp(start)
	if e.failed || e.status != tileLabels["gen_picked"] || len(edits) != 1 {
		t.Fatal("pick failed to clear previous warning or added an edit")
	}
	if p.stamp().size != image.Pt(1, 1) || p.stamp().tiles[0] != placed[start] {
		t.Fatal("pick lost artwork")
	}
	e.dispatch("erase", l)
	e.startStamp(start)
	e.Events = interaction.Input{Keys: []string{"Escape"}}
	e.UpdateAt(0, 0)
	if !maps.Equal(placed, p.draft) || p.stroke.Active() {
		t.Fatal("Escape committed erasure")
	}
	e.startStamp(start)
	if !(&View{e}).CancelGeneratorStroke() || !maps.Equal(placed, p.draft) {
		t.Fatal("focus loss committed erasure")
	}
	e.startStamp(start)
	e.selectMode(tileModeEditor)
	e.selectMode(tileModeGenerator)
	if !maps.Equal(placed, p.draft) || len(edits) != 1 {
		t.Fatal("switch committed erasure")
	}
	e.startStamp(start)
	p.stroke.Release()
	if len(p.draft) != 29 || len(edits) != 2 {
		t.Fatal("eraser did not remove a single cell")
	}
	e.dispatch("clear", l)
	if len(p.draft) != 0 || len(edits) != 3 || e.commands.Enabled("tile.generator.create") {
		t.Fatal("clear must empty the draft once")
	}
	edits[2](false)
	edits[1](false)
	if !maps.Equal(placed, p.draft) {
		t.Fatal("undo clear and erase lost draft")
	}
	edits[0](false)
	edits[0](true)
	if !maps.Equal(placed, p.draft) {
		t.Fatal("gesture replay changed draft")
	}
}

func generatorSend(t *testing.T, e *editor) func(image.Point, interaction.Input) {
	t.Helper()
	return func(at image.Point, in interaction.Input) {
		t.Helper()
		in.Cursor = at
		e.Events = in
		if err := e.UpdateAt(at.X, at.Y); err != nil {
			t.Fatal(err)
		}
	}
}

func generatorClick(t *testing.T, e *editor) func(image.Rectangle, bool) {
	t.Helper()
	send := generatorSend(t, e)
	return func(b image.Rectangle, primary bool) {
		t.Helper()
		if b.Empty() {
			t.Fatal("missing control")
		}
		at := b.Min.Add(b.Size().Div(2))
		send(at, interaction.Input{Left: interaction.Button{Clicked: true, Down: true}, Primary: primary})
		send(at, interaction.Input{})
	}
}

func TestGeneratorTerrainAfterPickup(t *testing.T) {
	for _, size := range []image.Point{{848, 520}, {1160, 720}} {
		t.Run(size.String(), func(t *testing.T) {
			e := commandView(t)
			e.Layout(size.X, size.Y)
			e.selectMode(tileModeGenerator)
			p := &e.generation
			panel := func() generationLayout { return p.layoutInspector(e.layout().inspector) }
			click := generatorClick(t, e)
			steps := 0
			e.recordDraft = func(func(bool)) { steps++ }
			click(splitRow(panel().categories, 2, 4), false)
			if p.kind() != "Gem" || !panel().piece.Empty() {
				t.Fatal("expected pickup controls")
			}
			at := image.Pt(10, 10)
			e.startStamp(at)
			p.stroke.Release()
			gem := p.draft[at]
			seed := p.seed
			terrain := splitRow(panel().categories, 0, 4)
			click(terrain, false)
			if p.kind() != "Grass" || panel().kind.Empty() || panel().piece.Empty() || p.piece != 0 || p.seed != seed {
				t.Fatal("expected Grass and Ground A with unchanged seed")
			}
			click(e.layout().candidate(2, p.visible()), false)
			batch := &p.candidates[0]
			click(terrain, false)
			if &p.candidates[0] != batch || p.selected != 2 || steps != 1 || len(p.draft) != 1 || p.draft[at] != gem || e.dirty {
				t.Fatal("repeat reset the selection, draft or history")
			}
			grass := p.variation(2)[0]
			e.startStamp(at.Add(image.Pt(1, 0)))
			p.stroke.Release()
			if steps != 2 || p.draft[at] != gem || p.draft[image.Pt(11, 10)] != grass || grass == gem {
				t.Fatal("mixed stamp changed the pickup")
			}
		})
	}
}

func TestGeneratorInspectorAndDock(t *testing.T) {
	for _, size := range []image.Point{{848, 520}, {1160, 720}} {
		t.Run(size.String(), func(t *testing.T) {
			e := commandView(t)
			e.Layout(size.X, size.Y)
			e.selectMode(tileModeGenerator)
			p := &e.generation
			l := e.layout()
			panel := func() generationLayout { return p.layoutInspector(l.inspector) }
			click := generatorClick(t, e)
			send := generatorSend(t, e)
			menu := func(b image.Rectangle, option int) {
				t.Helper()
				click(b, false)
				if p.inspector.menuID == "" {
					t.Fatal("menu did not open")
				}
				click(p.inspector.menu.Row(option), false)
			}
			menu(fieldBounds(panel().piece), 3)
			if !p.fixed() || p.visible() != 1 {
				t.Fatal("duplicated fixed wall")
			}
			click(splitRow(panel().categories, 2, 4), false)
			if p.kind() != "Gem" || p.visible() != 8 {
				t.Fatal("pickup controls")
			}
			click(splitRow(fieldBounds(panel().count), 1, 3), false)
			if p.visible() != 4 {
				t.Fatal("count")
			}
			seed := seedBounds(panel().seed)
			typeSeed := func(value, key string) {
				click(seed, false)
				send(seed.Min, interaction.Input{Primary: true, Keys: []string{"A"}})
				send(seed.Min, interaction.Input{Text: []rune(value)})
				send(seed.Min, interaction.Input{Keys: []string{key}})
			}
			typeSeed("123", "Escape")
			if p.typing || p.seed != 42 || p.seedText != "42" {
				t.Fatal("cancel seed", p.seedText)
			}
			typeSeed("18446744073709551616", "Enter")
			if !e.failed || p.seed != 42 || p.typing {
				t.Fatal("overflow accepted")
			}
			typeSeed("123", "Enter")
			if p.seed != 123 || p.typing {
				t.Fatal("seed entry", p.seedText, e.status)
			}
			lock := panel().seed
			lock.Min.X = lock.Max.X - ui.IconOnlyButtonSize
			click(lock, false)
			click(lock.Sub(image.Pt(ui.IconOnlyButtonSize+ui.ButtonMargin, 0)), false)
			click(seed, false)
			if !p.locked || p.seed != 123 || p.typing {
				t.Fatal("lock did not protect seed")
			}
			click(l.candidate(1, 4), false)
			click(l.candidate(3, 4), true)
			if p.stamp().size != image.Pt(2, 1) {
				t.Fatal("multi-select")
			}
			pair := p.stamp()
			source := &p.candidates[0]
			expanded := panel()
			click(expanded.panels[0].Header, false)
			folded := panel()
			if !folded.categories.Empty() || !folded.kind.Empty() || folded.seed.Min.Y >= expanded.seed.Min.Y {
				t.Fatal("Tile panel retained controls or did not release space")
			}
			click(folded.panels[0].Header, false)
			if panel().categories != expanded.categories || !reflect.DeepEqual(pair, p.stamp()) || source != &p.candidates[0] || !p.locked || e.HasUnsavedChanges() {
				t.Fatal("reopening Tile regenerated artwork, changed the stamp or dirtied the project")
			}
			click(l.allButton(), false)
			original := p.stamp()
			if original.size != image.Pt(4, 1) {
				t.Fatal("select all")
			}
			if size.X == 848 {
				if !panel().views.Empty() || !panel().panels[2].Header.In(panel().clip) {
					t.Fatal("Preview header clipped", panel().panels[2].Header, panel().clip)
				}
				click(panel().panels[2].Header, false)
			}
			click(splitRow(panel().views, 2, 3), false)
			ground := p.ground
			menu(panel().ground, 4)
			if p.material != 4 || reflect.DeepEqual(ground, p.ground) || !reflect.DeepEqual(original, p.stamp()) || e.HasUnsavedChanges() {
				t.Fatal("scene changed the selection or asset")
			}
		})
	}
}

func TestGeneratorPaletteConflictKeepsDraftEditable(t *testing.T) {
	e := commandView(t)
	e.selectMode(tileModeGenerator)
	p := &e.generation
	// Use real artwork, including the full range of hazard colors.
	for role, name := range visualRoles {
		for kind := range assetgen.VisualTypes(name) {
			if !e.generateVisual(role, kind, 0, 42) {
				t.Fatal(e.status)
			}
			for i := range p.visible() {
				p.selectVariation(i, false)
				e.startStamp(image.Pt(i, kind+role*5))
				p.stroke.Release()
			}
		}
	}
	original := maps.Clone(p.draft)
	before := e.project.Clone()
	e.createGenerated()
	if !e.failed || p.conflict == nil || !maps.Equal(original, p.draft) || !reflect.DeepEqual(e.project, before) || e.dirty {
		t.Fatal("expected recoverable conflict", e.status)
	}
	at := p.conflict.Cell
	if _, ok := original[at]; !ok {
		t.Fatal("marked empty cell", at)
	}
	e.dispatch("erase", e.layout())
	e.startStamp(at)
	p.stroke.Release()
	if p.conflict != nil || len(p.draft) != len(original)-1 {
		t.Fatal("correction did not clear marker")
	}
}

func TestGeneratorRailResumesDraftWithoutRegeneration(t *testing.T) {
	e := commandView(t)
	e.project.Tiles[0][0] = 3
	e.markDirty()
	before := e.project.Clone()
	rail := func(mode tileMode) {
		t.Helper()
		for i, c := range generatedTileModes {
			if c.Mode == mode && e.SelectRailMode(ui.ToolButtonBounds(e.layout().rail, i).Min, e.layout().rail) && e.mode() == mode {
				return
			}
		}
		t.Fatal("mode unavailable", mode)
	}
	rail(tileModeGenerator)
	p := &e.generation
	e.generateVisual(2, 0, 0, 99)
	p.selectVariation(3, true)
	source := &p.candidates[0]
	e.startStamp(image.Pt(6, 7))
	p.stroke.Release()
	draft := maps.Clone(p.draft)
	stamp := p.stamp()
	rail(tileModeEditor)
	rail(tileModeGenerator)
	rail(tileModeGenerator)
	if len(draft) != 2 || !maps.Equal(draft, p.draft) || source != &p.candidates[0] || !reflect.DeepEqual(stamp, p.stamp()) || !e.dirty || !reflect.DeepEqual(before, e.project) {
		t.Fatal("rail lost edits, reset selection or regenerated the variations")
	}
}

func TestGeneratorMaterialPreservesDraft(t *testing.T) {
	for _, size := range []image.Point{{848, 520}, {1160, 720}} {
		t.Run(size.String(), func(t *testing.T) {
			e := commandView(t)
			e.Layout(size.X, size.Y)
			e.selectMode(tileModeGenerator)
			p := &e.generation
			click := generatorClick(t, e)
			trigger := fieldBounds(p.layoutInspector(e.layout().inspector).kind)
			steps := 0
			e.recordDraft = func(func(bool)) { steps++ }
			e.startStamp(image.Pt(4, 5))
			p.stroke.Release()
			before := maps.Clone(p.draft)
			for i, name := range []string{"Grass", "Soil", "Concrete", "Brick", "Stone"} {
				click(trigger, false)
				if p.inspector.menuID != "kind" {
					t.Fatal("material menu unavailable")
				}
				click(p.inspector.menu.Row(i), false)
				want, err := assetgen.Terrain(name, 42, 8)
				if err != nil || p.kind() != name || p.piece != 0 || p.seed != 42 || !reflect.DeepEqual(p.candidates, want) {
					t.Fatalf("wrong artwork for %s: %v", name, err)
				}
			}
			click(e.layout().candidate(3, 8), false)
			source := &p.candidates[0]
			click(trigger, false)
			generatorSend(t, e)(trigger.Min, interaction.Input{Keys: []string{"Escape"}})
			if p.inspector.menuID != "" || !p.open {
				t.Fatal("Escape should close only the material menu")
			}
			click(trigger, false)
			click(p.inspector.menu.Row(4), false)
			if source != &p.candidates[0] || p.selected != 3 || steps != 1 || e.dirty || !maps.Equal(before, p.draft) {
				t.Fatal("material selection regenerated Stone or changed the draft")
			}
		})
	}
}

func TestGeneratorIndividualTerrainPieces(t *testing.T) {
	for _, size := range []image.Point{{848, 520}, {1160, 720}} {
		t.Run(size.String(), func(t *testing.T) {
			e := commandView(t)
			e.Layout(size.X, size.Y)
			e.selectMode(tileModeGenerator)
			p := &e.generation
			layout := e.layout()
			inspector := p.layoutInspector(layout.inspector)
			click := generatorClick(t, e)
			steps := 0
			e.recordDraft = func(func(bool)) { steps++ }
			batch := &p.candidates[0]
			// Recipe order puts the wall before its left edge.
			for i, slot := range []int{0, 1, 3, 2, 4} {
				click(fieldBounds(inspector.piece), false)
				if p.inspector.menuID != "piece" {
					t.Fatal("missing piece menu")
				}
				click(p.inspector.menu.Row(i), false)
				want := 8
				if i >= 2 {
					want = 1
					click(splitRow(fieldBounds(inspector.count), 0, 3), false)
					click(layout.allButton(), false)
				}
				if p.piece != i || p.visible() != want || p.count != 8 || &p.candidates[0] != batch || steps != i || p.seed != 42 {
					t.Fatalf("piece %d changed batch, count or history", i)
				}
				at := image.Pt(8+i, 7)
				e.startStamp(at)
				p.stroke.Release()
				if len(p.draft) != i+1 || p.draft[at].Pixels != batch.Tiles[slot] || steps != i+1 {
					t.Fatalf("incorrect placement for piece %d", i)
				}
			}
			click(fieldBounds(inspector.piece), false)
			click(p.inspector.menu.Row(1), false)
			if p.visible() != 8 || p.fixed() || e.dirty || len(p.draft) != 5 || steps != 5 {
				t.Fatal("return to Ground B failed to restore variations or changed the sheet")
			}
		})
	}
}

// Keep one variation of every object type in each sheet. All eight
// variations of all hazards together would exceed two artwork palettes.
func TestGeneratorObjectColorsInEditor(t *testing.T) {
	e := commandView(t)
	for variation := range maxVariations {
		e.selectMode(tileModeGenerator)
		p := &e.generation
		var names []string
		for role, name := range visualRoles[1:] {
			for kind, object := range assetgen.VisualTypes(name) {
				if !e.generateVisual(role+1, kind, kind%len(terrainMaterials), 42) {
					t.Fatal(e.status)
				}
				p.selectVariation(variation, false)
				e.startStamp(image.Pt(3+len(names), 6))
				p.stroke.Release()
				names = append(names, object)
			}
		}
		draft := p.draft
		e.createGenerated()
		if e.failed || p.open || e.sheet.layout.Columns != len(names) || e.sheet.layout.Rows != 1 {
			t.Fatal("unexpected object sheet", e.status)
		}
		for i, cell := range e.sheet.pixels {
			want := draft[image.Pt(3+i, 6)]
			palette := e.sheetPalette(i)
			for j, ink := range cell {
				original := want.Pixels[j]
				if (ink == 0) != (original == 0) || palette[ink] != want.Palette[original] {
					t.Fatalf("%s variation %d pixel %d changed during creation", names[i], variation+1, j)
				}
			}
		}
	}
}
