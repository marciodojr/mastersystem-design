package tileset_test

import (
	"image"
	"path/filepath"
	"slices"
	"testing"

	"github.com/marciodojr/mastersystem-design/internal/romkit/assetlibrary"
	"github.com/marciodojr/mastersystem-design/internal/romkit/rombuild"
	"github.com/marciodojr/mastersystem-design/internal/romkit/tile"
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
			if err := tileset.ImportLibrarySet(&g, m.Palettes, entry.Name, lib, entry, art); err != nil {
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
			placed, _, err := plan.Manifest.Graphics()
			if err != nil {
				t.Fatal(err)
			}
			current, _ := placed.SheetFor(s.Set)
			before, _ := g.SheetPixels(s.Set)
			after, _ := placed.SheetPixels(s.Set)
			if !slices.Equal(before, after) {
				t.Fatal("placement changed artwork")
			}
			for y := range r.Dy() {
				for x := range r.Dx() {
					src := current.Cells[(r.Min.Y+y)*s.Columns+r.Min.X+x]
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

func TestPublishUnplacedDrawing(t *testing.T) {
	p := tile.NewProject()
	id, err := p.SizeSheet(0, "Pair", 2, 1, 0)
	if err != nil {
		t.Fatal(err)
	}
	pair := []tile.Tile{{1, 3, 4}, {}}
	pair[1] = tile.FlipHorizontal.Apply(pair[0])
	p, err = p.EditSheet(id, pair)
	if err != nil {
		t.Fatal(err)
	}
	p, err = p.WithGroups(id, []tile.SheetGroup{{ID: 1, Name: "Mirror", Width: 2, Height: 1}})
	if err != nil {
		t.Fatal(err)
	}
	usage, err := p.SheetUsage(id)
	if err != nil || usage.Unique != 1 || usage.Flipped != 1 {
		t.Fatal(usage, err)
	}
	lib := assetlibrary.Library{Dir: t.TempDir()}
	if err = lib.PublishTileSet("Pair", p.CopySetWithSheet(id)); err != nil {
		t.Fatal(err)
	}
	entries, err := lib.TileSets()
	if err != nil || len(entries) != 1 {
		t.Fatal(err)
	}
	imported, err := lib.LoadTileSet(entries[0])
	if err != nil {
		t.Fatal(err)
	}
	got, err := imported.SheetPixels(1)
	if err != nil || !slices.Equal(got, pair) || len(imported.Tiles) != 1 || len(imported.Catalog.Sheets[0].Groups) != 1 {
		t.Fatal("published layout", err)
	}
	// Publishing can turn a pair of private drawings into one pattern with
	// a flip. Importing that publication into its source must be idempotent.
	portable, err := tileset.LibrarySheet(lib, entries[0], imported)
	if err != nil || portable == nil {
		t.Fatal("missing published layout", err)
	}
	m := rombuild.Manifest{Name: "Drawing", Version: rombuild.ProjectVersion}
	if err := m.SetGraphics(p); err != nil {
		t.Fatal(err)
	}
	plan, err := tileset.PlanImport(m, *portable, nil)
	if err != nil || plan.SetID != id || plan.Added != 0 {
		t.Fatal("equivalent drawing was treated as different artwork", err)
	}
	portable.Cells[1].Transform = tile.Identity
	if _, err := tileset.PlanImport(m, *portable, nil); err == nil {
		t.Fatal("different displayed pixels must still conflict")
	}
	got[0][3] = 7
	edited, err := imported.EditSheet(1, got)
	if err != nil {
		t.Fatal(err)
	}
	actual, _ := edited.SheetPixels(1)
	if !slices.Equal(got, actual) || len(edited.Tiles) != 1 {
		t.Fatal("library copy lost independent editing")
	}
}
