package smsengine

import (
	"fmt"
	"image"
	"strconv"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/inpututil"
	"github.com/marciodojr/mastersystem-design/internal/frontend/ui"
	"github.com/marciodojr/mastersystem-design/internal/romkit/tilemap"
)

func positionField(i int) panelChild {
	child, _ := mapTextInput([2]string{"column_input", "row_input"}[i])
	return child
}

type positionInput struct {
	fields [2]ui.TextInput
	values [2]string
}

func (p *positionInput) focused() bool { return p.fields[0].Focused() || p.fields[1].Focused() }
func positionBox(b image.Rectangle, i int) image.Rectangle {
	if b.Empty() {
		return image.Rectangle{}
	}
	box := inspectorCell(b, b.Min.Y+56, 28, i, 2)
	box.Min.X += 22
	return box
}

func (w *workspace) drawPosition(v *ebiten.Image, b image.Rectangle, at image.Point) {
	p := &w.room.position
	for i, n := range []int{at.X, at.Y} {
		box := positionBox(b, i)
		w.toolLabel(v, box.Sub(image.Pt(22, 0)), 4, positionField(i).Label)
		val := strconv.Itoa(n)
		if p.fields[i].Focused() {
			val = p.values[i]
		}
		theme.DrawTextInput(v, w.face.Source, box, p.fields[i], val, "", true)
	}
}

func (w *workspace) updateToolInputs(cursor image.Point, clicked bool, l mapLayout) bool {
	r := &w.room
	captured := false
	entry, ok := r.instance()
	at := image.Pt(entry.Column, entry.Row)
	b := l.section("instance").body
	if r.tool == selectCells {
		b = l.section("region").body
		bounds := r.regionBounds()
		ok = !bounds.Empty()
		at = bounds.Min
	}
	for i, n := range []int{at.X, at.Y} {
		p := &r.position
		f := &p.fields[i]
		box := positionBox(b, i).Intersect(l.clip)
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
		value, used := f.Update(box, cursor, clicked, *draft, child.MaxLength, func(c rune) bool { return c >= '0' && c <= '9' })
		*draft = value
		captured = captured || used
		if used && inpututil.IsKeyJustPressed(ebiten.KeyEnter) {
			number, err := strconv.Atoi(value)
			if i == 0 {
				at.X = number
			} else {
				at.Y = number
			}
			if err != nil || !at.In(image.Rect(0, 0, tilemap.Columns, tilemap.Rows)) {
				w.warn(fmt.Errorf("position outside map"))
				continue
			}
			if r.tool == selectCells {
				if err := r.moveSelectedTiles(at.Sub(r.regionBounds().Min)); err != nil {
					w.warn(err)
				}
				continue
			}
			r.moveEntity = true
			w.placeEntity(at)
			r.moveEntity = false
		}
	}
	return captured
}
