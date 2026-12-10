package assetgen

import (
	"bytes"
	"os"
	"path/filepath"
	"reflect"
	"testing"

	"github.com/marciodojr/mastersystem-design/internal/romkit/sound"
	"github.com/marciodojr/mastersystem-design/internal/romkit/tile"
)

func TestBatchRoundTrip(t *testing.T) {
	for _, theme := range []string{"grass", "error"} {
		t.Run(theme, func(t *testing.T) {
			parent := t.TempDir()
			first, err := GenerateBatch(parent, theme, 42, 8)
			if err != nil {
				t.Fatal(err)
			}
			second, err := GenerateBatch(parent, theme, 42, 8)
			if err != nil {
				t.Fatal(err)
			}
			if first == second {
				t.Fatal("regeneration reused an existing batch directory")
			}
			entries, err := os.ReadDir(first)
			if err != nil {
				t.Fatal(err)
			}
			for _, entry := range entries {
				assertSameFile(t, first, second, entry.Name())
			}
		})
	}
}

func TestGrassEditorProject(t *testing.T) {
	dir, err := GenerateBatch(t.TempDir(), "grass", 42, 8)
	if err != nil {
		t.Fatal(err)
	}
	project, err := tile.Load(filepath.Join(dir, "grass-01.json"))
	if err != nil {
		t.Fatal(err)
	}
	for _, floor := range project.Tiles[:2] {
		for index, color := range floor {
			row, column := index/tile.Side, index%tile.Side
			if (row == 0 || row == tile.Side-1 || column == 0 || column == tile.Side-1) && color != 2 {
				t.Fatal("floor variation changed its border")
			}
		}
	}
	copyPath := filepath.Join(t.TempDir(), "edit.json")
	project.Tiles[0][9] = 4
	if err := project.Save(copyPath); err != nil {
		t.Fatal(err)
	}
	reopened, err := tile.Load(copyPath)
	if err != nil || !reflect.DeepEqual(project, reopened) {
		t.Fatalf("tile edit did not survive reopening: %v", err)
	}
	first, err := project.Export(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	second, err := reopened.Export(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	assertSameFile(t, first, second, "tiles.bin")
	assertSameFile(t, first, second, "palette.bin")
}

func TestErrorEditorProject(t *testing.T) {
	dir, err := GenerateBatch(t.TempDir(), "error", 42, 8)
	if err != nil {
		t.Fatal(err)
	}
	library, err := sound.LoadLibrary(filepath.Join(dir, "error-effects.json"))
	if err != nil {
		t.Fatal(err)
	}
	if len(library.Effects) != 8 {
		t.Fatalf("got %d effects, want 8", len(library.Effects))
	}
	copyPath := filepath.Join(t.TempDir(), "edit.json")
	library.Effects[0].Steps[0].Frames++
	if err := library.Save(copyPath); err != nil {
		t.Fatal(err)
	}
	reopened, err := sound.LoadLibrary(copyPath)
	if err != nil || !reflect.DeepEqual(library, reopened) {
		t.Fatalf("sound edit did not survive reopening: %v", err)
	}
	first, err := library.Export(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	second, err := reopened.Export(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	entries, err := os.ReadDir(first)
	if err != nil {
		t.Fatal(err)
	}
	for _, entry := range entries {
		assertSameFile(t, first, second, entry.Name())
	}
}

func assertSameFile(t *testing.T, first, second, name string) {
	t.Helper()
	a, err := os.ReadFile(filepath.Join(first, name))
	if err != nil {
		t.Fatal(err)
	}
	b, err := os.ReadFile(filepath.Join(second, name))
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(a, b) {
		t.Fatalf("%s differs", name)
	}
}
