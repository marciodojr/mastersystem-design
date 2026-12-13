package frontend

import (
	"errors"
	"fmt"
	"image"
	"image/color"
	"os"
	"sync/atomic"
	"time"

	"github.com/hajimehoshi/ebiten/v2"
	ebitenaudio "github.com/hajimehoshi/ebiten/v2/audio"
	"github.com/hajimehoshi/ebiten/v2/text/v2"

	"github.com/marciodojr/mastersystem-design/internal/emulator"
	"github.com/marciodojr/mastersystem-design/internal/frontend/ui"
	"github.com/marciodojr/mastersystem-design/internal/input"
	"github.com/marciodojr/mastersystem-design/internal/vdp"
)

const (
	windowWidth     = 768
	windowHeight    = 504
	gamepadDeadZone = 0.35
)

// OpenROM loads a cartridge and constructs a fresh machine at reset.
func OpenROM(path string) (*emulator.Machine, error) {
	rom, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("read ROM %q: %w", path, err)
	}
	machine, err := emulator.NewROMMachine(emulator.DefaultConfig(), rom)
	if err != nil {
		return nil, fmt.Errorf("construct machine from ROM %q: %w", path, err)
	}
	return machine, nil
}

// Run hosts playback in a window owned by the calling command.
func Run(machine *emulator.Machine, title string) error {
	ebiten.SetRunnableOnUnfocused(false)
	ebiten.SetTPS(60)
	ebiten.SetWindowSize(windowWidth, windowHeight)
	ebiten.SetWindowTitle(title)

	game := &ebitenGame{NewPlayback(machine)}
	runErr := errors.Join(ebiten.RunGame(game), game.Close())
	if runErr != nil {
		return fmt.Errorf("run Ebitengine frontend: %w", runErr)
	}
	return nil
}

// Playback presents one machine and owns its input and audio player lifecycle.
type Playback struct {
	coordinator *coordinator
	presenter   *ebitenPresenter
	focusReader *focusAwareReader
	paused      bool
}

// NewPlayback prepares a session without opening a window or audio device.
func NewPlayback(machine *emulator.Machine) *Playback {
	diagnosticLog := newDiagnostics(os.Getenv("MASTERSYSTEM_DIAGNOSTICS"), os.Stderr)
	if diagnosticLog != nil {
		diagnosticLog.startup()
	}
	sampleRate := machine.Config().AudioSampleRateHz
	queue := newPCMQueue(sampleRate, defaultAudioQueueFrames)
	focusReader := &focusAwareReader{queue: queue}
	players := &ebitenPlayerLifecycle{reader: focusReader, sampleRate: int(sampleRate)}
	presenter := &ebitenPresenter{}
	inputSource := ebitenControllerSource{}
	return &Playback{
		coordinator: newCoordinator(machine, inputSource, presenter, queue, players, diagnosticLog),
		presenter:   presenter,
		focusReader: focusReader,
	}
}

type ebitenGame struct{ *Playback }

func (game *ebitenGame) Update() error {
	return game.Playback.Update(true)
}

// Paused reports a manual pause, independent of window focus and tab changes.
func (game *Playback) Paused() bool { return game.paused }

// SetPaused releases input and audio immediately. Resume on the next active update.
func (game *Playback) SetPaused(paused bool) error {
	game.paused = paused
	if paused {
		return game.Update(false)
	}
	return nil
}

// Update advances playback when its view owns input and the window has focus.
func (game *Playback) Update(active bool) error {
	active = active && !game.paused
	game.focusReader.inactive.Store(!active)
	return game.updateWithFocus(func() bool { return active && ebiten.IsFocused() })
}

// Close releases the controllers and stops the session's audio player.
func (game *Playback) Close() error {
	game.focusReader.inactive.Store(true)
	return game.coordinator.update(false)
}

func (game *Playback) updateWithFocus(isFocused func() bool) error {
	if game.focusReader.unfocusedObserved.Swap(false) {
		if err := game.coordinator.update(false); err != nil {
			return err
		}
	}
	return game.coordinator.update(isFocused())
}

type focusAwareReader struct {
	queue             *pcmQueue
	inactive          atomic.Bool
	unfocusedObserved atomic.Bool
}

func (reader *focusAwareReader) Read(destination []byte) (int, error) {
	return reader.readWithFocus(destination, !reader.inactive.Load() && ebiten.IsFocused())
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
		lifecycle.context = ebitenaudio.CurrentContext()
		if lifecycle.context == nil {
			lifecycle.context = ebitenaudio.NewContext(lifecycle.sampleRate)
		}
	}
	if lifecycle.context.SampleRate() != lifecycle.sampleRate {
		return fmt.Errorf("audio context sample rate %d, expected %d", lifecycle.context.SampleRate(), lifecycle.sampleRate)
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
	// Allow the focus-loss frame to reach the screen before the host sleeps.
	ebiten.SetRunnableOnUnfocused(ebiten.IsFocused())
	game.Playback.Draw(screen)
}

// Draw renders the last complete frame into the supplied surface.
func (game *Playback) Draw(screen *ebiten.Image) {
	screen.Fill(color.Black)
	if game.presenter.image == nil {
		return
	}
	rect := DisplayRect(screen.Bounds().Dx(), screen.Bounds().Dy())
	options := &ebiten.DrawImageOptions{Filter: ebiten.FilterNearest}
	options.GeoM.Scale(float64(rect.Dx())/frameWidth, float64(rect.Dy())/frameHeight)
	options.GeoM.Translate(float64(rect.Min.X), float64(rect.Min.Y))
	paused := game.paused || !ebiten.IsFocused()
	if paused {
		options.ColorScale.Scale(0.4, 0.4, 0.4, 1)
	}
	screen.DrawImage(game.presenter.image, options)
	if paused {
		drawPauseBadge(screen, rect)
	}
}

func drawPauseBadge(screen *ebiten.Image, rect image.Rectangle) {
	if rect.Dx() < 40 || rect.Dy() < 40 {
		return
	}
	theme := ui.DefaultTheme()
	center := rect.Min.Add(rect.Size().Div(2))
	half := 20
	source, err := ui.DefaultFont()
	if err == nil && rect.Dx() >= 124 {
		half = 62
	}
	badge := image.Rect(-half, -20, half, 20).Add(center)
	ui.FillRect(screen, badge, theme.Background)
	for _, offset := range []int{14, 22} {
		ui.FillRect(screen, image.Rect(offset, 11, offset+4, 29).Add(badge.Min), theme.Focus)
	}
	if half > 20 {
		face := &text.GoTextFace{Source: source, Size: ui.BodyFontSize}
		ui.DrawLabel(screen, face, "Paused", badge.Min.Add(image.Pt(40, 9)), theme.Text)
	}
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
