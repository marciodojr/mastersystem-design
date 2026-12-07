package input

import "testing"

func TestPortsMapEveryButtonActiveLow(t *testing.T) {
	cases := []struct {
		name   string
		port   Port
		button Button
		wantDC byte
		wantDD byte
	}{
		{"Port1 up", Port1, ButtonUp, 0xFE, 0xFF},
		{"Port1 down", Port1, ButtonDown, 0xFD, 0xFF},
		{"Port1 left", Port1, ButtonLeft, 0xFB, 0xFF},
		{"Port1 right", Port1, ButtonRight, 0xF7, 0xFF},
		{"Port1 Button1", Port1, Button1, 0xEF, 0xFF},
		{"Port1 Button2", Port1, Button2, 0xDF, 0xFF},
		{"Port2 up", Port2, ButtonUp, 0xBF, 0xFF},
		{"Port2 down", Port2, ButtonDown, 0x7F, 0xFF},
		{"Port2 left", Port2, ButtonLeft, 0xFF, 0xFE},
		{"Port2 right", Port2, ButtonRight, 0xFF, 0xFD},
		{"Port2 Button1", Port2, Button1, 0xFF, 0xFB},
		{"Port2 Button2", Port2, Button2, 0xFF, 0xF7},
	}

	for _, test := range cases {
		t.Run(test.name, func(t *testing.T) {
			ports := NewPorts()
			ports.SetState(test.port, ControllerState{Buttons: Buttons(test.button)})
			if got := ports.ReadPort(0xDC); got != test.wantDC {
				t.Errorf("ReadPort($DC) = $%02X, want $%02X", got, test.wantDC)
			}
			if got := ports.ReadPort(0xDD); got != test.wantDD {
				t.Errorf("ReadPort($DD) = $%02X, want $%02X", got, test.wantDD)
			}
		})
	}
}

func TestPortsCombineButtonsAndKeepControllerStatesIndependent(t *testing.T) {
	ports := NewPorts()
	ports.SetState(Port1, ControllerState{Buttons: Buttons(ButtonRight | Button2)})
	ports.SetState(Port2, ControllerState{Buttons: Buttons(ButtonUp | ButtonLeft | Button1)})
	if got := ports.ReadPort(0xDC); got != 0x97 {
		t.Fatalf("combined ReadPort($DC) = $%02X, want $97", got)
	}
	if got := ports.ReadPort(0xDD); got != 0xFA {
		t.Fatalf("combined ReadPort($DD) = $%02X, want $FA", got)
	}

	ports.SetState(Port1, ControllerState{Buttons: Buttons(Button1)})
	if got := ports.ReadPort(0xDC); got != 0xAF {
		t.Errorf("replaced Port1 ReadPort($DC) = $%02X, want $AF", got)
	}
	if got := ports.ReadPort(0xDD); got != 0xFA {
		t.Errorf("Port1 update changed Port2 ReadPort($DD) = $%02X, want $FA", got)
	}
}

func TestPortsKeepLogicalButtonsAndControlLatchIndependent(t *testing.T) {
	ports := NewPorts()
	ports.SetState(Port1, ControllerState{Buttons: Buttons(Button2)})
	ports.WritePort(0x3F, 0x00)
	if got := ports.ReadPort(0xDC); got&0x20 != 0 {
		t.Fatalf("output-low TR after control write = $%02X, want low", got)
	}

	ports.SetState(Port1, ControllerState{Buttons: Buttons(Button1 | Button2)})
	if got := ports.ReadPort(0xDC); got != 0xCF {
		t.Fatalf("button update changed $3F outputs: $DC=$%02X, want $CF", got)
	}
	ports.SetState(Port2, ControllerState{Buttons: Buttons(Button1)})
	if got := ports.ReadPort(0xDD); got != 0x33 {
		t.Fatalf("controller update changed $3F outputs: $DD=$%02X, want $33", got)
	}

	ports.WritePort(0x3F, 0xFF)
	if got := ports.ReadPort(0xDC); got != 0xCF {
		t.Fatalf("control update changed logical buttons: $DC=$%02X, want $CF", got)
	}
	if got := ports.ReadPort(0xDD); got != 0xFB {
		t.Fatalf("control update changed logical buttons: $DD=$%02X, want $FB", got)
	}
}

func TestPortsReadMirrorsAndIgnoreUnclaimedWrites(t *testing.T) {
	ports := NewPorts()
	ports.SetState(Port1, ControllerState{Buttons: Buttons(ButtonUp | Button1)})
	ports.SetState(Port2, ControllerState{Buttons: Buttons(ButtonDown | ButtonRight)})
	wantDC, wantDD := ports.ReadPort(0xDC), ports.ReadPort(0xDD)

	for address := 0xC0; address <= 0xFE; address += 2 {
		if got := ports.ReadPort(uint8(address)); got != wantDC {
			t.Errorf("ReadPort($%02X) = $%02X, want $%02X", address, got, wantDC)
		}
	}
	for address := 0xC1; address <= 0xFF; address += 2 {
		if got := ports.ReadPort(uint8(address)); got != wantDD {
			t.Errorf("ReadPort($%02X) = $%02X, want $%02X", address, got, wantDD)
		}
	}
	for address := 0; address < 0xC0; address++ {
		if got := ports.ReadPort(uint8(address)); got != 0xFF {
			t.Errorf("ReadPort($%02X) = $%02X, want $FF", address, got)
		}
	}

	for address := 0xC0; address <= 0xFF; address++ {
		ports.WritePort(uint8(address), 0x00)
	}
	if got := ports.ReadPort(0xDC); got != wantDC {
		t.Errorf("controller state changed after controller-range writes: $DC=$%02X, want $%02X", got, wantDC)
	}
	if got := ports.ReadPort(0xDD); got != wantDD {
		t.Errorf("controller state changed after controller-range writes: $DD=$%02X, want $%02X", got, wantDD)
	}
}

func TestPortsControlWriteMirrorsAndReadFallback(t *testing.T) {
	for address := 0x01; address <= 0x3F; address += 2 {
		value := byte(address * 37)
		ports := NewPorts()
		ports.WritePort(uint8(address), value)

		canonical := NewPorts()
		canonical.WritePort(0x3F, value)
		for _, controllerPort := range []uint8{0xDC, 0xDD} {
			if got, want := ports.ReadPort(controllerPort), canonical.ReadPort(controllerPort); got != want {
				t.Errorf("write $%02X=$%02X yields ReadPort($%02X)=$%02X, canonical gives $%02X", address, value, controllerPort, got, want)
			}
		}
	}

	ports := NewPorts()
	for address := 0x01; address <= 0x3F; address++ {
		if got := ports.ReadPort(uint8(address)); got != 0xFF {
			t.Errorf("ReadPort($%02X) = $%02X, want write-only fallback $FF", address, got)
		}
	}
}

func TestPortsResolveTRAndTHFromDirectionAndOutputLatches(t *testing.T) {
	ports := NewPorts()
	ports.SetState(Port1, ControllerState{Buttons: Buttons(Button2)})
	ports.SetState(Port2, ControllerState{Buttons: Buttons(Button2)})
	if got := ports.ReadPort(0xDC); got&0x20 != 0 {
		t.Errorf("input Port1 TR bit = $%02X, want active-low Button2", got)
	}
	if got := ports.ReadPort(0xDD); got&0xC8 != 0xC0 {
		t.Errorf("input Port2 TR and TH bits = $%02X, want TR low and TH high", got&0xC8)
	}
	if got := ports.ReadPort(0xDD); got&0x30 != 0x30 {
		t.Errorf("SMS II fixed bits 4-5 = $%02X, want both high", got&0x30)
	}

	lines := []struct {
		name      string
		direction uint8
		output    uint8
		port      uint8
		bit       uint8
	}{
		{"Port1 TR", 0, 4, 0xDC, 5},
		{"Port1 TH", 1, 5, 0xDD, 6},
		{"Port2 TR", 2, 6, 0xDD, 3},
		{"Port2 TH", 3, 7, 0xDD, 7},
	}
	for _, line := range lines {
		t.Run(line.name, func(t *testing.T) {
			for _, high := range []bool{false, true} {
				control := byte(0xFF &^ ((1 << line.direction) | (1 << line.output)))
				if high {
					control |= 1 << line.output
				}
				ports := NewPorts()
				ports.SetState(Port1, ControllerState{Buttons: Buttons(Button2)})
				ports.SetState(Port2, ControllerState{Buttons: Buttons(Button2)})
				ports.WritePort(0x3F, control)
				got := ports.ReadPort(line.port)
				mask := byte(1 << line.bit)
				if (got&mask != 0) != high {
					t.Errorf("control $%02X line read $%02X, want bit %d high=%t", control, got, line.bit, high)
				}
			}
		})
	}
}

func TestPortsReportOnlyEffectiveTHTransitions(t *testing.T) {
	ports := NewPorts()
	if ports.WritePort(0x3F, 0xDF) {
		t.Fatal("changing the Port A TH output latch while it is input reported a transition")
	}
	if ports.WritePort(0x3F, 0xFF) {
		t.Fatal("restoring an input-mode TH output latch reported a transition")
	}
	if ports.WritePort(0x3F, 0xA8) {
		t.Fatal("switching Port A TH from input-high to output-high reported a transition")
	}
	if !ports.WritePort(0x3F, 0x00) {
		t.Fatal("driving both TH lines low did not report transitions")
	}
	if ports.WritePort(0x3F, 0x00) {
		t.Fatal("rewriting unchanged TH levels reported a transition")
	}
	if !ports.WritePort(0x3F, 0x20) {
		t.Fatal("driving Port A TH high did not report its rising transition")
	}
	if !ports.WritePort(0x3F, 0xA0) {
		t.Fatal("driving Port B TH high did not report its rising transition")
	}
	if !ports.WritePort(0x3F, 0x80) {
		t.Fatal("driving Port A TH low did not report its falling transition")
	}
	if !ports.WritePort(0x3F, 0xFF) {
		t.Fatal("changing Port A TH from output-low to input-high did not report a transition")
	}
}

func TestPortsResetReleasesControllersAndControlState(t *testing.T) {
	ports := NewPorts()
	ports.SetState(Port1, ControllerState{Buttons: Buttons(ButtonUp | Button2)})
	ports.SetState(Port2, ControllerState{Buttons: Buttons(ButtonDown | Button1)})
	ports.WritePort(0x3F, 0x00)
	if got := ports.ReadPort(0xDC); got == 0xFF {
		t.Fatal("pre-reset held/output state unexpectedly reads as released")
	}

	ports.Reset()
	if got := ports.ReadPort(0xDC); got != 0xFF {
		t.Errorf("ReadPort($DC) after reset = $%02X, want $FF", got)
	}
	if got := ports.ReadPort(0xDD); got != 0xFF {
		t.Errorf("ReadPort($DD) after reset = $%02X, want $FF", got)
	}
	ports.SetState(Port1, ControllerState{Buttons: Buttons(Button2)})
	ports.SetState(Port2, ControllerState{Buttons: Buttons(Button2)})
	if got := ports.ReadPort(0xDC); got&0x20 != 0 {
		t.Errorf("Port1 TR after reset did not return to input: $DC=$%02X", got)
	}
	if got := ports.ReadPort(0xDD); got&0xC8 != 0xC0 {
		t.Errorf("Port2 TR/TH after reset = $%02X, want TR input low and TH inputs high", got&0xC8)
	}
}
