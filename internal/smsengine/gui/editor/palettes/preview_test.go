package palettes

import (
	"bytes"
	"fmt"
	"image"
	"reflect"
	"testing"

	"github.com/marciodojr/mastersystem-design/internal/frontend/interaction"
	"github.com/marciodojr/mastersystem-design/internal/frontend/tilepreview"
	"github.com/marciodojr/mastersystem-design/internal/romkit/actor"
	"github.com/marciodojr/mastersystem-design/internal/romkit/tile"
	"github.com/marciodojr/mastersystem-design/internal/smsengine/gui/editor/project"
)

func TestPreviewDefaults(t *testing.T) {
	palettes := project.StarterPalettes()
	fern, ember := palettes.Assets[0].Colors, palettes.Assets[1].Colors
	g := tile.NewProject()
	before := g.Clone()
	a, b := tilePicture(g, 0, 0, fern), tilePicture(g, 0, 0, ember)
	if a.Rect.Size() != image.Pt(8, 8) || a.RGBAAt(0, 0) != tilepreview.Color(fern[0]) || bytes.Equal(a.Pix, b.Pix) {
		t.Fatal("default tile must show ink zero and change with the palette")
	}
	a, b = spritePicture(g, actor.Sprite{}, fern), spritePicture(g, actor.Sprite{}, ember)
	if a.RGBAAt(0, 0).A != 0 || a.RGBAAt(10, 4).A != 255 || bytes.Equal(a.Pix, b.Pix) {
		t.Fatal("default sprite must have a transparent background and change with the palette")
	}
	if !reflect.DeepEqual(before, g) {
		t.Fatal("preview added artwork to a new project")
	}
}

func TestPreviewProjectPictures(t *testing.T) {
	g := tile.NewProject()
	g.Tiles[0][0] = 5
	g.EnsureCatalog()
	// A stored pattern at two orientations and an empty padding cell.
	g.Catalog.Sheets = []tile.Sheet{{
		Set: 1, Columns: 3, Rows: 1, Padding: 1,
		Stored: []tile.StoredPattern{{ID: 2, Pixels: tile.Tile{4}}},
		Cells:  []tile.SheetCell{{TileID: 2}, {TileID: 2, Palette: 1, Transform: tile.FlipHorizontal}},
	}}
	before := g.Clone()
	colors := [tile.Colors]byte{0: 63, 4: 7, 5: 38}
	sheet := tilePicture(g, 1, 0, colors)
	if sheet.RGBAAt(0, 0) != tilepreview.Color(7) || sheet.RGBAAt(15, 0) != tilepreview.Color(7) ||
		sheet.RGBAAt(8, 0) != tilepreview.Color(63) || sheet.RGBAAt(16, 0).A != 0 {
		t.Fatal("whole sheet lost orientation, palette override or padding")
	}
	colors[4] = 48
	cell := tilePicture(g, 1, 2, colors)
	if cell.Rect.Dx() != 8 || cell.RGBAAt(7, 0) != tilepreview.Color(48) {
		t.Fatal("inspected tile did not follow the displayed occurrence and edited ink")
	}

	sprite := actor.Sprite{OriginX: 4, OriginY: -2, Parts: []actor.Part{{X: -3, Y: 4}, {X: 5, Y: -4}}}
	img := spritePicture(g, sprite, colors)
	if img.Rect.Size() != image.Pt(16, 16) || img.RGBAAt(0, 8) != tilepreview.Color(38) ||
		img.RGBAAt(8, 0) != tilepreview.Color(38) || img.RGBAAt(9, 0).A != 0 {
		t.Fatal("multipart sprite lost offsets or transparency")
	}
	if !reflect.DeepEqual(before, g) {
		t.Fatal("preview modified the project")
	}
}

func TestPreviewNavigation(t *testing.T) {
	g := tile.NewProject()
	if err := g.EnsureSheets(); err != nil {
		t.Fatal(err)
	}
	id, err := g.SizeSheet(0, "Second", 2, 1, 0)
	if err != nil {
		t.Fatal(err)
	}
	sprites := []actor.Sprite{{ID: "one", Name: "One"}, {ID: "two", Name: "Two"}}
	e := &Editor{Graphics: func() tile.Project { return g }, Sprites: func() []actor.Sprite { return sprites }}
	p := &e.preview
	clip := image.Rect(0, 0, 262, 286)
	r := image.Rect(0, 40, 262, 214)
	button := image.Pt(120, 195)
	click := func(pt image.Point) {
		t.Helper()
		v := palettePass{Editor: e, cursor: pt, click: true}
		if p.open {
			v.previewMenu(clip)
		} else {
			v.preview(r, clip, g.Palette)
		}
	}
	pick := func(index int) {
		t.Helper()
		click(button)
		if !p.open || !p.menu.Row(index).In(clip) {
			t.Fatal("missing option", index)
		}
		click(p.menu.Row(index).Min)
	}
	before := g.Clone()
	pick(2)
	if p.set != id || p.cell != 0 {
		t.Fatal("wrong sheet")
	}
	click(image.Pt(162, 110))
	if p.cell != 2 {
		t.Fatal("expected the second displayed cell")
	}
	click(image.Pt(244, 195))
	if p.cell != 1 {
		t.Fatal("next tile did not wrap")
	}
	click(image.Pt(14, 195))
	if p.cell != 2 {
		t.Fatal("previous tile did not wrap")
	}
	click(image.Pt(120, 110))
	if p.cell != 0 {
		t.Fatal("could not return to sheet")
	}
	click(image.Pt(200, 50))
	pick(2)
	sprites[0], sprites[1] = sprites[1], sprites[0]
	if !p.sprite || p.spriteID != "two" || e.choices(g).selected != 1 {
		t.Fatal("lost sprite after reordering")
	}
	click(image.Pt(20, 50))
	if p.set != id || p.sprite || !reflect.DeepEqual(g, before) {
		t.Fatal("lost sheet or edited project")
	}
	if err := g.RemoveStoredSet(id); err != nil {
		t.Fatal(err)
	}
	if e.choices(g).selected != 0 || p.set != 0 {
		t.Fatal("removed sheet did not fall back")
	}
	click(image.Pt(200, 50))
	sprites = nil
	if e.choices(g).count() != 1 || p.spriteID != "" {
		t.Fatal("missing default for empty sprite list")
	}
	for i := range 18 {
		sprites = append(sprites, actor.Sprite{ID: fmt.Sprint(i)})
	}
	click(button)
	e.Events = interaction.Input{WheelY: -50}
	palettePass{Editor: e}.previewMenu(clip)
	e.Events = interaction.Input{}
	click(p.menu.Row(p.menu.VisibleRows(len(sprites)+1) - 1).Min)
	if p.spriteID != "17" || e.Scroll != 0 {
		t.Fatal("long list did not scroll independently")
	}
	click(button)
	e.Events.Keys = []string{"Escape"}
	palettePass{Editor: e}.previewMenu(clip)
	if p.open || p.spriteID != "17" {
		t.Fatal("Escape did not cancel selection")
	}
	e.Events = interaction.Input{}
	click(button)
	e.Deactivate()
	if p.open {
		t.Fatal("dropdown survived tab switch")
	}
}
