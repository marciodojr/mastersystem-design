package rombuild_test

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"

	"github.com/marciodojr/mastersystem-design/internal/romkit/rombuild"
	"github.com/marciodojr/mastersystem-design/internal/romkit/sound"
	"github.com/marciodojr/mastersystem-design/internal/romkit/tile"
)

const workspaceFilename = "smsengine.json"

type testManifest struct {
	Version int              `json:"version"`
	Sources []string         `json:"sources"`
	Assets  []rombuild.Asset `json:"assets,omitempty"`
}

type testWorkspace struct {
	testManifest
	Tiles    tile.Project `json:"tiles"`
	Palettes tile.PalettePair
	Sound    sound.Library `json:"sound"`
}

func readExampleWorkspace(t *testing.T, dir string) testWorkspace {
	t.Helper()
	m, err := rombuild.ReadProject(filepath.Join(dir, workspaceFilename))
	if err != nil {
		t.Fatal(err)
	}
	graphics, palettes, err := m.Graphics()
	if err != nil {
		t.Fatal(err)
	}
	workspace := testWorkspace{testManifest: testManifest{m.Version, m.Sources, m.Assets}, Tiles: graphics, Palettes: palettes}
	if m.Sound != nil {
		workspace.Sound = *m.Sound
	}
	return workspace
}

func stageExampleSources(t *testing.T, from, to string, sources []string) {
	t.Helper()
	for _, path := range sources {
		target := filepath.Join(to, path)
		if err := os.MkdirAll(filepath.Dir(target), 0o755); err != nil {
			t.Fatal(err)
		}
		copyExampleFile(t, filepath.Join(from, path), target)
	}
}

// stageExportTestProject preserves the explicit export inputs used by the
// native editor tests. The workspace build generates its own saved inputs.
func stageExportTestProject(t *testing.T, from, to string, exports string) testWorkspace {
	t.Helper()
	workspace := readExampleWorkspace(t, from)
	stageExampleSources(t, from, to, workspace.Sources)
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

func buildCopiedWorkspace(t *testing.T, example string) []byte {
	t.Helper()
	workspace := readExampleWorkspace(t, example)
	dir := t.TempDir()
	stageExampleSources(t, example, dir, workspace.Sources)
	manifest := filepath.Join(dir, workspaceFilename)
	copyExampleFile(t, filepath.Join(example, workspaceFilename), manifest)
	return buildTestROM(t, manifest)
}

func TestMaintainedWorkspacesBuildFromCopy(t *testing.T) {
	examples := filepath.Dir(mode4Example)
	dirs, err := os.ReadDir(examples)
	if err != nil {
		t.Fatal(err)
	}
	var projects []string
	for _, dir := range dirs {
		if !dir.IsDir() {
			continue
		}
		// The course keeps its starting and playable projects side by side.
		if dir.Name() == "redsuns" {
			projects = append(projects, "redsuns/starter", "redsuns/complete-game")
		} else if dir.Name() == "tidewatch" {
			projects = append(projects, "tidewatch/starter")
		} else {
			projects = append(projects, dir.Name())
		}
	}
	for _, project := range projects {
		t.Run(project, func(t *testing.T) {
			t.Setenv("PATH", t.TempDir())
			image := buildCopiedWorkspace(t, filepath.Join(examples, project))
			want := 32 * 1024
			switch project {
			case "grimoires", "tidewatch/starter":
				want = 64 * 1024
			case "bernadete":
				want = 256 * 1024
			}
			if len(image) != want {
				t.Fatalf("ROM size = %d, want %d bytes", len(image), want)
			}
		})
	}
}
