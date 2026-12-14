package ebiten

import (
	"fmt"
	"io"
	"time"

	ebitenaudio "github.com/hajimehoshi/ebiten/v2/audio"

	"github.com/marciodojr/mastersystem-design/internal/playback"
)

type audioPlayer struct {
	context    *ebitenaudio.Context
	reader     io.Reader
	sampleRate int
	player     *ebitenaudio.Player
}

func (lifecycle *audioPlayer) Start() error {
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

func (lifecycle *audioPlayer) Stop() error {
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

func (*host) NewPlayer(reader io.Reader, sampleRate uint32) playback.Player {
	return &audioPlayer{reader: reader, sampleRate: int(sampleRate)}
}
