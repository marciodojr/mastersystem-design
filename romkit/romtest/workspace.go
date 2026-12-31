// Package romtest provides build and emulator probes for the ROM examples and compiler tests.
package romtest

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"

	"github.com/marciodojr/mastersystem-design/internal/romkit/rombuild"
	"github.com/marciodojr/mastersystem-design/internal/romkit/sound"
	"github.com/marciodojr/mastersystem-design/internal/romkit/tile"
)

const ManifestName = "smsengine.json"

type testManifest struct {
	Version int              `json:"version"`
	Sources []string         `json:"sources"`
	Assets  []rombuild.Asset `json:"assets,omitempty"`
}

type Workspace struct {
	testManifest
	Tiles    tile.Project `json:"tiles"`
	Palettes tile.PalettePair
	Sound    sound.Library `json:"sound"`
}

func ReadWorkspace(t *testing.T, dir string) Workspace {
	t.Helper()
	m, err := rombuild.ReadProject(filepath.Join(dir, ManifestName))
	if err != nil {
		t.Fatal(err)
	}
	graphics, palettes, err := m.Graphics()
	if err != nil {
		t.Fatal(err)
	}
	workspace := Workspace{testManifest: testManifest{m.Version, m.Sources, m.Assets}, Tiles: graphics, Palettes: palettes}
	if m.Sound != nil {
		workspace.Sound = *m.Sound
	}
	return workspace
}

func StageSources(t *testing.T, from, to string, sources []string) {
	t.Helper()
	for _, path := range sources {
		target := filepath.Join(to, path)
		if err := os.MkdirAll(filepath.Dir(target), 0o755); err != nil {
			t.Fatal(err)
		}
		CopyFile(t, filepath.Join(from, path), target)
	}
}

// StageExport preserves the explicit export inputs used by the
// native editor tests. The workspace build generates its own saved inputs.
func StageExport(t *testing.T, from, to string, exports string) Workspace {
	t.Helper()
	workspace := ReadWorkspace(t, from)
	StageSources(t, from, to, workspace.Sources)
	for i := range workspace.Assets {
		asset := &workspace.Assets[i]
		asset.Path = filepath.Join(exports, filepath.Base(asset.Path))
	}
	data, err := json.Marshal(workspace.testManifest)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(to, "project.json"), data, 0o644); err != nil {
		t.Fatal(err)
	}
	return workspace
}

// BuildCopy stages only the manifest and declared sources in a clean directory.
func BuildCopy(t *testing.T, example string) []byte {
	t.Helper()
	workspace := ReadWorkspace(t, example)
	dir := t.TempDir()
	StageSources(t, example, dir, workspace.Sources)
	manifest := filepath.Join(dir, ManifestName)
	CopyFile(t, filepath.Join(example, ManifestName), manifest)
	return Build(t, manifest)
}

// Build returns the cartridge bytes from a temporary output file.
func Build(t *testing.T, manifest string) []byte {
	t.Helper()
	output := filepath.Join(t.TempDir(), "example.sms")
	if err := rombuild.Build(manifest, output); err != nil {
		t.Fatal(err)
	}
	image, err := os.ReadFile(output)
	if err != nil {
		t.Fatal(err)
	}
	return image
}

func CopyFile(t *testing.T, from, to string) {
	t.Helper()
	data, err := os.ReadFile(from)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(to, data, 0o644); err != nil {
		t.Fatal(err)
	}
}

// Maintain complete sheets in the kit while accepting older pattern-only
// projects and user libraries in the general-purpose readers.
func CheckSheetCoverage(t *testing.T, p tile.Project) {
	t.Helper()
	seen := map[tile.TileID]bool{}
	for _, set := range p.Catalog.Sets {
		sheet, ok := p.SheetFor(set.ID)
		if !ok || sheet.Padding != 0 || len(sheet.Stored) != 0 {
			t.Fatalf("expected a complete, allocated sheet for %q", set.Name)
		}
		for _, c := range sheet.Cells {
			seen[c.TileID] = true
		}
	}
	for i, slot := range p.Catalog.Slots {
		if !seen[slot.ID] {
			t.Fatalf("pattern %d missing from sheet", i)
		}
	}
}
