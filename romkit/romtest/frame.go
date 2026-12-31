package romtest

import (
	"bytes"
	"testing"

	"github.com/marciodojr/mastersystem-design/internal/emulator"
	"github.com/marciodojr/mastersystem-design/internal/input"
	"github.com/marciodojr/mastersystem-design/internal/romkit/tile"
)

// Advance holds buttons for the given frames and reports any nonzero audio.
func Advance(t *testing.T, machine *emulator.Machine, buttons input.Button, frames int) bool {
	t.Helper()
	machine.SetState(input.Port1, input.ControllerState{Buttons: input.Buttons(buttons)})
	machine.DrainAudio()
	target := machine.FrameNumber() + uint64(frames)
	for machine.FrameNumber() < target {
		if _, err := machine.Step(); err != nil {
			t.Fatal(err)
		}
	}
	for _, sample := range machine.DrainAudio().Samples {
		if sample != 0 {
			return true
		}
	}
	return false
}

// CheckPixels compares a tile in the completed frame against SMS palette values.
func CheckPixels(t *testing.T, machine *emulator.Machine, row, column int, colorAt func(int) byte) {
	t.Helper()
	frame := machine.CompletedFrame()
	for index := range tile.Side * tile.Side {
		value := colorAt(index)
		want := [3]byte{(value & 3) * 85, (value >> 2 & 3) * 85, (value >> 4 & 3) * 85}
		x, y := column*tile.Side+index%tile.Side, row*tile.Side+index/tile.Side
		offset := (y*int(frame.Width) + x) * 3
		if got := [3]byte(frame.Pixels[offset : offset+3]); got != want {
			t.Fatalf("cell (%d, %d) pixel %d = %v, want %v", row, column, index, got, want)
		}
	}
}
func CheckMode4Frame(t *testing.T, image []byte, expected func(x, y int) [3]byte) {
	t.Helper()
	machine, err := emulator.NewROMMachine(emulator.DefaultConfig(), image)
	if err != nil {
		t.Fatal(err)
	}
	CheckMode4Machine(t, machine, expected)
}

func CheckMode4Machine(t *testing.T, machine *emulator.Machine, expected func(x, y int) [3]byte) {
	t.Helper()
	for steps := 0; machine.FrameNumber() < 6 && steps < 300000; steps++ {
		if _, err := machine.Step(); err != nil {
			t.Fatal(err)
		}
	}
	if machine.FrameNumber() != 6 {
		t.Fatalf("expected frame 6, got frame %d", machine.FrameNumber())
	}
	CheckFrame(t, machine, expected)
}

func CheckFrame(t *testing.T, machine *emulator.Machine, expected func(x, y int) [3]byte) {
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
