package rombuild_test

import (
	"testing"

	"github.com/marciodojr/mastersystem-design/internal/emulator"
	"github.com/marciodojr/mastersystem-design/internal/input"
	"github.com/marciodojr/mastersystem-design/romkit/romtest"
)

func TestGoROMControllerButtons(t *testing.T) {
	t.Setenv("PATH", t.TempDir())
	manifest := writeGoProject(t, t.TempDir(), `package main
import "github.com/marciodojr/mastersystem-design/romkit/sms"
func main() {
	var color uint8
	if sms.Button1Pressed() { color = color | 1 }
	if sms.Button2Pressed() { color = color | 2 }
	if sms.Player2Button1Pressed() { color = color | 4 }
	if sms.Player2Button2Pressed() { color = color | 16 }
	sms.FillScreen(color)
}
`)
	rom := romtest.Build(t, manifest)
	for _, test := range []struct {
		name   string
		p1, p2 input.Buttons
		rgb    [3]byte
	}{
		{"released", 0, 0, [3]byte{}},
		{"player 1 button 1", input.Buttons(input.Button1), 0, [3]byte{85, 0, 0}},
		{"player 1 button 2", input.Buttons(input.Button2), 0, [3]byte{170, 0, 0}},
		{"player 2 button 1", 0, input.Buttons(input.Button1), [3]byte{0, 85, 0}},
		{"player 2 button 2", 0, input.Buttons(input.Button2), [3]byte{0, 0, 85}},
		{"simultaneous", input.Buttons(input.Button1 | input.Button2), input.Buttons(input.Button1 | input.Button2), [3]byte{255, 85, 85}},
		{"directions are separate", input.Buttons(input.ButtonRight), input.Buttons(input.ButtonLeft | input.ButtonDown), [3]byte{}},
	} {
		t.Run(test.name, func(t *testing.T) {
			machine, err := emulator.NewROMMachine(emulator.DefaultConfig(), rom)
			if err != nil {
				t.Fatal(err)
			}
			machine.SetState(input.Port1, input.ControllerState{Buttons: test.p1})
			machine.SetState(input.Port2, input.ControllerState{Buttons: test.p2})
			romtest.CheckMode4Machine(t, machine, func(_, _ int) [3]byte { return test.rgb })
		})
	}
}
