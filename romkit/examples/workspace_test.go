package examples_test

import (
	"bytes"
	"os"
	"path/filepath"
	"testing"

	"github.com/marciodojr/mastersystem-design/internal/romkit/rombuild"
	"github.com/marciodojr/mastersystem-design/romkit/romtest"
)

func exampleProjects(t *testing.T) []string {
	t.Helper()
	dirs, err := os.ReadDir(".")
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
	return projects
}

func TestMaintainedWorkspacesBuildFromCopy(t *testing.T) {
	for _, project := range exampleProjects(t) {
		t.Run(project, func(t *testing.T) {
			t.Setenv("PATH", t.TempDir())
			image := romtest.BuildCopy(t, project)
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

func TestExampleAssetDeclarationsAreCurrent(t *testing.T) {
	for _, dir := range exampleProjects(t) {
		t.Run(dir, func(t *testing.T) {
			path := filepath.Join(dir, romtest.ManifestName)
			project, err := rombuild.ReadProject(path)
			if err != nil {
				t.Fatal(err)
			}
			if len(project.Assets) == 0 {
				return
			} // The fill demo declares no assets.
			generated, err := rombuild.GoAssetDeclarations(path)
			if err != nil {
				t.Fatal(err)
			}
			checkedIn, err := os.ReadFile(filepath.Join(dir, "cmd", "manifest_assets.go"))
			if err != nil {
				t.Fatal(err)
			}
			if !bytes.Equal(generated, checkedIn) {
				t.Fatal("regenerate manifest_assets.go with smsengine project declarations")
			}
		})
	}
}
