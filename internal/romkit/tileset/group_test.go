package tileset_test

import (
	"image"
	"path/filepath"
	"testing"

	"github.com/marciodojr/mastersystem-design/internal/romkit/assetlibrary"
	"github.com/marciodojr/mastersystem-design/internal/romkit/rombuild"
	"github.com/marciodojr/mastersystem-design/internal/romkit/tilemap"
	"github.com/marciodojr/mastersystem-design/internal/romkit/tileset"
	"github.com/marciodojr/mastersystem-design/romkit/library"
)

func TestReviewSheetPlacement(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "library")
	if err := library.Install(dir); err != nil {
		t.Fatal(err)
	}
	lib := assetlibrary.Library{Dir: dir}
	entries, err := lib.TileSets()
	if err != nil {
		t.Fatal(err)
	}
	tested := 0
	for _, entry := range entries {
		switch entry.Name {
		case "Review · Furniture", "Review · Coin", "Review · Study", "Review · Great hall":
		default:
			continue
		}
		tested++
		t.Run(entry.Name, func(t *testing.T) {
			m, err := rombuild.ReadProject("../../../romkit/examples/gopickuproom/smsengine.json")
			if err != nil {
				t.Fatal(err)
			}
			g, _, err := m.Graphics()
			if err != nil {
				t.Fatal(err)
			}
			if entry.Name == "Review · Study" {
				// The populated room plus the Study exceeds the editable slot budget.
				// Start with an empty destination for this full-room comparison.
				m, err = rombuild.ReadProject("../../../romkit/examples/gotiles/smsengine.json")
				if err != nil {
					t.Fatal(err)
				}
				g, _, err = m.Graphics()
				if err != nil {
					t.Fatal(err)
				}
				layers, err := tilemap.NewLayers().WithTileIDs(g)
				if err != nil {
					t.Fatal(err)
				}
				m.Tilemap = &layers.Visual
			}
			art, err := lib.LoadTileSet(entry)
			if err != nil {
				t.Fatal(err)
			}
			if err := tileset.ImportLibrarySet(&g, entry.Name, lib, entry, art); err != nil {
				t.Fatal(err)
			}
			if err := m.SetGraphics(g); err != nil {
				t.Fatal(err)
			}
			s, _ := g.SheetFor(g.Catalog.Sets[len(g.Catalog.Sets)-1].ID)
			r := image.Rect(0, 0, s.Columns, s.Rows)
			if entry.Name == "Review · Furniture" {
				r = image.Rectangle{}
				for _, group := range s.Groups {
					if group.Name == "Chest" {
						r = group.Bounds()
					}
				}
			}
			dest := tileset.Placement{Room: m.RoomID, Layer: "base"}
			plan, err := tileset.PlanRegion(m, s.Set, r, dest)
			if entry.Name == "Review · Great hall" {
				if err == nil {
					t.Fatal("placed an oversized sheet")
				}
				return
			}
			if err != nil {
				t.Fatal(err)
			}
			for y := range r.Dy() {
				for x := range r.Dx() {
					src := s.Cells[(r.Min.Y+y)*s.Columns+r.Min.X+x]
					got := (*plan.Manifest.Tilemap)[y][x]
					if src.TileID != got.TileID || src.Transform != got.Transform || src.Palette != got.Palette {
						t.Fatalf("cell %d,%d changed", x, y)
					}
				}
			}
		})
	}
	if tested != 4 {
		t.Fatal("missing review fixtures", tested)
	}
}
