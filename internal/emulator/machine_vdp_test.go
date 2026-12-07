package emulator

import (
	"bytes"
	"testing"
)

func TestMachineFrameNumberTracksVDPAndReset(t *testing.T) {
	machine, err := NewROMMachine(DefaultConfig(), make([]byte, 8*1024))
	if err != nil {
		t.Fatal(err)
	}
	if machine.FrameNumber() != 0 || machine.CompletedFrame().Pixels != nil {
		t.Fatal("new machine reports a completed frame")
	}
	machine.video.Advance(uint64(NTSCFrameTicks))
	if machine.FrameNumber() != 1 {
		t.Fatalf("machine frame number = %d, want 1", machine.FrameNumber())
	}
	machine.Reset()
	if machine.FrameNumber() != 0 || machine.CompletedFrame().Pixels != nil {
		t.Fatalf("machine frame state after reset: number=%d", machine.FrameNumber())
	}
}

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
	if got := machine.system.ReadPort(0x7E); got != 0x00 {
		t.Fatalf("even V/H/PSG alias read = %#02x, want current V counter $00", got)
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

func TestMachineDiagnosticsDoNotChangeTicksOrFrameOutput(t *testing.T) {
	observed, err := NewROMMachine(DefaultConfig(), make([]byte, 8*1024))
	if err != nil {
		t.Fatal(err)
	}
	control, err := NewROMMachine(DefaultConfig(), make([]byte, 8*1024))
	if err != nil {
		t.Fatal(err)
	}
	for index := 0; index < 32; index++ {
		before := observed.Diagnostics()
		observedStep, err := observed.Step()
		if err != nil {
			t.Fatal(err)
		}
		controlStep, err := control.Step()
		if err != nil {
			t.Fatal(err)
		}
		if observedStep != controlStep || before.Ticks != Tick(index*12) {
			t.Fatalf("step %d changed under observation: observed=%+v control=%+v snapshot=%+v", index, observedStep, controlStep, before)
		}
	}
	observed.video.Advance(uint64(NTSCFrameTicks))
	control.video.Advance(uint64(NTSCFrameTicks))
	observedFrame := observed.CompletedFrame()
	controlFrame := control.CompletedFrame()
	if observed.Now() != control.Now() || observed.FrameNumber() != control.FrameNumber() || !bytes.Equal(observedFrame.Pixels, controlFrame.Pixels) {
		t.Fatal("diagnostic observation changed machine ticks, frame number, or frame pixels")
	}
	snapshot := observed.Diagnostics()
	if !snapshot.HasFrame || snapshot.Frame != observed.FrameNumber() || snapshot.PC != observed.cpu.PC || snapshot.Ticks != observed.Now() {
		t.Fatalf("diagnostic snapshot does not match machine state: %+v", snapshot)
	}
	var nonBlack uint32
	for index := 0; index+2 < len(observedFrame.Pixels); index += 3 {
		if observedFrame.Pixels[index]|observedFrame.Pixels[index+1]|observedFrame.Pixels[index+2] != 0 {
			nonBlack++
		}
	}
	if snapshot.NonBlackPixels != nonBlack {
		t.Fatalf("reported non-black pixels = %d, want frame count %d", snapshot.NonBlackPixels, nonBlack)
	}
}
