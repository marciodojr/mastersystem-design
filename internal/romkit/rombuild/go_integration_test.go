package rombuild_test

import (
	"bytes"
	"crypto/sha256"
	"encoding/binary"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/marciodojr/mastersystem-design/internal/emulator"
	"github.com/marciodojr/mastersystem-design/internal/romkit/rombuild"
)

func TestGoFillROM(t *testing.T) {
	t.Setenv("PATH", t.TempDir())
	manifest := filepath.Join(mode4Example, "..", "gofill", workspaceFilename)
	first := buildTestROM(t, manifest)
	second := buildTestROM(t, manifest)
	if !bytes.Equal(first, second) {
		t.Fatal("clean Go builds produced different ROMs")
	}
	if len(first) != 0x8000 || string(first[0x7ff0:0x7ff8]) != "TMR SEGA" || first[0x7fff] != 0x4c {
		t.Fatal("incorrect fixed 32 KiB export cartridge")
	}
	var sum uint16
	for _, value := range first[:0x7ff0] {
		sum += uint16(value)
	}
	if stored := binary.LittleEndian.Uint16(first[0x7ffa:]); sum != stored {
		t.Fatalf("checksum = %#04x, want %#04x", stored, sum)
	}
	checkMode4Frame(t, first, func(_, _ int) [3]byte { return [3]byte{0, 255, 0} })
	t.Logf("all 49,152 pixels are green; matching ROM SHA-256 %x", sha256.Sum256(first))
}

func TestGoROMScalarAndControlFlow(t *testing.T) {
	t.Setenv("PATH", t.TempDir())
	dir := t.TempDir()
	writeGoProject(t, dir, `package main
import "github.com/marciodojr/mastersystem-design/romkit/sms"
func main() {
	var local [2]uint8
	var color uint8 = 3
	var index uint8 = 0
	var sum uint16 = 65535
	if local[index] != 0 || global[1] != 7 || zero != 0 { sms.FillScreen(color); return }
	for i := uint8(0); i < 4; i++ {
		if i == 1 { continue }
		if i == 3 { break }
		sum++
		local[index] = local[index] + i
	}
	if false && mark(1) == 1 { return }
	if true || mark(2) == 2 {
		index++
		local[index] = pair(mark(3), uint16(mark(4)))
	}
	if sum == 1 && local[index] == 34 && sequence == 2 && wrap(global[0]) == 0 && local[0] == 2 {
		color = 12
	}
	sms.FillScreen(color)
}
`)
	if err := os.WriteFile(filepath.Join(dir, "helper.go"), []byte(`package main
var global = [2]uint8{255, 7}
var zero uint16
var sequence uint8
func mark(a uint8) uint8 {
	if sequence == 0 && a == 3 || sequence == 1 && a == 4 {
		sequence++
	}
	return a
}
func pair(a uint8, b uint16) uint8 {
	return (a+a+a+a+a+a+a+a+a+a) + uint8(b)
}
func wrap(x uint8) uint8 { return x + 1 }
`), 0o644); err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(dir, "project.json")
	if err := os.WriteFile(path, []byte(`{"version":3,"sources":["main.go","helper.go"]}`), 0o644); err != nil {
		t.Fatal(err)
	}
	checkMode4Frame(t, buildTestROM(t, path), func(_, _ int) [3]byte { return [3]byte{0, 255, 0} })
}

func TestGoROMBoundsTrap(t *testing.T) {
	t.Setenv("PATH", t.TempDir())
	dir := t.TempDir()
	manifest := writeGoProject(t, dir, `package main
import "github.com/marciodojr/mastersystem-design/romkit/sms"
var colors = [2]uint8{3, 12}
func main() {
	var index uint8 = 2
	sms.FillScreen(colors[index])
}
`)
	machine, err := emulator.NewROMMachine(emulator.DefaultConfig(), buildTestROM(t, manifest))
	if err != nil {
		t.Fatal(err)
	}
	for steps := 0; steps < 10000 && !machine.Diagnostics().CPUHalted; steps++ {
		if _, err := machine.Step(); err != nil {
			t.Fatal(err)
		}
	}
	snapshot := machine.Diagnostics()
	if !snapshot.CPUHalted || snapshot.VDPRegisters[1]&0x40 != 0 {
		t.Fatalf("out-of-bounds read did not halt before the fill call: %+v", snapshot)
	}
}

func TestRejectedGoBuildPreservesOutput(t *testing.T) {
	t.Setenv("PATH", t.TempDir())
	dir := t.TempDir()
	manifest := writeGoProject(t, dir, `package main
func main() {
	go main()
}
`)
	output := filepath.Join(dir, "existing.sms")
	previous := []byte("existing output")
	if err := os.WriteFile(output, previous, 0o644); err != nil {
		t.Fatal(err)
	}
	if err := rombuild.Build(manifest, output); err == nil {
		t.Fatal("unsupported source was accepted")
	}
	data, err := os.ReadFile(output)
	if err != nil || !bytes.Equal(data, previous) {
		t.Fatalf("failed build changed existing output: %q, %v", data, err)
	}
}

func TestBuildRejectsLegacyProject(t *testing.T) {
	for _, test := range []struct {
		name, manifest, message string
	}{
		{"version 2", `{"version":2,"sources":["main.go"]}`, "must use version 3"},
		{"version 1", `{"version":1,"sources":["main.c"]}`, "must use version 3"},
		{"C source", `{"version":3,"sources":["main.c"]}`, "require Go source files"},
		{"assembly source", `{"version":3,"sources":["startup.s"]}`, "require Go source files"},
	} {
		t.Run(test.name, func(t *testing.T) {
			t.Setenv("PATH", t.TempDir())
			dir := t.TempDir()
			manifest := filepath.Join(dir, "project.json")
			if err := os.WriteFile(manifest, []byte(test.manifest), 0o644); err != nil {
				t.Fatal(err)
			}
			output := filepath.Join(dir, "example.sms")
			if err := rombuild.Build(manifest, output); err == nil || !strings.Contains(err.Error(), test.message) {
				t.Fatalf("Build returned %v, want a diagnostic containing %q", err, test.message)
			}
			if _, err := os.Stat(output); !os.IsNotExist(err) {
				t.Fatalf("rejected build should leave no output, stat returned %v", err)
			}
		})
	}
}

func writeGoProject(t *testing.T, dir, source string) string {
	t.Helper()
	if err := os.WriteFile(filepath.Join(dir, "main.go"), []byte(source), 0o644); err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(dir, "project.json")
	if err := os.WriteFile(path, []byte(`{"version":3,"sources":["main.go"]}`), 0o644); err != nil {
		t.Fatal(err)
	}
	return path
}

// Check both the last directly addressable IX slot and the first wider offset.
func TestGoROMScalarSlots(t *testing.T) {
	manifest := writeGoProject(t, t.TempDir(), `package main
import "github.com/marciodojr/mastersystem-design/romkit/sms"
var word uint16 = 0x1234
func change() uint16 {
    word = 0xffff
    return 0x101
}
func main() {
    var padding [63]uint8
    edge := word
    beyond := edge + 0x100
    word = change()
    if edge == 0x1234 && beyond == 0x1334 && word == 0x101 && padding[62] == 0 {
        sms.FillScreen(12)
    }
}
`)
	checkMode4Frame(t, buildTestROM(t, manifest), func(_, _ int) [3]byte { return [3]byte{0, 255, 0} })
}

func TestGoROMBranchConditions(t *testing.T) {
	manifest := writeGoProject(t, t.TempDir(), `package main
import "github.com/marciodojr/mastersystem-design/romkit/sms"
var high uint16 = 0xffff
var low uint16 = 1
var calls uint8
func touch() bool {
    calls++
    return true
}
func main() {
    max := uint8(high)
    atLimit := max >= 255
    if !atLimit || max < 255 || max != 255 || max+1 != 0 || max == 0 || max > 255 || max <= 254 {
        return
    }
    equal := high == 0xffff
    if !(high > low && low < high) || !equal || high == low || low >= high {
        return
    }
    if (high != low || touch()) && !(high <= low && touch()) &&
        (low >= 1 && high <= 0xffff) && touch() && calls == 1 {
        sms.FillScreen(12)
    }
}
`)
	checkMode4Frame(t, buildTestROM(t, manifest), func(_, _ int) [3]byte { return [3]byte{0, 255, 0} })
}
