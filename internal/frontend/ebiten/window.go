package ebiten

import (
	"errors"
	"fmt"

	"github.com/hajimehoshi/ebiten/v2"

	"github.com/marciodojr/mastersystem-design/internal/emulator"
)

const (
	windowWidth  = 768
	windowHeight = 504
)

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

type ebitenGame struct{ *Playback }

func (game *ebitenGame) Update() error {
	return game.Playback.Update(true)
}

func (game *ebitenGame) Draw(screen *ebiten.Image) {
	// Allow the focus-loss frame to reach the screen before the host sleeps.
	ebiten.SetRunnableOnUnfocused(ebiten.IsFocused())
	game.Playback.Draw(screen)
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

var _ ebiten.Game = (*ebitenGame)(nil)
