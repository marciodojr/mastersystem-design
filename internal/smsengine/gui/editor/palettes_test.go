package editor

import (
	"image"
	"reflect"
	"testing"

	"github.com/marciodojr/mastersystem-design/internal/frontend/ui"
	"github.com/marciodojr/mastersystem-design/internal/romkit/assetlibrary"
)

func TestPaletteTransactions(t *testing.T) {
	w := openGraphicsFixture(t, "gotiles")
	w.selectTab(palettesTab)
	p := &w.palettes
	p.Library = assetlibrary.Library{Dir: t.TempDir()}
	do := func(action string, n int) {
		t.Helper()
		w.beginEditorHistory(true)
		w.palettes.Apply(action, n)
		w.finishEditorHistory(false)
		if p.Problem != "" {
			t.Fatal(p.Problem)
		}
	}
	before := p.Catalog.Clone()
	p.Index = 3
	do("color", 42)
	g, _ := w.tiles.Snapshot()
	if g.Palette[3] != 42 || w.room.alternatePalette != nil || !w.room.redraw || !w.hasUnsavedChanges() {
		t.Fatal("missing shared edit")
	}
	w.restoreEditorHistory(false)
	if !reflect.DeepEqual(p.Catalog, before) || w.hasUnsavedChanges() {
		t.Fatal("undo did not restore saved catalog")
	}
	w.restoreEditorHistory(true)
	if p.Catalog.Assets[0].Colors[3] != 42 {
		t.Fatal("redo")
	}
	p.Begin("Duplicate")
	do("Duplicate", 0)
	do("color", 11)
	w.assignMapPalette(1, p.Selected)
	if w.room.alternatePalette == nil || w.room.alternatePalette[3] != 11 || p.Catalog.Assets[0].Colors[3] != 42 {
		t.Fatal("alternate not independent")
	}
	p.Begin("Publish")
	do("Publish", 0)
	if len(p.Entries) != 1 {
		t.Fatal("publication")
	}
	p.Selected = 0
	both := p.Catalog.Clone()
	p.Begin("Delete")
	p.Replacement = p.Catalog.Assets[1].ID
	p.Cancel()
	if !reflect.DeepEqual(both, p.Catalog) {
		t.Fatal("cancel mutated state")
	}
	p.Begin("Delete")
	p.Replacement = p.Catalog.Assets[1].ID
	do("Delete", 0)
	if w.room.alternatePalette != nil || len(p.Catalog.Assets) != 1 {
		t.Fatal("replacement")
	}
	w.restoreEditorHistory(false)
	if !reflect.DeepEqual(p.Catalog, both) {
		t.Fatal("undo failed to restore references")
	}
	root := w.project.root
	w.project.root = w.project.manifest
	if err := w.save(); err == nil || !w.hasUnsavedChanges() {
		t.Fatal("failed save lost dirty state")
	}
	w.project.root = root
	if err := w.save(); err != nil || w.hasUnsavedChanges() {
		t.Fatal("retry", err)
	}
	if err := w.open(root); err != nil || !reflect.DeepEqual(w.palettes.Catalog, both) {
		t.Fatal("reopen", err)
	}
	if _, err := w.project.build(); err != nil {
		t.Fatal(err)
	}
}

func TestTileUndoPreservesPaletteEdits(t *testing.T) {
	w := openGraphicsFixture(t, "gotiles")
	w.beginEditorHistory(true)
	state := w.tiles.CaptureHistory()
	state.Project.Tiles[0][1] ^= 1
	w.tiles.RestoreHistory(state)
	w.finishEditorHistory(false)
	w.selectTab(palettesTab)
	w.beginEditorHistory(true)
	w.palettes.Apply("color", 19)
	w.finishEditorHistory(false)
	w.selectTab(tilesTab)
	w.restoreEditorHistory(false)
	g, _ := w.tiles.Snapshot()
	if g.Palette[0] != 19 || g.Tiles[0] == state.Project.Tiles[0] {
		t.Fatal("tile undo overwrote palette or failed")
	}
}

func TestPublishedPaletteSurvivesLocalEdits(t *testing.T) {
	w := openGraphicsFixture(t, "gotiles")
	w.selectTab(palettesTab)
	p := &w.palettes
	p.Library = assetlibrary.Library{Dir: t.TempDir()}
	p.Begin("New")
	p.Name = "Winter"
	w.palettes.Apply("New", 0)
	w.palettes.Apply("color", 51)
	p.Begin("Publish")
	w.palettes.Apply("Publish", 0)
	if len(p.Entries) != 1 {
		t.Fatal("missing published palette", p.Problem)
	}
	entry := p.Entries[0]
	w.palettes.Apply("color", 3)
	p.Begin("Rename")
	p.Name = "Summer"
	w.palettes.Apply("Rename", 0)
	p.Refresh()
	p.Begin("Import")
	p.Name, p.Imported = entry.Name, p.Previews[entry.ID]
	w.palettes.Apply("Import", 0)
	if p.Problem != "" || len(p.Catalog.Assets) != 3 || p.Catalog.Assets[2].Colors[0] != 51 || p.Catalog.Assets[1].Colors[0] != 3 {
		t.Fatalf("import shared mutable state: %+v %s", p.Catalog, p.Problem)
	}
	if err := w.save(); err != nil {
		t.Fatal(err)
	}
	if err := w.open(w.project.root); err != nil {
		t.Fatal(err)
	}
	if got := w.palettes.Catalog.Assets; len(got) != 3 || got[2].Name != "Winter" || got[1].Name != "Summer" {
		t.Fatalf("reopened %v", got)
	}
}

func TestMapPaletteHistoryPreservesColors(t *testing.T) {
	w := openGraphicsFixture(t, "gopickuproom")
	p := &w.palettes
	old := p.Catalog.Clone()
	w.selectTab(mapTab)
	w.assignMapPalette(0, 1)
	if !w.room.dirty || w.room.alternatePalette != nil || w.editorHistory[palettesTab].Dirty() {
		t.Fatal("map assignment history ownership")
	}
	w.selectTab(palettesTab)
	p.Selected = 1
	w.beginEditorHistory(true)
	w.palettes.Apply("color", int(old.Assets[1].Colors[0]^1))
	w.finishEditorHistory(false)
	edited := p.Catalog.Assets[1].Colors
	w.selectTab(mapTab)
	w.restoreMapHistory(false)
	if w.room.dirty || !reflect.DeepEqual(p.Catalog.Slots, old.Slots) || p.Catalog.Assets[1].Colors != edited || *w.room.alternatePalette != edited {
		t.Fatal("undo overwrote later colors")
	}
	w.selectTab(palettesTab)
	w.restoreEditorHistory(false)
	if !reflect.DeepEqual(p.Catalog, old) {
		t.Fatal("palette undo changed slots")
	}
	w.selectTab(mapTab)
	w.restoreMapHistory(true)
	if err := w.save(); err != nil {
		t.Fatal(err)
	}
	root := w.project.root
	if err := w.open(root); err != nil {
		t.Fatal(err)
	}
	if w.room.alternatePalette != nil || w.palettes.Catalog.Slots[0] != old.Slots[1] {
		t.Fatal("lost slot assignment")
	}
}

func TestPaletteWorkspaceLayout(t *testing.T) {
	w := openGraphicsFixture(t, "gopickuproom")
	w.selectTab(palettesTab)
	for _, size := range []image.Point{{minWidth, minHeight}, {initialWidth, initialHeight}} {
		w.Layout(size.X, size.Y)
		l := w.palettes.Layout(w.contentBounds())
		for _, r := range []image.Rectangle{l.Rail, l.Canvas, l.Inspector, l.Browser} {
			if !r.In(w.contentBounds()) || r.Empty() {
				t.Fatalf("outside workspace: %v", r)
			}
		}
		if l.Rail.Overlaps(l.Canvas) || l.Canvas.Overlaps(l.Inspector) || l.Browser.Overlaps(l.Canvas) {
			t.Fatal("overlapping panels")
		}
		for i := range paletteModes {
			if !ui.ToolButtonBounds(l.Rail, i).In(l.Rail) {
				t.Fatal("mode outside rail")
			}
		}
		bar := w.mapLayout().toolbar.Bounds
		if mapPaletteMenu(bar, 0).Trigger().Overlaps(generatedMapToolbar.controlBounds(w.mapLayout().toolbar, "grid")) || !mapPaletteMenu(bar, 1).Trigger().In(bar) {
			t.Fatal("palette selector overlaps Map tools")
		}
	}
}

func TestSpritePalettePreviewIsIsolated(t *testing.T) {
	w := openGraphicsFixture(t, "gopickuproom")
	w.selectTab(spritesTab)
	g, _ := w.tiles.Snapshot()
	runtime := w.spritePalette(g)
	other := runtime
	for i := range other {
		other[i] ^= 63
	}
	catalog := w.palettes.Catalog.Clone()
	id, err := catalog.Add("Isolated preview", other)
	if err != nil {
		t.Fatal(err)
	}
	w.installPalettes(catalog, 0)
	layout := w.actorLayout()
	menu := toolbarDropdown(layout.Toolbar.Bounds, 204, 0)
	choose := func(row int) {
		t.Helper()
		for _, r := range []image.Rectangle{menu.Trigger(), menu.Row(row)} {
			if !w.spritePaletteMenu(nil, layout, r.Min.Add(image.Pt(2, 2)), true) {
				t.Fatal("preview click passed through to editor")
			}
		}
	}
	before := catalog.Clone()
	const slot = 3
	original := w.actors.SpritePattern(g, slot, runtime)
	choose(catalog.Index(id) + 1)
	if w.spritePreviewColors(g) != other || w.spritePalette(g) != runtime || w.hasUnsavedChanges() || !reflect.DeepEqual(before, w.palettes.Catalog) {
		t.Fatal("preview selection failed or changed the project")
	}
	if err := w.save(); err != nil {
		t.Fatal(err)
	}
	saved, err := w.project.readConfig()
	if err != nil {
		t.Fatal(err)
	}
	banks, err := saved.Palettes.Resolve()
	if err != nil || banks[1] != runtime || !reflect.DeepEqual(saved.Palettes.Slots, before.Slots) {
		t.Fatalf("preview changed exported palette assignments: %v", err)
	}
	if reflect.DeepEqual(original, w.actors.SpritePattern(g, slot, w.spritePreviewColors(g))) {
		t.Fatal("preview reused runtime colors")
	}
	w.selectTab(entitiesTab)
	if !reflect.DeepEqual(original, w.actors.SpritePattern(g, slot, w.spritePalette(g))) {
		t.Fatal("sprite preview leaked into entities")
	}
	w.selectTab(spritesTab)
	choose(0)
	if w.spritePreviewColors(g) != runtime || w.actors.PreviewPalette != 0 {
		t.Fatal("failed to resume following Map slot 1")
	}
	choose(catalog.Index(id) + 1)
	catalog.Assets = catalog.Assets[:len(catalog.Assets)-1]
	w.installPalettes(catalog, 0)
	if w.actors.PreviewPalette != 0 || w.spritePreviewColors(g) != runtime {
		t.Fatal("removing preview palette did not restore Map slot 1")
	}
}
