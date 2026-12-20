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
