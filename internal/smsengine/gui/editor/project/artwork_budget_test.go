package project

import (
	"image"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/marciodojr/mastersystem-design/internal/romkit/rombuild"
	"github.com/marciodojr/mastersystem-design/internal/romkit/tile"
	"github.com/marciodojr/mastersystem-design/internal/romkit/tilemap"
	"github.com/marciodojr/mastersystem-design/internal/romkit/tileset"
)

// A full screen is 768 editable positions, plus a pinned gem. All blank positions use one additional ROM pattern.
func TestArtworkBudgetRoundTrip(t *testing.T) {
	m, err := rombuild.ReadProject("../../../../../romkit/examples/gotiles/smsengine.json")
	if err != nil {
		t.Fatal(err)
	}
	p, _, err := m.Graphics()
	if err != nil {
		t.Fatal(err)
	}
	id, err := p.SizeSheet(0, "Screen", 32, 24, 0)
	if err != nil {
		t.Fatal(err)
	}
	stamp, draft, err := tilemap.SheetStamp(p, id, image.Rect(0, 0, 32, 24), tile.Identity, nil, false, false)
	if err != nil {
		t.Fatal(err)
	}
	if len(draft.Tiles) != 769 || len(p.Tiles) != 1 {
		t.Fatal("placement draft changed source")
	}
	l := tilemap.NewLayers()
	stamp.Paint(l, image.Point{}, false, func() {})
	saved, err := l.WithTileIDs(draft)
	if err != nil {
		t.Fatal(err)
	}
	m.Tilemap = &saved.Visual
	if err = m.SetGraphics(draft); err != nil {
		t.Fatal(err)
	}
	check := func(m Config, want int) {
		t.Helper()
		usage, err := m.BackgroundUsage()
		if err != nil || usage.Slots != want {
			t.Fatal(usage, want, err)
		}
	}
	check(m, 2)
	if err = m.ValidateWorkspace(); err != nil {
		t.Fatal(err)
	}
	pixels, _ := draft.SheetPixels(id)
	for i := range pixels {
		pixels[i] = tile.Tile{15, byte(i % 16), byte(i / 16 % 16), byte(i / 256), 1}
	}
	edited, err := draft.EditSheet(id, pixels)
	if err != nil {
		t.Fatal(err)
	}
	if err = m.SetGraphics(edited); err != nil {
		t.Fatal(err)
	}
	check(m, 769)
	if err = m.ValidateWorkspace(); err == nil || !strings.Contains(err.Error(), "448") {
		t.Fatal("strict export accepted overflow", err)
	}
	dir := t.TempDir()
	project := Project{Root: dir, Manifest: filepath.Join(dir, ManifestName)}
	if err = project.SaveConfig(m); err != nil {
		t.Fatal(err)
	}
	reopened, err := project.ReadConfig()
	if err != nil {
		t.Fatal(err)
	}
	check(reopened, 769)
	if err = os.Mkdir(filepath.Join(dir, "cmd"), 0755); err != nil {
		t.Fatal(err)
	}
	if err = os.WriteFile(filepath.Join(dir, "cmd/main.go"), []byte("package main\nfunc main() {}\n"), 0644); err != nil {
		t.Fatal(err)
	}
	if err = rombuild.Build(project.Manifest, filepath.Join(dir, "overflow.sms")); err == nil || !strings.Contains(err.Error(), "448") {
		t.Fatal("build must reject excess patterns", err)
	}
	report, err := reopened.PlanPatterns("", false, false)
	if err != nil || report.Usage.Slots != 769 || report.Sheets["Screen"].Unique != 768 {
		t.Fatal("usage report unavailable for over-budget artwork", err)
	}
	g, pair, err := reopened.Graphics()
	if err != nil {
		t.Fatal(err)
	}
	got, _ := g.SheetPixels(id)
	if got[767] != pixels[767] {
		t.Fatal("lost last tile")
	}
	source, err := tileset.Inspect(g, pair, "Screen")
	if err != nil {
		t.Fatal(err)
	}
	source.Name = "Unplaced copy"
	if _, err = tileset.PlanImport(reopened, source, nil); err != nil {
		t.Fatal("set-only import requires no ROM capacity", err)
	}
	if _, err = tileset.PlanImport(reopened, source, &tileset.Placement{Layer: "base"}); err == nil || !strings.Contains(err.Error(), "448") {
		t.Fatal("placing the same import must enforce capacity", err)
	}
	(*reopened.Tilemap)[23][31].TileID = g.Catalog.NextID
	if err = project.SaveConfig(reopened); err == nil {
		t.Fatal("overflow bypassed reference checks")
	}
	cleared, err := g.EditSheet(id, make([]tile.Tile, len(got)))
	if err != nil {
		t.Fatal(err)
	}
	if !slices.Equal(cleared.Catalog.Slots, draft.Catalog.Slots) {
		t.Fatal("repainting to identical pixels changed source IDs")
	}
	if err = m.SetGraphics(cleared); err != nil {
		t.Fatal(err)
	}
	if err = m.ValidateWorkspace(); err != nil {
		t.Fatal(err)
	}
	check(m, 2)
}
