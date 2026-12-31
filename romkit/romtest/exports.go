package romtest

import (
	"flag"
	"path/filepath"
	"testing"

	"github.com/marciodojr/mastersystem-design/internal/emulator"
	"github.com/marciodojr/mastersystem-design/internal/romkit/sound"
	"github.com/marciodojr/mastersystem-design/internal/romkit/tile"
)

type ExportFlags struct {
	TileProject  *string
	TileExport   *string
	SoundProject *string
	SoundEffect  *string
	SoundExport  *string
}

// RegisterExportFlags lets the two gem demos substitute native editor exports.
func RegisterExportFlags() ExportFlags {
	return ExportFlags{
		TileProject:  flag.String("tile-project", "", "saved editor project for a native export check"),
		TileExport:   flag.String("tile-export", "", "matching editor export directory for a native export check"),
		SoundProject: flag.String("sound-project", "", "saved sound editor project for the native export check"),
		SoundEffect:  flag.String("sound-effect", "", "effect name when the saved sound project has multiple effects"),
		SoundExport:  flag.String("sound-export", "", "matching sound editor export for the native export check"),
	}
}

func (flags ExportFlags) StagePickup(t *testing.T, example, dir string) (tile.Project, sound.Project) {
	t.Helper()
	graphics := ReadWorkspace(t, example).Tiles
	effect := PickupSound(t, example, "Pickup")
	var err error
	if (*flags.TileProject == "") != (*flags.TileExport == "") || (*flags.SoundProject == "") != (*flags.SoundExport == "") {
		t.Fatal("supply each editor's project and export paths together")
	}
	if *flags.TileProject != "" {
		graphics, err = tile.Load(*flags.TileProject)
		if err != nil {
			t.Fatal(err)
		}
	}
	if *flags.SoundProject != "" {
		effect = LoadEffect(t, *flags.SoundProject, *flags.SoundEffect)
	}
	tileDir := *flags.TileExport
	if tileDir == "" {
		tileDir, err = graphics.Export(t.TempDir())
		if err != nil {
			t.Fatal(err)
		}
	}
	effectFile := *flags.SoundExport
	if effectFile == "" {
		effectFile, err = effect.Export(t.TempDir())
		if err != nil {
			t.Fatal(err)
		}
	}
	for _, name := range []string{"tiles.bin", "palette.bin"} {
		CopyFile(t, filepath.Join(tileDir, name), filepath.Join(dir, name))
	}
	CopyFile(t, effectFile, filepath.Join(dir, "effect.psg"))
	return graphics, effect
}

func PickupSound(t *testing.T, example, name string) sound.Project {
	t.Helper()
	workspace := ReadWorkspace(t, example)
	for _, effect := range workspace.Sound.Effects {
		if effect.Name == name {
			return effect.Project()
		}
	}
	t.Fatalf("pickup workspace is missing effect %q", name)
	return sound.Project{}
}

func CheckGem(t *testing.T, machine *emulator.Machine, project tile.Project, row, column int) {
	t.Helper()
	originY := row * tile.Side
	originX := column * tile.Side
	CheckFrame(t, machine, func(x, y int) [3]byte {
		index := byte(0)
		if x >= originX && x < originX+tile.Side && y >= originY && y < originY+tile.Side {
			index = project.Tiles[0][(y-originY)*tile.Side+x-originX]
		}
		value := project.Palette[index]
		return [3]byte{(value & 3) * 85, (value >> 2 & 3) * 85, (value >> 4 & 3) * 85}
	})
}
