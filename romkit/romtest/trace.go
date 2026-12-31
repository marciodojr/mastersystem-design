package romtest

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/marciodojr/mastersystem-design/internal/bus"
	"github.com/marciodojr/mastersystem-design/internal/cartridge"
	"github.com/marciodojr/mastersystem-design/internal/cpu/z80"
	"github.com/marciodojr/mastersystem-design/internal/romkit/rombuild/gocompile"
)

// TraceBus records PSG writes and counts video transfers between simulated
// vertical blanks. Controls contains active-low port values, one per update.
// An omitted value releases every button.
type TraceBus struct {
	Memory                 [65536]byte
	Writes                 [][]byte
	Controls               []byte
	VideoWrites, Transfers int
}

func (b *TraceBus) Read(a uint16) byte     { return b.Memory[a] }
func (b *TraceBus) Write(a uint16, v byte) { b.Memory[a] = v }
func (b *TraceBus) ReadPort(port byte) byte {
	if port == 0xbe {
		return 0 // Blank tile data on the audio-only bus.
	}
	// A ready VBlank separates successive updates in these driver-only ROMs.
	if port == 0xdc {
		if len(b.Writes) < len(b.Controls) {
			return b.Controls[len(b.Writes)]
		}
		return 0xff
	}
	if port == 0xbf {
		b.VideoWrites = 0
		b.Writes = append(b.Writes, nil)
	}
	return 0x80
}
func (b *TraceBus) WritePort(port, v byte) {
	if port == 0xbe {
		b.VideoWrites++
		if b.VideoWrites == 32*24*2 {
			b.Transfers++
		}
	}
	if port == 0x7f && len(b.Writes) > 0 {
		i := len(b.Writes) - 1
		b.Writes[i] = append(b.Writes[i], v)
	}
}

// TraceTracks compiles a small sound driver and checks its NTSC update budget.
func TraceTracks(t *testing.T, body string, assets ...gocompile.Asset) [][]byte {
	t.Helper()
	path := filepath.Join(t.TempDir(), "main.go")
	source := `package main
import "github.com/marciodojr/mastersystem-design/romkit/sms"
func main(){` + body + "}"
	if err := os.WriteFile(path, []byte(source), 0644); err != nil {
		t.Fatal(err)
	}
	rom, err := gocompile.Compile([]string{path}, assets...)
	if err != nil {
		t.Fatal(err)
	}
	b := new(TraceBus)
	copy(b.Memory[:], rom)
	cpu := z80.NewCPU(b, b)
	var start, worst uint64
	for i := 0; i < 2000000; i++ {
		before := len(b.Writes)
		ticks := cpu.Step().TotalTStates
		if before != len(b.Writes) || cpu.Halted {
			if before != 0 {
				worst = max(worst, ticks-start)
			}
			start = ticks
		}
		if cpu.Halted {
			t.Logf("slowest update interval including harness: %d T-states", worst)
			if worst >= 59736 {
				t.Fatal("audio exceeded NTSC frame budget")
			}
			return b.Writes
		}
	}
	t.Fatal("track program did not finish")
	return nil
}

// Use the cartridge mapper for complete ROMs, including banked builds.
func (b *TraceBus) Machine(t *testing.T, rom []byte) *z80.CPU {
	t.Helper()
	cart, err := cartridge.Load(rom)
	if err != nil {
		t.Fatal(err)
	}
	system, err := bus.NewSystem(cart, b)
	if err != nil {
		t.Fatal(err)
	}
	return z80.NewCPU(system, system)
}
