package playback

import (
	"fmt"

	"github.com/marciodojr/mastersystem-design/internal/audio"
	"github.com/marciodojr/mastersystem-design/internal/cpu/z80"
	"github.com/marciodojr/mastersystem-design/internal/emulator"
	"github.com/marciodojr/mastersystem-design/internal/input"
	"github.com/marciodojr/mastersystem-design/internal/vdp"
)

type machine interface {
	Step() (z80.StepResult, error)
	FrameNumber() uint64
	CompletedFrame() vdp.Frame
	DrainAudio() audio.Batch
	SetState(input.Port, input.ControllerState)
}

// ControllerSource samples both logical ports on the update thread.
type ControllerSource interface {
	Poll() (input.ControllerState, input.ControllerState)
}

// FrameSink accepts complete frames from the machine.
type FrameSink interface {
	Present(vdp.Frame) error
}

type audioSink interface {
	Enqueue(audio.Batch) error
	Clear()
}

// Player starts and stops the host audio device for a session.
type Player interface {
	Start() error
	Stop() error
}

type framePacer struct {
	credit uint64
}

func (pacer *framePacer) due() bool {
	pacer.credit += emulator.NTSCClockHz
	threshold := uint64(emulator.NTSCFrameTicks) * 60
	if pacer.credit < threshold {
		return false
	}
	pacer.credit -= threshold
	return true
}

func (pacer *framePacer) rebase() {
	pacer.credit = 0
}

type coordinator struct {
	machine      machine
	input        ControllerSource
	video        FrameSink
	audio        audioSink
	players      Player
	pacer        framePacer
	lastFrame    uint64
	suspended    bool
	playerActive bool
	diagnostics  *diagnostics
	updates      uint64
	audioSamples uint64
}

func newCoordinator(machine machine, input ControllerSource, video FrameSink, sound audioSink, players Player, diagnosticLog ...*diagnostics) *coordinator {
	result := &coordinator{
		machine:   machine,
		input:     input,
		video:     video,
		audio:     sound,
		players:   players,
		lastFrame: machine.FrameNumber(),
	}
	if len(diagnosticLog) > 0 {
		result.diagnostics = diagnosticLog[0]
	}
	return result
}

func (coordinator *coordinator) update(focused bool) error {
	if coordinator.diagnostics != nil {
		coordinator.updates++
		defer coordinator.diagnostics.sample(coordinator, focused)
	}
	if !focused {
		if !coordinator.suspended {
			coordinator.machine.SetState(input.Port1, input.ControllerState{})
			coordinator.machine.SetState(input.Port2, input.ControllerState{})
			coordinator.observeInput(input.Port1, input.ControllerState{})
			coordinator.observeInput(input.Port2, input.ControllerState{})
			coordinator.suspended = true
			coordinator.audio.Clear()
			coordinator.playerActive = false
			if err := coordinator.players.Stop(); err != nil {
				return fmt.Errorf("stop audio player on focus loss: %w", err)
			}
		}
		return nil
	}
	port1, port2 := coordinator.input.Poll()
	coordinator.machine.SetState(input.Port1, port1)
	coordinator.machine.SetState(input.Port2, port2)
	coordinator.observeInput(input.Port1, port1)
	coordinator.observeInput(input.Port2, port2)
	if coordinator.suspended {
		coordinator.pacer.rebase()
		coordinator.audio.Clear()
		if err := coordinator.players.Start(); err != nil {
			return fmt.Errorf("start audio player on focus regain: %w", err)
		}
		coordinator.playerActive = true
		coordinator.suspended = false
	} else if !coordinator.playerActive {
		if err := coordinator.players.Start(); err != nil {
			return fmt.Errorf("start audio player: %w", err)
		}
		coordinator.playerActive = true
	}
	if !coordinator.pacer.due() {
		return nil
	}

	before := coordinator.machine.FrameNumber()
	for coordinator.machine.FrameNumber() == before {
		if _, err := coordinator.machine.Step(); err != nil {
			return fmt.Errorf("step machine to next frame: %w", err)
		}
	}
	sequence := coordinator.machine.FrameNumber()
	if sequence != coordinator.lastFrame {
		frame := coordinator.machine.CompletedFrame()
		if err := ValidateFrame(frame); err != nil {
			return fmt.Errorf("validate completed frame %d: %w", sequence, err)
		}
		if err := coordinator.video.Present(frame); err != nil {
			return fmt.Errorf("present completed frame %d: %w", sequence, err)
		}
		coordinator.lastFrame = sequence
	}
	batch := coordinator.machine.DrainAudio()
	coordinator.audioSamples += uint64(len(batch.Samples))
	if err := coordinator.audio.Enqueue(batch); err != nil {
		return fmt.Errorf("queue generated audio: %w", err)
	}
	return nil
}

func (coordinator *coordinator) observeInput(port input.Port, state input.ControllerState) {
	if coordinator.diagnostics != nil {
		coordinator.diagnostics.observeInput(port, state)
	}
}
