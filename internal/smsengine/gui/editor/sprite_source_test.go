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
	"github.com/marciodojr/mastersystem-design/internal/smsengine/gui/editor/sprites"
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
	if got := sprites.PatternSummary(actor.Sprite{Parts: []actor.Part{{Tile: 1}, {Tile: e.Pattern}}}, p.Tiles); got != "2 parts · 1 pattern · 32 bytes" {
		t.Fatal("double-counted the mapped sprite slot", got)
	}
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
	l = w.actorLayout()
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
	// Only the first cell fits against the right edge.
	pan := e.SpritePan
	e.SpritePan = image.Pt(112, 0).Mul(e.Zoom)
	edgeOrigin, _ := w.actorViewport(l.Canvas, e.Zoom)
	importClick(t, w, edgeOrigin.Add(origin).Add(image.Pt(120*e.Zoom, 0)))
	e.SpritePan = pan
	if !w.spriteSource.Active() || e.EditRevision != before {
		t.Fatal("out-of-bounds stamp should allow retry")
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

func TestSpriteOverwrite(t *testing.T) {
	for _, size := range []image.Point{{848, 620}, {1160, 820}} {
		w := openGraphicsFixture(t, "gopickuproom")
		w.Layout(size.X, size.Y)
		w.selectTab(shell.SpritesTab)
		origin := w.ContentBounds().Min
		e := &w.actors
		l := w.actorLayout()
		control := func(name string) {
			t.Helper()
			l := w.actorLayout()
			for i, c := range l.View.Controls {
				if c.Action == name {
					importClick(t, w, l.ControlBounds(i).Min.Add(origin))
					return
				}
			}
			t.Fatal("missing control", name)
		}
		pick := func(i int) {
			_, g := w.spriteEditor().PickerBounds(w.actorLayout())
			importClick(t, w, origin.Add(g.Bounds.Min).Add(g.Picture(i).Min).Add(image.Pt(3, 3)))
		}
		control("edit")
		center, _ := w.actorViewport(l.Canvas, e.Zoom)
		at := func(x, y int) image.Point { return origin.Add(center).Add(image.Pt(x, y).Mul(e.Zoom)) }
		send := func(in interaction.Input) {
			t.Helper()
			if err := w.dispatch(in); err != nil {
				t.Fatal(err)
			}
		}
		check := func(want ...actor.Part) {
			t.Helper()
			if !slices.Equal(e.SelectedSprite().Parts, want) {
				t.Fatalf("%v: got %v, want %v", size, e.SelectedSprite().Parts, want)
			}
		}
		// Blue gem has a sparkle that shares part of the gem's footprint.
		card := func(i int) { importClick(t, w, origin.Add(w.actorCards(l).card(i).Min).Add(image.Pt(4, 4))) }
		card(2)
		center, _ = w.actorViewport(w.actorLayout().Canvas, e.Zoom)
		gem := actor.Part{Tile: 188}
		sparkle := actor.Part{Tile: 189, X: 6, Y: -4}
		check(gem, sparkle)
		pick(9)
		importClick(t, w, at(2, 2))
		check(gem, sparkle, actor.Part{Tile: 189, X: 8})
		if !e.SelectParts || e.PartMask != 5 {
			t.Fatal("group touched the partially overlapping sparkle")
		}
		w.restore(false)
		control("snap")
		control("tiles")
		pick(1)
		// Clicking inside the gem with Snap off adds a new offset.
		importClick(t, w, at(3, 2))
		check(gem, sparkle, actor.Part{Tile: 1, X: 3, Y: 2})
		w.restore(false)
		importClick(t, w, at(6, -4))
		check(gem, actor.Part{Tile: 1, X: 6, Y: -4})
		w.restore(false)
		control("groups")
		pick(9)
		importClick(t, w, at(2, 2))
		check(gem, sparkle, actor.Part{Tile: 188, X: 2, Y: 2}, actor.Part{Tile: 189, X: 10, Y: 2})
		w.restore(false)
		control("snap")
		card(0)
		old := e.SelectedSprite().Parts[0]
		control("tiles")
		pick(1)
		target := at(3, 4)
		press := interaction.Input{Cursor: target, Left: interaction.Button{Clicked: true, Down: true}}
		send(press)
		check(old)
		send(interaction.Input{Cursor: target, Keys: []string{"Escape"}})
		send(press)
		send(interaction.Input{Cursor: at(11, 4), Left: interaction.Button{Down: true}})
		send(interaction.Input{Cursor: target})
		send(press)
		send(interaction.Input{Cursor: origin})
		check(old)
		if w.hasProjectEdits() || w.canRestore(false) {
			t.Fatal("cancel or drag back painted")
		}
		// A drag from an occupied cell still moves the original tile.
		send(press)
		send(interaction.Input{Cursor: at(11, 4)})
		check(actor.Part{Tile: old.Tile, X: 8})
		w.restore(false)
		importClick(t, w, target)
		replacement := actor.Part{Tile: 1}
		check(replacement)
		rev := e.EditRevision
		importClick(t, w, target)
		if e.EditRevision != rev || e.Part != 0 {
			t.Fatal("repeat created an edit or changed target")
		}
		w.restore(false)
		check(old)
		if w.canRestore(false) || w.hasProjectEdits() {
			t.Fatal("overwrite undo")
		}
		w.restore(true)
		check(replacement)
		// Preserve a neighboring part between the replaced and appended indices.
		importClick(t, w, at(3, 12))
		neighbor := actor.Part{Tile: 1, Y: 8}
		check(replacement, neighbor)
		control("groups")
		pick(9)
		send(press)
		check(replacement, neighbor)
		send(interaction.Input{Cursor: target})
		first, last := actor.Part{Tile: 188}, actor.Part{Tile: 189, X: 8}
		check(first, neighbor, last)
		if e.PartMask != 5 || !e.SelectParts || w.spriteSource.Active() {
			t.Fatal("mixed stamp selection", e.PartMask)
		}
		importClick(t, w, at(20, 4))
		check(first, neighbor, last)
		w.restore(false)
		check(replacement, neighbor)
		w.restore(true)
		check(first, neighbor, last)
		if e.PartMask != 5 {
			t.Fatal("redo mask", e.PartMask)
		}
		// A fully matching stamp still ends placement, without dirtying the project.
		if err := w.save(); err != nil {
			t.Fatal(err)
		}
		pick(9)
		importClick(t, w, target)
		if w.hasProjectEdits() || w.spriteSource.Active() || e.PartMask != 5 {
			t.Fatal("identical stamp")
		}
		if err := w.open(w.project.Root); err != nil {
			t.Fatal(err)
		}
		check(first, neighbor, last)
	}
}
