package project

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/marciodojr/mastersystem-design/internal/romkit/rombuild"
)

func TestProjectCreationPreservesExistingSource(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "main.go")
	const original = "existing source"
	if err := os.WriteFile(path, []byte(original), 0644); err != nil {
		t.Fatal(err)
	}
	if _, err := Create(dir); err == nil {
		t.Fatal("created a project over existing source")
	}
	data, err := os.ReadFile(path)
	if err != nil || string(data) != original {
		t.Fatalf("existing source changed: %q, %v", data, err)
	}
	if _, err := os.Stat(filepath.Join(dir, ManifestName)); !os.IsNotExist(err) {
		t.Fatalf("creation left an incomplete manifest: %v", err)
	}
}

func TestOpenWorkspaceCreatesAndReopensInCurrentDirectory(t *testing.T) {
	dir := t.TempDir()
	t.Chdir(dir)
	first, err := Open(".")
	if err != nil {
		t.Fatal(err)
	}
	second, err := Open(dir)
	if err != nil {
		t.Fatal(err)
	}
	if first != second || filepath.Base(first.Manifest) != ManifestName {
		t.Fatalf("created workspace %v, reopened %v", first, second)
	}
}

func TestOpenWorkspaceCreatesInNamedFolder(t *testing.T) {
	dir := t.TempDir()
	t.Chdir(dir)
	const folder = "named folder"
	if _, err := Open(folder); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(filepath.Join(dir, folder, ManifestName)); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(filepath.Join(dir, ManifestName)); !os.IsNotExist(err) {
		t.Fatalf("unexpected manifest in caller's directory: %v", err)
	}
}

func TestProjectRejectsMissingActorDefinitions(t *testing.T) {
	cfg, err := rombuild.ReadProject(filepath.Join("..", "..", "..", "..", "..", "romkit", "examples", "gopickuproom", "smsengine.json"))
	if err != nil {
		t.Fatal(err)
	}
	cfg.Placements[0].DefinitionID = ""
	if err := cfg.ValidateWorkspace(); err == nil || !strings.Contains(err.Error(), "explicit definition") {
		t.Fatalf("missing definition: %v", err)
	}
	cfg.ActorLibrary = nil
	if err := cfg.ValidateWorkspace(); err == nil || !strings.Contains(err.Error(), "actorLibrary") {
		t.Fatalf("missing actor library: %v", err)
	}
}

func TestNewProjectStoresSheet(t *testing.T) {
	p, err := Create(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	cfg, err := p.ReadConfig()
	if err != nil {
		t.Fatal(err)
	}
	g, _, err := cfg.Graphics()
	if err != nil {
		t.Fatal(err)
	}
	sheet, ok := g.SheetFor(g.SetForSlot(0).ID)
	if !ok || sheet.Columns != 1 || sheet.Rows != 1 || sheet.Cells[0].TileID != g.Catalog.Slots[0].ID {
		t.Fatal("missing initial sheet")
	}
}

func TestNewProjectPaletteSlots(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "Empty")
	if err := NewDirectory(dir); err != nil {
		t.Fatal(err)
	}
	p, err := Existing(dir)
	if err != nil {
		t.Fatal(err)
	}
	cfg, err := p.ReadConfig()
	if err != nil {
		t.Fatal(err)
	}
	g, pair, err := cfg.Graphics()
	if err != nil {
		t.Fatal(err)
	}
	pal := cfg.Palettes
	if len(pal.Assets) != 2 || pal.Slots[0] == pal.Slots[1] || pair[0] == pair[1] {
		t.Fatalf("expected two independent game palettes, got %+v", pal)
	}
	for i, name := range []string{"Fern", "Ember"} {
		if pal.Assets[pal.Index(pal.Slots[i])].Name != name || g.Catalog.Sets[0].PaletteIDs[i] != pal.Slots[i] {
			t.Fatalf("slot %d and the initial sheet should use %s", i, name)
		}
	}
	// A user can still share one asset between both slots. Reopening must
	// preserve that choice and the original artwork bindings.
	pal.Slots[1] = pal.Slots[0]
	if err := p.SaveConfig(cfg); err != nil {
		t.Fatal(err)
	}
	reopened, err := Open(dir)
	if err != nil {
		t.Fatal(err)
	}
	saved, err := reopened.ReadConfig()
	if err != nil {
		t.Fatal(err)
	}
	if saved.Palettes.Slots[1] != pal.Slots[0] || saved.Tiles.Catalog.Sets[0].PaletteIDs != g.Catalog.Sets[0].PaletteIDs {
		t.Fatal("reopening reset the palette assignments")
	}
}
