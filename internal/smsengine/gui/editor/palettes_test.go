package editor

import (
	"image"
	"reflect"
	"testing"

	"github.com/marciodojr/mastersystem-design/internal/frontend/interaction"
	"github.com/marciodojr/mastersystem-design/internal/frontend/tilepreview"
	"github.com/marciodojr/mastersystem-design/internal/frontend/ui"
	"github.com/marciodojr/mastersystem-design/internal/romkit/assetlibrary"
	"github.com/marciodojr/mastersystem-design/internal/romkit/tile"
	"github.com/marciodojr/mastersystem-design/internal/romkit/tileset"
	"github.com/marciodojr/mastersystem-design/internal/smsengine/gui/editor/shell"
	"github.com/marciodojr/mastersystem-design/internal/smsengine/gui/editor/view"
	"github.com/marciodojr/mastersystem-design/internal/smsengine/history"
)

func TestPaletteTransactions(t *testing.T) {
	w := openGraphicsFixture(t, "gotiles")
	w.selectTab(shell.PalettesTab)
	p := &w.palettes
	p.Library = assetlibrary.Library{Dir: t.TempDir()}
	do := func(action string, n int) {
		t.Helper()
		w.History.Begin(w.historyKind())
		w.palettes.Apply(action, n)
		w.History.Finish(w.historyKind())
		if p.Problem != "" {
			t.Fatal(p.Problem)
		}
	}
	before := p.Catalog.Clone()
	original := w.tiles.Snapshot()
	p.Index = 3
	do("color", 42)
	g := w.tiles.Snapshot()
	if g.Palette[3] != 42 || w.Map.Room.AlternatePalette != nil || !w.Map.Room.Redraw || !w.hasUnsavedChanges() {
		t.Fatal("missing shared edit")
	}
	w.restore(false)
	if !reflect.DeepEqual(p.Catalog, before) || w.hasUnsavedChanges() {
		t.Fatal("undo did not restore saved catalog")
	}
	w.restore(true)
	if p.Catalog.Assets[0].Colors[3] != 42 {
		t.Fatal("redo")
	}
	p.Begin("Duplicate")
	do("Duplicate", 0)
	do("color", 11)
	do("assign", 1)
	if w.Map.Room.AlternatePalette == nil || w.Map.Room.AlternatePalette[3] != 11 || p.Catalog.Assets[0].Colors[3] != 42 {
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
	p.Apply("Delete", 0)
	if p.Problem == "" || !reflect.DeepEqual(p.Catalog, both) {
		t.Fatal("deleted artwork palette")
	}
	p.Cancel()
	p.Selected = 1
	p.Begin("Delete")
	p.Replacement = p.Catalog.Assets[0].ID
	do("Delete", 0)
	if w.Map.Room.AlternatePalette != nil || len(p.Catalog.Assets) != 1 {
		t.Fatal("replacement")
	}
	w.restore(false)
	if !reflect.DeepEqual(p.Catalog, both) {
		t.Fatal("undo failed to restore references")
	}
	root := w.project.Root
	w.project.Root = w.project.Manifest
	if err := w.save(); err == nil || !w.hasUnsavedChanges() {
		t.Fatal("failed save lost dirty state")
	}
	w.project.Root = root
	if err := w.save(); err != nil || w.hasUnsavedChanges() {
		t.Fatal("retry", err)
	}
	if err := w.open(root); err != nil || !reflect.DeepEqual(w.palettes.Catalog, both) {
		t.Fatal("reopen", err)
	}
	reopened := w.tiles.Snapshot()
	if !reflect.DeepEqual(original.Tiles, reopened.Tiles) || !reflect.DeepEqual(original.Catalog.Sheets, reopened.Catalog.Sheets) {
		t.Fatal("shared color edits changed tile indices or sheet assignments")
	}
	if _, err := w.project.Build(); err != nil {
		t.Fatal(err)
	}
}

func TestTileUndoPreservesPaletteEdits(t *testing.T) {
	w := openGraphicsFixture(t, "gotiles")
	w.History.Begin(w.historyKind())
	state := w.tiles.CaptureHistory()
	state.Project.Tiles[0][1] ^= 1
	w.tiles.RestoreHistory(state)
	w.History.Finish(w.historyKind())
	w.selectTab(shell.PalettesTab)
	w.History.Begin(w.historyKind())
	w.palettes.Apply("color", 19)
	w.History.Finish(w.historyKind())
	w.selectTab(shell.TilesTab)
	w.restore(false)
	g := w.tiles.Snapshot()
	if g.Palette[0] != 19 || g.Tiles[0] == state.Project.Tiles[0] {
		t.Fatal("tile undo overwrote palette or failed")
	}
}

func TestPublishedPaletteSurvivesLocalEdits(t *testing.T) {
	w := openGraphicsFixture(t, "gotiles")
	w.selectTab(shell.PalettesTab)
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
	if err := w.open(w.project.Root); err != nil {
		t.Fatal(err)
	}
	if got := w.palettes.Catalog.Assets; len(got) != 3 || got[2].Name != "Winter" || got[1].Name != "Summer" {
		t.Fatalf("reopened %v", got)
	}
}

func TestGamePaletteAssignmentHistory(t *testing.T) {
	w := openGraphicsFixture(t, "gopickuproom")
	p := &w.palettes
	old := p.Catalog.Clone()
	w.selectTab(shell.PalettesTab)
	p.Selected = 1
	do := func(action string, value int) {
		w.History.Begin(w.historyKind())
		p.Apply(action, value)
		w.History.Finish(w.historyKind())
	}
	do("assign", 0)
	if w.Map.Room.Dirty || w.Map.Room.AlternatePalette != nil || !w.History.Dirty(history.Palettes) {
		t.Fatal("palette assignment ownership")
	}
	do("color", int(old.Assets[1].Colors[0]^1))
	w.restore(false)
	if p.Catalog.Slots[0] != old.Slots[1] || p.Catalog.Assets[1].Colors != old.Assets[1].Colors {
		t.Fatal("undo color changed slots")
	}
	w.restore(false)
	if !reflect.DeepEqual(old, p.Catalog) || w.hasUnsavedChanges() {
		t.Fatal("undo assignment")
	}
	w.restore(true)
	if err := w.save(); err != nil {
		t.Fatal(err)
	}
	root := w.project.Root
	if err := w.open(root); err != nil {
		t.Fatal(err)
	}
	if w.Map.Room.AlternatePalette != nil || w.palettes.Catalog.Slots[0] != old.Slots[1] {
		t.Fatal("lost slot assignment")
	}
}

func TestPaletteWorkspaceLayout(t *testing.T) {
	w := openGraphicsFixture(t, "gopickuproom")
	w.selectTab(shell.PalettesTab)
	for _, size := range []image.Point{{minWidth, minHeight}, {initialWidth, initialHeight}} {
		w.Layout(size.X, size.Y)
		l := w.palettes.Layout(w.ContentBounds())
		for _, r := range []image.Rectangle{l.Rail, l.Canvas, l.Inspector, l.Browser} {
			if !r.In(w.ContentBounds()) || r.Empty() {
				t.Fatalf("outside workspace: %v", r)
			}
		}
		if l.Rail.Overlaps(l.Canvas) || l.Canvas.Overlaps(l.Inspector) || l.Browser.Overlaps(l.Canvas) {
			t.Fatal("overlapping panels")
		}
		for i := range shell.PaletteModes {
			if !ui.ToolButtonBounds(l.Rail, i).In(l.Rail) {
				t.Fatal("mode outside rail")
			}
		}
	}
}

func TestPaletteBrowserActions(t *testing.T) {
	w := openGraphicsFixture(t, "gopickuproom")
	w.selectTab(shell.PalettesTab)
	p := &w.palettes
	before := p.Catalog.Clone()
	buttons := []struct{ action, icon string }{
		{"New", "New"}, {"Rename", "Pencil"}, {"Delete", "Delete"},
	}
	for _, size := range []image.Point{{848, 620}, {1160, 820}} {
		w.Layout(size.X, size.Y)
		l := p.Layout(w.ContentBounds())
		bar := l.BrowserToolbar()
		if bar.Format != ui.IconOnly || !bar.Bounds.In(l.Browser) || len(p.BrowserActions) != len(buttons) {
			t.Fatalf("%v: unexpected palette toolbar %+v", size, bar)
		}
		for i, want := range buttons {
			button := p.BrowserActions[i]
			r := bar.Right(len(buttons) - 1 - i)
			if r.Size() != ui.IconOnly.Size() || !r.In(bar.Bounds) || button.Icon != want.icon || button.Label == "" {
				t.Fatalf("%v: unexpected %s button %+v at %v", size, want.action, button, r)
			}
			// The full icon must be clickable between the resize grip and the cards.
			for _, point := range []image.Point{r.Min, r.Max.Sub(image.Pt(1, 1))} {
				importClick(t, w, point)
				if p.Action != want.action || p.Resizing {
					t.Fatalf("%v: click at %v opened %q, want %q", size, point, p.Action, want.action)
				}
				welcomeKeys(t, w, "Escape")
				if p.Action != "" || w.hasUnsavedChanges() || w.canRestore(false) || !reflect.DeepEqual(before, p.Catalog) {
					t.Fatalf("%v: canceling %s changed the project", size, want.action)
				}
			}
		}
	}
}

func TestSpritePalettePreviewIsIsolated(t *testing.T) {
	w := openGraphicsFixture(t, "gopickuproom")
	w.selectTab(shell.SpritesTab)
	g := w.tiles.Snapshot()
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
	menu := shell.ToolbarDropdown(layout.Toolbar.Bounds, 204, 0)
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
	saved, err := w.project.ReadConfig()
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
	w.selectTab(shell.EntitiesTab)
	if !reflect.DeepEqual(original, w.actors.SpritePattern(g, slot, w.spritePalette(g))) {
		t.Fatal("sprite preview leaked into entities")
	}
	w.selectTab(shell.SpritesTab)
	if w.spritePreviewColors(g) != runtime || w.actors.PreviewPalette != 0 {
		t.Fatal("leaving Sprites did not restore game colors")
	}
	choose(catalog.Index(id) + 1)
	for _, mode := range []int{1, 0} {
		importClick(t, w, ui.ToolButtonBounds(layout.List, mode).Min.Add(w.ContentBounds().Min))
		if w.actors.AnimationMode != (mode == 1) || w.actors.PreviewPalette != 0 || w.spritePreviewColors(g) != runtime {
			t.Fatal("mode change retained preview colors", mode)
		}
	}
	choose(catalog.Index(id) + 1)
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

func TestOpenTilePalette(t *testing.T) {
	w := openGraphicsFixture(t, "gotiles")
	w.Layout(848, 620)
	p := &w.palettes
	p.Library = assetlibrary.Library{Dir: t.TempDir()}
	_, cols, _ := w.tiles.ArtworkLayout(w.ContentBounds().Size(), 108)
	panel := cols.Right.Inset(8).Add(w.ContentBounds().Min)
	open := image.Pt(panel.Max.X-ui.IconOnlyButtonSize*3/2-ui.ButtonMargin, panel.Min.Y+ui.PanelHeaderHeight+ui.PanelPadding+ui.IconOnlyButtonSize/2)
	p.Browse, p.Publish, p.Folded[1] = true, true, true
	p.Query = "hidden"
	importClick(t, w, open)
	if w.Tab != shell.PalettesTab || p.Index != 1 || p.Selected != p.Catalog.Index(p.Catalog.Slots[0]) || p.Browse || p.Publish || p.Folded[1] || p.Query != "" || w.hasUnsavedChanges() {
		t.Fatal("failed to open the selected ink cleanly", w.Tab, p.Index, p.Selected)
	}
	next := p.Catalog.Clone()
	beforeID := w.tiles.ArtworkPalette(1)
	id, err := next.Add("Second", next.Assets[0].Colors)
	if err != nil {
		t.Fatal(err)
	}
	next.Slots[1] = id
	w.History.Begin(history.Palettes)
	w.installPalettes(next, 0)
	w.History.Finish(history.Palettes)
	w.selectTab(shell.TilesTab)
	rev := p.Revision
	w.openTilePalette(1, 3)
	if p.Selected != p.Catalog.Index(beforeID) || p.Index != 3 || p.Revision != rev || !w.hasUnsavedChanges() {
		t.Fatal("alternate palette", p.Selected, p.Index, p.Revision, rev, w.hasUnsavedChanges())
	}
}

func TestPaletteEditorUsesImportSwatches(t *testing.T) {
	w := openGraphicsFixture(t, "gopickuproom")
	w.selectTab(shell.PalettesTab)
	for _, size := range []image.Point{{848, 620}, {1000, 720}, {1160, 820}} {
		w.Layout(size.X, size.Y)
		canvas := w.palettes.Layout(w.ContentBounds()).Canvas.Inset(10)
		var importer artImport
		cells := importer.layout(size).swatches
		// Project the actual Import buttons onto the bottom of the canvas.
		// The master color rows above may leave a few pixels of padding.
		grid := cells[0].Union(cells[len(cells)-1])
		offset := image.Pt(canvas.Min.X+(canvas.Dx()-grid.Dx())/2-grid.Min.X, canvas.Max.Y-grid.Max.Y)
		for i, cell := range cells {
			importClick(t, w, cell.Min.Add(cell.Size().Div(2)).Add(offset))
			if w.palettes.Index != i {
				t.Fatalf("%v: clicked Import ink %X, selected %X", size, i, w.palettes.Index)
			}
		}
		gap := image.Pt((cells[0].Max.X+cells[1].Min.X)/2, cells[0].Min.Y+15)
		importClick(t, w, gap.Add(offset))
		if w.palettes.Index != 15 || w.hasUnsavedChanges() {
			t.Fatal("a gap selected an ink or browsing changed the project", size)
		}
	}
}

func TestPaletteAssignmentConfirmation(t *testing.T) {
	w := openGraphicsFixture(t, "gopickuproom")
	w.selectTab(shell.PalettesTab)
	p := &w.palettes
	old := p.Catalog.Clone()
	for _, size := range []image.Point{{minWidth, minHeight}, {initialWidth, initialHeight}} {
		w.Layout(size.X, size.Y)
		l := p.Layout(w.ContentBounds())
		area := l.Canvas.Union(l.Inspector).Inset(16)
		top := l.Inspector.Inset(10).Min.Y
		if size.Y == minHeight {
			// On short windows Preview comes first. Collapse it to reveal both slots.
			importClick(t, w, image.Pt(l.Inspector.Min.X+20, top+10))
			top += ui.PanelHeaderHeight + ui.PanelButtonGap
		}
		const slotStep = 30 + tilepreview.PaletteGridHeight + ui.PanelButtonGap
		assign := image.Pt(l.Inspector.Max.X-55, top+ui.PanelHeaderHeight+ui.PanelPadding+slotStep+14)
		p.Selected = 0
		importClick(t, w, assign)
		if p.Action != "Assign" || !reflect.DeepEqual(old, p.Catalog) || w.hasUnsavedChanges() {
			t.Fatal("preview mutated project or failed to open", p.Action)
		}
		importClick(t, w, area.Max.Sub(image.Pt(205, 26)))
		if p.Action != "" || !reflect.DeepEqual(old, p.Catalog) || w.hasUnsavedChanges() {
			t.Fatal("cancel")
		}
		importClick(t, w, assign)
		importClick(t, w, area.Max.Sub(image.Pt(80, 26)))
		if p.Action != "" || p.Catalog.Slots[1] != old.Slots[0] || w.Map.Room.AlternatePalette != nil || !w.History.Dirty(history.Palettes) {
			t.Fatal("assignment did not reach the project")
		}
		w.restore(false)
		if !reflect.DeepEqual(old, p.Catalog) || w.hasUnsavedChanges() {
			t.Fatal("one undo should restore both slots")
		}
	}
}

func TestCopyLibraryPaletteLeavesSlotsAlone(t *testing.T) {
	w := openGraphicsFixture(t, "gopickuproom")
	p := &w.palettes
	p.Library = assetlibrary.Library{Dir: t.TempDir()}
	before := p.Catalog.Clone()
	colors := before.Assets[1].Colors
	if err := p.Library.PublishPalette("Autumn", colors); err != nil {
		t.Fatal(err)
	}
	p.Refresh()
	w.selectTab(shell.PalettesTab)
	entry := p.Entries[0]
	p.BeginImport(entry.Name, p.Previews[entry.ID])
	if w.Tab != shell.PalettesTab || p.Action != "Import" || p.Name != "Autumn" || p.Imported != colors || w.hasUnsavedChanges() {
		t.Fatal("no editable copy form", p.Action, p.Problem)
	}
	w.History.Begin(w.historyKind())
	p.Apply("Import", 0)
	w.History.Finish(w.historyKind())
	if p.Browse || !reflect.DeepEqual(p.Catalog.Slots, before.Slots) || len(p.Catalog.Assets) != len(before.Assets)+1 || p.Catalog.Assets[p.Selected].Colors != colors {
		t.Fatal("copy changed slot assignments or did not open", p.Problem)
	}
	w.restore(false)
	if !reflect.DeepEqual(before, p.Catalog) || w.hasUnsavedChanges() {
		t.Fatal("undo copy")
	}
}

func TestRoomUndoKeepsLaterPaletteAssignment(t *testing.T) {
	w := openGraphicsFixture(t, "gopickuproom")
	w.selectTab(shell.MapTab)
	r := &w.Map.Room
	before := r.Visual[1][1]
	r.RecordEdit()
	r.Visual[1][1].Palette ^= 1
	edited := r.Visual[1][1]
	w.selectTab(shell.PalettesTab)
	p := &w.palettes
	p.Selected = 1
	w.History.Begin(w.historyKind())
	p.Apply("assign", 0)
	w.History.Finish(w.historyKind())
	expected := p.Catalog.Clone()
	w.selectTab(shell.MapTab)
	for _, redo := range []bool{false, true} {
		w.Map.RestoreMapHistory(redo)
		want := before
		if redo {
			want = edited
		}
		g := w.tiles.Snapshot()
		if r.Visual[1][1] != want || !reflect.DeepEqual(expected, p.Catalog) || g.Palette != expected.Assets[1].Colors || r.AlternatePalette != nil {
			t.Fatal("room history must only restore the placed cell", redo)
		}
	}
}

func TestPaletteExpansionHeaders(t *testing.T) {
	w := openGraphicsFixture(t, "gotiles")
	w.selectTab(shell.PalettesTab)
	p := &w.palettes
	before := p.Catalog.Clone()
	for _, size := range []image.Point{{848, 620}, {1160, 820}} {
		w.Layout(size.X, size.Y)
		content := w.ContentBounds()
		start := p.Layout(content).Inspector.Inset(10).Min
		click := func(y int) {
			t.Helper()
			in := interaction.Input{Cursor: start.Add(image.Pt(8, y)), Left: interaction.Button{Clicked: true, Down: true}}
			if err := p.Update(view.Input{Events: in, Content: content}); err != nil {
				t.Fatal(err)
			}
		}
		step := ui.PanelHeaderHeight + ui.PanelButtonGap
		for i := range 3 {
			click(i*step + ui.PanelHeaderHeight - 1)
		}
		if p.Folded != [3]bool{true, true, true} {
			t.Fatal("collapsed headers", size, p.Folded)
		}
		click(ui.PanelHeaderHeight + 1)
		if p.Folded != [3]bool{true, true, true} {
			t.Fatal("gap toggled a section")
		}
		for i := 2; i >= 0; i-- {
			click(i * step)
		}
		if p.Folded != [3]bool{} || !reflect.DeepEqual(before, p.Catalog) || w.hasUnsavedChanges() {
			t.Fatal("expanding panels changed palettes", size)
		}
	}
}

func TestArtworkPaletteHistoryAndOfflineReopen(t *testing.T) {
	w := openGraphicsFixture(t, "gopickuproom")
	w.selectTab(shell.TilesTab)
	lib := assetlibrary.Library{Dir: t.TempDir()}
	source := openGraphicsFixture(t, "gotiles")
	src := source.tiles.Snapshot()
	src.Tiles[0][0] = 3
	// Reuse the pattern in the other artwork bank with a mirrored occurrence.
	sheet := &src.Catalog.Sheets[0]
	sheet.Columns = 2
	sheet.Cells = append(sheet.Cells, tile.SheetCell{
		TileID: sheet.Cells[0].TileID, Palette: 1, Transform: tile.FlipHorizontal,
	})
	sourcePixels, err := src.SheetPixels(sheet.Set)
	if err != nil {
		t.Fatal(err)
	}
	pair := tile.PalettePair{{3: 3}, {3: 48}}
	if err := lib.PublishTileSetWithPalettes("Ink", src, pair); err != nil {
		t.Fatal(err)
	}
	entries, err := lib.TileSets()
	if err != nil || len(entries) != 1 {
		t.Fatal(err)
	}
	preview, err := lib.PreviewTileSet(entries[0], src.Palette)
	if err != nil {
		t.Fatal(err)
	}
	before := w.palettes.Catalog.Clone()
	w.History.Begin(history.Tiles)
	state := w.tiles.CaptureHistory()
	if err := tileset.ImportLibrarySet(&state.Project, &w.palettes.Catalog, "Ink", lib, entries[0], preview); err != nil {
		t.Fatal(err)
	}
	set := state.Project.Catalog.Sets[len(state.Project.Catalog.Sets)-1]
	w.tiles.RestoreHistory(state)
	w.History.Finish(history.Tiles)
	after := w.palettes.Catalog.Clone()
	if len(after.Assets) != len(before.Assets)+2 || !reflect.DeepEqual(before.Slots, after.Slots) {
		t.Fatal("game slots or artwork assets")
	}
	w.restore(false)
	if !reflect.DeepEqual(before, w.palettes.Catalog) || w.hasUnsavedChanges() {
		t.Fatal("undo left imported assets")
	}
	w.restore(true)
	if !reflect.DeepEqual(after, w.palettes.Catalog) || !w.hasUnsavedChanges() {
		t.Fatal("redo missed assets")
	}
	if err := w.save(); err != nil {
		t.Fatal(err)
	}
	w.libraryDir = t.TempDir()
	if err := w.open(w.project.Root); err != nil {
		t.Fatal(err)
	}
	g := w.tiles.Snapshot()
	saved := g.Catalog.Sets[len(g.Catalog.Sets)-1]
	if !reflect.DeepEqual(w.palettes.Catalog, after) {
		t.Fatal("offline reopen changed artwork assets or game slots")
	}
	imported, ok := g.SheetFor(saved.ID)
	if !ok || len(imported.Cells) != 2 || imported.Cells[0].Palette != 0 || imported.Cells[1].Palette != 1 {
		t.Fatal("mixed artwork slots lost on reopen")
	}
	pixels, err := g.SheetPixels(saved.ID)
	if err != nil || !reflect.DeepEqual(pixels, sourcePixels) {
		t.Fatal("offline artwork pixels changed", err)
	}
	got, err := w.palettes.Catalog.ArtworkPair(saved)
	if err != nil || got != pair || saved != set {
		t.Fatal("palette pair requires original library", err)
	}
	w.selectTab(shell.TilesTab)
	w.tiles.RevealImportedSet(saved.ID)
	rev := w.palettes.Revision
	for _, size := range []image.Point{{initialWidth, initialHeight}, {minWidth, minHeight}} {
		w.Layout(size.X, size.Y)
		for slot, id := range saved.PaletteIDs {
			w.openTilePalette(slot, 3)
			if w.Tab != shell.PalettesTab || w.palettes.Selected != after.Index(id) || w.palettes.Index != 3 {
				t.Fatalf("%v slot %d: expected artwork palette %d ink 3, got selection %d ink %d", size, slot, id, w.palettes.Selected, w.palettes.Index)
			}
			w.selectTab(shell.TilesTab)
			if w.palettes.Revision != rev || !reflect.DeepEqual(after, w.palettes.Catalog) || w.hasUnsavedChanges() {
				t.Fatalf("%v slot %d: opening the artwork ink changed project state", size, slot)
			}
			for _, kind := range []history.Kind{history.Tiles, history.Palettes} {
				if w.History.CanRestore(kind, false) || w.History.CanRestore(kind, true) {
					t.Fatalf("%v slot %d: navigation changed history for %v", size, slot, kind)
				}
			}
		}
	}
	w.Map.AdoptArtwork(saved)
	p := &w.palettes
	if p.Action != "Assign" || !reflect.DeepEqual(after, p.Catalog) {
		t.Fatal("assignment committed without approval")
	}
	p.Cancel()
	if !reflect.DeepEqual(after, p.Catalog) {
		t.Fatal("cancel changed colors")
	}
	w.Map.AdoptArtwork(saved)
	w.History.Begin(history.Palettes)
	p.Apply("assignPair", 0)
	w.History.Finish(history.Palettes)
	if game, err := p.Catalog.Resolve(); err != nil || game != pair {
		t.Fatal("assignment failed", err)
	}
	w.restore(false)
	if !reflect.DeepEqual(after, p.Catalog) {
		t.Fatal("undo did not restore game slots")
	}
}

func TestPalettePreviewLeavesProjectAndHistoryIntact(t *testing.T) {
	w := openGraphicsFixture(t, "redsuns/complete-game")
	w.selectTab(shell.PalettesTab)
	p := &w.palettes
	if p.PreviewLabels.Tile == "" || p.PreviewLabels.Sprite == "" {
		t.Fatal("default preview labels missing from workspace")
	}
	for _, size := range []image.Point{{1160, 820}, {848, 620}} {
		w.Layout(size.X, size.Y)
		l := p.Layout(w.ContentBounds())
		mid := (l.Inspector.Min.X + l.Inspector.Max.X) / 2
		top := l.Inspector.Min.Y + 10
		if size.Y == 820 {
			const slotsHeight = 2*(30+tilepreview.PaletteGridHeight+ui.PanelButtonGap) + 18
			top += ui.ExpansionHeight(slotsHeight, false) + ui.PanelButtonGap
		}
		y := top + ui.PanelHeaderHeight + ui.PanelPadding
		trigger := image.Pt(mid, min(y+174, l.Inspector.Max.Y-10-ui.PanelPadding)-ui.DropdownTriggerHeight/2)
		if !trigger.In(l.Inspector) {
			t.Fatal("preview selector clipped", size)
		}
		browse := func() {
			t.Helper()
			before := projectState{w}.Capture(history.Tiles)
			beforePaletteRevision := p.Revision
			// An open selector owns the first outside click, even over an ink.
			importClick(t, w, trigger)
			importClick(t, w, l.Canvas.Min.Add(l.Canvas.Size().Div(2)))
			if p.Revision != beforePaletteRevision {
				t.Fatal("preview click reached the master colors")
			}
			for _, x := range []int{mid - 60, mid + 60} {
				importClick(t, w, image.Pt(x, y+10))
				importClick(t, w, trigger)
				importClick(t, w, trigger.Sub(image.Pt(0, 33+2*ui.DropdownRowHeight)))
				importClick(t, w, image.Pt(l.Inspector.Max.X-30, trigger.Y))
				importClick(t, w, trigger)
				importClick(t, w, trigger.Sub(image.Pt(0, 33)))
			}
			if !reflect.DeepEqual(before, projectState{w}.Capture(history.Tiles)) {
				t.Fatal("browsing affected project graphics, assignments or actor state", size)
			}
		}
		browse()
		if w.hasUnsavedChanges() || w.canRestore(false) {
			t.Fatal("view-only change enabled Save or Undo")
		}
		original := p.Catalog.Clone()
		w.History.Begin(history.Palettes)
		p.Apply("color", int(original.Assets[p.Selected].Colors[p.Index]^1))
		w.History.Finish(history.Palettes)
		browse()
		if !w.hasUnsavedChanges() || !w.canRestore(false) {
			t.Fatal("lost the pending color edit")
		}
		w.restore(false)
		if w.hasUnsavedChanges() || !reflect.DeepEqual(original, p.Catalog) {
			t.Fatal("one Undo should restore the saved palette")
		}
		browse()
		if !w.canRestore(true) {
			t.Fatal("preview cleared Redo")
		}
	}
}
