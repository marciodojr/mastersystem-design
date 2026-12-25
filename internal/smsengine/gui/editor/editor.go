package editor

//go:generate go run ../../../uigen -all -root ../../../..

import (
	"log/slog"

	"github.com/marciodojr/mastersystem-design/internal/smsengine/gui/editor/actorview"
	playview "github.com/marciodojr/mastersystem-design/internal/smsengine/gui/editor/emulator"
	"github.com/marciodojr/mastersystem-design/internal/smsengine/gui/editor/shell"
	"github.com/marciodojr/mastersystem-design/internal/smsengine/gui/editor/view"
)

// Resolve against the current project and player, including after a rebuild.
func (w *workspace) activeEditor() view.Editor {
	switch w.Tab {
	case shell.TilesTab:
		if w.tiles != nil {
			return w.tiles
		}
	case shell.SoundTab:
		if w.sound != nil {
			return w.sound
		}
	case shell.PalettesTab:
		return &w.palettes
	case shell.MapTab:
		return &w.Map
	case shell.SpritesTab, shell.EntitiesTab:
		return actorTab{w}
	case shell.PlayTab:
		body := w.PlaybackBounds()
		return playview.Editor{Player: w.play, Bounds: body, Empty: func(f view.Frame) {
			w.Label(f.Screen, shell.PlaybackMessage, body.Min.X+shell.PlaybackMessageInset, body.Min.Y+shell.PlaybackMessageInset, theme.Text)
		}, PauseError: func(err error) {
			w.Logs.Event(slog.LevelError, "EMU", "Playback could not pause", slog.String("error", err.Error()))
		}}
	case shell.LogTab:
		return &w.Logs
	}
	return nil
}

type actorTab struct{ *workspace }

func (a actorTab) Activate() {
	if a.Tab == shell.SpritesTab {
		if a.tiles != nil {
			a.spriteEditor().RefreshSource(a.tiles.Snapshot())
		}
		a.actors.Browsers[a.actorView().Kind].Reveal = true
		if a.actors.SuspendedSpriteDraft.Field != "" {
			a.actors.Draft = a.actors.SuspendedSpriteDraft
			a.actors.SuspendedSpriteDraft = actorview.Draft{}
		}
	}
}
func (a actorTab) Deactivate() { a.deactivateActors() }
func (a actorTab) Update(in view.Input) error {
	a.updateActors(in.Events.Cursor.Sub(in.Content.Min))
	return nil
}

func (a actorTab) Draw(f view.Frame) { f.Canvas(a.drawActors) }
