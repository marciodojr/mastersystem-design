package maps

import (
	"errors"
	"fmt"
	"image"
	"strings"
	"testing"

	"github.com/marciodojr/mastersystem-design/internal/romkit/tile"
	"github.com/marciodojr/mastersystem-design/internal/romkit/tilemap"
)

func TestBrushPaintTargetPreservesOtherLayer(t *testing.T) {
	p := tile.NewProject()
	if _, err := p.SizeSheet(0, "Arch", 2, 1, 1); err != nil {
		t.Fatal(err)
	}
	for _, target := range Inspector.PaintTargets {
		t.Run(target.Label, func(t *testing.T) {
			w := pickerTestEditor(p, image.Pt(848, 620))
			r := &w.Room
			r.useGroup(0)
			r.Transform = tilemap.FlipHorizontal
			old := tilemap.Cell{Priority: true}
			for x := range 2 {
				r.Visual[0][x] = old
				r.Scenery[0][x] = &old
			}
			l := w.Layout()
			choose := func(scenery bool) {
				t.Helper()
				for i, c := range Inspector.PaintTargets {
					if (c.Tool == PaintScenery) == scenery {
						w.updateInspectorControls(l.PaintTarget(i).Min, true, true, l)
						return
					}
				}
				t.Fatal("missing layer button")
			}
			scenery := target.Tool == PaintScenery
			choose(!scenery)
			choose(scenery)
			choose(scenery)
			if r.Tool != target.Tool || r.paintSceneryMode != scenery || r.Dirty || r.History.Len(false) != 0 || r.Transform != tilemap.FlipHorizontal {
				t.Fatal("choosing a layer changed the brush or history")
			}
			w.beginPlacement(image.Point{})
			r.Placement.Release()
			for x := range 2 {
				painted, other := r.Visual[0][x], *r.Scenery[0][x]
				if scenery {
					painted, other = other, painted
				}
				if painted.Palette != 1 || painted.Priority || other != old {
					t.Fatalf("column %d: painted %+v, other %+v", x, painted, other)
				}
			}
			if r.History.Len(false) != 1 {
				t.Fatal("expected one group edit")
			}
		})
	}
}

func TestSceneryConflictPreservesBrushForRetry(t *testing.T) {
	p := tile.NewProject()
	if _, err := p.SizeSheet(0, "Stone", 1, 1, 1); err != nil {
		t.Fatal(err)
	}
	w := pickerTestEditor(p, image.Pt(848, 620))
	r := &w.Room
	r.useGroup(0)
	r.Tool = PaintScenery
	var warning error
	w.Warn = func(err error) { warning = err }
	w.CommitBrush = func(tile.Project) error { return fmt.Errorf("cell (3, 3): %w", tilemap.ErrPaletteConflict) }
	at := image.Pt(3, 3)
	w.beginPlacement(at)
	r.Placement.Release()
	if !errors.Is(warning, tilemap.ErrPaletteConflict) || !strings.HasPrefix(warning.Error(), "Palette conflict. Try another slot.") || !strings.Contains(warning.Error(), "(3, 3)") {
		t.Fatal(warning)
	}
	if r.Dirty || r.History.Len(false) != 0 || r.Scenery[3][3] != nil || r.groupIndex() != 0 {
		t.Fatal("failed stamp changed room or brush")
	}
	l := w.Layout()
	r.placementMenu = true
	w.choosePlacementColors(l, l.PlacementColors().Row(1).Min, true)
	w.CommitBrush = nil
	w.beginPlacement(at)
	r.Placement.Release()
	if c := r.Scenery[3][3]; c == nil || c.Palette != 0 || r.History.Len(false) != 1 {
		t.Fatal("retry should commit one slot 0 stamp")
	}
}

func TestPlacementColorsOnlyAffectFutureStamps(t *testing.T) {
	p := tile.NewProject()
	id, err := p.SizeSheet(0, "Mixed", 2, 1, 1)
	if err != nil {
		t.Fatal(err)
	}
	sheet, _ := p.SheetFor(id)
	sheet.Cells[1].Palette = 0
	w := pickerTestEditor(p, image.Pt(848, 620))
	r := &w.Room
	r.useGroup(0)
	l := w.Layout()
	click := func(box image.Rectangle) { w.updateInspectorControls(box.Min, true, true, l) }
	for i := range 3 {
		if i < 2 {
			click(l.PlacementColors().Trigger())
			click(l.PlacementColors().Row(i + 1))
		} else {
			click(brushTransformButton(t, l, tile.Identity))
		}
		r.Visual[i][0].Priority = true
		w.beginPlacement(image.Pt(0, i))
		r.Placement.Release()
	}
	for y, want := range [][2]byte{{0, 0}, {1, 1}, {1, 0}} {
		if got := [2]byte{r.Visual[y][0].Palette, r.Visual[y][1].Palette}; got != want {
			t.Errorf("row %d: got %v, want %v", y, got, want)
		}
	}
	if r.History.Len(false) != 3 || r.brushPalette() != nil || sheet.Cells[0].Palette != 1 || sheet.Cells[1].Palette != 0 {
		t.Fatal("placement colors changed history, reset or source artwork")
	}
}

func TestCenteredPlacementOrigin(t *testing.T) {
	var r Room
	r.Panel.Viewport = image.Rect(50, 20, 220, 170)
	for _, zoom := range []int{1, 4, 8} {
		r.Zoom = zoom
		r.SetOffset(image.Pt(13, 17))
		cell := r.CellSize()
		for _, tc := range []struct {
			size         image.Point
			transform    tile.Transform
			offset, want image.Point
		}{
			{image.Pt(1, 1), tile.Identity, image.Pt(cell-1, cell-1), image.Pt(0, 0)},
			{image.Pt(3, 3), tile.Identity, image.Pt(cell, cell), image.Pt(0, 0)},
			{image.Pt(2, 2), tile.Identity, image.Pt(cell/2-1, cell/2-1), image.Pt(-1, -1)},
			{image.Pt(2, 2), tile.Identity, image.Pt(cell/2, cell/2), image.Pt(0, 0)},
			{image.Pt(2, 3), tile.Rotate90, image.Pt(2*cell, cell), image.Pt(1, 0)},
			{image.Pt(32, 24), tile.Identity, image.Pt(cell, cell), image.Pt(0, 0)},
		} {
			r.group.region = image.Rectangle{Max: tc.size}
			r.Transform = tc.transform
			if got := r.placementOrigin(r.ContentOrigin().Add(tc.offset)); got != tc.want {
				t.Errorf("zoom %d, %+v: got %v", zoom, tc, got)
			}
		}
	}
}

func TestBrushAttributesRequireSelectedGroup(t *testing.T) {
	p := tile.NewProject()
	id, err := p.SizeSheet(0, "Pillar", 2, 2, 0)
	if err != nil {
		t.Fatal(err)
	}
	p, err = p.PaintSheet(id, []tile.Tile{{1}, {2}, {3}, {4}}, nil, 0)
	if err != nil {
		t.Fatal(err)
	}
	w := pickerTestEditor(p, image.Pt(848, 620))
	r := &w.Room
	l := w.Layout()
	click := func(b image.Rectangle) { w.updateInspectorControls(b.Min, true, true, l) }
	click(l.PriorityButton(1))
	if r.Priority {
		t.Fatal("disabled priority affected the next brush")
	}
	for i := range Inspector.BrushControls {
		click(l.TransformButton(i))
		if r.Transform != tile.Identity {
			t.Fatalf("disabled transform %d changed the brush", i)
		}
	}
	r.useGroup(0)
	for i := range 2 {
		click(l.PriorityButton(1 - i))
		w.beginPlacement(image.Pt(2*i, 0))
		r.Placement.Release()
	}
	if r.History.Len(false) != 2 {
		t.Fatal("expected one edit per stamp")
	}
	for y := range 2 {
		for x := range 4 {
			if r.Visual[y][x].Priority != (x < 2) {
				t.Fatalf("priority at (%d,%d) = %v", x, y, r.Visual[y][x].Priority)
			}
		}
	}
}

// Identity denotes the Reset button.
func brushTransformButton(t *testing.T, l Layout, transform tile.Transform) image.Rectangle {
	t.Helper()
	for i, c := range Inspector.BrushControls {
		if c.Action == len(RoomTransforms) {
			if transform == tile.Identity {
				return l.TransformButton(i)
			}
		} else if RoomTransforms[c.Action] == transform {
			return l.TransformButton(i)
		}
	}
	t.Fatalf("missing transform button for %q", transform)
	return image.Rectangle{}
}

func TestBrushFlipPlacement(t *testing.T) {
	p := tile.NewProject()
	id, err := p.SizeSheet(0, "Corners", 2, 2, 0)
	if err != nil {
		t.Fatal(err)
	}
	pixels := []tile.Tile{{1}, {2}, {3}, {4}}
	p, err = p.PaintSheet(id, pixels, nil, 0)
	if err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct {
		flip   tile.Transform
		order  [4]byte
		corner int
	}{
		{tile.FlipHorizontal, [4]byte{2, 1, 4, 3}, tile.Side - 1},
		{tile.FlipVertical, [4]byte{3, 4, 1, 2}, tile.Side * (tile.Side - 1)},
	} {
		t.Run(string(tc.flip), func(t *testing.T) {
			w := pickerTestEditor(p, image.Pt(848, 620))
			var placed tile.Project
			w.CommitBrush = func(draft tile.Project) error { placed = draft; return nil }
			r := &w.Room
			r.useGroup(0)
			l := w.Layout()
			button := brushTransformButton(t, l, tc.flip)
			for _, want := range []tile.Transform{tc.flip, tile.Identity, tc.flip} {
				w.updateInspectorControls(button.Min, true, true, l)
				if r.Transform != want || r.Dirty || r.History.Len(false) != 0 {
					t.Fatal("unexpected brush state", r.Transform)
				}
			}
			w.beginPlacement(image.Pt(3, 3))
			r.Placement.Release()
			for i, ink := range tc.order {
				c := r.Visual[3+i/2][3+i%2]
				if c.Tile < 0 || c.Tile >= len(placed.Tiles) {
					t.Fatalf("missing pattern for cell %d", i)
				}
				var want tile.Tile
				want[tc.corner] = ink
				if got := c.Transform.Apply(placed.Tiles[c.Tile]); got != want {
					t.Fatalf("wrong artwork in cell %d: %v", i, got)
				}
			}
			r.RestoreHistory(false)
			if r.History.Len(false) != 0 || r.History.Len(true) != 1 {
				t.Fatal("flip must not add an undo step")
			}
		})
	}
}

func TestBrushQuarterTurnAtTopEdge(t *testing.T) {
	p := tile.NewProject()
	id, err := p.SizeSheet(0, "Signs", 2, 1, 1)
	if err != nil {
		t.Fatal(err)
	}
	p, err = p.PaintSheet(id, []tile.Tile{{1}, {2}}, nil, 1)
	if err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct {
		turn   tile.Transform
		order  [2]byte
		corner int
	}{
		{tile.Rotate270, [2]byte{2, 1}, tile.Side * (tile.Side - 1)},
		{tile.Rotate90, [2]byte{1, 2}, tile.Side - 1},
	} {
		t.Run(string(tc.turn), func(t *testing.T) {
			w := pickerTestEditor(p, image.Pt(848, 620))
			r := &w.Room
			r.useGroup(0)
			var placed tile.Project
			w.CommitBrush = func(draft tile.Project) error { placed = draft; return nil }
			l := w.Layout()
			w.updateInspectorControls(brushTransformButton(t, l, tc.turn).Min, true, true, l)
			if r.groupSize() != image.Pt(1, 2) || r.Transform != tc.turn || r.Dirty {
				t.Fatal("expected a vertical preview on a clean room")
			}
			cursor := r.ContentOrigin().Add(image.Pt(3*r.CellSize(), 0))
			w.beginPlacement(r.placementOrigin(cursor))
			if r.Placement.Active() || r.Dirty || r.History.Len(false) != 0 {
				t.Fatal("partial group at top edge was accepted")
			}
			cursor.Y += r.CellSize()
			w.beginPlacement(r.placementOrigin(cursor))
			r.Placement.Release()
			for y, ink := range tc.order {
				c := r.Visual[y][3]
				var want tile.Tile
				want[tc.corner] = ink
				if c.Tile >= len(placed.Tiles) || c.Transform.Apply(placed.Tiles[c.Tile]) != want || c.Palette != 1 {
					t.Fatalf("incorrect rotated cell at row %d: %+v", y, c)
				}
			}
			if r.History.Len(false) != 1 {
				t.Fatal("expected one edit for the valid placement")
			}
		})
	}
}

func TestBrushResetPreservesPlacementSettings(t *testing.T) {
	p := tile.NewProject()
	if _, err := p.SizeSheet(0, "Signs", 2, 1, 1); err != nil {
		t.Fatal(err)
	}
	w := pickerTestEditor(p, image.Pt(848, 620))
	r := &w.Room
	r.useGroup(0)
	l := w.Layout()
	click := func(box image.Rectangle) { w.updateInspectorControls(box.Min, true, true, l) }
	r.Tool = PaintScenery
	r.Priority = true
	r.skipBlanks = true
	click(l.PlacementColors().Trigger())
	click(l.PlacementColors().Row(1))
	click(brushTransformButton(t, l, tile.FlipHorizontal))
	click(brushTransformButton(t, l, tile.Rotate90))
	if r.groupSize() != image.Pt(1, 2) || r.brushPalette() == nil || r.paletteChoice() != 0 {
		t.Fatal("expected transformed brush with slot override")
	}
	for range 2 {
		click(brushTransformButton(t, l, tile.Identity))
		if r.Transform != tile.Identity || r.brushPalette() != nil || r.paletteChoice() != 1 || r.groupIndex() != 0 {
			t.Fatal("reset did not restore source orientation and colors")
		}
		if r.Tool != PaintScenery || !r.Priority || !r.skipBlanks || r.Dirty || r.History.Len(false) != 0 {
			t.Fatal("reset changed placement settings or project history")
		}
	}
	click(l.PlacementColors().Trigger())
	click(l.PlacementColors().Row(1))
	if !w.SetPanelSelection("active_group", 0) || r.brushPalette() != nil {
		t.Fatal("reselecting via the panel left the override active")
	}
	if w.SetPanelSelection("active_group", 0) {
		t.Fatal("reselecting an unchanged brush should be a no-op")
	}
}
