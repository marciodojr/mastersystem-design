package emulator

import (
	"fmt"
	"math"

	"github.com/marciodojr/mastersystem-design/internal/audio"
	"github.com/marciodojr/mastersystem-design/internal/bus"
	"github.com/marciodojr/mastersystem-design/internal/cartridge"
	"github.com/marciodojr/mastersystem-design/internal/cpu/z80"
	"github.com/marciodojr/mastersystem-design/internal/input"
	"github.com/marciodojr/mastersystem-design/internal/psg"
	"github.com/marciodojr/mastersystem-design/internal/vdp"
)

// ClockedDevice is reset and advanced only by the owning machine.
type ClockedDevice interface {
	Reset()
	Advance(ticks Tick)
}

// InterruptSource exposes a device's logical, asserted /INT request level.
type InterruptSource interface {
	InterruptRequested() bool
}

// Machine coordinates the shared integer timeline and device lifecycle.
type Machine struct {
	config  Config
	devices []ClockedDevice
	system  *bus.System
	cpu     *z80.CPU
	video   *vdp.VDP
	input   *input.Ports
	sound   *psg.PSG
	now     Tick
}

// DiagnosticSnapshot is a read-only sample of runtime state for troubleshooting.
type DiagnosticSnapshot struct {
	Ticks          Tick
	Frame          uint64
	PC             uint16
	CPUHalted      bool
	VDPRegisters   [11]byte
	HasFrame       bool
	NonBlackPixels uint32
}

type vdpPortRouter struct {
	device *vdp.VDP
}

type machinePortRouter struct {
	video vdpPortRouter
	input *input.Ports
	sound *psg.PSG
}

type vdpClockedDevice struct {
	*vdp.VDP
}

type psgClockedDevice struct {
	device *psg.PSG
}

func (device vdpClockedDevice) Advance(ticks Tick) {
	device.VDP.Advance(uint64(ticks))
}

func (device psgClockedDevice) Reset() {
	device.device.Reset()
}

func (device psgClockedDevice) Advance(ticks Tick) {
	device.device.Advance(uint64(ticks))
}

func (router vdpPortRouter) ReadPort(port uint8) uint8 {
	if port < 0x80 || port > 0xBF {
		return 0xFF
	}
	if port&1 == 0 {
		return router.device.ReadData()
	}
	return router.device.ReadStatus()
}

func (router vdpPortRouter) WritePort(port uint8, value uint8) {
	if port < 0x80 || port > 0xBF {
		return
	}
	if port&1 == 0 {
		router.device.WriteData(value)
		return
	}
	router.device.WriteControl(value)
}

func (router machinePortRouter) ReadPort(port uint8) uint8 {
	if port >= 0x80 && port <= 0xBF {
		return router.video.ReadPort(port)
	}
	if port >= 0x40 && port <= 0x7F {
		if port&1 == 0 {
			return router.video.device.ReadVCounter()
		}
		return router.video.device.ReadHCounter()
	}
	return router.input.ReadPort(port)
}

func (router machinePortRouter) WritePort(port uint8, value uint8) {
	if port >= 0x80 && port <= 0xBF {
		router.video.WritePort(port, value)
		return
	}
	if port >= 0x40 && port <= 0x7F {
		router.sound.Write(value)
		return
	}
	if router.input.WritePort(port, value) {
		router.video.device.LatchHCounter()
	}
}

// NewMachine validates configuration and takes ownership of the device list.
func NewMachine(config Config, devices ...ClockedDevice) (*Machine, error) {
	if err := config.Validate(); err != nil {
		return nil, err
	}
	for index, device := range devices {
		if device == nil {
			return nil, fmt.Errorf("device %d is nil", index)
		}
	}
	return &Machine{
		config:  config,
		devices: append([]ClockedDevice(nil), devices...),
		input:   input.NewPorts(),
	}, nil
}

// NewROMMachine constructs an owned CPU, cartridge, and system bus from raw ROM bytes.
func NewROMMachine(config Config, rom []byte, devices ...ClockedDevice) (*Machine, error) {
	if err := config.Validate(); err != nil {
		return nil, fmt.Errorf("validate machine config: %w", err)
	}
	for index, device := range devices {
		if device == nil {
			return nil, fmt.Errorf("validate machine devices: device %d is nil", index)
		}
	}

	loadedCartridge, err := cartridge.Load(rom)
	if err != nil {
		return nil, fmt.Errorf("load cartridge ROM: %w", err)
	}
	video := vdp.New()
	controllerPorts := input.NewPorts()
	sound, err := psg.New(config.AudioSampleRateHz)
	if err != nil {
		return nil, fmt.Errorf("construct PSG: %w", err)
	}
	system, err := bus.NewSystem(loadedCartridge, machinePortRouter{
		video: vdpPortRouter{device: video},
		input: controllerPorts,
		sound: sound,
	})
	if err != nil {
		return nil, fmt.Errorf("construct system bus: %w", err)
	}
	cpu := z80.NewCPU(system, system)
	machine := &Machine{
		config:  config,
		devices: append([]ClockedDevice{vdpClockedDevice{VDP: video}, psgClockedDevice{device: sound}}, devices...),
		system:  system,
		cpu:     cpu,
		video:   video,
		input:   controllerPorts,
		sound:   sound,
	}
	machine.Reset()
	return machine, nil
}

// Config returns the machine's immutable configuration value.
func (machine *Machine) Config() Config {
	return machine.config
}

// DrainAudio transfers generated PCM without advancing machine time or devices.
func (machine *Machine) DrainAudio() audio.Batch {
	if machine.sound == nil {
		return audio.Batch{
			SampleRateHz: machine.config.AudioSampleRateHz,
			Format:       audio.SampleFormatSignedPCM16,
		}
	}
	return machine.sound.DrainAudio()
}

// SetState submits the complete logical state for one standard controller.
func (machine *Machine) SetState(port input.Port, state input.ControllerState) {
	if machine.input != nil {
		machine.input.SetState(port, state)
	}
}

// Now returns elapsed machine time in canonical oscillator ticks.
func (machine *Machine) Now() Tick {
	return machine.now
}

// CompletedFrame returns a caller-owned VDP snapshot for ROM-backed machines.
func (machine *Machine) CompletedFrame() vdp.Frame {
	if machine.video == nil {
		return vdp.Frame{}
	}
	return machine.video.CompletedFrame()
}

// FrameNumber returns the number of complete rasters produced since reset.
func (machine *Machine) FrameNumber() uint64 {
	if machine.video == nil {
		return 0
	}
	return machine.video.FrameNumber()
}

// Diagnostics returns sampled machine state without advancing any device.
func (machine *Machine) Diagnostics() DiagnosticSnapshot {
	snapshot := DiagnosticSnapshot{Ticks: machine.now}
	if machine.cpu != nil {
		snapshot.PC = machine.cpu.PC
		snapshot.CPUHalted = machine.cpu.Halted
	}
	if machine.video == nil {
		return snapshot
	}
	snapshot.Frame = machine.video.FrameNumber()
	for index := range snapshot.VDPRegisters {
		snapshot.VDPRegisters[index] = machine.video.Register(uint8(index))
	}
	frame := machine.video.CompletedFrame()
	if frame.Pixels == nil {
		return snapshot
	}
	snapshot.HasFrame = true
	for index := 0; index+2 < len(frame.Pixels); index += 3 {
		if frame.Pixels[index]|frame.Pixels[index+1]|frame.Pixels[index+2] != 0 {
			snapshot.NonBlackPixels++
		}
	}
	return snapshot
}

// Reset resets every device and starts a new machine timeline at tick zero.
func (machine *Machine) Reset() {
	if machine.system != nil {
		machine.system.Reset()
	}
	if machine.input != nil {
		machine.input.Reset()
	}
	for _, device := range machine.devices {
		device.Reset()
	}
	if machine.cpu != nil {
		machine.cpu.Reset()
	}
	machine.now = 0
}

var _ input.ControllerSink = (*Machine)(nil)
var _ audio.BatchSource = (*Machine)(nil)

// Advance forwards an exact tick delta for clock-only machines and updates machine time.
// ROM-backed machines must use Step so CPU and device time remain synchronized.
func (machine *Machine) Advance(ticks Tick) error {
	if machine.cpu != nil {
		return fmt.Errorf("exact clock-only Advance is unavailable on a ROM-backed machine; use Step")
	}
	if ticks > ^Tick(0)-machine.now {
		return fmt.Errorf("machine tick overflow")
	}
	for _, device := range machine.devices {
		device.Advance(ticks)
	}
	machine.now += ticks
	return nil
}

// Step executes one CPU step and advances all clocked devices by its reported ticks.
func (machine *Machine) Step() (z80.StepResult, error) {
	if machine.cpu == nil {
		return z80.StepResult{}, fmt.Errorf("machine has no CPU; construct it with NewROMMachine")
	}
	maximumStepTicks := Tick(math.MaxUint32)
	if maximumStepTicks > ^Tick(0)-machine.now {
		return z80.StepResult{}, fmt.Errorf("machine tick overflow preflight")
	}

	machine.cpu.SetInterruptLine(machine.interruptRequested())
	result := machine.cpu.Step()
	stepTicks := Tick(result.MachineTicks)
	for _, device := range machine.devices {
		device.Advance(stepTicks)
	}
	machine.now += stepTicks
	machine.cpu.SetInterruptLine(machine.interruptRequested())
	return result, nil
}

func (machine *Machine) interruptRequested() bool {
	for _, device := range machine.devices {
		source, ok := device.(InterruptSource)
		if ok && source.InterruptRequested() {
			return true
		}
	}
	return false
}
