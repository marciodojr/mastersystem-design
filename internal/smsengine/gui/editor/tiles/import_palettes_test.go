package tiles

import (
	"image"
	"image/color"
	"reflect"
	"slices"
	"testing"

	"github.com/marciodojr/mastersystem-design/internal/frontend/tilepreview"
	"github.com/marciodojr/mastersystem-design/internal/romkit/assetlibrary"
	"github.com/marciodojr/mastersystem-design/internal/romkit/tile"
	"github.com/marciodojr/mastersystem-design/internal/romkit/tilemap"
	"github.com/marciodojr/mastersystem-design/romkit/library"
)

func TestReviewLibraryCardOpensSavedSheet(t *testing.T) {
	dir := t.TempDir() + "/library"
	if err := library.Install(dir); err != nil {
		t.Fatal(err)
	}
	v, err := NewEmbedded(tile.NewProject(), dir, nil)
	if err != nil {
		t.Fatal(err)
	}
	defer v.Dispose()
	v.selectMode(tileModeLibrary)
	p := &v.setLibrary
	p.browse.query = "Review · Furniture"
	v.applyBrowserSearch(&p.browse)
	if len(p.matches) != 1 {
		t.Fatalf("expected one Furniture publication, got %d", len(p.matches))
	}
	entry := p.matches[0]
	card, err := v.loadLibraryCard(entry)
	if err != nil {
		t.Fatal(err)
	}
	p.cache[entry.ID] = card
	if card.columns != 24 || card.rows != 16 || card.sheet == nil || card.sheet.Bounds().Size() != image.Pt(192, 128) {
		t.Fatal("browser lost the 24 × 16 layout")
	}
	v.selectLibraryTileSet(entry)
	before := p.preview.Clone()
	pair := p.artwork
	v.project.Palette = pair[0]
	inverted := pair[0]
	for i := range inverted {
		inverted[i] ^= 63
	}
	v.SetAlternatePalette(inverted)
	bounds := image.Rect(0, 0, 270, 140)
	for _, mode := range []int{1, 2, 0, 2} {
		v.cursor = image.Pt(mode*90+10, 10)
		if !v.libraryComparison(nil, bounds, true) || p.comparison.mode != mode || p.comparison.textures[0].image.Bounds().Size() != image.Pt(192, 128) {
			t.Fatal("missing full sheet", mode)
		}
		if mode != 2 && p.comparison.changed != 0 || mode == 2 && p.comparison.changed != 384 {
			t.Fatal("changed cells", mode, p.comparison.changed)
		}
	}
	v.selectMode(tileModeEditor)
	v.selectMode(tileModeLibrary)
	if p.comparison.mode != 2 || len(p.comparison.set.Cells) != 384 {
		t.Fatal("returning to Library lost the active comparison")
	}
	if p.artwork != pair || !reflect.DeepEqual(before, p.preview) || v.HasUnsavedChanges() {
		t.Fatal("comparison changed artwork")
	}
	if err := v.importLibraryTileSet("Furniture", p.entry, p.preview); err != nil {
		t.Fatal(err)
	}
	if v.mode() != tileModeEditor || v.sheet == nil || v.sheet.layout.Columns != 24 || len(v.sheet.pixels) != 384 || len(v.sheet.layout.Groups) != 6 || v.sheet.layout.Groups[3].Name != "Chest" {
		t.Fatal("expected the complete Furniture sheet in the editor")
	}
}

func TestImportPreviewSlots(t *testing.T) {
	lib := assetlibrary.Library{Dir: t.TempDir()}
	forest, autumn := [16]byte{2: 12, 3: 3}, [16]byte{2: 7, 3: 48}
	winter, character := [16]byte{2: 48, 3: 3}, [16]byte{2: 3, 3: 48}
	for name, colors := range map[string][16]byte{"Forest": forest, "Autumn": autumn} {
		if err := lib.PublishPalette(name, colors); err != nil {
			t.Fatal(err)
		}
	}
	entries, err := lib.Palettes()
	if err != nil || len(entries) != 2 {
		t.Fatal(entries, err)
	}
	pair := [2]string{entries[1].ID, entries[0].ID}
	const unchanged = "Copies indices · keeps game colors"
	var ramp, solid tile.Tile
	for i := range ramp {
		ramp[i], solid[i] = byte(i%16), 3
	}
	for _, tc := range []struct {
		name               string
		ids                [2]string
		primary, alternate [16]byte
		pixels             tile.Tile
		notice             string
	}{
		{"Both", pair, winter, character, ramp, "Copy changes colors in slots 0 and 1"},
		{"Primary", pair, winter, autumn, ramp, "Copy changes colors in slot 0"},
		{"Secondary", [2]string{"", pair[1]}, winter, character, ramp, "Copy changes colors in slot 1"},
		{"SeparateIndices", pair, [16]byte{7: 3}, [16]byte{9: 48}, solid, "Copy changes colors · no shared index"},
		{"SharedIndex", pair, [16]byte{7: 3}, [16]byte{7: 48}, solid, "Copy changes colors in slots 0 and 1"},
		{"UnusedColors", pair, winter, character, solid, unchanged},
		{"Matching", pair, forest, autumn, ramp, unchanged},
		{"Unset", [2]string{}, winter, character, ramp, "Copy changes colors in slot 0"},
		{"Shared", [2]string{pair[0], pair[0]}, forest, forest, ramp, unchanged},
	} {
		t.Run(tc.name, func(t *testing.T) {
			art := tile.NewProject()
			art.EnsureCatalog()
			art.Catalog.Sets[0].PreviewPaletteIDs = tc.ids
			art.Tiles[0] = tc.pixels
			if err := lib.PublishTileSet(tc.name, art.CopySet(1)); err != nil {
				t.Fatal(err)
			}
			dst := tile.NewProject()
			dst.Palette = tc.primary
			v, err := NewEmbedded(dst, lib.Dir, nil)
			if err != nil {
				t.Fatal(err)
			}
			defer v.Dispose()
			v.SetAlternatePalette(tc.alternate)
			v.selectMode(tileModeLibrary)
			for _, entry := range v.setLibrary.entries {
				if entry.Name == tc.name {
					v.selectLibraryTileSet(entry)
				}
			}
			p := v.setLibrary
			before, err := lib.LoadTileSet(p.entry)
			if err != nil {
				t.Fatal(err)
			}
			if got := v.importNotice(p.preview); got != tc.notice {
				t.Fatalf("notice %q, want %q", got, tc.notice)
			}
			if err := v.importLibraryTileSet(tc.name, p.entry, p.preview); err != nil {
				t.Fatal(err)
			}
			after, err := lib.LoadTileSet(p.entry)
			if err != nil || !reflect.DeepEqual(before, after) {
				t.Fatalf("library asset changed or failed to reload: %v", err)
			}
			checkAdjacentSlots(t, v.project, [2][16]byte{tc.primary, tc.alternate})
			local := v.project.SetForSlot(1)
			if local.PreviewPaletteIDs != [2]string{} || local.PaletteIDs[0] == 0 || local.PaletteIDs[1] == 0 || local.ID == 1 || v.project.Tiles[1] != tc.pixels || v.mapBank(0) != tc.primary || v.mapBank(1) != tc.alternate {
				t.Fatal("import changed indices, preview references or map colors")
			}
			if tc.name == "Both" {
				if v.bank(false) != forest || v.bank(true) != autumn || v.setPalette(local, 0) != forest || v.setPalette(local, 1) != autumn {
					t.Fatal("library reference overrode game colors or disappeared")
				}
				for _, banks := range [][2][16]byte{{winter, character}, {forest, autumn}} {
					checkAdjacentSlots(t, v.project, banks)
				}
			}
		})
	}
}

func checkAdjacentSlots(t *testing.T, project tile.Project, banks [2][16]byte) {
	t.Helper()
	frame := image.NewRGBA(image.Rect(0, 0, 16, 8))
	for slot, bank := range banks {
		pattern, selected, err := tilemap.Composite(tilemap.Cell{Tile: 1, Palette: uint8(slot)}, nil, project.Tiles, banks)
		if err != nil {
			t.Fatal(err)
		}
		var colors [16]color.RGBA
		for i, c := range banks[selected] {
			colors[i] = tilepreview.Color(c)
		}
		tilepreview.Raster(frame, image.Pt(slot*8, 0), pattern, colors, false)
		for i, index := range project.Tiles[1] {
			if frame.RGBAAt(slot*8+i%8, i/8) != tilepreview.Color(bank[index]) {
				t.Fatalf("slot %d pixel %d", slot, i)
			}
		}
	}
}

func TestFurnitureLibraryRoundTrip(t *testing.T) {
	dir := t.TempDir() + "/library"
	if err := library.Install(dir); err != nil {
		t.Fatal(err)
	}
	open := func(name string) *View {
		t.Helper()
		v, err := NewEmbedded(tile.NewProject(), dir, nil)
		if err != nil {
			t.Fatal(err)
		}
		t.Cleanup(v.Dispose)
		v.selectMode(tileModeLibrary)
		for _, entry := range v.setLibrary.entries {
			if entry.Name == name {
				v.selectLibraryTileSet(entry)
				v.applyLibraryAction()
				if v.failed || v.mode() != tileModeEditor {
					t.Fatal("import", v.status)
				}
				return v
			}
		}
		t.Fatalf("missing publication %q", name)
		return nil
	}
	source := open("Review · Furniture")
	id := source.activeSet().ID
	want, err := source.project.SheetPixels(id)
	if err != nil {
		t.Fatal(err)
	}
	layout, _ := source.project.SheetFor(id)
	names := []string{"Bookcase", "Clock", "Wardrobe", "Chest", "Fern", "Writing desk"}
	if len(layout.Groups) != len(names) {
		t.Fatal(layout.Groups)
	}
	for i, group := range layout.Groups {
		if group.Name != names[i] {
			t.Fatal(group)
		}
	}
	pair := source.artworkPair(source.activeSet())
	source.selectMode(tileModeLibrary)
	source.selectLibrarySource(true)
	source.setLibrary.name = "Parlor"
	source.applyLibraryAction()
	source.applyLibraryAction()
	if source.failed {
		t.Fatal(source.status)
	}
	edited := slices.Clone(want)
	edited[0][0] ^= 1
	source.project, err = source.project.EditSheet(id, edited)
	if err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{"Parlor", "Review · Furniture"} {
		v := open(name)
		set := v.activeSet()
		sheet, _ := v.project.SheetFor(set.ID)
		pixels, err := v.project.SheetPixels(set.ID)
		if err != nil || !slices.Equal(want, pixels) || !reflect.DeepEqual(layout.Groups, sheet.Groups) ||
			sheet.Columns != 24 || sheet.Rows != 16 || v.artworkPair(set) != pair {
			t.Fatalf("%s changed after editing the source: %v", name, err)
		}
		before := v.Snapshot()
		if _, err := v.project.SizeSheet(set.ID, name, 1, 1, 0); err == nil || !reflect.DeepEqual(before, v.Snapshot()) {
			t.Fatal("crop through a group must be rejected without changing the sheet")
		}
	}
}
