package frontend

import (
	"fmt"
	"io"

	"github.com/marciodojr/mastersystem-design/internal/emulator"
	"github.com/marciodojr/mastersystem-design/internal/input"
)

const diagnosticSampleUpdates = 60

type diagnostics struct {
	writer       io.Writer
	inputStates  [2]input.ControllerState
	inputChanges [2]uint64
}

type diagnosticMachine interface {
	Diagnostics() emulator.DiagnosticSnapshot
}

type diagnosticAudioQueue interface {
	BufferedBytes() int
	ConsumedBytes() uint64
}

func newDiagnostics(setting string, writer io.Writer) *diagnostics {
	if setting != "1" || writer == nil {
		return nil
	}
	return &diagnostics{writer: writer}
}

func (log *diagnostics) startup() {
	fmt.Fprintln(log.writer, "event=diagnostics_start component=frontend interval_updates=60")
}

func (log *diagnostics) observeInput(port input.Port, state input.ControllerState) {
	if log.inputStates[port] != state {
		log.inputChanges[port]++
		log.inputStates[port] = state
	}
}

func (log *diagnostics) sample(coordinator *coordinator, focused bool) {
	if coordinator.updates%diagnosticSampleUpdates != 0 {
		return
	}
	var state emulator.DiagnosticSnapshot
	if source, ok := coordinator.machine.(diagnosticMachine); ok {
		state = source.Diagnostics()
	}
	queueBytes, consumedBytes := 0, uint64(0)
	if queue, ok := coordinator.audio.(diagnosticAudioQueue); ok {
		queueBytes = queue.BufferedBytes()
		consumedBytes = queue.ConsumedBytes()
	}
	frameAvailable := state.HasFrame
	fmt.Fprintf(log.writer,
		"event=runtime_snapshot component=frontend updates=%d focused=%t player_active=%t frame=%d presented_frame=%d machine_ticks=%d cpu_pc=0x%04X cpu_halted=%t vdp_r0=0x%02X vdp_r1=0x%02X vdp_r2=0x%02X vdp_r7=0x%02X frame_available=%t non_black_pixels=%d input_p1_buttons=0x%02X input_p1_changes=%d input_p2_buttons=0x%02X input_p2_changes=%d audio_generated_samples=%d audio_queue_bytes=%d audio_consumed_bytes=%d\n",
		coordinator.updates, focused, coordinator.playerActive, state.Frame, coordinator.lastFrame, state.Ticks,
		state.PC, state.CPUHalted, state.VDPRegisters[0], state.VDPRegisters[1], state.VDPRegisters[2],
		state.VDPRegisters[7], frameAvailable, state.NonBlackPixels, log.inputStates[0].Buttons,
		log.inputChanges[0], log.inputStates[1].Buttons, log.inputChanges[1], coordinator.audioSamples,
		queueBytes, consumedBytes)
	log.inputChanges = [2]uint64{}
}
