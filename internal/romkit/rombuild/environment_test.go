package rombuild_test

import (
	"bytes"
	"encoding/binary"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/marciodojr/mastersystem-design/internal/cpu/z80"
	"github.com/marciodojr/mastersystem-design/internal/romkit/rombuild"
	"github.com/marciodojr/mastersystem-design/internal/romkit/rombuild/gocompile"
	"github.com/marciodojr/mastersystem-design/internal/romkit/tilemap"
	"github.com/marciodojr/mastersystem-design/romkit/romtest"
)

func TestEnvironmentReader(t *testing.T) {
	path := filepath.Join(t.TempDir(), "main.go")
	const source = `package main
import "github.com/marciodojr/mastersystem-design/romkit/sms"
var result [5]uint16
func main() {
 result[0] = sms.EnvironmentFlags(Start, 0)
 result[1] = sms.EnvironmentFlags(Start, 767)
 result[2] = sms.EnvironmentFlags(End, 0)
 result[3] = sms.EnvironmentFlags(End, 767)
 result[4] = 123
 result[4] = sms.EnvironmentFlags(Start, 768)
 result[4] = 456
}`
	if err := os.WriteFile(path, []byte(source), 0600); err != nil {
		t.Fatal(err)
	}
	first, last := make([]byte, tilemap.EnvironmentSize), make([]byte, tilemap.EnvironmentSize)
	first[0], first[len(first)-2] = 255, 1
	var compactTicks uint64
	for _, flags := range []uint16{255, 256} {
		binary.LittleEndian.PutUint16(last[len(last)-2:], flags)
		code, usage, err := gocompile.CompileWithUsage([]string{path},
			gocompile.Asset{Name: "Start", Kind: "environment", Data: first},
			gocompile.Asset{Name: "End", Kind: "environment", Data: last})
		if err != nil {
			t.Fatal(err)
		}
		wantBytes := tilemap.EnvironmentSize
		if flags == 256 {
			wantBytes *= 2
		}
		if usage.AssetBytes != wantBytes {
			t.Fatalf("flags %d: linked %d bytes, want %d", flags, usage.AssetBytes, wantBytes)
		}
		b := new(romtest.TraceBus)
		copy(b.Memory[:], code)
		cpu := z80.NewCPU(b, b)
		for i := 0; i < 2000 && !cpu.Halted; i++ {
			cpu.Step()
		}
		if !cpu.Halted {
			t.Fatal("invalid cell did not trap")
		}
		for i, want := range []uint16{255, 1, 0, flags, 123} {
			if got := binary.LittleEndian.Uint16(b.Memory[0xc000+2*i:]); got != want {
				t.Fatalf("flags %d: result[%d] = %d, want %d", flags, i, got, want)
			}
		}
		if flags == 255 {
			compactTicks = cpu.TotalTStates()
		} else if cpu.TotalTStates() != compactTicks {
			t.Fatalf("environment reader timing changed: byte %d, word %d", compactTicks, cpu.TotalTStates())
		}
	}
}

// Fill the image exactly with word exports whose linked representation is smaller.
func TestEnvironmentCapacity(t *testing.T) {
	root := t.TempDir()
	write := func(name string, data []byte) {
		t.Helper()
		if err := os.WriteFile(filepath.Join(root, name), data, 0600); err != nil {
			t.Fatal(err)
		}
	}
	write("main.go", []byte("package main\nfunc main(){}"))
	write("project.json", []byte(`{"version":3,"sources":["main.go"],"assets":[
 {"type":"environment","name":"First","path":"first.bin"},
 {"type":"tiles","name":"Tiles","path":"tiles.bin"},
 {"type":"environment","name":"Last","path":"last.bin"},
 {"type":"psg","name":"Cue","path":"cue.bin"}]}`))
	grid := make([]byte, tilemap.EnvironmentSize)
	write("first.bin", grid)
	write("last.bin", grid)
	write("tiles.bin", make([]byte, 32))
	write("cue.bin", []byte{0})
	output := filepath.Join(root, "game.sms")
	build := func() (rombuild.Usage, error) {
		return rombuild.BuildWithUsage(filepath.Join(root, "project.json"), output)
	}
	u, err := build()
	if err != nil {
		t.Fatal(err)
	}
	// Leave at least 32 bytes for a variable-length PSG record after
	// allocating whole tile patterns. The terminator is already counted.
	n := u.RemainingBytes() + 32
	write("tiles.bin", make([]byte, (n/32-1)*32))
	cue := func(extra int) {
		count := n%32 + 32 + extra - 2
		write("cue.bin", append([]byte{1, byte(count)}, make([]byte, count+1)...))
	}
	cue(0)
	if u, err = build(); err != nil || u.RemainingBytes() != 0 {
		t.Fatalf("exact fit: %v %v", u, err)
	}
	image, err := os.ReadFile(output)
	if err != nil {
		t.Fatal(err)
	}
	assertFailure := func(message string) {
		t.Helper()
		if _, err := build(); err == nil || !strings.Contains(err.Error(), message) {
			t.Fatalf("want %q, got %v", message, err)
		}
		if after, err := os.ReadFile(output); err != nil || !bytes.Equal(image, after) {
			t.Fatalf("failed build changed output: %v", err)
		}
	}
	cue(1)
	assertFailure("exceeds cartridge capacity by 1 ")
	cue(0)
	grid[len(grid)-1] = 1
	write("last.bin", grid)
	assertFailure("16-bit environment flags")
	write("last.bin", grid[:len(grid)-1])
	assertFailure("environment requires")
}
