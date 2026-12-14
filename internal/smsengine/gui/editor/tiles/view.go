package tiles

import (
	"image"

	"github.com/marciodojr/mastersystem-design/internal/smsengine/gui/editor/view"
)

func (v *View) Update(in view.Input) error {
	v.Events = in.Events
	point := in.Events.Cursor.Sub(in.Content.Min)
	if in.Claimed {
		point = image.Pt(-1, -1)
	}
	return v.UpdateAt(point.X, point.Y)
}
func (v *View) Draw(f view.Frame) { f.Canvas(v.editor.Draw) }
