package smsengine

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
	p.library = assetlibrary.Library{Dir: t.TempDir()}
	do := func(action string, n int) {
		t.Helper()
		w.beginEditorHistory(true)
		w.applyPalette(action, n)
		w.finishEditorHistory(false)
		if p.problem != "" {
			t.Fatal(p.problem)
		}
	}
	before := p.catalog.Clone()
	p.index = 3
	do("color", 42)
	g, _ := w.tiles.Snapshot()
	if g.Palette[3] != 42 || w.room.alternatePalette != nil || !w.room.redraw || !w.hasUnsavedChanges() {
		t.Fatal("missing shared edit")
	}
	w.restoreEditorHistory(false)
	if !reflect.DeepEqual(p.catalog, before) || w.hasUnsavedChanges() {
		t.Fatal("undo did not restore saved catalog")
	}
	w.restoreEditorHistory(true)
	if p.catalog.Assets[0].Colors[3] != 42 {
		t.Fatal("redo")
	}
	p.begin("Duplicate")
	do("Duplicate", 0)
	do("color", 11)
	w.assignMapPalette(1, p.selected)
	if w.room.alternatePalette == nil || w.room.alternatePalette[3] != 11 || p.catalog.Assets[0].Colors[3] != 42 {
		t.Fatal("alternate not independent")
	}
	p.begin("Publish")
	do("Publish", 0)
	if len(p.entries) != 1 {
		t.Fatal("publication")
	}
	p.selected = 0
	both := p.catalog.Clone()
	p.begin("Delete")
	p.replacement = p.catalog.Assets[1].ID
	p.cancel()
	if !reflect.DeepEqual(both, p.catalog) {
		t.Fatal("cancel mutated state")
	}
	p.begin("Delete")
	p.replacement = p.catalog.Assets[1].ID
	do("Delete", 0)
	if w.room.alternatePalette != nil || len(p.catalog.Assets) != 1 {
		t.Fatal("replacement")
	}
	w.restoreEditorHistory(false)
	if !reflect.DeepEqual(p.catalog, both) {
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
	if err := w.open(root); err != nil || !reflect.DeepEqual(w.palettes.catalog, both) {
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
	w.applyPalette("color", 19)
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
	p.library = assetlibrary.Library{Dir: t.TempDir()}
	p.begin("New")
	p.name = "Winter"
	w.applyPalette("New", 0)
	w.applyPalette("color", 51)
	p.begin("Publish")
	w.applyPalette("Publish", 0)
	if len(p.entries) != 1 {
		t.Fatal("missing published palette", p.problem)
	}
	entry := p.entries[0]
	w.applyPalette("color", 3)
	p.begin("Rename")
	p.name = "Summer"
	w.applyPalette("Rename", 0)
	p.refresh()
	p.begin("Import")
	p.name, p.imported = entry.Name, p.previews[entry.ID]
	w.applyPalette("Import", 0)
	if p.problem != "" || len(p.catalog.Assets) != 3 || p.catalog.Assets[2].Colors[0] != 51 || p.catalog.Assets[1].Colors[0] != 3 {
		t.Fatalf("import shared mutable state: %+v %s", p.catalog, p.problem)
	}
	if err := w.save(); err != nil {
		t.Fatal(err)
	}
	if err := w.open(w.project.root); err != nil {
		t.Fatal(err)
	}
	if got := w.palettes.catalog.Assets; len(got) != 3 || got[2].Name != "Winter" || got[1].Name != "Summer" {
		t.Fatalf("reopened %v", got)
	}
}

func TestMapPaletteHistoryPreservesColors(t *testing.T) {
	w := openGraphicsFixture(t, "gopickuproom")
	p := &w.palettes
	old := p.catalog.Clone()
	w.selectTab(mapTab)
	w.assignMapPalette(0, 1)
	if !w.room.dirty || w.room.alternatePalette != nil || w.editorHistory[palettesTab].Dirty() {
		t.Fatal("map assignment history ownership")
	}
	w.selectTab(palettesTab)
	p.selected = 1
	w.beginEditorHistory(true)
	w.applyPalette("color", int(old.Assets[1].Colors[0]^1))
	w.finishEditorHistory(false)
	edited := p.catalog.Assets[1].Colors
	w.selectTab(mapTab)
	w.restoreMapHistory(false)
	if w.room.dirty || !reflect.DeepEqual(p.catalog.Slots, old.Slots) || p.catalog.Assets[1].Colors != edited || *w.room.alternatePalette != edited {
		t.Fatal("undo overwrote later colors")
	}
	w.selectTab(palettesTab)
	w.restoreEditorHistory(false)
	if !reflect.DeepEqual(p.catalog, old) {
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
	if w.room.alternatePalette != nil || w.palettes.catalog.Slots[0] != old.Slots[1] {
		t.Fatal("lost slot assignment")
	}
}

func TestPaletteWorkspaceLayout(t *testing.T) {
	w := openGraphicsFixture(t, "gopickuproom")
	w.selectTab(palettesTab)
	for _, size := range []image.Point{{minWidth, minHeight}, {initialWidth, initialHeight}} {
		w.Layout(size.X, size.Y)
		l := w.paletteLayout()
		for _, r := range []image.Rectangle{l.rail, l.canvas, l.inspector, l.browser} {
			if !r.In(w.contentBounds()) || r.Empty() {
				t.Fatalf("outside workspace: %v", r)
			}
		}
		if l.rail.Overlaps(l.canvas) || l.canvas.Overlaps(l.inspector) || l.browser.Overlaps(l.canvas) {
			t.Fatal("overlapping panels")
		}
		for i := range paletteModes {
			if !ui.ToolButtonBounds(l.rail, i).In(l.rail) {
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
	catalog := w.palettes.catalog.Clone()
	id, err := catalog.Add("Isolated preview", other)
	if err != nil {
		t.Fatal(err)
	}
	w.installPalettes(catalog, 0)
	layout := w.actorLayout()
	menu := toolbarDropdown(layout.toolbar.Bounds, 204, 0)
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
	original := w.actors.spritePattern(g, slot, runtime)
	choose(catalog.Index(id) + 1)
	if w.spritePreviewColors(g) != other || w.spritePalette(g) != runtime || w.hasUnsavedChanges() || !reflect.DeepEqual(before, w.palettes.catalog) {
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
	if reflect.DeepEqual(original, w.actors.spritePattern(g, slot, w.spritePreviewColors(g))) {
		t.Fatal("preview reused runtime colors")
	}
	w.selectTab(entitiesTab)
	if !reflect.DeepEqual(original, w.actors.spritePattern(g, slot, w.spritePalette(g))) {
		t.Fatal("sprite preview leaked into entities")
	}
	w.selectTab(spritesTab)
	choose(0)
	if w.spritePreviewColors(g) != runtime || w.actors.previewPalette != 0 {
		t.Fatal("failed to resume following Map slot 1")
	}
	choose(catalog.Index(id) + 1)
	catalog.Assets = catalog.Assets[:len(catalog.Assets)-1]
	w.installPalettes(catalog, 0)
	if w.actors.previewPalette != 0 || w.spritePreviewColors(g) != runtime {
		t.Fatal("removing preview palette did not restore Map slot 1")
	}
}
