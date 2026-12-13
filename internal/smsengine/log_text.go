package smsengine

import (
	"image"
	"image/color"
	"math"
	"strings"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/inpututil"
	"github.com/hajimehoshi/ebiten/v2/text/v2"
	"github.com/marciodojr/mastersystem-design/internal/frontend/ui"
)

type logPosition struct{ line, column int }
type logRow struct {
	line, first int
	text        []rune
}

const logTextInset = ui.PanelPadding

func (w *workspace) logTextBounds() image.Rectangle {
	return image.Rect(logTextInset, w.logTop(), w.size.X-logTextInset-logScrollbarGap-logScrollbarWidth, w.contentBounds().Max.Y)
}

func (w *workspace) logCharWidth() float64 {
	width, _ := text.Measure("M", w.logFace, 0)
	return width
}

func (w *workspace) wrapLog() {
	columns := max(1, int(float64(w.logTextBounds().Dx())/w.logCharWidth()))
	if w.logRowsRevision == w.logRevision && w.logRowWidth == columns {
		return
	}
	w.logRowWidth, w.logRowsRevision = columns, w.logRevision
	w.logRows = w.logRows[:0]
	for line, entry := range w.log {
		if !w.includeLog(entry.level) {
			continue
		}
		runes := []rune(entry.text)
		for first := 0; first < len(runes); first += columns {
			w.logRows = append(w.logRows, logRow{line, first, runes[first:min(len(runes), first+columns)]})
		}
	}
}

func (w *workspace) logWindow() (first, end, visible int) {
	visible = max(1, w.logTextBounds().Dy()/logLineHeight)
	end = len(w.logRows) - min(w.logOffset, max(0, len(w.logRows)-visible))
	return max(0, end-visible), end, visible
}

func (w *workspace) logScrollbar() ui.Scrollbar {
	text := w.logTextBounds()
	track := image.Rect(text.Max.X+logScrollbarGap, text.Min.Y, text.Max.X+logScrollbarGap+logScrollbarWidth, text.Max.Y)
	first, _, visible := w.logWindow()
	return ui.LayoutScrollbar(track, true, visible, max(0, len(w.logRows)-visible), first)
}

func (w *workspace) orderedLogSelection() (logPosition, logPosition) {
	a, b := w.logAnchor, w.logCaret
	if a.line > b.line || a.line == b.line && a.column > b.column {
		return b, a
	}
	return a, b
}

func (w *workspace) selectedLogText() string {
	a, b := w.orderedLogSelection()
	if a == b || b.line >= len(w.log) {
		return ""
	}
	var selected strings.Builder
	firstLine := true
	for i := a.line; i <= b.line; i++ {
		if !w.includeLog(w.log[i].level) {
			continue
		}
		line := []rune(w.log[i].text)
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

func (w *workspace) updateLogText() {
	w.wrapLog()
	_, _, visible := w.logWindow()
	_, wheel := ebiten.Wheel()
	w.logOffset += int(wheel * logWheelRows)
	control := ebiten.IsKeyPressed(ebiten.KeyControl) || ebiten.IsKeyPressed(ebiten.KeyMeta)
	switch {
	case inpututil.IsKeyJustPressed(ebiten.KeyPageUp):
		w.logOffset += visible
	case inpututil.IsKeyJustPressed(ebiten.KeyPageDown):
		w.logOffset -= visible
	case inpututil.IsKeyJustPressed(ebiten.KeyHome):
		w.logOffset = len(w.logRows)
	case inpututil.IsKeyJustPressed(ebiten.KeyEnd):
		w.logOffset = 0
	case control && inpututil.IsKeyJustPressed(ebiten.KeyA) && len(w.logRows) > 0:
		first, last := w.logRows[0], w.logRows[len(w.logRows)-1]
		w.logAnchor, w.logCaret = logPosition{first.line, first.first}, logPosition{last.line, last.first + len(last.text)}
	case control && inpututil.IsKeyJustPressed(ebiten.KeyC):
		if selection := w.selectedLogText(); selection != "" {
			if err := w.clipboard.copy(selection); err != nil {
				w.warn(err)
			}
		}
	}
	x, y := ebiten.CursorPosition()
	bounds := w.logTextBounds()
	clicked := inpututil.IsMouseButtonJustPressed(ebiten.MouseButtonLeft)
	pressed := ebiten.IsMouseButtonPressed(ebiten.MouseButtonLeft) && !w.pointerClaimed
	bar := w.logScrollbar()
	cursor := image.Pt(x, y)
	if !pressed {
		w.logScrollDragging = false
	}
	if clicked && pressed && !bar.Thumb.Empty() && cursor.In(bar.Track) {
		w.logScrollDragging = true
		w.logScrollGrab = bar.Grab(cursor)
		w.logDragging = false
	}
	if w.logScrollDragging {
		w.logOffset = max(0, len(w.logRows)-visible) - bar.OffsetAt(cursor, w.logScrollGrab)
		return
	}
	if !pressed {
		w.logDragging = false
	}
	start := clicked && pressed && image.Pt(x, y).In(bounds)
	if w.logDragging && !start {
		if y < bounds.Min.Y {
			w.logOffset++
		}
		if y >= bounds.Max.Y {
			w.logOffset--
		}
	}
	w.logOffset = min(max(0, w.logOffset), max(0, len(w.logRows)-visible))
	first, end, _ := w.logWindow()
	if (start || w.logDragging) && first < end {
		row := w.logRows[min(end-1, first+max(0, (y-bounds.Min.Y)/logLineHeight))]
		column := min(len(row.text), max(0, int(math.Round(float64(x-bounds.Min.X)/w.logCharWidth()))))
		w.logCaret = logPosition{row.line, row.first + column}
		if start {
			w.logAnchor, w.logDragging = w.logCaret, true
		}
	}
}

func (w *workspace) drawLogText(screen *ebiten.Image) {
	ui.CursorTarget(screen, w.logTextBounds(), ebiten.CursorShapeText)
	w.wrapLog()
	bounds := w.logTextBounds()
	if bounds.Empty() {
		return
	}
	clipped := screen.SubImage(bounds).(*ebiten.Image)
	first, end, _ := w.logWindow()
	a, b := w.orderedLogSelection()
	charWidth := w.logCharWidth()
	for i, row := range w.logRows[first:end] {
		y := bounds.Min.Y + i*logLineHeight
		if a != b && row.line >= a.line && row.line <= b.line {
			start, end := 0, len(row.text)
			if row.line == a.line {
				start = max(0, a.column-row.first)
			}
			if row.line == b.line {
				end = min(end, b.column-row.first)
			}
			if end > start {
				ui.FillRect(clipped, image.Rect(bounds.Min.X+int(float64(start)*charWidth), y,
					bounds.Min.X+int(float64(end)*charWidth), y+logLineHeight), theme.Accent)
			}
		}
		var tint color.Color = theme.Text
		if row.first == 0 {
			tint = workspaceLevelColor(w.log[row.line].level)
		}
		ui.DrawLabel(clipped, w.logFace, string(row.text), image.Pt(bounds.Min.X, y), tint)
	}
	theme.DrawScrollbar(screen, w.logScrollbar())
}
