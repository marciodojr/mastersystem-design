package gotiles_test

import (
	"crypto/sha256"
	"flag"
	"path/filepath"
	"testing"

	"github.com/marciodojr/mastersystem-design/internal/romkit/tile"
	"github.com/marciodojr/mastersystem-design/romkit/romtest"
)

var tileProject = flag.String("tile-project", "", "saved editor project for a native export check")
var tileExport = flag.String("tile-export", "", "matching editor export directory for a native export check")

func TestMode4TileExport(t *testing.T) {
	t.Setenv("PATH", t.TempDir())

	project := tile.NewProject()
	project.Palette[7] = 0x32
	for index := range project.Tiles[0] {
		project.Tiles[0][index] = byte((index + index/tile.Side) % tile.Colors)
	}
	var exportDir string
	var err error
	switch {
	case *tileProject == "" && *tileExport == "":
		exportDir, err = project.Export(t.TempDir())
	case *tileProject != "" && *tileExport != "":
		project, err = tile.Load(*tileProject)
		exportDir = *tileExport
	default:
		t.Fatal("supply both -tile-project and -tile-export")
	}
	if err != nil {
		t.Fatal(err)
	}

	dir := t.TempDir()
	romtest.StageExport(t, ".", dir, "")
	for _, name := range []string{"tiles.bin", "palette.bin"} {
		romtest.CopyFile(t, filepath.Join(exportDir, name), filepath.Join(dir, name))
	}
	image := romtest.Build(t, filepath.Join(dir, "project.json"))
	romtest.CheckMode4Frame(t, image, func(x, y int) [3]byte {
		value := project.Palette[project.Tiles[0][(y%tile.Side)*tile.Side+x%tile.Side]]
		return [3]byte{(value & 3) * 85, (value >> 2 & 3) * 85, (value >> 4 & 3) * 85}
	})
	t.Logf("all 49,152 pixels match the saved tile and palette; ROM SHA-256 %x", sha256.Sum256(image))
}
