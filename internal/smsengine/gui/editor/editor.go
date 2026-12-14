package editor

import (
	"log/slog"

	playview "github.com/marciodojr/mastersystem-design/internal/smsengine/gui/editor/emulator"
	mapeditor "github.com/marciodojr/mastersystem-design/internal/smsengine/gui/editor/maps"
	"github.com/marciodojr/mastersystem-design/internal/smsengine/gui/editor/view"
)

// Resolve against the current project and player, including after a rebuild.
func (w *workspace) activeEditor() view.Editor {
	switch w.tab {
	case tilesTab:
		if w.tiles != nil {
			return w.tiles
		}
	case soundTab:
		if w.sound != nil {
			return w.sound
		}
	case palettesTab:
		return &w.palettes
	case mapTab:
		return mapeditor.Editor{
			Viewport: &w.room.Viewport, RevealPicker: &w.room.revealPicker,
			CancelTools: w.cancelMapTools, Handle: w.updateMap, Render: w.drawRoom,
		}
	case spritesTab, entitiesTab:
		return actorTab{w}
	case playTab:
		body := w.playbackBounds()
		return playview.Editor{Player: w.play, Bounds: body, Empty: func(f view.Frame) {
			w.label(f.Screen, playbackMessage, body.Min.X+playbackMessageInset, body.Min.Y+playbackMessageInset, theme.Text)
		}, PauseError: func(err error) {
			w.event(slog.LevelError, "EMU", "Playback could not pause", slog.String("error", err.Error()))
		}}
	case logTab:
		return logView{w}
	}
	return nil
}

type logView struct{ *workspace }

func (l logView) Activate() {}
func (l logView) Deactivate() {
	l.logDragging = false
	l.logScrollDragging = false
	l.logFilterOpen = false
}

func (l logView) Update(in view.Input) error {
	if l.updateLogFilter(in.Cursor, in.Clicked) {
		l.pointerClaimed = in.Pressed
	} else {
		l.updateLogText()
	}
	return nil
}

func (l logView) Draw(f view.Frame) { l.drawLogText(f.Screen); l.drawLogFilter(f.Screen) }

type actorTab struct{ *workspace }

func (a actorTab) Activate()   {}
func (a actorTab) Deactivate() { a.deactivateActors() }
func (a actorTab) Update(in view.Input) error {
	a.updateActors(in.Cursor.Sub(in.Content.Min))
	return nil
}

func (a actorTab) Draw(f view.Frame) { f.Canvas(a.drawActors) }
