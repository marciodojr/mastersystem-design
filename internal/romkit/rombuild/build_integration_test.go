package rombuild_test

import (
	"bytes"
	"crypto/sha256"
	"encoding/binary"
	"os"
	"path/filepath"
	"testing"

	"github.com/marciodojr/mastersystem-design/internal/emulator"
	"github.com/marciodojr/mastersystem-design/internal/romkit/rombuild"
)

const mode4Example = "../../../romkit/examples/mode4"

func TestMode4Starter(t *testing.T) {
	t.Setenv("PATH", t.TempDir())
	manifest := filepath.Join(mode4Example, "project.json")
	first := buildTestROM(t, manifest)
	second := buildTestROM(t, manifest)
	firstHash, secondHash := sha256.Sum256(first), sha256.Sum256(second)
	if firstHash != secondHash {
		t.Fatalf("clean build hashes differ: %x and %x", firstHash, secondHash)
	}
	t.Logf("both clean builds SHA-256 %x", firstHash)
	if len(first) != 32768 || string(first[0x7ff0:0x7ff8]) != "TMR SEGA" || first[0x7fff] != 0x4c {
		t.Fatal("unexpected fixed 32 KiB export SMS cartridge header")
	}
	var sum int
	for _, value := range first[:0x7ff0] {
		sum += int(value)
	}
	if want, got := sum%65536, int(binary.LittleEndian.Uint16(first[0x7ffa:0x7ffc])); got != want {
		t.Fatalf("header checksum = %#04x, want %#04x", got, want)
	}
	if !bytes.Equal(first[:7], []byte{0xf3, 0x31, 0xf0, 0xdf, 0xc3, 0x00, 0x01}) || !bytes.Equal(first[0x4000:0x7ff0], bytes.Repeat([]byte{0xff}, 0x3ff0)) {
		t.Fatal("unexpected reset entry or fixed second-slot padding")
	}
	t.Logf("validated export SMS header, checksum %04x, and fixed cartridge layout", sum%65536)

	red, green := [3]byte{255, 0, 0}, [3]byte{0, 255, 0}
	checkMode4Frame(t, first, func(x, y int) [3]byte {
		if (x/4+y)%2 == 1 {
			return green
		}
		return red
	})
	t.Log("all 49,152 pixels match the expected red/green pattern")
}

func checkMode4Frame(t *testing.T, image []byte, expected func(x, y int) [3]byte) {
	t.Helper()
	machine, err := emulator.NewROMMachine(emulator.DefaultConfig(), image)
	if err != nil {
		t.Fatal(err)
	}
	checkMode4Machine(t, machine, expected)
}

func checkMode4Machine(t *testing.T, machine *emulator.Machine, expected func(x, y int) [3]byte) {
	t.Helper()
	for steps := 0; machine.FrameNumber() < 6 && steps < 300000; steps++ {
		if _, err := machine.Step(); err != nil {
			t.Fatal(err)
		}
	}
	if machine.FrameNumber() != 6 {
		t.Fatalf("expected frame 6, got frame %d", machine.FrameNumber())
	}
	checkCompletedFrame(t, machine, expected)
}

func checkCompletedFrame(t *testing.T, machine *emulator.Machine, expected func(x, y int) [3]byte) {
	t.Helper()
	frame := machine.CompletedFrame()
	if frame.Width != 256 || frame.Height != 192 || len(frame.Pixels) != 256*192*3 {
		t.Fatalf("expected completed 256×192 frame, got %d×%d at frame %d", frame.Width, frame.Height, machine.FrameNumber())
	}
	for y := 0; y < 192; y++ {
		for x := 0; x < 256; x++ {
			want := expected(x, y)
			offset := (y*256 + x) * 3
			if got := frame.Pixels[offset : offset+3]; !bytes.Equal(got, want[:]) {
				t.Fatalf("pixel (%d, %d) = %v, want %v", x, y, got, want)
			}
		}
	}
}

func buildTestROM(t *testing.T, manifest string) []byte {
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
        "version": 2,
        "sources": ["main.go"],
        "assets": [
            {"name": "Pattern", "type": "tiles", "path": "pattern.bin"},
            {"name": "Colors", "type": "palette", "path": "colors.bin"},
            {"name": "Effect", "type": "psg", "path": "effect.bin"}
        ]
    }`))
	image := buildTestROM(t, filepath.Join(project, "project.json"))
	for _, export := range [][]byte{tile, palette, sound} {
		if !bytes.Contains(image[:0x7ff0], export) {
			t.Fatalf("ROM payload does not contain export %x", export)
		}
	}
}
