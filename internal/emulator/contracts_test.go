package emulator

import (
	"math"
	"reflect"
	"strings"
	"testing"

	"github.com/marciodojr/mastersystem-design/internal/audio"
	"github.com/marciodojr/mastersystem-design/internal/cpu/z80"
	"github.com/marciodojr/mastersystem-design/internal/input"
	"github.com/marciodojr/mastersystem-design/internal/vdp"
)

type fakeClockedDevice struct {
	resets   int
	advances []Tick
}

type machineTestDevice struct {
	name       string
	log        *[]string
	requested  bool
	setOnStep  bool
	advances   []Tick
	resetCount int
}

func (device *machineTestDevice) Reset() {
	device.resetCount++
	device.requested = false
	device.advances = nil
	if device.log != nil {
		*device.log = append(*device.log, "reset:"+device.name)
	}
}

func (device *machineTestDevice) Advance(ticks Tick) {
	device.advances = append(device.advances, ticks)
	if device.log != nil {
		*device.log = append(*device.log, "advance:"+device.name)
	}
	if device.setOnStep {
		device.requested = true
	}
}

func (device *machineTestDevice) InterruptRequested() bool {
	return device.requested
}

func (device *fakeClockedDevice) Reset() {
	device.resets++
}

func (device *fakeClockedDevice) Advance(ticks Tick) {
	device.advances = append(device.advances, ticks)
}

type fakeMemory struct{}

func (fakeMemory) Read(uint16) byte   { return 0 }
func (fakeMemory) Write(uint16, byte) {}

type fakeIO struct{}

func (fakeIO) ReadPort(uint8) uint8   { return 0 }
func (fakeIO) WritePort(uint8, uint8) {}

var _ z80.Memory = fakeMemory{}
var _ z80.IO = fakeIO{}

type fakeControllerSink struct {
	port  input.Port
	state input.ControllerState
}

func (sink *fakeControllerSink) SetState(port input.Port, state input.ControllerState) {
	sink.port = port
	sink.state = state
}

type fakeFrameSource struct {
	frame vdp.Frame
}

func (source fakeFrameSource) CompletedFrame() vdp.Frame { return source.frame }

type fakeAudioSource struct {
	batch audio.Batch
}

func (source fakeAudioSource) DrainAudio() audio.Batch { return source.batch }

var _ input.ControllerSink = (*fakeControllerSink)(nil)
var _ vdp.FrameSource = fakeFrameSource{}
var _ audio.BatchSource = fakeAudioSource{}

func TestSMSIINTSCProfileUsesExactIntegerTiming(t *testing.T) {
	profile := SMSIINTSCProfile()
	if err := profile.Validate(); err != nil {
		t.Fatal(err)
	}
	if profile.Model != ModelSMSII || profile.Region != RegionNTSC || profile.VDP != VDP3155246 || profile.DisplayMode != DisplayMode4 {
		t.Fatalf("unexpected hardware profile: %+v", profile)
	}
	if profile.FrameWidth != 256 || profile.FrameHeight != 192 {
		t.Fatalf("unexpected active frame dimensions: %dx%d", profile.FrameWidth, profile.FrameHeight)
	}
	if profile.ClockHz != 10_738_635 || profile.TicksPerZ80TState != 3 || profile.TicksPerVDPPixel != 2 {
		t.Fatalf("unexpected clock relationship: %+v", profile)
	}
	frameTicks := Tick(profile.PixelPositionsPerLine) * Tick(profile.ScanlinesPerFrame) * profile.TicksPerVDPPixel
	if frameTicks != 179_208 {
		t.Fatalf("frame tick count = %d, want %d", frameTicks, NTSCFrameTicks)
	}
	if NTSCFrameTicks != frameTicks {
		t.Fatalf("NTSCFrameTicks = %d, computed frame ticks = %d", NTSCFrameTicks, frameTicks)
	}
}

func TestConfigRejectsUnsupportedProfileAndZeroSampleRate(t *testing.T) {
	config := DefaultConfig()
	config.Profile.Region = Region(2)
	if err := config.Validate(); err == nil {
		t.Fatal("Validate() accepted an unsupported region")
	}

	config = DefaultConfig()
	config.AudioSampleRateHz = 0
	if err := config.Validate(); err == nil {
		t.Fatal("Validate() accepted a zero audio sample rate")
	}
}

func TestMachineAdvancesAndResetsDevices(t *testing.T) {
	first := &fakeClockedDevice{}
	second := &fakeClockedDevice{}
	machine, err := NewMachine(DefaultConfig(), first, second)
	if err != nil {
		t.Fatal(err)
	}

	if err := machine.Advance(17); err != nil {
		t.Fatal(err)
	}
	if machine.Now() != 17 {
		t.Fatalf("machine time = %d, want 17", machine.Now())
	}
	for index, device := range []*fakeClockedDevice{first, second} {
		if len(device.advances) != 1 || device.advances[0] != 17 {
			t.Errorf("device %d advances = %v, want [17]", index, device.advances)
		}
	}

	machine.Reset()
	if machine.Now() != 0 {
		t.Fatalf("machine time after reset = %d, want 0", machine.Now())
	}
	if first.resets != 1 || second.resets != 1 {
		t.Fatalf("device reset counts = %d, %d; want 1, 1", first.resets, second.resets)
	}
}

func TestMachineOverflowDoesNotAdvanceDevices(t *testing.T) {
	device := &fakeClockedDevice{}
	machine, err := NewMachine(DefaultConfig(), device)
	if err != nil {
		t.Fatal(err)
	}
	if err := machine.Advance(^Tick(0)); err != nil {
		t.Fatal(err)
	}
	if err := machine.Advance(1); err == nil {
		t.Fatal("Advance() accepted overflowing machine time")
	}
	if machine.Now() != ^Tick(0) || len(device.advances) != 1 {
		t.Fatalf("overflow changed state: now=%d advances=%v", machine.Now(), device.advances)
	}
}

func TestNewROMMachineConstructsOwnedHeadlessSystem(t *testing.T) {
	rom := make([]byte, 8*1024)
	copy(rom, []byte{0x3E, 0x42, 0x32, 0x00, 0xC0, 0xDB, 0x3E})
	device := &machineTestDevice{}
	machine, err := NewROMMachine(DefaultConfig(), rom, device)
	if err != nil {
		t.Fatal(err)
	}
	if machine.Now() != 0 || machine.cpu.PC != 0 || machine.cpu.AcknowledgeByte != 0xFF {
		t.Fatalf("startup state: now=%d PC=%#04x acknowledge=%#02x", machine.Now(), machine.cpu.PC, machine.cpu.AcknowledgeByte)
	}
	if machine.cpu.Memory != machine.system || machine.cpu.IO != machine.system {
		t.Fatal("CPU memory and I/O are not wired to the machine system bus")
	}
	if got := machine.system.Read(0); got != 0x3E {
		t.Fatalf("ROM first byte = %#02x, want %#02x", got, 0x3E)
	}
	rom[0] = 0
	if got := machine.system.Read(0); got != 0x3E {
		t.Fatalf("cartridge did not retain copied ROM data: got %#02x", got)
	}

	if result, err := machine.Step(); err != nil || result.TStates != 7 {
		t.Fatalf("LD A,n step = (%+v, %v), want 7 T-states", result, err)
	}
	if result, err := machine.Step(); err != nil || result.TStates != 13 {
		t.Fatalf("LD (nn),A step = (%+v, %v), want 13 T-states", result, err)
	}
	if got := machine.system.Read(0xC000); got != 0x42 {
		t.Fatalf("program RAM write = %#02x, want %#02x", got, 0x42)
	}
	if result, err := machine.Step(); err != nil || result.TStates != 11 {
		t.Fatalf("IN A,(n) step = (%+v, %v), want 11 T-states", result, err)
	}
	if machine.cpu.A != 0xFF {
		t.Fatalf("unhandled port read = %#02x, want $FF", machine.cpu.A)
	}
}

func TestNewROMMachineRejectsInvalidConstructionWithoutMachine(t *testing.T) {
	config := DefaultConfig()
	config.AudioSampleRateHz = 0
	if machine, err := NewROMMachine(config, make([]byte, 8*1024)); err == nil || machine != nil || !strings.Contains(err.Error(), "validate machine config") {
		t.Fatalf("invalid config result = (%v, %v), want contextual error and nil machine", machine, err)
	}
	if machine, err := NewROMMachine(DefaultConfig(), make([]byte, 1024)); err == nil || machine != nil || !strings.Contains(err.Error(), "load cartridge ROM") {
		t.Fatalf("unsupported ROM result = (%v, %v), want contextual error and nil machine", machine, err)
	}
	if machine, err := NewROMMachine(DefaultConfig(), make([]byte, 8*1024), nil); err == nil || machine != nil || !strings.Contains(err.Error(), "device 0 is nil") {
		t.Fatalf("nil device result = (%v, %v), want contextual error and nil machine", machine, err)
	}
}

func TestMachineStepUsesExactTicksAndStableDeviceOrder(t *testing.T) {
	var log []string
	first := &machineTestDevice{name: "first", log: &log}
	second := &machineTestDevice{name: "second", log: &log}
	rom := make([]byte, 8*1024)
	rom[0] = 0x00
	machine, err := NewROMMachine(DefaultConfig(), rom, first, second)
	if err != nil {
		t.Fatal(err)
	}
	log = nil
	result, err := machine.Step()
	if err != nil {
		t.Fatal(err)
	}
	if result.TStates != 4 || result.MachineTicks != 12 || Tick(result.MachineTicks) != Tick(result.TStates)*machine.Config().Profile.TicksPerZ80TState {
		t.Fatalf("step timing = %+v, want 4 T-states / 12 machine ticks", result)
	}
	if machine.Now() != 12 || !reflect.DeepEqual(first.advances, []Tick{12}) || !reflect.DeepEqual(second.advances, []Tick{12}) {
		t.Fatalf("machine/device ticks: now=%d first=%v second=%v", machine.Now(), first.advances, second.advances)
	}
	if !reflect.DeepEqual(log, []string{"advance:first", "advance:second"}) {
		t.Fatalf("device order = %v", log)
	}
}

func TestMachineStepHandsOffIRQAtInstructionBoundaries(t *testing.T) {
	rom := make([]byte, 8*1024)
	rom[0], rom[1] = 0xFB, 0x00 // EI; NOP
	firstSource := &machineTestDevice{name: "first-source"}
	secondSource := &machineTestDevice{name: "second-source"}
	machine, err := NewROMMachine(DefaultConfig(), rom, firstSource, secondSource)
	if err != nil {
		t.Fatal(err)
	}
	firstSource.requested = true
	machine.cpu.IM = 1
	first, err := machine.Step()
	if err != nil || first.TStates != 4 || machine.cpu.PC != 1 || machine.cpu.AcknowledgeByte != 0xFF {
		t.Fatalf("EI step = (%+v, %v), PC=%#04x ack=%#02x", first, err, machine.cpu.PC, machine.cpu.AcknowledgeByte)
	}
	firstSource.requested = false
	secondSource.requested = true
	second, err := machine.Step()
	if err != nil || second.TStates != 4 || machine.cpu.PC != 2 {
		t.Fatalf("EI-delay step = (%+v, %v), PC=%#04x; interrupt must remain masked for this instruction", second, err, machine.cpu.PC)
	}
	third, err := machine.Step()
	if err != nil || third.TStates != 13 || machine.cpu.PC != 0x38 {
		t.Fatalf("accepted IRQ step = (%+v, %v), PC=%#04x; want IM 1 entry at $0038", third, err, machine.cpu.PC)
	}
	secondSource.requested = false
	if _, err := machine.Step(); err != nil {
		t.Fatal(err)
	}
	if machine.cpu.IRQ {
		t.Fatal("deasserted source remained asserted on CPU IRQ input")
	}
}

func TestMachineStepRetainsIRQRaisedDuringDeviceAdvance(t *testing.T) {
	rom := make([]byte, 8*1024)
	device := &machineTestDevice{name: "irq", setOnStep: true}
	machine, err := NewROMMachine(DefaultConfig(), rom, device)
	if err != nil {
		t.Fatal(err)
	}
	machine.cpu.IM = 1
	machine.cpu.IFF1, machine.cpu.IFF2 = true, true
	first, err := machine.Step()
	if err != nil || first.TStates != 4 || machine.cpu.PC != 1 || !machine.cpu.IRQ {
		t.Fatalf("first step/result IRQ = (%+v, %v), PC=%#04x IRQ=%t", first, err, machine.cpu.PC, machine.cpu.IRQ)
	}
	device.setOnStep = false
	second, err := machine.Step()
	if err != nil || second.TStates != 13 || machine.cpu.PC != 0x38 {
		t.Fatalf("next-boundary IRQ = (%+v, %v), PC=%#04x; want IM 1 entry", second, err, machine.cpu.PC)
	}
}

func TestMachineResetOrderAndReplayAreDeterministic(t *testing.T) {
	var log []string
	first := &machineTestDevice{name: "first", log: &log, requested: true}
	second := &machineTestDevice{name: "second", log: &log}
	rom := make([]byte, 64*1024)
	for bank := 0; bank < 4; bank++ {
		for offset := bank * 16 * 1024; offset < (bank+1)*16*1024; offset++ {
			rom[offset] = byte(bank)
		}
	}
	rom[0] = 0x00
	machine, err := NewROMMachine(DefaultConfig(), rom, first, second)
	if err != nil {
		t.Fatal(err)
	}
	for address, want := range map[uint16]byte{0x0400: 0, 0x4000: 1, 0x8000: 2} {
		if got := machine.system.Read(address); got != want {
			t.Fatalf("startup Read(%#04x) = %#02x, want initial bank marker %#02x", address, got, want)
		}
	}
	log = nil
	machine.system.Write(0xFFFD, 3)
	machine.system.Write(0xC000, 0xA5)
	first.requested = true
	resultOne, err := machine.Step()
	if err != nil {
		t.Fatal(err)
	}
	log = nil
	machine.Reset()
	if !reflect.DeepEqual(log, []string{"reset:first", "reset:second"}) {
		t.Fatalf("reset order = %v", log)
	}
	if first.resetCount != 2 || second.resetCount != 2 {
		t.Fatalf("device reset counts = %d, %d; want 2, 2 including construction", first.resetCount, second.resetCount)
	}
	if machine.Now() != 0 || machine.cpu.PC != 0 || machine.cpu.TotalTStates() != 0 || machine.cpu.IRQ || machine.cpu.AcknowledgeByte != 0xFF {
		t.Fatalf("reset CPU/machine state: now=%d PC=%#04x T=%d IRQ=%t ack=%#02x", machine.Now(), machine.cpu.PC, machine.cpu.TotalTStates(), machine.cpu.IRQ, machine.cpu.AcknowledgeByte)
	}
	for address, want := range map[uint16]byte{0x0400: 0, 0x4000: 1, 0x8000: 2, 0xC000: 0} {
		if got := machine.system.Read(address); got != want {
			t.Errorf("reset Read(%#04x) = %#02x, want %#02x", address, got, want)
		}
	}
	resultTwo, err := machine.Step()
	if err != nil {
		t.Fatal(err)
	}
	if resultOne != resultTwo || machine.Now() != Tick(resultTwo.MachineTicks) {
		t.Fatalf("replay differs: first=%+v second=%+v now=%d", resultOne, resultTwo, machine.Now())
	}
	if !reflect.DeepEqual(first.advances, []Tick{Tick(resultTwo.MachineTicks)}) || !reflect.DeepEqual(second.advances, []Tick{Tick(resultTwo.MachineTicks)}) {
		t.Fatalf("device replay deltas differ: first=%v second=%v", first.advances, second.advances)
	}
}

func TestMachineStepOverflowPreflightDoesNotMutateState(t *testing.T) {
	rom := make([]byte, 8*1024)
	device := &machineTestDevice{requested: true}
	machine, err := NewROMMachine(DefaultConfig(), rom, device)
	if err != nil {
		t.Fatal(err)
	}
	if err := machine.Advance(1); err == nil {
		t.Fatal("ROM-backed machine accepted clock-only Advance")
	}
	maximumStepTicks := Tick(math.MaxUint32)
	// Set the timeline through the shared field to exercise the exact preflight boundary.
	machine.now = ^Tick(0) - maximumStepTicks + 1
	pc, total, irq, acknowledge := machine.cpu.PC, machine.cpu.TotalTStates(), machine.cpu.IRQ, machine.cpu.AcknowledgeByte
	_, err = machine.Step()
	if err == nil || !strings.Contains(err.Error(), "overflow preflight") {
		t.Fatalf("Step() error = %v, want overflow preflight", err)
	}
	if machine.cpu.PC != pc || machine.cpu.TotalTStates() != total || machine.cpu.IRQ != irq || machine.cpu.AcknowledgeByte != acknowledge || len(device.advances) != 0 || machine.now != ^Tick(0)-maximumStepTicks+1 {
		t.Fatalf("overflow preflight mutated state: PC=%#04x total=%d IRQ=%t ack=%#02x advances=%v now=%d", machine.cpu.PC, machine.cpu.TotalTStates(), machine.cpu.IRQ, machine.cpu.AcknowledgeByte, device.advances, machine.now)
	}
	machine.Reset()
	if machine.Now() != 0 {
		t.Fatalf("Reset after preflight failure left time at %d", machine.Now())
	}
}

func TestHostIndependentInputAndOutputContracts(t *testing.T) {
	state := input.ControllerState{Buttons: input.Buttons(input.Button1 | input.ButtonRight)}
	if !state.Buttons.Has(input.Button1) || !state.Buttons.Has(input.ButtonRight) {
		t.Fatalf("logical controller state lost buttons: %+v", state)
	}
	controller := &fakeControllerSink{}
	controller.SetState(input.Port1, state)
	if controller.port != input.Port1 || controller.state != state {
		t.Fatalf("controller sink received (%d, %+v), want (%d, %+v)", controller.port, controller.state, input.Port1, state)
	}

	frame := vdp.Frame{
		Width:       vdp.InitialFrameWidth,
		Height:      vdp.InitialFrameHeight,
		PixelFormat: vdp.PixelFormatRGB24,
		Display: vdp.AspectRatio{
			Width:  vdp.InitialDisplayAspectWidth,
			Height: vdp.InitialDisplayAspectHeight,
		},
		Pixels: make([]byte, int(vdp.InitialFrameWidth)*int(vdp.InitialFrameHeight)*3),
	}
	frameSource := fakeFrameSource{frame: frame}
	completedFrame := frameSource.CompletedFrame()
	if len(completedFrame.Pixels) != int(completedFrame.Width)*int(completedFrame.Height)*3 || completedFrame.Display != (vdp.AspectRatio{Width: 8, Height: 7}) {
		t.Fatalf("invalid headless frame contract: %+v", frame)
	}

	batch := audio.Batch{SampleRateHz: DefaultAudioSampleRate, Format: audio.SampleFormatSignedPCM16, Samples: []int16{-1, 0, 1}}
	audioSource := fakeAudioSource{batch: batch}
	generatedBatch := audioSource.DrainAudio()
	if generatedBatch.SampleRateHz != DefaultAudioSampleRate || generatedBatch.Format != audio.SampleFormatSignedPCM16 || len(generatedBatch.Samples) != 3 {
		t.Fatalf("invalid headless audio contract: %+v", batch)
	}
}
