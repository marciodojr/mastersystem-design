package sound

import (
	"image"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/marciodojr/mastersystem-design/internal/frontend/ui"
	"github.com/marciodojr/mastersystem-design/internal/smsengine/gui/editor/view"
)

func (v *View) Activate() {}

func (v *View) surface(content image.Rectangle) ui.Surface {
	width, height := v.Layout(content.Dx(), content.Dy())
	return ui.FitSurface(content, image.Pt(width, height))
}

func (v *View) Update(in view.Input) error {
	v.Events = in.Events
	point := v.surface(in.Content).Local(in.Events.Cursor)
	if in.Events.Left.Clicked && in.Events.Cursor.In(in.Toolbar.Bounds) {
		v.ClickToolbar(in.Events.Cursor, in.Toolbar)
		return nil
	}
	return v.UpdateAt(point.X, point.Y)
}

func (v *View) Draw(f view.Frame) {
	surface := v.surface(f.Content)
	f.DrawSurface(f.Screen, surface, func(canvas *ebiten.Image) { v.DrawAtScale(canvas, surface.Scale) })
	ui.FillRect(f.Screen, f.Toolbar.Bounds, ui.DefaultTheme().Panel)
	v.DrawToolbar(f.Screen, f.Toolbar, f.Cursor)
}
