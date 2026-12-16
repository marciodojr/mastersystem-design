package tiles

import (
	"image"
	"image/color"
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
	v, err := NewEmbedded(tile.NewProject(), nil, dir, nil)
	if err != nil {
		t.Fatal(err)
	}
	defer v.Dispose()
	v.selectMode(tileModeLibrary)
	p := &v.setLibrary
	p.query = "Review · Furniture"
	p.search()
	if len(p.matches) != 1 {
		t.Fatalf("expected one Furniture publication, got %d", len(p.matches))
	}
	entry := p.matches[0]
	card, err := v.loadLibraryCard(entry)
	if err != nil {
		t.Fatal(err)
	}
	p.cache[entry.ID] = card
	if card.groups != 6 || card.sheet == nil || card.sheet.Bounds().Size() != image.Pt(192, 128) {
		t.Fatal("gallery lost the 24 × 16 layout")
	}
	v.selectLibraryTileSet(entry)
	if err := v.importLibraryTileSet("Furniture", p.entry, p.preview); err != nil {
		t.Fatal(err)
	}
	if v.mode() != tileModeEditor || v.sheet == nil || v.sheet.layout.Columns != 24 || len(v.sheet.pixels) != 384 || len(v.sheet.layout.Groups) != 6 || v.sheet.layout.Groups[3].Name != "Chest" {
		t.Fatal("expected the complete Furniture sheet in the editor")
	}
}

func TestImportPreviewSlots(t *testing.T) {
	lib := assetlibrary.Library{Dir: t.TempDir()}
	forest, autumn := [16]byte{2: 12}, [16]byte{2: 7}
	winter, character := [16]byte{2: 48}, [16]byte{2: 3}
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
	for _, tc := range []struct {
		name               string
		ids                [2]string
		primary, alternate [16]byte
		notice             string
	}{
		{"Both", pair, winter, character, "Game colors differ in slots 0 and 1"},
		{"Primary", pair, winter, autumn, "Game colors differ in slot 0"},
		{"Secondary", [2]string{"", pair[1]}, winter, character, "Game colors differ in slot 1"},
		{"Matching", pair, forest, autumn, unchanged},
		{"Unset", [2]string{}, winter, character, unchanged},
		{"Shared", [2]string{pair[0], pair[0]}, forest, forest, unchanged},
	} {
		t.Run(tc.name, func(t *testing.T) {
			art := tile.NewProject()
			art.EnsureCatalog()
			art.Catalog.Sets[0].PreviewPaletteIDs = tc.ids
			for i := range art.Tiles[0] {
				art.Tiles[0][i] = byte(i % 16)
			}
			if err := lib.PublishTileSet(tc.name, art.CopySet(1)); err != nil {
				t.Fatal(err)
			}
			dst := tile.NewProject()
			dst.Palette = tc.primary
			v, err := NewEmbedded(dst, nil, lib.Dir, nil)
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
			if got := v.importNotice(p.preview); got != tc.notice {
				t.Fatalf("notice %q, want %q", got, tc.notice)
			}
			if err := v.importLibraryTileSet(tc.name, p.entry, p.preview); err != nil {
				t.Fatal(err)
			}
			local := v.project.SetForSlot(1)
			if local.PreviewPaletteIDs != tc.ids || local.ID == 1 || v.project.Tiles[1] != art.Tiles[0] || v.mapBank(0) != tc.primary || v.mapBank(1) != tc.alternate {
				t.Fatal("import changed indices, preview references or map colors")
			}
			if tc.name == "Both" {
				if v.bank(false) != winter || v.bank(true) != character || v.setPalette(local, 0) != forest || v.setPalette(local, 1) != autumn {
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
