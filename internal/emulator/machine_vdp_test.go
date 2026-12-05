package emulator

import (
	"testing"
)

func TestROMMachineRoutesMirroredVDPPortsAndPreservesStepTiming(t *testing.T) {
	rom := make([]byte, 8*1024)
	copy(rom, []byte{
		0x3E, 0x00, // LD A,$00
		0xD3, 0x9F, // OUT ($9F),A: mirrored control port, first command byte
		0x3E, 0x40, // LD A,$40
		0xD3, 0x9F, // OUT ($9F),A: VRAM write command at address zero
		0x3E, 0x5A, // LD A,$5A
		0xD3, 0x9E, // OUT ($9E),A: mirrored data port
	})
	machine, err := NewROMMachine(DefaultConfig(), rom)
	if err != nil {
		t.Fatal(err)
	}
	var expectedTicks Tick
	for index := 0; index < 6; index++ {
		result, err := machine.Step()
		if err != nil {
			t.Fatalf("Step %d: %v", index, err)
		}
		expectedTicks += Tick(result.MachineTicks)
	}
	machine.system.WritePort(0xBF, 0x00)
	machine.system.WritePort(0xBF, 0x00)
	if got := machine.system.ReadPort(0xBE); got != 0x5A {
		t.Fatalf("CPU mirrored VDP write/readback = %#02x, want %#02x", got, 0x5A)
	}
	if machine.Now() != expectedTicks || expectedTicks != 162 {
		t.Fatalf("machine/device ticks = %d, want exact instruction total 162", machine.Now())
	}

	machine.system.WritePort(0x7F, 0xFF)
	if got := machine.system.ReadPort(0x7E); got != 0xFF {
		t.Fatalf("unhandled V/H/PSG alias read = %#02x, want unhandled-port value $FF", got)
	}
	if machine.video.Register(0) != 0x04 {
		t.Fatalf("unrelated port changed VDP register 0 to %#02x", machine.video.Register(0))
	}
}

func TestVDPInterruptRaisedDuringAdvanceIsSampledNextStep(t *testing.T) {
	rom := make([]byte, 8*1024)
	device, err := NewROMMachine(DefaultConfig(), rom)
	if err != nil {
		t.Fatal(err)
	}
	device.system.WritePort(0xBF, 0x14)
	device.system.WritePort(0xBF, 0x80)
	device.cpu.IFF1 = true
	device.cpu.IFF2 = true
	device.cpu.IM = 1

	for index := 0; index < 57; index++ {
		if _, err := device.Step(); err != nil {
			t.Fatalf("NOP %d: %v", index, err)
		}
	}
	if device.Now() != 684 || device.cpu.PC != 57 || !device.video.InterruptRequested() || !device.cpu.IRQ {
		t.Fatalf("VDP IRQ boundary: ticks=%d PC=%#04x VDPIRQ=%v CPUIRQ=%v", device.Now(), device.cpu.PC, device.video.InterruptRequested(), device.cpu.IRQ)
	}

	second, err := device.Step()
	if err != nil {
		t.Fatal(err)
	}
	if second.TStates != 13 || device.cpu.PC != 0x38 {
		t.Fatalf("next step did not accept IM 1 VDP IRQ: result %+v PC=%#04x", second, device.cpu.PC)
	}
}
