package tiles

import (
	"image"
	"maps"
	"reflect"
	"testing"

	"github.com/marciodojr/mastersystem-design/internal/frontend/interaction"
	"github.com/marciodojr/mastersystem-design/internal/frontend/ui"
	"github.com/marciodojr/mastersystem-design/internal/romkit/projectassets"
	"github.com/marciodojr/mastersystem-design/internal/romkit/tile"
)

func TestDrawingInspector(t *testing.T) {
	p := tile.NewProject()
	id, err := p.SizeSheet(0, "Study", 32, 24, 0)
	if err != nil {
		t.Fatal(err)
	}
	v, err := NewEmbedded(p, t.TempDir(), nil)
	if err != nil {
		t.Fatal(err)
	}
	defer v.Dispose()
	v.RevealImportedSet(id)
	before := v.CaptureHistory()
	var clip image.Rectangle
	section := func(id string) ui.Expansion { return v.inspectorLayout(clip).section(id) }
	send := func(pt image.Point, input interaction.Input) {
		t.Helper()
		if !pt.In(clip) {
			t.Fatal("unreachable control", pt, clip)
		}
		v.Events = input
		if err := v.UpdateAt(pt.X, pt.Y); err != nil {
			t.Fatal(err)
		}
	}
	click := func(pt image.Point) {
		t.Helper()
		send(pt, interaction.Input{Left: interaction.Button{Clicked: true, Down: true}})
		send(pt, interaction.Input{})
	}
	for _, size := range []image.Point{{1160, 720}, {848, 520}} {
		v.Layout(size.X, size.Y)
		clip = v.layout().inspector.Inset(8)
		colors := section("colors").Content
		plus := colors.Max.Sub(image.Pt(16, 16))
		minus := plus.Sub(image.Pt(96, 0))
		checkSteps := func(button image.Point, start, delta int) {
			t.Helper()
			send(button, interaction.Input{Right: interaction.Button{Clicked: true, Down: true}})
			send(button, interaction.Input{})
			if max(1, v.brushSize) != start {
				t.Fatalf("right-click changed width from %d to %d", start, v.brushSize)
			}
			originalTool := v.tool
			// Include one extra press at the disabled limit.
			for i := 1; i <= tile.Side; i++ {
				want := min(tile.Side, max(1, start+i*delta))
				send(button, interaction.Input{Left: interaction.Button{Clicked: true, Down: true}})
				if v.brushSize != want {
					t.Fatalf("step %+d: got %d px, want %d", delta, v.brushSize, want)
				}
				for frame := 0; frame < 5; frame++ {
					send(button, interaction.Input{Left: interaction.Button{Down: true}})
				}
				send(button, interaction.Input{})
				if v.brushSize != want {
					t.Fatalf("held step %+d: got %d px, want %d", delta, v.brushSize, want)
				}
				for _, tool := range []string{"pencil", "erase", "line"} {
					v.tool = tool
					if got := v.tipBounds(image.Pt(8, 8)).Size(); got != image.Pt(want, want) {
						t.Fatalf("%s tip: got %v, want %d × %d", tool, got, want, want)
					}
				}
				v.tool = originalTool
			}
		}
		checkSteps(plus, 1, 1)
		checkSteps(minus, tile.Side, -1)
		if v.HasUnsavedChanges() || !reflect.DeepEqual(before, v.CaptureHistory()) {
			t.Fatal("size changed history")
		}
		top := clip.Min.Y
		for _, name := range []string{"colors", "tile_colors", "selection", "groups", "preview"} {
			panel := section(name)
			reachable := panel.Header
			if !reachable.In(clip) {
				v.colors.scroll = v.inspectorLayout(clip).limit
				reachable = section(name).Header
				v.colors.scroll = 0
			}
			if panel.Header.Min.Y != top || !reachable.In(clip) {
				t.Fatalf("%s out of order or clipped at %v: %v in %v", name, size, panel, clip)
			}
			expanded := name == "colors" || name == "preview" && size.X == 1160
			if expanded == panel.Body.Empty() {
				t.Fatal("unexpected default", name, size, clip)
			}
			top = panel.Header.Union(panel.Body).Max.Y + ui.PanelButtonGap
		}
	}
	colors := section("colors").Content
	click(colors.Min.Add(image.Pt(3*colors.Dx()/8+5, activeColorsHeight+32+5)))
	if v.selectedColor != 11 {
		t.Fatal("bottom ink row", v.selectedColor)
	}
	click(section("selection").Header.Min.Add(image.Pt(8, 8)))
	v.tool = "select_tiles"
	selected := section("selection").Content
	click(image.Pt(selected.Max.X-10, selected.Min.Y+8))
	if c, _ := v.selectedSlots(nil); c != 32*24 {
		t.Fatal("select all", c)
	}
	v.tool = "pencil"
	v.Deactivate()
	v.Activate()
	if section("selection").Body.Empty() || !section("groups").Body.Empty() {
		t.Fatal("tool or workspace change reset panels")
	}
	click(section("selection").Header.Min.Add(image.Pt(8, 8)))
	v.colors.scroll = v.inspectorLayout(clip).limit
	click(section("preview").Header.Min.Add(image.Pt(8, 8)))
	if section("preview").Body.Empty() {
		t.Fatal("compact preview did not open")
	}
	v.Layout(1160, 720)
	clip = v.layout().inspector.Inset(8)
	if section("preview").Content.Dy() < 192 {
		t.Fatal("preview too small")
	}
	click(section("preview").Header.Min.Add(image.Pt(8, 8)))
	v.Deactivate()
	v.Activate()
	if !section("preview").Body.Empty() || v.HasUnsavedChanges() || !reflect.DeepEqual(before.Project, v.project) {
		t.Fatal("preview preference lost or artwork modified")
	}
}

func TestInspectorHeaderTogglesOncePerPress(t *testing.T) {
	for _, section := range []string{"preview", "colors", "tile_colors", "selection", "groups"} {
		t.Run(section, func(t *testing.T) { checkInspectorHeader(t, section) })
	}
}

func checkInspectorHeader(t *testing.T, section string) {
	for _, size := range []image.Point{{1160, 720}, {848, 520}} {
		p := tile.NewProject()
		id, err := p.SizeSheet(0, "Study", 32, 24, 0)
		if err != nil {
			t.Fatal(err)
		}
		sparse := section == "selection"
		mixed := section == "tile_colors" || sparse
		if mixed {
			p, err = p.WithSheetPalette(id, []int{2}, 1)
			if err != nil {
				t.Fatal(err)
			}
		}
		v, err := NewEmbedded(p, t.TempDir(), nil)
		if err != nil {
			t.Fatal(err)
		}
		defer v.Dispose()
		selection := image.Rect(8, 8, 16, 16)
		if mixed {
			catalog := projectassets.NewPalettes(p.Palette)
			catalog.Slots[1], err = catalog.Add("Meadow", [tile.Colors]byte{2: 12})
			if err != nil {
				t.Fatal(err)
			}
			v.SetPalettes(catalog)
			selection = image.Rect(0, 0, 24, 8)
		}
		v.RevealImportedSet(id)
		v.Layout(size.X, size.Y)
		v.SetSpritePreview(!mixed)
		if mixed {
			v.tool = "select_tiles"
		}
		v.selectedColor = 3
		v.secondary = 5
		v.brushSize = 2
		wantCount := 3
		if sparse {
			// Ctrl-click the first and third tiles, leaving the middle unselected.
			v.Events = interaction.Input{Primary: true}
			for _, cell := range []int{0, 2} {
				v.locateCell(cell)
				v.startStroke(image.Pt(cell*tile.Side+1, 1), false)
				v.gesture.Release()
			}
			v.Events = interaction.Input{}
			wantCount = 2
			if len(v.art.mask) == 0 {
				t.Fatal("expected a disconnected tile selection")
			}
		} else {
			v.art.selection = selection
			v.art.step = tile.Side
		}
		wantMask := maps.Clone(v.art.mask)
		active := v.sheet.active
		before := v.CaptureHistory()
		rev := v.EditRevision()
		clip := v.layout().inspector.Inset(8)
		panel := func() inspectorLayout { return v.inspectorLayout(clip) }
		send := func(pt image.Point, in interaction.Input) {
			v.Events = in
			if err := v.UpdateAt(pt.X, pt.Y); err != nil {
				t.Fatal(err)
			}
		}
		if section == "preview" || section == "groups" || mixed {
			send(clip.Min.Add(image.Pt(3, 3)), interaction.Input{WheelY: -20})
		}
		for i := 0; i < 6; i++ {
			sec := panel().section(section)
			if !sec.Header.In(clip) {
				t.Fatal("header clipped", size, sec.Header, clip)
			}
			pos := sec.Header.Min.Add(image.Pt(12, 12))
			if section == "colors" && sec.Body.Empty() {
				pos.X = sec.Header.Max.X - 20
			}
			send(pos, interaction.Input{Left: interaction.Button{Clicked: true, Down: true}})
			if panel().section(section).Body.Empty() == sec.Body.Empty() {
				t.Fatalf("%v press %d did not toggle header immediately", size, i+1)
			}
			send(pos, interaction.Input{Left: interaction.Button{Down: true}})
			send(pos, interaction.Input{})
			if !maps.Equal(v.art.mask, wantMask) || v.art.selection != selection || v.sheet.active != active {
				t.Fatalf("%v press %d changed selection or active tile", size, i+1)
			}
			if mixed {
				count, mask := v.selectedSlots(nil)
				if count != wantCount || mask != 3 {
					t.Fatalf("mixed selection changed: count %d, mask %d", count, mask)
				}
				if sparse && v.selectionLabel(count, mask) != "2 tiles · Mixed" {
					t.Fatal("disconnected selection should show its tile count and mixed slots")
				}
				if v.colors.choices.open || v.sheet.pending != nil || v.colors.overlay {
					t.Fatal("header changed palette controls", size)
				}
			}
			next := panel().section(section)
			if next.Body.Empty() == sec.Body.Empty() || !next.Header.In(clip) {
				t.Fatal("toggle", size, sec, next)
			}
			if !next.Body.Empty() {
				visible := next.Content
				if section == "groups" {
					// The thumbnail grid can extend below the viewport. Opening
					// must reveal the selected preview, actions and search row.
					visible.Max.Y = visible.Min.Y + groupHeader
					if v.selectedRegion() != image.Rect(1, 1, 2, 2) {
						t.Fatal("Groups lost the selected tile", size)
					}
				}
				if section == "tile_colors" && !visible.In(clip) {
					// Both palettes must fit when opened. The extra selection
					// controls below them are reachable by scrolling.
					visible.Max.Y -= slotCaptionHeight + 36
					at := clip.Min.Add(image.Pt(30, 80))
					send(at, interaction.Input{WheelY: -2})
					if panel().section(section).Content.Max.Y > clip.Max.Y {
						t.Fatal("cannot reach slot controls", size)
					}
					send(at, interaction.Input{WheelY: 2})
				}
				if !visible.In(clip) {
					t.Fatal("scroll needed", size, next, clip)
				}
			}
		}
		if !reflect.DeepEqual(before, v.CaptureHistory()) || v.EditRevision() != rev || v.HasUnsavedChanges() {
			t.Fatal("Header changed project history", size)
		}
		if v.spritePreview() != !mixed || v.selectedColor != 3 || v.secondary != 5 || v.brushSize != 2 || v.art.selection != selection || v.art.step != 8 {
			t.Fatal("Header changed drawing settings or selection", size)
		}
	}
}

func TestInspectorScroll(t *testing.T) {
	for _, size := range []image.Point{{1160, 720}, {848, 520}} {
		t.Run(size.String(), func(t *testing.T) {
			v := newTwoBankSwatchView(t, size)
			before, revision, zoom := v.CaptureHistory(), v.EditRevision(), v.layout().pixelSize
			clip := v.layout().inspector.Inset(8)
			layout := func() inspectorLayout { return v.inspectorLayout(clip) }
			send := func(p image.Point, wheel float64, click bool) {
				t.Helper()
				v.Events = interaction.Input{WheelY: wheel, Left: interaction.Button{Clicked: click, Down: click}}
				if err := v.UpdateAt(p.X, p.Y); err != nil {
					t.Fatal(err)
				}
			}
			pointer := clip.Min.Add(image.Pt(20, 60))
			if !layout().section("tile_colors").Header.In(clip) {
				send(pointer, -2, false)
			}
			send(layout().section("tile_colors").Header.Min.Add(image.Pt(20, 12)), 0, true)
			send(pointer, 20, false)
			const step = 38
			limit := layout().limit
			if layout().section("tile_colors").Body.Empty() || limit < step || v.colors.scroll != 0 {
				t.Fatalf("expected overflow at top after expanding Tile colors, scroll=%d limit=%d", v.colors.scroll, limit)
			}
			for i := 1; i <= limit/step+2; i++ {
				send(pointer, -1, false)
				if want := min(step*i, limit); v.colors.scroll != want {
					t.Fatalf("wheel step %d: scroll=%d, want %d", i, v.colors.scroll, want)
				}
			}
			send(pointer, 0, false)
			if v.colors.scroll != limit {
				t.Fatal("scroll moved after wheel stopped")
			}
			send(pointer, 1, false)
			if v.colors.scroll != limit-step {
				t.Fatal("first reverse step did not leave the bottom")
			}
			send(pointer, 20, false)
			send(pointer, -0.5, false)
			// Hit the same header on opposite sides of the viewport edge.
			clipped := clip.Min.Add(image.Pt(20, -2))
			visible := clipped.Add(image.Pt(0, 5))
			header := layout().section("colors").Header
			if v.colors.scroll != step/2 || !clipped.In(header) || !visible.In(header) {
				t.Fatalf("expected Painting header %v across clip %v after half step", header, clip)
			}
			send(clipped, 0, true)
			if layout().section("colors").Body.Empty() {
				t.Fatal("clipped header accepted click")
			}
			send(pointer, 0, false)
			send(visible, 0, true)
			if !layout().section("colors").Body.Empty() || v.colors.scroll > layout().limit {
				t.Fatal("visible header did not collapse and clamp scroll")
			}
			if v.layout().pixelSize != zoom || v.EditRevision() != revision || v.HasUnsavedChanges() || !reflect.DeepEqual(before, v.CaptureHistory()) {
				t.Fatal("inspector interaction changed canvas zoom or project state")
			}
		})
	}
}

func enableInspectorTransforms(t *testing.T) {
	t.Helper()
	if generatedTileTransforms.Visible {
		t.Fatal("transform panel should be hidden by default")
	}
	generatedTileTransforms.Visible = true
	t.Cleanup(func() { generatedTileTransforms.Visible = false })
}

func openInspectorTransform(t *testing.T, v *View, index int, id string) (press func(), checkHint func(string)) {
	t.Helper()
	clip := v.layout().inspector.Inset(8)
	panel := func(id string) ui.Expansion { return v.inspectorLayout(clip).section(id) }
	click := func(p image.Point) {
		t.Helper()
		for _, left := range []interaction.Button{{Clicked: true, Down: true}, {Down: true}, {}} {
			v.Events = interaction.Input{Left: left}
			if err := v.UpdateAt(p.X, p.Y); err != nil {
				t.Fatal(err)
			}
		}
	}
	click(panel("colors").Header.Min.Add(image.Pt(14, 12)))
	click(panel("selection").Header.Min.Add(image.Pt(14, 12)))
	body := panel("selection").Content
	target := body.Min.Add(image.Pt((2*index+1)*body.Dx()/8, 146))
	action := generatedTileTransforms.Controls[index]
	command := tileModeEditor.commandID(id)
	if action.command != command || action.icon != id {
		t.Fatalf("transform %d: got command %q and icon %q", index, action.command, action.icon)
	}
	hint := func(want string) {
		t.Helper()
		if got := v.toolbarHint(action, v.layout()); got != interaction.Shortcut(action.command).Hint(want) {
			t.Fatalf("got %q, want %q", got, want)
		}
	}

	return func() { click(target) }, hint
}

func TestOptionalInspectorFlips(t *testing.T) {
	enableInspectorTransforms(t)
	cases := []struct {
		id, direction string
		transform     tile.Transform
		columns, rows int
		pattern       tile.Tile
		start, end    image.Point
	}{
		{
			id: "flip_horizontal", direction: "horizontally", transform: tile.FlipHorizontal,
			columns: 3, rows: 1, pattern: tile.Tile{2: 1, 22: 3, 63: 2},
			start: image.Pt(5, 1), end: image.Pt(12, 3),
		},
		{
			id: "flip_vertical", direction: "vertically", transform: tile.FlipVertical,
			columns: 1, rows: 3, pattern: tile.Tile{16: 1, 50: 3, 63: 2},
			start: image.Pt(1, 5), end: image.Pt(3, 12),
		},
	}
	for index, tc := range cases {
		for _, size := range []image.Point{{1160, 720}, {848, 520}} {
			t.Run(tc.id+"/"+size.String(), func(t *testing.T) {
				v := newMirroredSheetView(t)
				sheet := &v.project.Catalog.Sheets[0]
				sheet.Columns, sheet.Rows = tc.columns, tc.rows
				sheet.Cells[1].Transform = tc.transform
				v.project.Tiles[0] = tc.pattern
				v.reloadSheet()
				v.Layout(size.X, size.Y)
				v.tool = "select"
				flip, hint := openInspectorTransform(t, v, index, tc.id)
				hint("Flip entire tile set " + tc.direction)
				v.startStroke(tc.start, false)
				v.dragStroke(tc.end)
				v.gesture.Release()
				hint("Flip selection " + tc.direction)
				before, rev := [3]tile.Tile(v.sheet.pixels), v.EditRevision()
				v.execute(tileModeEditor.commandID(tc.id), v.layout())
				want := [3]tile.Tile(v.sheet.pixels)
				if want == before || v.EditRevision() != rev+1 {
					t.Fatal("toolbar did not mirror across the seam")
				}
				flip()
				if [3]tile.Tile(v.sheet.pixels) != before || v.EditRevision() != rev+2 {
					t.Fatal("one inspector press should reverse the toolbar flip exactly once")
				}
				flip()
				if [3]tile.Tile(v.sheet.pixels) != want || v.EditRevision() != rev+3 {
					t.Fatal("inspector and toolbar results differ")
				}
				v.art.mask = map[image.Point]bool{tc.start: true, tc.end: true}
				hint("Flip " + tc.direction + " · Select a rectangle without gaps")
				flip()
				if [3]tile.Tile(v.sheet.pixels) != want || v.EditRevision() != rev+3 {
					t.Fatal("inspector flipped a selection with gaps")
				}
			})
		}
	}
}

func TestOptionalInspectorRotations(t *testing.T) {
	enableInspectorTransforms(t)
	for index, direction := range []string{"left", "right"} {
		id := "rotate_" + direction
		for _, size := range []image.Point{{1160, 720}, {848, 520}} {
			t.Run(id+"/"+size.String(), func(t *testing.T) {
				v := newMirroredSheetView(t)
				v.project.Tiles[0] = tile.Tile{1: 2, 14: 3, 40: 5}
				v.reloadSheet()
				v.Layout(size.X, size.Y)
				v.tool = "select"
				rotate, hint := openInspectorTransform(t, v, index+2, id)
				before, rev := [3]tile.Tile(v.sheet.pixels), v.EditRevision()
				reject := func() {
					t.Helper()
					hint("Rotate " + direction + " · Select a square without gaps")
					rotate()
					if [3]tile.Tile(v.sheet.pixels) != before || v.EditRevision() != rev {
						t.Fatal("invalid rotation changed the drawing")
					}
				}
				reject()
				v.startStroke(image.Pt(8, 0), false)
				v.dragStroke(image.Pt(15, 7))
				v.gesture.Release()
				v.art.mask = map[image.Point]bool{{8, 0}: true, {15, 7}: true}
				reject()
				v.art.mask = nil
				hint("Rotate selection 90° " + direction)
				v.execute(tileModeEditor.commandID(id), v.layout())
				want := [3]tile.Tile(v.sheet.pixels)
				if want == before || want[0] != before[0] || want[2] != before[2] || v.EditRevision() != rev+1 {
					t.Fatal("toolbar should rotate only the mirrored occurrence")
				}
				for turn := 1; turn <= 4; turn++ {
					rotate()
					if v.EditRevision() != rev+1+uint64(turn) {
						t.Fatalf("inspector turn %d must commit exactly once", turn)
					}
					if turn == 3 && [3]tile.Tile(v.sheet.pixels) != before {
						t.Fatal("four quarter-turns did not restore the drawing")
					}
				}
				if [3]tile.Tile(v.sheet.pixels) != want {
					t.Fatal("inspector and toolbar rotations differ")
				}
			})
		}
	}
}
