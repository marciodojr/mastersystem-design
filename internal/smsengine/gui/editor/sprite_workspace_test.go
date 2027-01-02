package editor

import (
	"image"
	"slices"
	"testing"

	"github.com/marciodojr/mastersystem-design/internal/frontend/interaction"
	"github.com/marciodojr/mastersystem-design/internal/frontend/tilepreview"
	"github.com/marciodojr/mastersystem-design/internal/frontend/ui"
	"github.com/marciodojr/mastersystem-design/internal/romkit/actor"
	"github.com/marciodojr/mastersystem-design/internal/romkit/tile"
	"github.com/marciodojr/mastersystem-design/internal/smsengine/gui/editor/actorview"
	"github.com/marciodojr/mastersystem-design/internal/smsengine/gui/editor/shell"
)

func TestSpriteGroupWorkflow(t *testing.T) {
	for _, size := range []image.Point{{1160, 820}, {848, 620}} {
		w := openGraphicsFixture(t, "grimoires")
		w.Layout(size.X, size.Y)
		w.selectTab(shell.SpritesTab)
		l := w.actorLayout()
		origin := w.ContentBounds().Min
		click := func(r image.Rectangle) {
			t.Helper()
			if r.Empty() {
				t.Fatal("empty target", size)
			}
			importClick(t, w, r.Min.Add(r.Size().Div(2)).Add(origin))
		}
		action := func(action string) image.Rectangle {
			for i, b := range actorview.ActorLibrary {
				if b.Action == action {
					return w.actorLayout().BrowserButton(i)
				}
			}
			t.Fatal("missing action", action)
			return image.Rectangle{}
		}
		if !l.Groups || l.Bottom.Dy() != 108 || l.List.Dx() != ui.ToolRailWidth {
			t.Fatal("layout", size, l)
		}
		for _, section := range l.Panels {
			if !section.Header.In(l.Clip) {
				t.Fatal("hidden header", size, section.Header, l.Clip)
			}
		}
		e := &w.actors
		source := &w.spriteSource
		row, grid := w.spriteEditor().PickerBounds(l)
		wantRows := 4
		if size.X == 848 {
			wantRows = 2
		}
		if grid.Columns != 7 || grid.Rows != wantRows {
			t.Fatal("unexpected group grid", size, grid.Columns, grid.Rows)
		}
		click(row.Grid)
		if !source.Picker().Browser.HideGrid {
			t.Fatal("group borders")
		}
		click(row.Search)
		if err := w.dispatch(interaction.Input{Cursor: origin.Add(l.Bottom.Min), Text: []rune("South 1")}); err != nil {
			t.Fatal(err)
		}
		if source.GroupSearch.Query != "South 1" || !w.hasTextFocus() {
			t.Fatal("search did not capture text")
		}
		click(grid.Picture(0).Add(grid.Bounds.Min))
		if source.Name() != "South 1" || w.hasTextFocus() || w.hasProjectEdits() {
			t.Fatal("selection", size, source.Name())
		}
		click(row.Search)
		if err := w.dispatch(interaction.Input{Keys: []string{"Escape"}}); err != nil {
			t.Fatal(err)
		}
		if source.GroupSearch.Query != "" || source.Name() != "South 1" || source.Picker().Browser.PickerRow == 0 {
			t.Fatal("clearing search did not reveal the selected group")
		}
		if size.X == 1160 {
			row := source.Picker().Browser.PickerRow
			w.Layout(848, 620)
			w.spriteEditor().PickerBounds(w.actorLayout())
			if source.Picker().Browser.PickerRow != row+2 {
				t.Fatal("shrinking the picker hid the selected last row")
			}
			w.Layout(size.X, size.Y)
		}
		click(w.actorCards(l).card(2))
		l = w.actorLayout()
		original := slices.Clone(e.SelectedSprite().Parts)
		center, _ := w.actorViewport(l.Canvas, e.Zoom)
		stamp := center.Add(origin).Add(image.Pt(2*min((l.Canvas.Viewport.Dx()-96)/32, (l.Canvas.Viewport.Dy()-40)/32), 0))
		importClick(t, w, stamp)
		expected := append(slices.Clone(original), actor.Part{Tile: 46, X: 16, Y: -8}, actor.Part{Tile: 51, X: 16})
		if e.Sprite != 2 || !slices.Equal(e.SelectedSprite().Parts, expected) || e.Fit || source.Active() || !e.SelectParts || e.PartMask != 3<<len(original) {
			t.Fatal("stamp", size, e.Sprite, e.SelectedSprite().Parts)
		}
		w.restore(false)
		if e.Sprite != 2 || !slices.Equal(e.SelectedSprite().Parts, original) || w.canRestore(false) || e.Dirty {
			t.Fatal("stamp undo", e.Sprite, e.Dirty)
		}
		w.restore(true)
		if !slices.Equal(e.SelectedSprite().Parts, expected) || e.Part != 2 {
			t.Fatal("stamp redo")
		}
		if err := w.requestClose(); err != nil || w.Dialog != shell.CloseDialog {
			t.Fatal("missing close prompt", err)
		}
		if err := w.dispatch(interaction.Input{Keys: []string{"Escape"}}); err != nil || w.Dialog != shell.NoDialog || source.Active() || !source.Groups {
			t.Fatal("cancel close lost the source", err)
		}
		// The same group on its own has no placeholder and has a separate part list.
		count := len(e.Library.Sprites)
		click(row.Search)
		if err := w.dispatch(interaction.Input{Text: []rune("South 1")}); err != nil {
			t.Fatal(err)
		}
		click(grid.Picture(0).Add(grid.Bounds.Min))
		e.SpritePan = image.Pt(100, 100).Mul(e.Zoom)
		click(action("create"))
		newOrigin, _ := w.actorViewport(l.Canvas, e.Zoom)
		if !newOrigin.In(l.Canvas.Viewport) {
			t.Fatal("creation left the new pose outside the viewport")
		}
		if e.Sprite != count || source.Active() || !e.SelectParts || e.PartMask != 3 || !slices.Equal(e.SelectedSprite().Parts, e.Library.Sprites[1].Parts) {
			t.Fatal("create from group", e.SelectedSprite())
		}
		w.restore(false)
		if e.Sprite != 2 || len(e.Library.Sprites) != count {
			t.Fatal("creation undo")
		}
		w.restore(true)
		w.selectTab(shell.MapTab)
		w.selectTab(shell.SpritesTab)
		cards := w.actorCards(w.actorLayout())
		if !slices.Contains(cards.visible(&e.Browsers[0]), count) || source.Active() {
			t.Fatal("return did not reveal selection")
		}
		click(cards.search)
		if err := w.dispatch(interaction.Input{Text: []rune("North")}); err != nil {
			t.Fatal(err)
		}
		click(action("delete"))
		if e.Sprite != count || len(e.Library.Sprites) != count+1 {
			t.Fatal("filtered selection retargeted")
		}
		click(ui.ToolButtonBounds(l.List, 1))
		if !e.AnimationMode || w.hasTextFocus() {
			t.Fatal("mode switch retained focus")
		}
		cards = w.actorCards(w.actorLayout())
		sourceIndex := slices.Index(cards.visible(&e.FrameBrowser), count)
		if sourceIndex < 0 {
			t.Fatal("new pose not visible")
		}
		click(cards.card(sourceIndex))
		click(action("create"))
		if a := e.SelectedAnimation(); a == nil || a.Frames[0].Sprite != e.SelectedSprite().ID {
			t.Fatal("wrong animation source")
		}
		click(action("rename"))
		if err := w.dispatch(interaction.Input{Text: []rune("Walk south")}); err != nil {
			t.Fatal(err)
		}
		if err := w.dispatch(interaction.Input{Keys: []string{"Enter"}}); err != nil || e.SelectedAnimation().Name != "Walk south" {
			t.Fatal("rename did not replace the selected name", e.Input, err)
		}
		if err := w.save(); err != nil {
			t.Fatal(err)
		}
		if err := w.open(w.project.Root); err != nil {
			t.Fatal(err)
		}
		if !slices.Equal(e.Library.Sprites[2].Parts, expected) || len(e.Library.Sprites) != count+1 || e.Dirty {
			t.Fatal("reopen after group placement")
		}
	}
}

func TestSpriteDetailsPalette(t *testing.T) {
	for _, size := range []image.Point{{1160, 820}, {848, 620}} {
		w := openGraphicsFixture(t, "gopickuproom")
		w.Layout(size.X, size.Y)
		w.selectTab(shell.SpritesTab)
		l := w.actorLayout()
		if l.Panels[1].Body.Empty() {
			importClick(t, w, l.Panels[1].Header.Min.Add(w.ContentBounds().Min).Add(image.Pt(12, 12)))
			l = w.actorLayout()
		}
		r := l.Panels[1].Content
		grid := tilepreview.PaletteBounds(r, r.Max.Y-tilepreview.PaletteGridHeight, l.Right.Dx())
		if !grid.In(l.Clip) || r.Dy() < grid.Dy() || w.hasProjectEdits() {
			t.Fatal("opening sprite details must reveal every ink without editing", size, r, grid, l.Clip)
		}
	}
}

func TestSpriteBrowserAndInspectorRouting(t *testing.T) {
	w := openGraphicsFixture(t, "grimoires")
	w.Layout(848, 620)
	w.selectTab(shell.SpritesTab)
	offset := w.ContentBounds().Min
	dispatch := func(in interaction.Input) {
		t.Helper()
		in.Cursor = in.Cursor.Add(offset)
		if err := w.dispatch(in); err != nil {
			t.Fatal(err)
		}
	}
	l := w.actorLayout()
	_, g := w.spriteEditor().PickerBounds(l)
	dispatch(interaction.Input{Cursor: g.Bounds.Min, WheelY: -1})
	if w.spriteSource.Picker().Browser.PickerRow != 1 || w.actorLayout().Panels[0] != l.Panels[0] {
		t.Fatal("grid scroll leaked")
	}
	dispatch(interaction.Input{Cursor: g.Bounds.Min, WheelY: 1, Primary: true})
	_, zoomed := w.spriteEditor().PickerBounds(w.actorLayout())
	if zoomed.Cell <= g.Cell || w.actors.Zoom != 4 {
		t.Fatal("grid zoom", g, zoomed)
	}
	dispatch(interaction.Input{Cursor: g.Bounds.Min, WheelY: -1, Primary: true})
	_, g = w.spriteEditor().PickerBounds(l)
	from := image.Pt(g.Panel.Max.X-3, g.Bounds.Min.Y+2)
	to := l.Bottom.Min.Add(image.Pt(50, 60))
	dispatch(interaction.Input{Cursor: from, Left: interaction.Button{Clicked: true, Down: true}})
	dispatch(interaction.Input{Cursor: to, Left: interaction.Button{Down: true}})
	picker := &w.spriteSource.Picker().Browser
	if !picker.Dragging || picker.PickerRow <= 1 {
		t.Fatal("lost picker drag over project cards", picker.PickerRow)
	}
	dispatch(interaction.Input{Cursor: to})
	if picker.Dragging || w.actorLayout().Panels != l.Panels {
		t.Fatal("picker release leaked to inspector")
	}
	importClick(t, w, l.Panels[0].Header.Min.Add(offset))
	if !w.actorLayout().Panels[0].Body.Empty() {
		t.Fatal("source did not collapse")
	}
	l = w.actorLayout()
	importClick(t, w, l.Panels[1].Header.Min.Add(offset))
	if w.actorLayout().Panels[1].Body.Empty() {
		t.Fatal("expand sprite details")
	}
	l = w.actorLayout()
	grip := w.actorCards(l).grip.Min.Add(image.Pt(10, 2))
	dispatch(interaction.Input{Cursor: grip, Left: interaction.Button{Down: true, Clicked: true}})
	dispatch(interaction.Input{Cursor: grip.Sub(image.Pt(0, 60)), Left: interaction.Button{Down: true}})
	dispatch(interaction.Input{})
	if w.actorLayout().Bottom.Dy() != 168 || w.actorCards(w.actorLayout()).rows != 2 {
		t.Fatal("drag browser", w.actorLayout().Bottom)
	}
	if w.hasProjectEdits() || w.canRestore(false) {
		t.Fatal("navigation recorded an edit")
	}
}

func TestAnimationBrowserReturnsToLongSequence(t *testing.T) {
	w := openGraphicsFixture(t, "gopickuproom")
	w.Layout(1160, 820)
	w.selectTab(shell.SpritesTab)
	e := &w.actors
	for len(e.Library.Animations) < 20 {
		w.animationEditor().EditLibrary("copy")
	}
	sequence := e.SelectedAnimation()
	for len(sequence.Frames) < 20 {
		sequence.Frames = append(sequence.Frames, sequence.Frames[0])
	}
	e.Frame = 19
	click := func(r image.Rectangle) {
		t.Helper()
		if r.Empty() {
			t.Fatal("missing control")
		}
		importClick(t, w, r.Min.Add(w.ContentBounds().Min).Add(r.Size().Div(2)))
	}
	click(ui.ToolButtonBounds(w.actorLayout().List, 1))
	for _, size := range []image.Point{{848, 620}, {1160, 820}} {
		w.selectTab(shell.TilesTab)
		w.Layout(size.X, size.Y)
		w.selectTab(shell.SpritesTab)
		l := w.actorLayout()
		if !animationRowFor(t, l, 19).In(l.Clip) || e.Animation != 19 || e.Frame != 19 {
			t.Fatal("selection lost on return", size, e.Animation, e.Frame)
		}
		if err := w.dispatch(interaction.Input{Cursor: l.Ruler.Min.Add(w.ContentBounds().Min), WheelY: -40}); err != nil {
			t.Fatal(err)
		}
		l = w.actorLayout()
		if !l.Timeline.Block(19).In(l.Timeline.Track) {
			t.Fatal("cannot reach final block")
		}
		click(l.Timeline.Block(18))
		if e.Frame != 18 {
			t.Fatal("wrong frame after scrolling", size, e.Frame)
		}
		click(l.Timeline.Block(19))
	}
}

func TestSpriteHoverReadout(t *testing.T) {
	for _, size := range []image.Point{{1160, 820}, {848, 620}} {
		w := openGraphicsFixture(t, "grimoires")
		w.Layout(size.X, size.Y)
		w.selectTab(shell.SpritesTab)
		l := w.actorLayout()
		e := &w.actors
		sp := e.SelectedSprite()
		e.Fit = false
		sp.OriginX, sp.OriginY = -6, 3
		sp.Parts[0].X = -4
		e.Part = 1
		center, _ := w.actorViewport(l.Canvas, e.Zoom)
		for _, tc := range []struct {
			point image.Point
			want  string
		}{
			{center.Add(image.Pt(2, -11).Mul(e.Zoom)), "Part offset (2, -11)  ·  Sprite origin (0, 0)"},
			{center.Add(image.Pt(6, -3).Mul(e.Zoom)), "Part offset (6, -3)  ·  Sprite origin (0, 0)"},
			{center, "Part offset —  ·  Sprite origin (0, 0)"},
			{l.Canvas.Status.Min, "instructions"},
		} {
			if err := w.dispatch(interaction.Input{Cursor: tc.point.Add(w.ContentBounds().Min)}); err != nil {
				t.Fatal(err)
			}
			if got := w.spriteEditor().CanvasStatus(l.Canvas, "instructions"); got != tc.want {
				t.Fatal(size, tc.point, got)
			}
		}
		importClick(t, w, l.Canvas.Status.Min.Add(w.ContentBounds().Min))
		if e.Part != 1 || e.Field != "" || w.hasProjectEdits() || w.canRestore(false) {
			t.Fatal("readout changed selection, focus or history")
		}
		if sp.OriginX != -6 || sp.OriginY != 3 || sp.Parts[0].X != -4 {
			t.Fatal("viewing legacy sprite changed its anchor")
		}
	}
}

func TestSpriteTilePickerWorkflow(t *testing.T) {
	for _, size := range []image.Point{{1160, 820}, {848, 620}} {
		w := openGraphicsFixture(t, "grimoires")
		w.Layout(size.X, size.Y)
		w.selectTab(shell.SpritesTab)
		e := &w.actors
		offset := w.ContentBounds().Min
		click := func(r image.Rectangle) {
			t.Helper()
			if r.Empty() {
				t.Fatal("empty target")
			}
			importClick(t, w, offset.Add(r.Min).Add(r.Size().Div(2)))
		}
		input := func(in interaction.Input) {
			t.Helper()
			in.Cursor = in.Cursor.Add(offset)
			if err := w.dispatch(in); err != nil {
				t.Fatal(err)
			}
		}
		switchSource := func(action string) {
			t.Helper()
			l := w.actorLayout()
			for i, b := range l.View.Controls {
				if b.Action == action {
					click(l.ControlBounds(i))
					return
				}
			}
			t.Fatal("missing source", action)
		}
		layout := w.actorLayout()
		search, grid := w.spriteEditor().PickerBounds(layout)
		for _, panel := range layout.Panels {
			if !panel.Header.In(layout.Clip) {
				t.Fatal("hidden inspector header", size)
			}
		}
		if grid.Columns != 7 || !grid.Bounds.In(grid.Panel) || grid.Cell <= 24 || !grid.Bounds.In(layout.Clip) {
			t.Fatal("small or clipped pictures", size, grid)
		}
		// The set name must not match a group-name query.
		click(search.Search)
		input(interaction.Input{Text: []rune("Default Tile Set")})
		click(grid.Picture(0).Add(grid.Bounds.Min))
		if w.spriteSource.Active() {
			t.Fatal("group search matched the tile set name")
		}
		click(search.Search)
		input(interaction.Input{Keys: []string{"Escape"}})
		click(search.Search)
		input(interaction.Input{Text: []rune("sOuTh 1")})
		click(search.Set.Trigger())
		click(search.Set.Row(2)) // Broken pillar has no named groups.
		click(grid.Picture(0).Add(grid.Bounds.Min))
		if w.spriteSource.Active() || w.spriteSource.Picker().Filter.Set != 2 {
			t.Fatal("group grid ignored the set")
		}
		click(search.Set.Trigger())
		click(search.Set.Row(1))
		click(grid.Picture(0).Add(grid.Bounds.Min))
		if w.spriteSource.Name() != "South 1" {
			t.Fatal("group name query lost on set change")
		}
		click(search.Set.Trigger())
		input(interaction.Input{Keys: []string{"Escape"}})
		if w.spriteSource.Picker().Filter.Open || !w.spriteSource.Active() {
			t.Fatal("Escape should close the menu without clearing the stamp")
		}
		switchSource("tiles")
		tilePicker := w.spriteSource.Picker()
		row, tiles := w.spriteEditor().PickerBounds(w.actorLayout())
		if w.spriteSource.Groups || tiles != grid || row.Grid != search.Grid || !row.Search.Empty() || tilePicker.Filter.Set != 0 {
			t.Fatal("unexpected tile controls or leaked set selection")
		}
		click(row.Grid)
		click(row.Set.Trigger())
		click(shell.ToolbarDropdown(layout.Toolbar.Bounds, 204, 0).Trigger())
		if tilePicker.Filter.Open || w.palettes.Menu != 0 {
			t.Fatal("set menu click leaked to preview palette")
		}
		click(row.Set.Trigger())
		click(w.actorCards(layout).card(1))
		if tilePicker.Filter.Open || e.Sprite != 0 {
			t.Fatal("outside click reached a project card")
		}
		click(row.Set.Trigger())
		input(interaction.Input{Cursor: row.Set.Row(1).Min, WheelY: -2})
		click(row.Set.Row(1)) // Signal bell, after scrolling past All and Default.
		if tilePicker.Filter.Set != 3 || e.Pattern != 313 || tilePicker.Browser.PickerRow != 0 {
			t.Fatal("wrong initial project slot or menu wheel leaked", e.Pattern)
		}
		click(tiles.Picture(2).Add(tiles.Bounds.Min))
		click(tiles.Picture(6).Add(tiles.Bounds.Min)) // Outside the six-tile set.
		if e.Pattern != 315 || w.hasTextFocus() {
			t.Fatal("set-local thumbnail did not resolve to its project slot", e.Pattern)
		}
		switchSource("groups")
		if w.spriteSource.Name() != "South 1" || w.spriteSource.GroupSearch.Query != "sOuTh 1" || w.spriteSource.Picker().Filter.Set != 1 || w.spriteSource.Picker().Browser.HideGrid {
			t.Fatal("tile navigation changed groups")
		}
		click(search.Set.Trigger())
		click(search.Set.Row(2))
		if w.spriteSource.Active() {
			t.Fatal("a group from another set stayed armed")
		}
		switchSource("tiles")
		if tilePicker.Filter.Set != 3 || !tilePicker.Browser.HideGrid || e.Pattern != 315 {
			t.Fatal("lost tile view")
		}
		click(row.Set.Trigger())
		click(row.Set.Row(0))
		start, end := tiles.Window(tilePicker.Browser.PickerRow, len(w.tiles.Snapshot().Tiles))
		if start > 315 || end <= 315 || tilePicker.Filter.Set != 0 {
			t.Fatal("All tile sets hid the active tile", start, end)
		}
		click(row.Set.Trigger())
		click(row.Set.Row(1))
		input(interaction.Input{Cursor: tiles.Bounds.Min, WheelY: -6})
		click(tiles.Picture(4).Add(tiles.Bounds.Min))
		if e.Pattern != 46 {
			t.Fatal("did not choose slot 46", e.Pattern)
		}
		before := tilePicker.Browser.PickerRow
		input(interaction.Input{Cursor: tiles.Bounds.Min, WheelY: -1})
		if tilePicker.Browser.PickerRow != before+1 {
			t.Fatal("tile scrolling")
		}
		input(interaction.Input{Cursor: tiles.Bounds.Min, WheelY: 1, Primary: true})
		_, larger := w.spriteEditor().PickerBounds(w.actorLayout())
		if larger.Cell <= tiles.Cell || e.Zoom != 4 || e.Pattern != 46 || w.hasProjectEdits() || w.canRestore(false) {
			t.Fatal("tile zoom changed project state or canvas zoom")
		}
		e.Fit = false
		center, _ := w.actorViewport(layout.Canvas, e.Zoom)
		original := slices.Clone(e.SelectedSprite().Parts)
		importClick(t, w, offset.Add(center).Add(image.Pt(16*e.Zoom, 0)))
		want := append(slices.Clone(original), actor.Part{Tile: 46, X: 16})
		if !slices.Equal(e.SelectedSprite().Parts, want) {
			t.Fatal("single tile placement", e.SelectedSprite().Parts)
		}
		w.restore(false)
		if !slices.Equal(e.SelectedSprite().Parts, original) || w.canRestore(false) {
			t.Fatal("undo tile placement")
		}
		w.restore(true)
		if err := w.save(); err != nil {
			t.Fatal(err)
		}
		if err := w.open(w.project.Root); err != nil {
			t.Fatal(err)
		}
		if !slices.Equal(e.Library.Sprites[0].Parts, want) || w.hasProjectEdits() {
			t.Fatal("reopen single tile placement")
		}
	}
}

func TestSpritePickerWithoutProjectSlots(t *testing.T) {
	w := openGraphicsFixture(t, "grimoires")
	w.Layout(848, 620)
	w.selectTab(shell.SpritesTab)
	editor := w.spriteEditor()
	editor.Source.Groups = false
	p := w.tiles.Snapshot().Clone()
	sheet, err := p.StoreSet(tile.TileSet{Name: "Unallocated"}, []tile.Tile{{1}})
	if err != nil {
		t.Fatal(err)
	}
	filter := &editor.Source.Picker().Filter
	filter.Set = sheet.Set
	editor.RefreshSource(p)
	l := w.actorLayout()
	center, _ := w.actorViewport(l.Canvas, w.actors.Zoom)
	editor.Handle(center.Add(image.Pt(16*w.actors.Zoom, 0)), l, true)
	editor.EditLibrary("create")
	if w.actors.Pattern != -1 || w.hasProjectEdits() {
		t.Fatal("an empty picker allowed placement of a hidden tile")
	}
	editor.RefreshSource(w.tiles.Snapshot())
	if filter.Set != 0 || w.actors.Pattern != 0 {
		t.Fatal("removing a set did not restore All tile sets")
	}
}

func TestSpriteFixedBoardControlsAndHistory(t *testing.T) {
	for _, size := range []image.Point{{1160, 820}, {848, 620}} {
		w := openGraphicsFixture(t, "grimoires")
		w.Layout(size.X, size.Y)
		w.selectTab(shell.SpritesTab)
		l := w.actorLayout()
		offset := w.ContentBounds().Min
		e := &w.actors
		click := func(point image.Point) { t.Helper(); importClick(t, w, offset.Add(point)) }
		control := func(action string) image.Rectangle {
			t.Helper()
			for i, c := range l.View.Controls {
				if c.Action == action {
					return l.ControlBounds(i)
				}
			}
			t.Fatal("missing", action)
			return image.Rectangle{}
		}
		if !e.Fit || len(l.View.Sections) != 2 || l.View.Sections[1] != "Sprite details" {
			t.Fatal("not fixed board layout")
		}
		bar := []image.Rectangle{w.historyBounds(false).Sub(offset), w.historyBounds(true).Sub(offset), l.GridButton(), control("snap"), control("move_pose"), control("select_parts")}
		for i, r := range bar {
			if r != l.Toolbar.CenteredButton(i, actorview.SpriteToolbarCount) || r.Size() != ui.IconOnly.Size() {
				t.Fatal("toolbar", size, i, r)
			}
		}
		click(bar[2].Min)
		click(bar[3].Max.Sub(image.Pt(1, 1)))
		click(bar[4].Min)
		click(control("edit").Min)
		if !e.HideGrid || e.Snap || !e.MovePose || e.Fit || e.Zoom != min(8, l.Canvas.Viewport.Dy()/32) {
			t.Fatal("toggle routing", size)
		}
		center, _ := w.actorViewport(l.Canvas, e.Zoom)
		click(l.Canvas.Viewport.Min.Add(image.Pt(l.Canvas.Viewport.Dx()-32, 22)))
		if e.SpritePan.X <= 0 || e.SpritePan.Y >= 0 {
			t.Fatal("overview navigation")
		}
		click(l.Canvas.Viewport.Min.Add(image.Pt(l.Canvas.Viewport.Dx()-13, 12)))
		edge, _ := w.actorViewport(l.Canvas, e.Zoom)
		if edge.Y-128*e.Zoom < l.Canvas.Viewport.Min.Y+80 {
			t.Fatal("overview hides the top-right edge")
		}
		click(control("edit").Min)
		if e.SpritePan != (image.Point{}) || w.hasProjectEdits() || w.canRestore(false) {
			t.Fatal("navigation edited the project")
		}
		part := center.Add(image.Pt(3, 3).Mul(e.Zoom))
		original := slices.Clone(e.SelectedSprite().Parts)
		dispatch := func(at image.Point, down, pressed bool, keys ...string) {
			t.Helper()
			if err := w.dispatch(interaction.Input{Cursor: offset.Add(at), Left: interaction.Button{Down: down, Clicked: pressed}, Keys: keys}); err != nil {
				t.Fatal(err)
			}
		}
		end := part.Add(image.Pt(3, -2).Mul(e.Zoom))
		dispatch(part, true, true)
		dispatch(end, true, false)
		if !e.Dragging || !slices.Equal(original, e.SelectedSprite().Parts) || e.Dirty {
			t.Fatal("drag mutated the draft before release")
		}
		dispatch(end, true, false, "Escape")
		dispatch(end, false, false)
		if e.Dragging || e.Dirty || w.canRestore(false) {
			t.Fatal("cancelled drag committed")
		}
		click(end.Add(image.Pt(12*e.Zoom, 0)))
		if e.Dirty {
			t.Fatal("Move pose stamped on empty space")
		}
		dispatch(part, true, true)
		dispatch(end, true, false)
		dispatch(end, false, false)
		want := slices.Clone(original)
		for i := range want {
			want[i].X += 3
			want[i].Y -= 2
		}
		if !slices.Equal(e.SelectedSprite().Parts, want) {
			t.Fatal("pose did not move together", e.SelectedSprite())
		}
		click(bar[0].Min)
		if !slices.Equal(e.SelectedSprite().Parts, original) || w.canRestore(false) || e.Dirty {
			t.Fatal("move was not one Undo")
		}
		click(bar[1].Min)
		if !slices.Equal(e.SelectedSprite().Parts, want) {
			t.Fatal("pose redo")
		}
		click(control("move_pose").Min)
		click(control("snap").Min)
		dispatch(end, true, true)
		dispatch(end.Add(image.Pt(7*e.Zoom, 0)), false, false)
		want[1].X += 8
		if !slices.Equal(e.SelectedSprite().Parts, want) {
			t.Fatal("part snap changed spacing or moved other parts", e.SelectedSprite())
		}
		if err := w.save(); err != nil {
			t.Fatal(err)
		}
		if err := w.open(w.project.Root); err != nil {
			t.Fatal(err)
		}
		if !slices.Equal(e.Library.Sprites[0].Parts, want) || w.hasProjectEdits() {
			t.Fatal("saved pose did not round trip")
		}
	}
}

func TestSpriteFitRejectsOutsideAndPartialEdits(t *testing.T) {
	for _, size := range []image.Point{{1160, 820}, {848, 620}} {
		w := openGraphicsFixture(t, "grimoires")
		w.Layout(size.X, size.Y)
		w.selectTab(shell.SpritesTab)
		l := w.actorLayout()
		offset := w.ContentBounds().Min
		e := &w.actors
		row, g := w.spriteEditor().PickerBounds(l)
		importClick(t, w, offset.Add(row.Search.Min))
		if err := w.dispatch(interaction.Input{Text: []rune("South 1")}); err != nil {
			t.Fatal(err)
		}
		importClick(t, w, offset.Add(g.Bounds.Min))
		if w.spriteSource.Name() != "South 1" {
			t.Fatal("missing group")
		}
		center := offset.Add(l.Canvas.Viewport.Min).Add(l.Canvas.Viewport.Size().Div(2))
		cell := (l.Canvas.Viewport.Dy() - 40) / 32
		at := func(x, y int) image.Point { return center.Add(image.Pt(x, y).Mul(cell)) }
		importClick(t, w, at(3, -16)) // First cell outside; second inside.
		if e.Dirty || w.canRestore(false) {
			t.Fatal("partial group stamp")
		}
		for i, c := range l.View.Controls {
			if c.Action == "tiles" {
				importClick(t, w, offset.Add(l.ControlBounds(i).Min))
			}
		}
		if err := w.dispatch(interaction.Input{Cursor: at(4, 3), Space: true, Left: interaction.Button{Clicked: true, Down: true}}); err != nil {
			t.Fatal(err)
		}
		if err := w.dispatch(interaction.Input{Cursor: at(5, 3)}); err != nil {
			t.Fatal(err)
		}
		importClick(t, w, at(16, 1))
		if e.Dirty || w.canRestore(false) {
			t.Fatal("outside tile clamped onto board")
		}
		if err := w.dispatch(interaction.Input{Cursor: at(14, 14), Left: interaction.Button{Clicked: true, Down: true}}); err != nil {
			t.Fatal(err)
		}
		if err := w.dispatch(interaction.Input{Cursor: at(15, 15)}); err != nil {
			t.Fatal(err)
		}
		if len(e.SelectedSprite().Parts) != 3 || e.SelectedSprite().Parts[2].X != 120 || e.SelectedSprite().Parts[2].Y != 120 {
			t.Fatal("last cell is not usable")
		}
		w.restore(false)
		for i, c := range l.View.Controls {
			if c.Action == "move_pose" {
				importClick(t, w, offset.Add(l.ControlBounds(i).Min))
			}
		}
		if err := w.dispatch(interaction.Input{Cursor: center, Left: interaction.Button{Clicked: true, Down: true}}); err != nil {
			t.Fatal(err)
		}
		if err := w.dispatch(interaction.Input{Cursor: at(0, -16)}); err != nil {
			t.Fatal(err)
		}
		if e.Dirty || w.canRestore(false) || e.SelectedSprite().Parts[1].Y != 0 {
			t.Fatal("pose moved partially at top edge")
		}
	}
}

func TestSpriteInspectorWheelAndCapture(t *testing.T) {
	for _, size := range []image.Point{{848, 620}, {1160, 820}} {
		w := openGraphicsFixture(t, "gopickuproom")
		w.Layout(size.X, size.Y)
		w.selectTab(shell.SpritesTab)
		e := &w.actors
		e.AnimationMode = true
		a := e.SelectedAnimation()
		for len(a.Frames) < 20 {
			a.Frames = append(a.Frames, a.Frames[0])
		}
		send := func(pt image.Point, in interaction.Input) {
			t.Helper()
			in.Cursor = pt.Add(w.ContentBounds().Min)
			if err := w.dispatch(in); err != nil {
				t.Fatal(err)
			}
		}
		l := w.actorLayout()
		start := l.Panels[0].Header.Min.Y
		for range 100 {
			send(l.Right.Min, interaction.Input{WheelY: -0.01})
		}
		l = w.actorLayout()
		if shift := start - l.Panels[0].Header.Min.Y; shift != 38 {
			t.Fatalf("%v: fractional wheel moved %d pixels", size, shift)
		}
		for _, in := range []interaction.Input{
			{Left: interaction.Button{Down: true}}, {Middle: interaction.Button{Down: true}},
			{Right: interaction.Button{Down: true}}, {Primary: true}, {Shift: true},
		} {
			in.WheelY = -1
			send(l.Clip.Min, in)
			if w.actorLayout().Panels != l.Panels {
				t.Fatalf("%v: wheel leaked during %+v", size, in)
			}
		}

		send(l.Right.Min, interaction.Input{WheelY: -0.5})
		l = w.actorLayout()
		// Transport stays accessible as properties scroll.
		click := func(pt image.Point) { importClick(t, w, pt.Add(w.ContentBounds().Min)) }
		var visible image.Point
		for j, c := range l.View.Controls {
			if c.Action == "play" {
				visible = l.ControlBounds(j).Min
			}
		}
		click(visible)
		if !e.Playing {
			t.Fatal("visible button edge ignored")
		}
		click(visible)

		press := interaction.Input{Left: interaction.Button{Clicked: true, Down: true}}
		held := interaction.Input{Left: interaction.Button{Down: true}}
		grab := l.Bar.Thumb.Min.Add(l.Bar.Thumb.Size().Div(2))
		send(grab, press)
		overBrowser := l.Bottom.Min.Add(image.Pt(3, 3))
		send(overBrowser, held)
		send(overBrowser, interaction.Input{})
		l = w.actorLayout()
		drag := &e.Inspectors[actorview.Animation].Drag
		if drag.Dragging() || l.Bar.Thumb.Max.Y != l.Bar.Track.Max.Y || l.Panels[2].Content.Max.Y > l.Clip.Max.Y || e.Frame != 0 {
			t.Fatal("release over browser", size, l.Bar, e.Frame)
		}
		click(l.Bar.Track.Min)
		if w.actorLayout().Panels[0].Header.Min.Y != start {
			t.Fatal("track click did not restore playback")
		}
		for _, cancel := range []func(){
			func() { send(grab, interaction.Input{Left: held.Left, Keys: []string{"Escape"}}) },
			func() { w.showDialog(shell.CloseDialog); w.Dialog = shell.NoDialog },
			func() { w.selectTab(shell.TilesTab); w.selectTab(shell.SpritesTab) },
			func() { a.Frames = a.Frames[:1]; w.Layout(1160, 1480); w.actorLayout() },
		} {
			send(grab, press)
			if !drag.Dragging() {
				t.Fatal("missed thumb")
			}
			cancel()
			if drag.Dragging() {
				t.Fatal("capture survived cancellation or hidden scrollbar")
			}
			send(grab, interaction.Input{})
		}
		if w.hasProjectEdits() || w.canRestore(false) {
			t.Fatal("navigation created history")
		}
	}
}
