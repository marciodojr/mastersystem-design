package rombuild_test

import (
	"bytes"
	"os"
	"path/filepath"
	"testing"

	"github.com/marciodojr/mastersystem-design/romkit/romtest"
)

const mode4Example = "../../../romkit/examples/mode4"

func TestBuildEmbedsExports(t *testing.T) {
	t.Setenv("PATH", t.TempDir())
	project := t.TempDir()
	write := func(name string, data []byte) {
		t.Helper()
		if err := os.WriteFile(filepath.Join(project, name), data, 0o644); err != nil {
			t.Fatal(err)
		}
	}

	tile := bytes.Repeat([]byte{0xaa, 0x55, 0x33, 0xcc}, 8)
	palette := []byte{0, 3, 12, 48, 63, 1, 4, 16, 2, 8, 32, 15, 60, 51, 21, 42}
	sound := []byte{20, 3, 0x80, 0x12, 0x90, 1, 1, 0x9f, 0}
	write("main.go", []byte(`package main
import "github.com/marciodojr/mastersystem-design/romkit/sms"

func main() {
	sms.UploadTile(1, Pattern, 0)
	sms.UploadPalette(Colors)
	sms.StartEffect(Effect)
}
`))
	write("pattern.bin", tile)
	write("colors.bin", palette)
	write("effect.bin", sound)
	write("project.json", []byte(`{
        "version": 3,
        "sources": ["main.go"],
        "assets": [
            {"name": "Pattern", "type": "tiles", "path": "pattern.bin"},
            {"name": "Colors", "type": "palette", "path": "colors.bin"},
            {"name": "Effect", "type": "psg", "path": "effect.bin"}
        ]
    }`))
	image := romtest.Build(t, filepath.Join(project, "project.json"))
	for _, export := range [][]byte{tile, palette, sound} {
		if !bytes.Contains(image[:0x7ff0], export) {
			t.Fatalf("ROM payload does not contain export %x", export)
		}
	}
}
