package logs

import (
	"image"
	"image/color"
	"iter"
	"math"
	"strings"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/text/v2"
	"github.com/marciodojr/mastersystem-design/internal/frontend/ui"
	"github.com/marciodojr/mastersystem-design/internal/smsengine/gui/editor/shell"
)

type logPosition struct{ line, column int }
type logRow struct {
	Line, first int
	text        []rune
}

const logTextInset = ui.PanelPadding

func (w *Editor) LogTextBounds() image.Rectangle {
	return image.Rect(logTextInset, w.LogTop(), w.Size.X-logTextInset-shell.LogScrollbarGap-shell.LogScrollbarWidth, w.ContentBounds().Max.Y)
}

func (w *Editor) logCharWidth() float64 {
	width, _ := text.Measure("M", w.TextFace, 0)
	return width
}

// Keep spaces in the source range so selection offsets survive reflow.
// A token wider than the viewport still wraps at the column limit.
func wrappedLogRows(text string, columns int) iter.Seq2[int, []rune] {
	return func(yield func(int, []rune) bool) {
		runes := []rune(text)
		for first := 0; first < len(runes); {
			end := min(first+columns, len(runes))
			if end < len(runes) && runes[end] != ' ' {
				for i := end - 1; i > first; i-- {
					if runes[i] == ' ' {
						end = i + 1
						break
					}
				}
			}
			if !yield(first, runes[first:end]) {
				return
			}
			first = end
		}
	}
}

func (w *Editor) WrapLog() {
	columns := max(1, int(float64(w.LogTextBounds().Dx())/w.logCharWidth()))
	if w.logRowsRevision == w.logRevision && w.logRowWidth == columns {
		return
	}
	w.logRowWidth, w.logRowsRevision = columns, w.logRevision
	w.logRows = w.logRows[:0]
	for line, entry := range w.Lines {
		if !w.includeLog(entry.Level) {
			continue
		}
		for first, row := range wrappedLogRows(entry.Text, columns) {
			w.logRows = append(w.logRows, logRow{line, first, row})
		}
	}
}

func (w *Editor) logWindow() (first, end, visible int) {
	visible = max(1, w.LogTextBounds().Dy()/shell.LogLineHeight)
	end = len(w.logRows) - min(w.LogOffset, max(0, len(w.logRows)-visible))
	return max(0, end-visible), end, visible
}

func (w *Editor) LogScrollbar() ui.Scrollbar {
	text := w.LogTextBounds()
	track := image.Rect(text.Max.X+shell.LogScrollbarGap, text.Min.Y, text.Max.X+shell.LogScrollbarGap+shell.LogScrollbarWidth, text.Max.Y)
	first, _, visible := w.logWindow()
	return ui.LayoutScrollbar(track, true, visible, max(0, len(w.logRows)-visible), first)
}

func (w *Editor) orderedLogSelection() (logPosition, logPosition) {
	a, b := w.logAnchor, w.logCaret
	if a.line > b.line || a.line == b.line && a.column > b.column {
		return b, a
	}
	return a, b
}

func (w *Editor) SelectedLogText() string {
	a, b := w.orderedLogSelection()
	if a == b || b.line >= len(w.Lines) {
		return ""
	}
	var selected strings.Builder
	firstLine := true
	for i := a.line; i <= b.line; i++ {
		if !w.includeLog(w.Lines[i].Level) {
			continue
		}
		line := []rune(w.Lines[i].Text)
		first, end := 0, len(line)
		if i == a.line {
			first = min(a.column, end)
		}
		if i == b.line {
			end = min(b.column, end)
		}
		if !firstLine {
			selected.WriteByte('\n')
		}
		firstLine = false
		selected.WriteString(string(line[first:end]))
	}
	return selected.String()
}

func (w *Editor) updateLogText() {
	w.WrapLog()
	_, _, visible := w.logWindow()
	wheel := w.Events.WheelY
	w.LogOffset += int(wheel * shell.LogWheelRows)

	switch {
	case w.Events.Pressed("log.page_up"):
		w.LogOffset += visible
	case w.Events.Pressed("log.page_down"):
		w.LogOffset -= visible
	case w.Events.Pressed("log.home"):
		w.LogOffset = len(w.logRows)
	case w.Events.Pressed("log.end"):
		w.LogOffset = 0
	case w.Events.Pressed("log.select_all") && len(w.logRows) > 0:
		first, last := w.logRows[0], w.logRows[len(w.logRows)-1]
		w.logAnchor, w.logCaret = logPosition{first.Line, first.first}, logPosition{last.Line, last.first + len(last.text)}
	case w.Events.Pressed("log.copy"):
		if selection := w.SelectedLogText(); selection != "" {
			if err := w.Clipboard.copy(selection); err != nil {
				w.Warn(err)
			}
		}
	}
	cursor := w.Events.Cursor
	bounds := w.LogTextBounds()
	clicked := w.Events.Left.Clicked
	pressed := w.Events.Left.Down && !w.PointerClaimed
	bar := w.LogScrollbar()

	if !pressed {
		w.LogScrollDragging = false
	}
	if clicked && pressed && !bar.Thumb.Empty() && cursor.In(bar.Track) {
		w.LogScrollDragging = true
		w.logScrollGrab = bar.Grab(cursor)
		w.LogDragging = false
	}
	if w.LogScrollDragging {
		w.LogOffset = max(0, len(w.logRows)-visible) - bar.OffsetAt(cursor, w.logScrollGrab)
		return
	}
	if !pressed {
		w.LogDragging = false
	}
	start := clicked && pressed && cursor.In(bounds)
	if w.LogDragging && !start {
		if cursor.Y < bounds.Min.Y {
			w.LogOffset++
		}
		if cursor.Y >= bounds.Max.Y {
			w.LogOffset--
		}
	}
	w.LogOffset = min(max(0, w.LogOffset), max(0, len(w.logRows)-visible))
	first, end, _ := w.logWindow()
	if (start || w.LogDragging) && first < end {
		row := w.logRows[min(end-1, first+max(0, (cursor.Y-bounds.Min.Y)/shell.LogLineHeight))]
		column := min(len(row.text), max(0, int(math.Round(float64(cursor.X-bounds.Min.X)/w.logCharWidth()))))
		w.logCaret = logPosition{row.Line, row.first + column}
		if start {
			w.logAnchor, w.LogDragging = w.logCaret, true
		}
	}
}

func (w *Editor) drawLogText(screen *ebiten.Image) {
	ui.CursorTarget(screen, w.LogTextBounds(), ebiten.CursorShapeText)
	ui.Hint(screen, w.LogTextBounds(), "Drag to select log text for copying")
	w.WrapLog()
	bounds := w.LogTextBounds()
	if bounds.Empty() {
		return
	}
	clipped := screen.SubImage(bounds).(*ebiten.Image)
	first, end, _ := w.logWindow()
	a, b := w.orderedLogSelection()
	charWidth := w.logCharWidth()
	for i, row := range w.logRows[first:end] {
		y := bounds.Min.Y + i*shell.LogLineHeight
		if a != b && row.Line >= a.line && row.Line <= b.line {
			start, end := 0, len(row.text)
			if row.Line == a.line {
				start = max(0, a.column-row.first)
			}
			if row.Line == b.line {
				end = min(end, b.column-row.first)
			}
			if end > start {
				ui.FillRect(clipped, image.Rect(bounds.Min.X+int(float64(start)*charWidth), y,
					bounds.Min.X+int(float64(end)*charWidth), y+shell.LogLineHeight), theme.Accent)
			}
		}
		var tint color.Color = theme.Text
		if row.first == 0 {
			tint = workspaceLevelColor(w.Lines[row.Line].Level)
		}
		ui.DrawLabel(clipped, w.TextFace, string(row.text), image.Pt(bounds.Min.X, y), tint)
	}
	theme.DrawScrollbar(screen, w.LogScrollbar())
}
