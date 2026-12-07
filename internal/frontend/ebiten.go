package frontend

import (
	"fmt"
	"image/color"
	"os"
	"sync/atomic"
	"time"

	"github.com/hajimehoshi/ebiten/v2"
	ebitenaudio "github.com/hajimehoshi/ebiten/v2/audio"

	"github.com/marciodojr/mastersystem-design/internal/emulator"
	"github.com/marciodojr/mastersystem-design/internal/input"
	"github.com/marciodojr/mastersystem-design/internal/vdp"
)

const (
	windowWidth     = 768
	windowHeight    = 504
	gamepadDeadZone = 0.35
)

func Run(machine *emulator.Machine) error {
	ebiten.SetRunnableOnUnfocused(false)
	ebiten.SetTPS(60)
	ebiten.SetWindowSize(windowWidth, windowHeight)
	ebiten.SetWindowTitle("Master System Emulator")

	diagnosticLog := newDiagnostics(os.Getenv("MASTERSYSTEM_DIAGNOSTICS"), os.Stderr)
	if diagnosticLog != nil {
		diagnosticLog.startup()
	}
	game := newEbitenGame(machine, diagnosticLog)
	runErr := ebiten.RunGame(game)
	if err := game.players.Stop(); err != nil {
		if runErr == nil {
			runErr = fmt.Errorf("stop audio player: %w", err)
		} else {
			runErr = fmt.Errorf("%w; stop audio player: %v", runErr, err)
		}
	}
	if runErr != nil {
		return fmt.Errorf("run Ebitengine frontend: %w", runErr)
	}
	return nil
}

type ebitenGame struct {
	coordinator *coordinator
	presenter   *ebitenPresenter
	players     *ebitenPlayerLifecycle
	focusReader *focusAwareReader
}

func newEbitenGame(machine *emulator.Machine, diagnosticLog *diagnostics) *ebitenGame {
	sampleRate := machine.Config().AudioSampleRateHz
	queue := newPCMQueue(sampleRate, defaultAudioQueueFrames)
	focusReader := &focusAwareReader{queue: queue}
	players := &ebitenPlayerLifecycle{reader: focusReader, sampleRate: int(sampleRate)}
	presenter := &ebitenPresenter{}
	inputSource := ebitenControllerSource{}
	return &ebitenGame{
		coordinator: newCoordinator(machine, inputSource, presenter, queue, players, diagnosticLog),
		presenter:   presenter,
		players:     players,
		focusReader: focusReader,
	}
}

func (game *ebitenGame) Update() error {
	return game.updateWithFocus(ebiten.IsFocused)
}

func (game *ebitenGame) update(focused bool) error {
	return game.updateWithFocus(func() bool { return focused })
}

func (game *ebitenGame) updateWithFocus(isFocused func() bool) error {
	if game.focusReader.unfocusedObserved.Swap(false) {
		if err := game.coordinator.update(false); err != nil {
			return err
		}
	}
	return game.coordinator.update(isFocused())
}

type focusAwareReader struct {
	queue             *pcmQueue
	unfocusedObserved atomic.Bool
}

func (reader *focusAwareReader) Read(destination []byte) (int, error) {
	return reader.readWithFocus(destination, ebiten.IsFocused())
}

func (reader *focusAwareReader) readWithFocus(destination []byte, focused bool) (int, error) {
	if !focused {
		clear(destination)
		reader.unfocusedObserved.Store(true)
		return len(destination), nil
	}
	return reader.queue.Read(destination)
}

type ebitenPlayerLifecycle struct {
	context    *ebitenaudio.Context
	reader     *focusAwareReader
	sampleRate int
	player     *ebitenaudio.Player
}

func (lifecycle *ebitenPlayerLifecycle) Start() error {
	if lifecycle.player != nil {
		return nil
	}
	if lifecycle.context == nil {
		lifecycle.context = ebitenaudio.NewContext(lifecycle.sampleRate)
	}
	player, err := lifecycle.context.NewPlayer(lifecycle.reader)
	if err != nil {
		return fmt.Errorf("initialize audio player: %w", err)
	}
	player.SetBufferSize(30 * time.Millisecond)
	player.Play()
	lifecycle.player = player
	return nil
}

func (lifecycle *ebitenPlayerLifecycle) Stop() error {
	if lifecycle.player == nil {
		return nil
	}
	player := lifecycle.player
	lifecycle.player = nil
	player.Pause()
	if err := player.Close(); err != nil {
		return fmt.Errorf("close audio player: %w", err)
	}
	return nil
}

func (game *ebitenGame) Draw(screen *ebiten.Image) {
	screen.Fill(color.Black)
	if game.presenter.image == nil {
		return
	}
	rect := DisplayRect(screen.Bounds().Dx(), screen.Bounds().Dy())
	options := &ebiten.DrawImageOptions{Filter: ebiten.FilterNearest}
	options.GeoM.Scale(float64(rect.Dx())/frameWidth, float64(rect.Dy())/frameHeight)
	options.GeoM.Translate(float64(rect.Min.X), float64(rect.Min.Y))
	screen.DrawImage(game.presenter.image, options)
}

func (game *ebitenGame) Layout(outsideWidth, outsideHeight int) (int, int) {
	if outsideWidth < 1 {
		outsideWidth = 1
	}
	if outsideHeight < 1 {
		outsideHeight = 1
	}
	return outsideWidth, outsideHeight
}

type ebitenPresenter struct {
	image *ebiten.Image
	rgba  []byte
}

func (presenter *ebitenPresenter) Present(frame vdp.Frame) error {
	if err := ValidateFrame(frame); err != nil {
		return err
	}
	if presenter.image == nil {
		presenter.image = ebiten.NewImage(frameWidth, frameHeight)
		presenter.rgba = make([]byte, frameWidth*frameHeight*4)
	}
	if err := ConvertRGB24ToRGBA(frame, presenter.rgba); err != nil {
		return err
	}
	presenter.image.WritePixels(presenter.rgba)
	return nil
}

type ebitenControllerSource struct{}

func (ebitenControllerSource) Poll() (input.ControllerState, input.ControllerState) {
	keyboard := [2]input.ControllerState{
		{Buttons: keyboardButtons(ebiten.IsKeyPressed(ebiten.KeyArrowUp), ebiten.IsKeyPressed(ebiten.KeyArrowDown), ebiten.IsKeyPressed(ebiten.KeyArrowLeft), ebiten.IsKeyPressed(ebiten.KeyArrowRight), ebiten.IsKeyPressed(ebiten.KeyZ), ebiten.IsKeyPressed(ebiten.KeyX))},
		{Buttons: keyboardButtons(ebiten.IsKeyPressed(ebiten.KeyW), ebiten.IsKeyPressed(ebiten.KeyS), ebiten.IsKeyPressed(ebiten.KeyA), ebiten.IsKeyPressed(ebiten.KeyD), ebiten.IsKeyPressed(ebiten.KeyF), ebiten.IsKeyPressed(ebiten.KeyG))},
	}
	ids := ebiten.AppendGamepadIDs(nil)
	gamepads := make([]gamepadState, 0, 2)
	for _, id := range ids {
		if !ebiten.IsStandardGamepadLayoutAvailable(id) {
			continue
		}
		state := gamepadState{Connected: true, StandardLayout: true}
		if standardButtonPressed(id, ebiten.StandardGamepadButtonLeftTop) {
			state.Buttons |= input.Buttons(input.ButtonUp)
		}
		if standardButtonPressed(id, ebiten.StandardGamepadButtonLeftBottom) {
			state.Buttons |= input.Buttons(input.ButtonDown)
		}
		if standardButtonPressed(id, ebiten.StandardGamepadButtonLeftLeft) {
			state.Buttons |= input.Buttons(input.ButtonLeft)
		}
		if standardButtonPressed(id, ebiten.StandardGamepadButtonLeftRight) {
			state.Buttons |= input.Buttons(input.ButtonRight)
		}
		if standardButtonPressed(id, ebiten.StandardGamepadButtonRightBottom) {
			state.Buttons |= input.Buttons(input.Button1)
		}
		if standardButtonPressed(id, ebiten.StandardGamepadButtonRightRight) {
			state.Buttons |= input.Buttons(input.Button2)
		}
		if ebiten.IsStandardGamepadAxisAvailable(id, ebiten.StandardGamepadAxisLeftStickHorizontal) {
			state.AxisX = ebiten.StandardGamepadAxisValue(id, ebiten.StandardGamepadAxisLeftStickHorizontal)
		}
		if ebiten.IsStandardGamepadAxisAvailable(id, ebiten.StandardGamepadAxisLeftStickVertical) {
			state.AxisY = ebiten.StandardGamepadAxisValue(id, ebiten.StandardGamepadAxisLeftStickVertical)
		}
		gamepads = append(gamepads, state)
		if len(gamepads) == 2 {
			break
		}
	}
	return controllerStates(keyboard, gamepads)
}

func keyboardButtons(up, down, left, right, button1, button2 bool) input.Buttons {
	var buttons input.Buttons
	if up {
		buttons |= input.Buttons(input.ButtonUp)
	}
	if down {
		buttons |= input.Buttons(input.ButtonDown)
	}
	if left {
		buttons |= input.Buttons(input.ButtonLeft)
	}
	if right {
		buttons |= input.Buttons(input.ButtonRight)
	}
	if button1 {
		buttons |= input.Buttons(input.Button1)
	}
	if button2 {
		buttons |= input.Buttons(input.Button2)
	}
	return buttons
}

func standardButtonPressed(id ebiten.GamepadID, button ebiten.StandardGamepadButton) bool {
	return ebiten.IsStandardGamepadButtonAvailable(id, button) && ebiten.IsStandardGamepadButtonPressed(id, button)
}

var _ ebiten.Game = (*ebitenGame)(nil)
