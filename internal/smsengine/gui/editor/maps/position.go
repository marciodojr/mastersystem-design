package maps

import (
	"fmt"
	"image"
	"strconv"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/marciodojr/mastersystem-design/internal/frontend/interaction"
	"github.com/marciodojr/mastersystem-design/internal/frontend/ui"
	"github.com/marciodojr/mastersystem-design/internal/romkit/tilemap"
)

func positionField(i int) PanelChild {
	child, _ := mapTextInput([2]string{"column_input", "row_input"}[i])
	return child
}

type positionInput struct {
	fields [2]interaction.TextInput
	values [2]string
}

func (p *positionInput) Focused() bool { return p.fields[0].Focused() || p.fields[1].Focused() }
func positionBox(b image.Rectangle, i int) image.Rectangle {
	if b.Empty() {
		return image.Rectangle{}
	}
	box := inspectorCell(b, b.Min.Y+56, 28, i, 2)
	box.Min.X += 22
	return box
}

func (w *Editor) drawPosition(v *ebiten.Image, b image.Rectangle, at image.Point) {
	p := &w.Room.Position
	for i, n := range []int{at.X, at.Y} {
		box := positionBox(b, i)
		w.toolLabel(v, box.Sub(image.Pt(22, 0)), 4, positionField(i).Label)
		val := strconv.Itoa(n)
		if p.fields[i].Focused() {
			val = p.values[i]
		}
		theme.DrawTextInput(v, w.Face.Source, box, p.fields[i], val, "", true)
		ui.Hint(v, box, "Edit the "+positionField(i).Label+" coordinate")
	}
}

func (w *Editor) updateToolInputs(cursor image.Point, clicked bool, l Layout) bool {
	r := &w.Room
	captured := false
	entry, ok := r.Instance()
	at := image.Pt(entry.Column, entry.Row)
	b := l.Section("instance").Body
	if r.Tool == SelectCells {
		b = l.Section("region").Body
		bounds := r.regionBounds()
		ok = !bounds.Empty()
		at = bounds.Min
	}
	for i, n := range []int{at.X, at.Y} {
		p := &r.Position
		f := &p.fields[i]
		box := positionBox(b, i).Intersect(l.Clip)
		if !ok || box.Empty() {
			f.Blur()
			continue
		}
		if !f.Focused() {
			p.values[i] = strconv.Itoa(n)
		}
		child := positionField(i)
		draft := w.panelTextInputValue(child.Binding)
		if draft == nil {
			continue
		}
		value, used := ui.EditTextInput(w.Face.Source, f, w.Events, box, cursor, clicked, *draft, child.MaxLength, func(c rune) bool { return c >= '0' && c <= '9' })
		*draft = value
		captured = captured || used
		if used && w.Events.Pressed("confirm") {
			number, err := strconv.Atoi(value)
			if i == 0 {
				at.X = number
			} else {
				at.Y = number
			}
			if err != nil || !at.In(image.Rect(0, 0, tilemap.Columns, tilemap.Rows)) {
				w.Warn(fmt.Errorf("position outside map"))
				continue
			}
			if r.Tool == SelectCells {
				if err := r.MoveSelectedTiles(at.Sub(r.regionBounds().Min)); err != nil {
					w.Warn(err)
				}
				continue
			}
			r.MoveEntity = true
			w.placeEntity(at)
			r.MoveEntity = false
		}
	}
	return captured
}
