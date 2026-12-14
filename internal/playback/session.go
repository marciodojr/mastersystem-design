// Package playback coordinates emulated frames, input and audio without a desktop dependency.
package playback

import (
	"io"
	"sync/atomic"

	"github.com/marciodojr/mastersystem-design/internal/emulator"
)

// Host supplies controller input, frame presentation and audio output.
// IsFocused may be called concurrently by the audio reader.
type Host interface {
	ControllerSource
	FrameSink
	IsFocused() bool
	NewPlayer(reader io.Reader, sampleRate uint32) Player
}

// Session coordinates playback for one machine. Only the update loop advances it.
type Session struct {
	coordinator *coordinator
	focusReader *focusAwareReader
	paused      bool
}

// NewSession prepares a player. The first focused update starts audio.
func NewSession(machine *emulator.Machine, host Host, diagnosticSetting string, output io.Writer) *Session {
	diagnosticLog := newDiagnostics(diagnosticSetting, output)
	if diagnosticLog != nil {
		diagnosticLog.startup()
	}
	rate := machine.Config().AudioSampleRateHz
	queue := newPCMQueue(rate, defaultAudioQueueFrames)
	reader := &focusAwareReader{queue: queue, isFocused: host.IsFocused}
	player := host.NewPlayer(reader, rate)
	return &Session{coordinator: newCoordinator(machine, host, host, queue, player, diagnosticLog), focusReader: reader}
}

// Paused reports a manual pause, independent of window focus and tab changes.
func (game *Session) Paused() bool { return game.paused }

// SetPaused releases input and audio immediately. Resume on the next active update.
func (game *Session) SetPaused(paused bool) error {
	game.paused = paused
	if paused {
		return game.Update(false)
	}
	return nil
}

// Update advances playback when its view owns input and the window has focus.
func (game *Session) Update(active bool) error {
	active = active && !game.paused
	game.focusReader.inactive.Store(!active)
	return game.updateWithFocus(func() bool { return active && game.focusReader.isFocused() })
}

// Close releases the controllers and stops the session's audio player.
func (game *Session) Close() error {
	game.focusReader.inactive.Store(true)
	return game.coordinator.update(false)
}

func (game *Session) updateWithFocus(isFocused func() bool) error {
	if game.focusReader.unfocusedObserved.Swap(false) {
		if err := game.coordinator.update(false); err != nil {
			return err
		}
	}
	return game.coordinator.update(isFocused())
}

type focusAwareReader struct {
	isFocused         func() bool
	queue             *pcmQueue
	inactive          atomic.Bool
	unfocusedObserved atomic.Bool
}

func (reader *focusAwareReader) Read(destination []byte) (int, error) {
	return reader.readWithFocus(destination, !reader.inactive.Load() && reader.isFocused())
}

func (reader *focusAwareReader) readWithFocus(destination []byte, focused bool) (int, error) {
	if !focused {
		clear(destination)
		reader.unfocusedObserved.Store(true)
		return len(destination), nil
	}
	return reader.queue.Read(destination)
}
