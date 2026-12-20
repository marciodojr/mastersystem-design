package maps

import (
	"image"
	"image/color"
	"math"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/vector"
	"github.com/marciodojr/mastersystem-design/internal/frontend/ui"
)

func drawResetIcon(screen *ebiten.Image, x, y float32, ink color.Color) {
	var arc vector.Path
	arc.Arc(x, y, 7, math.Pi, math.Pi*2.78, vector.Clockwise)
	arc.MoveTo(x-10, y-3)
	arc.LineTo(x-7, y+1)
	arc.LineTo(x-3, y-3)
	var opts vector.DrawPathOptions
	opts.ColorScale.ScaleWithColor(ink)
	opts.AntiAlias = true
	vector.StrokePath(screen, &arc, &vector.StrokeOptions{Width: ui.ButtonIconStroke}, &opts)
	vector.FillCircle(screen, x, y, 2, ink, true)
}

func (w *Editor) brushButton(screen *ebiten.Image, b image.Rectangle, hint string, active, available bool, icon func(float32, float32, color.Color)) {
	state := ui.SelectionState(active, w.inspectorCursor().In(b))
	if !available {
		state = ui.ButtonDisabled
	}
	theme.DrawToolbarButton(screen, w.Face.Source, b, ui.IconOnly, hint, state, icon)
}

func (w *Editor) drawBrushChoices(screen *ebiten.Image, l Layout, enabled bool) {
	r := &w.Room
	for i, target := range Inspector.PaintTargets {
		w.brushButton(screen, l.PaintTarget(i), target.Label, r.Tool == target.Tool, true, func(x, y float32, ink color.Color) {
			// A filled plane marks the layer that receives the next stroke.
			for _, top := range []bool{false, true} {
				cy := y + 4
				if top {
					cy = y - 4
				}
				for j := -3; j <= 3; j++ {
					half := float32(8 - 2*max(j, -j))
					if top == (target.Tool == PaintScenery) {
						vector.StrokeLine(screen, x-half, cy+float32(j), x+half, cy+float32(j), 1, ink, false)
					} else {
						for _, dx := range []float32{-half, half} {
							vector.FillRect(screen, x+dx-1, cy+float32(j), 3, 1, ink, false)
						}
					}
				}
			}
		})
	}
	for _, attr := range Inspector.BrushAttributes {
		if attr.Attribute != BrushPriority {
			continue
		}
		for i, label := range attr.Choices {
			w.brushButton(screen, l.PriorityButton(i), attr.Hints[i], priorityValue(r.Priority) == i, enabled, func(x, y float32, ink color.Color) {
				// Direction is relative to sprites, independent of the target layer.
				dy := float32(1 - 2*i)
				vector.StrokeLine(screen, x-5, y-6*dy, x-5, y+5*dy, 2, ink, false)
				for _, dx := range []float32{-5, 5} {
					vector.StrokeLine(screen, x-5+dx, y, x-5, y+5*dy, 2, ink, false)
				}
				ui.DrawButtonLabel(screen, w.Face.Source, label, image.Pt(int(x)+3, int(y)-8), ink)
			})
		}
	}
}
