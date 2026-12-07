package emulator

import (
	"testing"

	"github.com/marciodojr/mastersystem-design/internal/input"
)

func TestROMMachineRoutesControllerAndSystemPortsByDirection(t *testing.T) {
	machine, err := NewROMMachine(DefaultConfig(), make([]byte, 8*1024))
	if err != nil {
		t.Fatal(err)
	}

	if got := machine.system.ReadPort(0xDC); got != 0xFF {
		t.Fatalf("initial $DC = $%02X, want $FF", got)
	}
	if got := machine.system.ReadPort(0xDD); got != 0xFF {
		t.Fatalf("initial $DD = $%02X, want $FF", got)
	}
	machine.SetState(input.Port1, input.ControllerState{Buttons: input.Buttons(input.ButtonRight)})
	machine.SetState(input.Port2, input.ControllerState{Buttons: input.Buttons(input.Button1)})
	if got := machine.system.ReadPort(0xC0); got != 0xF7 {
		t.Errorf("mirrored Port A read = $%02X, want $F7", got)
	}
	if got := machine.system.ReadPort(0xFF); got != 0xFB {
		t.Errorf("mirrored Port B read = $%02X, want $FB", got)
	}

	for address := 0xC0; address <= 0xFF; address++ {
		machine.system.WritePort(uint8(address), 0x00)
	}
	if got := machine.system.ReadPort(0xDC); got != 0xF7 {
		t.Errorf("controller-range writes changed $DC to $%02X, want $F7", got)
	}
	if got := machine.system.ReadPort(0xDD); got != 0xFB {
		t.Errorf("controller-range writes changed $DD to $%02X, want $FB", got)
	}

	machine.system.WritePort(0x01, 0x00)
	if got := machine.system.ReadPort(0xDC); got != 0xD7 {
		t.Errorf("$3F mirror write did not set Port A output low: $DC=$%02X, want $D7", got)
	}
	if got := machine.system.ReadPort(0xDD); got != 0x33 {
		t.Errorf("$3F mirror write did not set Port B TR/TH low: $DD=$%02X, want $33", got)
	}
	for address := 0x01; address <= 0x3F; address++ {
		if got := machine.system.ReadPort(uint8(address)); got != 0xFF {
			t.Errorf("read from $3F alias $%02X = $%02X, want $FF", address, got)
		}
	}

	for _, address := range []uint8{0x3E} {
		if got := machine.system.ReadPort(address); got != 0xFF {
			t.Errorf("unimplemented ReadPort($%02X) = $%02X, want $FF", address, got)
		}
	}
	beforeDC, beforeDD := machine.system.ReadPort(0xDC), machine.system.ReadPort(0xDD)
	machine.system.WritePort(0x3E, 0xFF)
	for address := 0x40; address <= 0x7F; address++ {
		machine.system.WritePort(uint8(address), 0xFF)
	}
	if got := machine.system.ReadPort(0xDC); got != beforeDC {
		t.Errorf("unimplemented low-port writes changed $DC to $%02X, want $%02X", got, beforeDC)
	}
	if got := machine.system.ReadPort(0xDD); got != beforeDD {
		t.Errorf("unimplemented low-port writes changed $DD to $%02X, want $%02X", got, beforeDD)
	}
	if got := machine.video.Register(0); got != 0x04 {
		t.Errorf("unimplemented writes changed VDP register 0 to $%02X, want startup $04", got)
	}
}

func TestROMMachineCounterReadMirrorsUseAddressParity(t *testing.T) {
	machine, err := NewROMMachine(DefaultConfig(), make([]byte, 8*1024))
	if err != nil {
		t.Fatal(err)
	}
	machine.video.Advance(uint64(100*NTSCPixelPositionsLine+254) * 2)
	machine.video.LatchHCounter()

	for address := 0x40; address <= 0x7F; address++ {
		want := machine.video.ReadVCounter()
		if address&1 != 0 {
			want = machine.video.ReadHCounter()
		}
		if got := machine.system.ReadPort(uint8(address)); got != want {
			t.Errorf("ReadPort($%02X) = $%02X, want counter $%02X", address, got, want)
		}
	}
}

func TestROMMachineCounterReadsAndTHCaptureUseInstructionStepBoundary(t *testing.T) {
	rom := make([]byte, 8*1024)
	copy(rom, []byte{0xD3, 0x3F})
	writeMachine, err := NewROMMachine(DefaultConfig(), rom)
	if err != nil {
		t.Fatal(err)
	}
	writeMachine.video.Advance(37 * 2)
	if _, err := writeMachine.Step(); err != nil {
		t.Fatal(err)
	}
	if got := writeMachine.system.ReadPort(0x7F); got != 0x12 {
		t.Fatalf("H after CPU OUT capture = $%02X, want pre-advance pixel 37 >> 1 = $12", got)
	}
	if writeMachine.Now() == 0 {
		t.Fatal("CPU OUT did not advance machine time after its instruction-boundary capture")
	}

	readROM := make([]byte, 8*1024)
	copy(readROM, []byte{0xDB, 0x40})
	readMachine, err := NewROMMachine(DefaultConfig(), readROM)
	if err != nil {
		t.Fatal(err)
	}
	readMachine.video.Advance(uint64(218*NTSCPixelPositionsLine+335) * 2)
	if _, err := readMachine.Step(); err != nil {
		t.Fatal(err)
	}
	if readMachine.cpu.A != 0xDA {
		t.Fatalf("CPU IN at line boundary = $%02X, want beginning-of-step V value $DA", readMachine.cpu.A)
	}
	if got := readMachine.system.ReadPort(0x40); got != 0xD5 {
		t.Fatalf("V after aggregate step crossed into line 219 = $%02X, want $D5", got)
	}
}

func TestROMMachineForwardsEitherEffectiveTHTransitionToVDP(t *testing.T) {
	machine, err := NewROMMachine(DefaultConfig(), make([]byte, 8*1024))
	if err != nil {
		t.Fatal(err)
	}
	transitions := []struct {
		pixel   uint64
		control byte
		want    byte
	}{
		{32, 0x00, 0x10},
		{254, 0x20, 0x7F},
		{340, 0xA0, 0xAA},
	}
	var currentPosition uint64
	for _, transition := range transitions {
		machine.video.Advance((transition.pixel - currentPosition) * 2)
		currentPosition = transition.pixel
		machine.system.WritePort(0x3F, transition.control)
		if got := machine.system.ReadPort(0x7F); got != transition.want {
			t.Errorf("H after $3F=$%02X at pixel %d = $%02X, want $%02X", transition.control, transition.pixel, got, transition.want)
		}
	}
}

func TestROMMachineCPUINOUTUsesControllerAndSystemPortRouting(t *testing.T) {
	rom := make([]byte, 8*1024)
	copy(rom, []byte{
		0x3E, 0x00,
		0xD3, 0x1D,
		0xDB, 0xDD,
	})
	machine, err := NewROMMachine(DefaultConfig(), rom)
	if err != nil {
		t.Fatal(err)
	}
	for index := 0; index < 3; index++ {
		if _, err := machine.Step(); err != nil {
			t.Fatalf("Step %d: %v", index, err)
		}
	}
	if machine.cpu.A != 0x37 {
		t.Fatalf("CPU IN from $DD = $%02X, want released inputs and fixed SMS II bits $37", machine.cpu.A)
	}

	inputROM := make([]byte, 8*1024)
	copy(inputROM, []byte{0xDB, 0xDC, 0xDB, 0xDC})
	inputMachine, err := NewROMMachine(DefaultConfig(), inputROM)
	if err != nil {
		t.Fatal(err)
	}
	inputMachine.SetState(input.Port1, input.ControllerState{Buttons: input.Buttons(input.ButtonRight)})
	if _, err := inputMachine.Step(); err != nil {
		t.Fatal(err)
	}
	if inputMachine.cpu.A != 0xF7 {
		t.Fatalf("first CPU IN = $%02X, want $F7", inputMachine.cpu.A)
	}
	inputMachine.SetState(input.Port1, input.ControllerState{Buttons: input.Buttons(input.ButtonUp)})
	if _, err := inputMachine.Step(); err != nil {
		t.Fatal(err)
	}
	if inputMachine.cpu.A != 0xFE {
		t.Fatalf("next CPU IN after state update = $%02X, want $FE", inputMachine.cpu.A)
	}
}

func TestROMMachineResetReleasesControllerAndSystemPortState(t *testing.T) {
	machine, err := NewROMMachine(DefaultConfig(), make([]byte, 8*1024))
	if err != nil {
		t.Fatal(err)
	}
	machine.SetState(input.Port1, input.ControllerState{Buttons: input.Buttons(input.ButtonUp | input.Button2)})
	machine.SetState(input.Port2, input.ControllerState{Buttons: input.Buttons(input.ButtonDown | input.Button2)})
	machine.system.WritePort(0x3F, 0x00)

	machine.Reset()
	if got := machine.system.ReadPort(0xDC); got != 0xFF {
		t.Errorf("$DC after reset = $%02X, want $FF", got)
	}
	if got := machine.system.ReadPort(0xDD); got != 0xFF {
		t.Errorf("$DD after reset = $%02X, want $FF", got)
	}
	machine.SetState(input.Port1, input.ControllerState{Buttons: input.Buttons(input.Button2)})
	machine.SetState(input.Port2, input.ControllerState{Buttons: input.Buttons(input.Button2)})
	if got := machine.system.ReadPort(0xDC); got&0x20 != 0 {
		t.Errorf("Port A TR did not reset to input mode: $DC=$%02X", got)
	}
	if got := machine.system.ReadPort(0xDD); got&0xC8 != 0xC0 {
		t.Errorf("Port B TR/TH did not reset to input mode: $DD=$%02X", got&0xC8)
	}
}

func TestROMMachineControllerAndSystemAccessesPreserveVDPState(t *testing.T) {
	machine, err := NewROMMachine(DefaultConfig(), make([]byte, 8*1024))
	if err != nil {
		t.Fatal(err)
	}
	machine.system.WritePort(0xBF, 0x04)
	machine.system.WritePort(0xBF, 0x80)
	if got := machine.video.Register(0); got != 0x04 {
		t.Fatalf("VDP control alias set register 0 to $%02X, want $04", got)
	}

	machine.SetState(input.Port1, input.ControllerState{Buttons: input.Buttons(input.ButtonRight)})
	if got := machine.system.ReadPort(0xC0); got != 0xF7 {
		t.Fatalf("controller read during VDP use = $%02X, want $F7", got)
	}
	machine.system.WritePort(0x1F, 0x00)
	machine.system.WritePort(0x50, 0xFF)
	if got := machine.video.Register(0); got != 0x04 {
		t.Errorf("controller/PSG writes changed VDP register 0 to $%02X", got)
	}

	machine.system.WritePort(0x9E, 0x5A)
	machine.system.WritePort(0x9F, 0x00)
	machine.system.WritePort(0x9F, 0x40)
	if got := machine.system.ReadPort(0xBE); got != 0x5A {
		t.Errorf("VDP data alias after mixed routing = $%02X, want $5A", got)
	}
}
