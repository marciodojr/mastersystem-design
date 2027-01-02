package tiles

import (
	"image"
	"reflect"
	"slices"
	"strings"
	"testing"

	"github.com/marciodojr/mastersystem-design/internal/frontend/interaction"
	"github.com/marciodojr/mastersystem-design/internal/frontend/ui"
	"github.com/marciodojr/mastersystem-design/internal/romkit/tile"
	"github.com/marciodojr/mastersystem-design/romkit/library"
)

func libraryClick(t *testing.T, v *View, at image.Point) {
	t.Helper()
	for _, button := range []interaction.Button{{Clicked: true, Down: true}, {}} {
		v.Events = interaction.Input{Left: button}
		if err := v.UpdateAt(at.X, at.Y); err != nil {
			t.Fatal(err)
		}
	}
}

func TestLibrarySheetBrowserAndInspector(t *testing.T) {
	dir := t.TempDir() + "/library"
	if err := library.Install(dir); err != nil {
		t.Fatal(err)
	}
	v, err := NewEmbedded(tile.NewProject(), dir, nil)
	if err != nil {
		t.Fatal(err)
	}
	defer v.Dispose()
	before := v.Snapshot()
	v.selectMode(tileModeLibrary)
	p := &v.setLibrary
	if len(p.comparison.set.Cells) != 0 || p.name != "" {
		t.Fatal("Browse preselected a set")
	}
	p.browse.query = "Review"
	v.applyBrowserSearch(&p.browse)
	v.Layout(1160, 720)
	l := v.layout()
	if l.panel != ui.EditorCanvas.Layout(l.canvas) {
		t.Fatal("Library did not use the shared canvas")
	}
	libraryClick(t, v, l.browser.Min.Add(image.Pt(30, 60)))
	if p.entry.ID != p.matches[0].ID {
		t.Fatal("first card selected the wrong asset")
	}
	p.browse.query = "Furniture"
	v.applyBrowserSearch(&p.browse)
	libraryClick(t, v, l.browser.Min.Add(image.Pt(30, 60)))
	if len(p.comparison.set.Cells) != 384 || len(p.comparison.set.Groups) != 6 {
		t.Fatal("missing Furniture sheet")
	}
	for _, size := range []image.Point{image.Pt(1160, 720), image.Pt(848, 520)} {
		v.Layout(size.X, size.Y)
		l = v.layout()
		c := p.content(l.panel)
		if !c.Bounds.In(l.panel.Viewport) || c.Bounds.Empty() {
			t.Fatal("sheet did not refit", c, l.panel)
		}
		libraryClick(t, v, c.Bounds.Max.Sub(image.Pt(2, 2)))
		if p.cell != 383 {
			t.Fatal("last displayed tile", p.cell)
		}
		p.name = "Local furniture"
		libraryClick(t, v, l.browser.Min.Add(image.Pt(30, 60)))
		if p.cell != 383 || p.name != "Local furniture" || p.entry.ID != p.matches[0].ID {
			t.Fatal("clicking the selected card reset inspection or the local name")
		}
		a := p.layoutInspector(l.inspector)
		if !a.panels[2].Body.In(a.clip) {
			t.Fatal("import action clipped", a)
		}
		libraryClick(t, v, a.panels[1].Header.Min.Add(image.Pt(10, 10)))
		next := p.layoutInspector(l.inspector)
		if !next.panels[2].Body.In(next.clip) {
			t.Fatal("colors clipped the import action")
		}
		if next.panels[1].Body.Empty() == a.panels[1].Body.Empty() {
			t.Fatal("colors panel did not toggle")
		}
		libraryClick(t, v, next.panels[1].Header.Min.Add(image.Pt(10, 10)))
	}
	if v.HasUnsavedChanges() || !reflect.DeepEqual(before, v.Snapshot()) {
		t.Fatal("read-only navigation changed project")
	}
	p.browse.query = "not a match"
	v.applyBrowserSearch(&p.browse)
	if len(p.matches) != 0 || len(p.comparison.set.Cells) != 0 || p.name != "" || len(p.comparison.textures) != 0 {
		t.Fatal("no results kept a stale import")
	}
}

func TestPublishCardsUseProjectSheetsWithoutOpeningTabs(t *testing.T) {
	v := navigationView(t, 1160, 820, 3)
	initial := v.activeSet()
	v.selectMode(tileModeLibrary)
	l := v.layout()
	p := &v.setLibrary
	a := p.layoutInspector(l.inspector)
	libraryClick(t, v, a.panels[0].Content.Max.Sub(image.Pt(12, 12)))
	if !p.publish || p.local != initial.ID {
		t.Fatal("missing local source")
	}
	libraryClick(t, v, l.browser.Min.Add(image.Pt(240, 60)))
	if p.local != v.project.Catalog.Sets[1].ID || v.activeSet().ID != initial.ID || len(v.tabs.ids) != 1 || p.comparison.set.Name != "Stone 2" {
		t.Fatal("wrong preview or tab", p.local, p.comparison.set.Name)
	}
	a = p.layoutInspector(l.inspector)
	action := a.panels[2].Content.Max.Sub(image.Pt(15, 15))
	libraryClick(t, v, action)
	if !p.review {
		t.Fatal("missing confirmation")
	}
	v.Events = interaction.Input{Keys: []string{"Escape"}}
	if err := v.UpdateAt(0, 0); err != nil {
		t.Fatal(err)
	}
	entries, err := v.tileSets.TileSets()
	if err != nil || p.review || len(entries) != 0 {
		t.Fatal("review wrote to library or ignored Escape", err)
	}
	libraryClick(t, v, action)
	libraryClick(t, v, action)
	entries, err = v.tileSets.TileSets()
	if err != nil || len(entries) != 1 || entries[0].Name != "Stone 2" || v.HasUnsavedChanges() {
		t.Fatal("wrong publication", entries, err)
	}
	libraryClick(t, v, a.panels[0].Content.Min.Add(image.Pt(15, 15)))
	if p.publish || p.name != "" || len(p.matches) != 1 {
		t.Fatal("stale publication")
	}
	libraryClick(t, v, l.browser.Min.Add(image.Pt(30, 60)))
	if p.entry.ID != entries[0].ID || len(p.comparison.set.Cells) != 1 {
		t.Fatal("new publication unavailable")
	}
}

func TestLibraryCellWarningUsesPatternAtPosition(t *testing.T) {
	v := navigationView(t, 1160, 820, 2)
	project := tile.NewProject()
	project.Tiles = append(project.Tiles, tile.Tile{3})
	project.Palette[3] ^= 63
	if err := project.EnsureSheets(); err != nil {
		t.Fatal(err)
	}
	sheet := &project.Catalog.Sheets[0]
	sheet.Columns = 3
	sheet.Cells = append(sheet.Cells, sheet.Cells[0])
	if err := v.tileSets.PublishTileSet("Repeated", project); err != nil {
		t.Fatal(err)
	}
	v.selectMode(tileModeLibrary)
	p := &v.setLibrary
	v.selectLibraryTileSet(p.entries[0])
	panel := v.layout().panel
	c := p.content(panel)
	for i, expected := range []string{"Copies indices · keeps game colors", "Copy changes colors in slot 0", "Copies indices · keeps game colors"} {
		v.cursor = c.Bounds.Min.Add(image.Pt(i*c.Bounds.Dx()/3+1, 1))
		v.libraryCanvasInput(panel, true)
		if got := v.importNotice(p.preview); p.cell != i || got != expected {
			t.Fatal(i, p.cell, got)
		}
	}
}

func TestLibraryCanvasToolbar(t *testing.T) {
	v := navigationView(t, 1160, 820, 3)
	if err := v.tileSets.PublishTileSet("Example", v.project.CopySet(1)); err != nil {
		t.Fatal(err)
	}
	before := v.Snapshot()
	v.selectMode(tileModeLibrary)
	p := &v.setLibrary
	buttons := map[string]image.Point{}
	var order []string
	v.actions(v.layout(), func(a tileAction, r image.Rectangle) {
		if v.commands.Enabled(a.command) || r.Dx() != ui.IconOnlyButtonSize {
			t.Fatalf("empty preview action %s", a.id)
		}
		if hint := v.toolbarHint(a, v.layout()); !strings.Contains(hint, tileLabels["library_select"]) {
			t.Fatalf("missing selection guidance for %s: %q", a.id, hint)
		}
		order = append(order, a.id)
		buttons[a.id] = r.Min.Add(r.Size().Div(2))
	})
	if !reflect.DeepEqual(order, []string{"fit", "grid", "edges"}) {
		t.Fatal(order)
	}
	if len(p.matches) != 1 {
		t.Fatal("missing publication")
	}
	v.selectLibraryTileSet(p.matches[0])
	key := func(k string, at image.Point) {
		t.Helper()
		v.Events = interaction.Input{Keys: []string{k}}
		if err := v.UpdateAt(at.X, at.Y); err != nil {
			t.Fatal(err)
		}
		v.Events = interaction.Input{}
	}
	guides := v.sheetGuides
	for _, publish := range []bool{false, true} {
		if publish {
			v.Layout(848, 520)
			r := p.layoutInspector(v.layout().inspector).panels[0].Content
			libraryClick(t, v, r.Max.Sub(image.Pt(6, 6)))
			v.actions(v.layout(), func(a tileAction, r image.Rectangle) { buttons[a.id] = r.Min.Add(r.Size().Div(2)) })
		}
		if p.publish != publish || !v.commands.Enabled("tile.library.fit") {
			t.Fatal("selected sheet missing")
		}
		for _, a := range tileActions[tileModeLibrary] {
			if got := v.toolbarHint(a, v.layout()); got != a.hint() {
				t.Fatalf("selected %s hint = %q", a.id, got)
			}
		}
		p.previewZoom = 1
		initial := p.sheetGuides
		libraryClick(t, v, buttons["edges"])
		if p.sheetGuides != initial || v.commands.Enabled("tile.library.edges") {
			t.Fatal("edges changed at native scale")
		}
		p.previewZoom = 2
		libraryClick(t, v, buttons["edges"])
		if p.edgesHidden == initial.edgesHidden || p.gridHidden != initial.gridHidden {
			t.Fatal("boundary toggle")
		}
		p.previewZoom = 19
		libraryClick(t, v, buttons["grid"])
		if p.gridHidden != initial.gridHidden || v.commands.Enabled("tile.library.grid") {
			t.Fatal("pixel grid below threshold")
		}
		key("Equal", v.layout().panel.Viewport.Min)
		if p.previewZoom != 20 || !v.commands.Enabled("tile.library.grid") {
			t.Fatal("canvas keyboard zoom", p.previewZoom)
		}
		libraryClick(t, v, buttons["grid"])
		if p.gridHidden == initial.gridHidden || p.edgesHidden == initial.edgesHidden {
			t.Fatal("independent pixel grid")
		}
		b := v.activeBrowser()
		card := v.layout().browser.Min.Add(image.Pt(40, 70))
		key("Equal", card)
		if b.zoom != 1 || p.previewZoom != 20 {
			t.Fatal("card key changed preview zoom")
		}
		comparison := &p.comparison
		mode, cell := 0, p.cell
		if !publish {
			mode = 2 // Compare with Game 1.
		}
		if err := comparison.render(mode, v.mapBank(max(0, mode-1))); err != nil {
			t.Fatal(err)
		}
		texture := comparison.textures[0].image
		p.previewOffset = image.Pt(32, 40)
		key("F", card)
		if p.previewZoom != 0 || p.previewOffset != (image.Point{}) || b.zoom != 1 {
			t.Fatal("F did not reset only the preview")
		}
		p.previewZoom = 64
		p.previewOffset = image.Pt(12, 34)
		libraryClick(t, v, buttons["fit"])
		l := v.layout()
		if p.previewZoom != 0 || p.previewOffset != (image.Point{}) || !l.content.Bounds.In(l.panel.Viewport) || p.gridHidden == initial.gridHidden || p.edgesHidden == initial.edgesHidden {
			t.Fatal("Fit lost guide choices or failed to recenter")
		}
		if comparison.mode != mode || p.cell != cell || len(comparison.textures) == 0 || comparison.textures[0].image != texture {
			t.Fatal("Fit changed the comparison, inspection or sheet texture")
		}
	}
	if v.sheetGuides != guides || v.HasUnsavedChanges() || !reflect.DeepEqual(before, v.Snapshot()) {
		t.Fatal("preview changed Editor state or project")
	}
}

func TestLibraryHeaderTracksDisplayedZoom(t *testing.T) {
	v := navigationView(t, 1160, 820, 1)
	v.selectMode(tileModeLibrary)
	p := &v.setLibrary
	p.publish = true
	v.refreshLocalTileSet()
	set := &p.comparison.set
	set.Name = strings.Repeat("Long name ", 20)
	set.Columns, set.Rows = 24, 16
	check := func(want string) {
		t.Helper()
		title, full := v.libraryHeader(v.layout())
		if !strings.Contains(title, "tiles · "+want+"×") || !strings.Contains(full, set.Name) {
			t.Fatal(title, full)
		}
	}
	check("3")
	v.Layout(848, 520)
	check("1")
	p.previewZoom = 20
	check("20")
	clickFit(t, v.editor)
	check("1")
	set.Columns, set.Rows = 96, 64
	check("0.395")
}

func TestLibraryRailAndSourceTransitions(t *testing.T) {
	v := navigationView(t, 848, 620, 2)
	if err := v.tileSets.PublishTileSet("Shared", v.project.CopySet(1)); err != nil {
		t.Fatal(err)
	}
	before := v.Snapshot()
	rail := func(mode tileMode) {
		t.Helper()
		for i, control := range generatedTileModes {
			if control.Mode == mode {
				libraryClick(t, v, ui.ToolButtonBounds(v.layout().rail, i).Min.Add(image.Pt(8, 8)))
				if v.mode() != mode {
					t.Fatalf("rail opened %v, want %v", v.mode(), mode)
				}
				return
			}
		}
		t.Fatalf("missing rail mode %v", mode)
	}
	rail(tileModeLibrary)
	p := &v.setLibrary
	if len(p.matches) != 1 {
		t.Fatal("expected one shared set")
	}
	v.selectLibraryTileSet(p.matches[0])
	p.previewZoom = 12
	p.name = "Local copy"
	for _, mode := range []tileMode{tileModeLibrary, tileModeEditor, tileModeLibrary} {
		rail(mode)
		if p.name != "Local copy" || p.previewZoom != 12 || p.entry.ID != p.matches[0].ID {
			t.Fatal("rail lost the selected shared sheet or draft name")
		}
	}
	v.selectLibrarySource(false)
	if p.name != "Local copy" || p.previewZoom != 12 {
		t.Fatal("repeating Browse reset the preview")
	}
	v.selectLibrarySource(true)
	if p.local != v.activeSet().ID || p.name != v.activeSet().Name || p.previewZoom != 0 {
		t.Fatal("Publish did not start from the active project set")
	}
	v.selectLocalTileSet(v.project.Catalog.Sets[1])
	v.applyLibraryAction()
	v.selectLibrarySource(true)
	if !p.review || p.name != "Stone 2" {
		t.Fatal("repeating Publish lost the pending review")
	}
	rail(tileModeEditor)
	rail(tileModeLibrary)
	if p.review || !p.publish || p.name != "Stone 2" {
		t.Fatal("returning should keep the publication candidate and cancel confirmation")
	}
	v.selectLibrarySource(false)
	if p.name != "" || len(p.comparison.set.Cells) != 0 || len(p.matches) != 1 {
		t.Fatal("Browse retained a local preview or published the draft")
	}
	if v.HasUnsavedChanges() || !reflect.DeepEqual(before, v.Snapshot()) {
		t.Fatal("source navigation edited the project")
	}
}

func TestLibraryCompactSourceRestoresWideColors(t *testing.T) {
	v := navigationView(t, 848, 620, 1)
	v.selectMode(tileModeLibrary)
	v.selectLibrarySource(true)
	p := &v.setLibrary
	panels := func() expansionLayout { return p.layoutInspector(v.layout().inspector) }
	toggle := func(index int) {
		libraryClick(t, v, panels().panels[index].Header.Min.Add(image.Pt(10, 10)))
	}
	check := func(source, colors bool) {
		t.Helper()
		a := panels()
		if !a.panels[0].Body.Empty() != source || !a.panels[1].Body.Empty() != colors {
			t.Fatalf("expected source=%t, colors=%t, got %+v", source, colors, a.panels)
		}
	}
	check(true, false)
	toggle(1)
	check(false, true)
	before := v.Snapshot()
	for _, slot := range []int{1, 0} {
		a := panels()
		grid := a.panels[1].Content
		if !grid.In(a.clip) {
			t.Fatal("artwork palettes clipped", a)
		}
		libraryClick(t, v, grid.Min.Add(image.Pt(30, slot*(ui.PanelButtonHeight+ui.PanelButtonGap)+ui.PanelButtonHeight/2)))
		if p.referenceSlot != slot || !reflect.DeepEqual(before, v.Snapshot()) {
			t.Fatal("slot preview failed or modified the tile set", slot)
		}
	}
	scroll := func(wheel float64) {
		at := panels().clip.Min.Add(image.Pt(30, 80))
		v.Events = interaction.Input{WheelY: wheel}
		if err := v.UpdateAt(at.X, at.Y); err != nil {
			t.Fatal(err)
		}
	}
	scroll(-5)
	if a := panels(); !a.panels[2].Content.In(a.clip) {
		t.Fatal("cannot reach publication controls", a)
	}
	scroll(5)
	toggle(0)
	check(true, false)
	v.Layout(1160, 720)
	check(true, true)
	// An explicit fold on a wide screen should still survive resizing.
	toggle(1)
	v.Layout(848, 520)
	toggle(0)
	toggle(0)
	v.Layout(1160, 720)
	check(true, false)
}

func TestLibraryCopyNameAndPublicationReview(t *testing.T) {
	v := navigationView(t, 848, 620, 2)
	before := v.Snapshot()
	v.selectMode(tileModeLibrary)
	p := &v.setLibrary
	if src := v.librarySource(); src.count != 0 || src.empty != tileLabels["library_empty"] {
		t.Fatal("empty library reported as a search miss")
	}
	v.selectLibrarySource(true)
	v.selectLocalTileSet(v.project.Catalog.Sets[1])
	p.name = "  "
	v.applyLibraryAction()
	if p.review || p.hasCopyName() {
		t.Fatal("blank publication entered review")
	}
	p.name = "Shared"
	v.applyLibraryAction()
	if !p.review {
		t.Fatal("missing review")
	}
	header := p.layoutInspector(v.layout().inspector).panels[2].Header
	libraryClick(t, v, header.Min.Add(image.Pt(6, 6)))
	libraryClick(t, v, header.Min.Add(image.Pt(6, 6)))
	if p.review || p.name != "Shared" {
		t.Fatal("reopening the panel should retain the name but cancel confirmation")
	}
	v.applyLibraryAction()
	entries, err := v.tileSets.TileSets()
	if err != nil || len(entries) != 0 || !p.review {
		t.Fatal("reopening skipped review", err)
	}
	v.applyLibraryAction()
	if p.review || v.failed || !reflect.DeepEqual(before, v.Snapshot()) {
		t.Fatal("publication changed the project", v.status)
	}
	v.selectLibrarySource(false)
	if len(p.matches) != 1 {
		t.Fatal("expected one independent publication")
	}
	v.selectLibraryTileSet(p.matches[0])
	for _, name := range []string{"", "  ", v.activeSet().Name} {
		p.name = name
		v.applyLibraryAction()
		if v.mode() != tileModeLibrary || !reflect.DeepEqual(before, v.Snapshot()) {
			t.Fatalf("invalid name %q imported a set", name)
		}
	}
	p.name = "Imported"
	v.applyLibraryAction()
	if v.mode() != tileModeEditor || v.activeSet().Name != "Imported" || v.failed {
		t.Fatal("retry failed", v.status)
	}
}

func TestLibraryFractionalZoomAnchor(t *testing.T) {
	v := navigationView(t, 848, 620, 1)
	v.selectMode(tileModeLibrary)
	v.selectLibrarySource(true)
	p := &v.setLibrary
	set := &p.comparison.set
	set.Columns, set.Rows = 96, 64
	set.Cells = slices.Repeat(set.Cells[:1], set.Columns*set.Rows)
	panel := v.layout().panel
	fit := p.content(panel)
	cursor := fit.Bounds.Min.Add(fit.Bounds.Size().Mul(2).Div(5))
	before := p.cellAt(panel, fit, cursor)
	p.zoomPreview(panel, cursor, 1)
	if got := p.cellAt(panel, p.content(panel), cursor); before < 0 || got != before || p.previewZoom != 1 {
		t.Fatalf("fractional zoom moved from cell %d to %d at %d×", before, got, p.previewZoom)
	}
	p.zoomPreview(panel, cursor, -1)
	if p.content(panel).Bounds != fit.Bounds {
		t.Fatal("zooming out did not restore fit")
	}
}

func TestLibraryFilteredPublishNavigation(t *testing.T) {
	v := navigationView(t, 848, 620, 8)
	original := v.activeSet()
	v.selectMode(tileModeLibrary)
	v.selectLibrarySource(true)
	p := &v.setLibrary
	b := &p.publishBrowser
	b.query = "Stone"
	v.applyBrowserSearch(b)
	press := func(key string, want tile.SetID) {
		t.Helper()
		v.Events = interaction.Input{Keys: []string{key}}
		if err := v.UpdateAt(-1, -1); err != nil {
			t.Fatal(err)
		}
		v.Events = interaction.Input{}
		if p.local != want || v.activeSet().ID != original.ID || len(v.tabs.ids) != 1 || v.HasUnsavedChanges() {
			t.Fatalf("%s previewed %d, editor set %d, tabs %v", key, p.local, v.activeSet().ID, v.tabs.ids)
		}
	}
	press("ArrowRight", 2)
	v.applyLibraryAction()
	if !p.review {
		t.Fatal("expected pending publication")
	}
	press("ArrowDown", 6)
	if p.review || p.name != "Stone 6" {
		t.Fatal("navigation left confirmation bound to the previous set")
	}
	press("ArrowUp", 2)
	b.search.Focus(b.query)
	press("ArrowRight", 2)
}

func TestLibraryStoredSheetPublication(t *testing.T) {
	v := navigationView(t, 1160, 820, 2)
	set := v.project.Catalog.Sets[1]
	pixels := []tile.Tile{{1, 2, 3}}
	project, err := v.project.EditSheet(set.ID, pixels)
	if err != nil {
		t.Fatal(err)
	}
	groups := []tile.SheetGroup{{ID: 7, Name: "Gem", Width: 1, Height: 1}}
	project, err = project.WithGroups(set.ID, groups)
	if err != nil {
		t.Fatal(err)
	}
	if len(project.CopySetWithSheet(set.ID).Tiles) != 0 {
		t.Fatal("fixture must have no allocated slots")
	}
	state := v.CaptureHistory()
	state.Project = project
	v.RestoreHistory(state)
	before := v.Snapshot()
	v.selectMode(tileModeLibrary)
	v.selectLibrarySource(true)
	v.selectLocalTileSet(set)
	v.setLibrary.name = "Stored gem"
	v.applyLibraryAction()
	v.applyLibraryAction()
	if v.failed || !reflect.DeepEqual(before, v.Snapshot()) {
		t.Fatal("publication changed the source", v.status)
	}
	v.selectLibrarySource(false)
	if len(v.setLibrary.matches) != 1 {
		t.Fatal("missing publication")
	}
	v.selectLibraryTileSet(v.setLibrary.matches[0])
	v.applyLibraryAction()
	id := v.activeSet().ID
	sheet, ok := v.project.SheetFor(id)
	got, err := v.project.SheetPixels(id)
	if err != nil || !ok || id == set.ID || !slices.Equal(got, pixels) || !reflect.DeepEqual(sheet.Groups, groups) {
		t.Fatal("stored publication lost its drawing or group", err, v.status)
	}
}
