// Package logs records diagnostics and implements the Log tab.
package logs

import (
	"github.com/hajimehoshi/ebiten/v2/text/v2"
	"github.com/marciodojr/mastersystem-design/internal/frontend/ui"
	"github.com/marciodojr/mastersystem-design/internal/smsengine/gui/editor/shell"
	"github.com/marciodojr/mastersystem-design/internal/smsengine/gui/editor/view"
)

type Editor struct {
	*shell.State
	TextFace                     *text.GoTextFace
	Latest                       Line
	Lines                        []Line
	LogOffset                    int
	LogFilter                    Selection
	LogFilterOpen                bool
	logRevision, logRowsRevision uint64
	logRowWidth                  int
	logRows                      []logRow
	logAnchor, logCaret          logPosition
	LogDragging                  bool
	LogScrollDragging            bool
	logScrollGrab                int
	Clipboard                    LogClipboard
}

func (l *Editor) Activate() {}
func (l *Editor) Deactivate() {
	l.LogDragging = false
	l.LogScrollDragging = false
	l.LogFilterOpen = false
}

func (l *Editor) Update(in view.Input) error {
	if l.UpdateLogFilter(in.Events.Cursor, in.Events.Left.Clicked) {
		l.PointerClaimed = in.Events.Left.Down
	} else {
		l.updateLogText()
	}
	return nil
}

func (l *Editor) Draw(f view.Frame) { l.drawLogText(f.Screen); l.drawLogFilter(f.Screen) }

const logLimit = 2000

var theme = ui.DefaultTheme()
