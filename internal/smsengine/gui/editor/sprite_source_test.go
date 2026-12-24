package editor

import (
	"image"
	"slices"
	"testing"

	"github.com/marciodojr/mastersystem-design/internal/frontend/interaction"
	"github.com/marciodojr/mastersystem-design/internal/frontend/tilepreview"
	"github.com/marciodojr/mastersystem-design/internal/romkit/actor"
	"github.com/marciodojr/mastersystem-design/internal/romkit/tile"
	"github.com/marciodojr/mastersystem-design/internal/smsengine/gui/editor/shell"
)

func TestSpriteSourceBank(t *testing.T) {
	w := openGraphicsFixture(t, "gopickuproom")
	w.selectTab(shell.SpritesTab)
	tool := w.spriteEditor()
	p := w.tiles.Snapshot().Clone()
	p.Tiles = append(p.Tiles, make([]tile.Tile, 256-len(p.Tiles))...)
	p.Tiles = append(p.Tiles, tile.Tile{15, 14, 13, 12}, p.Tiles[1])
	tool.Graphics = func() tile.Project { return p }
	tool.Source.Groups = false
	e := tool.State
	e.Pattern = 256
	before := e.EditRevision
	if tool.TileAvailability() == nil {
		t.Fatal("unencodable pattern available")
	}
	tool.EditLibrary("create")
	if before != e.EditRevision {
		t.Fatal("unencodable pattern created a sprite")
	}
	e.Pattern++
	tool.EditLibrary("create")
	if e.SelectedSprite().Parts[0].Tile != 257 {
		t.Fatal("lost the original project slot")
	}
	if _, err := e.Library.Encode(p.Tiles); err != nil {
		t.Fatal(err)
	}
}

func TestSpriteEditPlacedParts(t *testing.T) {
	w := openGraphicsFixture(t, "gopickuproom")
	w.Layout(848, 620)
	w.selectTab(shell.SpritesTab)
	origin := w.ContentBounds().Min
	l := w.actorLayout()
	_, grid := w.spriteEditor().PickerBounds(l)
	pick := grid.Picture(9).Add(grid.Bounds.Min).Min.Add(origin).Add(image.Pt(4, 4))
	importClick(t, w, pick)
	clickSpriteCommand(t, w, "create")
	e := &w.actors
	parts := func() []actor.Part { return e.SelectedSprite().Parts }
	if e.Fit || !e.SelectParts || e.PartMask != 3 || w.spriteSource.Active() || len(parts()) != 2 {
		t.Fatal("expected two selected parts in Edit", e.Fit, e.SelectParts, e.PartMask, len(parts()))
	}
	center, _ := w.actorViewport(l.Canvas, e.Zoom)
	at := func(x, y int) image.Point { return center.Add(origin).Add(image.Pt(x, y).Mul(e.Zoom)) }
	send := func(input interaction.Input) {
		t.Helper()
		if err := w.dispatch(input); err != nil {
			t.Fatal(err)
		}
	}
	hold := func(p image.Point, toggle bool) {
		send(interaction.Input{Cursor: p, Primary: toggle, Left: interaction.Button{Clicked: true, Down: true}})
	}
	release := func(p image.Point) { send(interaction.Input{Cursor: p}) }
	key := func(k string) { send(interaction.Input{Cursor: at(1, 1), Keys: []string{k}}) }
	before := e.EditRevision
	importClick(t, w, at(0, 8))
	if e.EditRevision != before || e.PartMask != 3 {
		t.Fatal("second click changed the pose")
	}
	importClick(t, w, pick)
	importClick(t, w, at(-8, 0))
	if !w.spriteSource.Active() || e.EditRevision != before {
		t.Fatal("overlap should allow retry")
	}
	importClick(t, w, at(0, 8))
	importClick(t, w, at(0, 8))
	if w.spriteSource.Active() || e.PartMask != 12 || len(parts()) != 4 {
		t.Fatal("stamp", e.PartMask, len(parts()))
	}
	original := slices.Clone(parts())
	before = e.EditRevision
	key("Escape")
	hold(at(-2, -2), false)
	release(at(13, 5))
	if e.PartMask != 3 || e.EditRevision != before {
		t.Fatal("box selection", e.PartMask)
	}
	hold(at(1, 1), false)
	key("Escape")
	release(at(9, 1))
	hold(at(1, 1), false)
	release(pick)
	if e.Dragging || e.EditRevision != before || !slices.Equal(original, parts()) {
		t.Fatal("cancelled drag committed")
	}
	hold(at(1, 1), false)
	release(at(9, 1))
	moved := slices.Clone(original)
	moved[0].X += 8
	moved[1].X += 8
	if !slices.Equal(moved, parts()) {
		t.Fatal("move", parts())
	}
	w.restore(false)
	if !slices.Equal(original, parts()) || e.PartMask != 3 {
		t.Fatal("move undo")
	}
	w.restore(true)
	if !slices.Equal(moved, parts()) || e.PartMask != 3 {
		t.Fatal("move redo")
	}
	hold(at(9, 1), true)
	release(at(9, 1))
	if e.PartMask != 2 {
		t.Fatal("toggle", e.PartMask)
	}
	hold(at(-2, -2), true)
	release(at(21, 14))
	if e.PartMask != 13 {
		t.Fatal("toggle box", e.PartMask)
	}
	key("Delete")
	if len(parts()) != 1 || parts()[0] != moved[1] {
		t.Fatal("delete subset")
	}
	w.restore(false)
	if !slices.Equal(moved, parts()) || e.PartMask != 13 {
		t.Fatal("undo delete")
	}
	hold(at(-2, -2), false)
	release(at(21, 14))
	key("Delete")
	if e.PartMask != 15 || !slices.Equal(moved, parts()) {
		t.Fatal("deleted last part")
	}
	p := w.tiles.Snapshot().Clone()
	p.Catalog.Sheets[0].Groups = nil
	w.spriteEditor().RefreshSource(p)
	if !slices.Equal(moved, parts()) {
		t.Fatal("changed group rearranged pose")
	}
}

func TestSpriteMapPreviewInks(t *testing.T) {
	w := openGraphicsFixture(t, "gopickuproom")
	w.selectTab(shell.SpritesTab)
	g := w.tiles.Snapshot().Clone()
	for i := range g.Tiles[1] {
		g.Tiles[1][i] = byte(i % tile.Colors)
	}
	game := w.spritePalette(g)
	w.actors.PreviewPalette = w.palettes.Catalog.Slots[0]
	if game == w.spritePreviewColors(g) {
		t.Fatal("expected different sprite preview colors")
	}
	_, sprites := w.Map.Room.RasterScene(g, w.actors.Library)
	for i := range tile.Colors {
		// The animated coin starts on Gold coin with no priority scenery.
		got := sprites.RGBAAt(13*8+i%8, 10*8+i/8)
		if i == 0 && got.A != 0 || i != 0 && got != tilepreview.Color(game[i]) {
			t.Fatalf("coin ink %d got %v, game value %d", i, got, game[i])
		}
	}
}
