package editor

import (
	"image"

	"github.com/marciodojr/mastersystem-design/internal/frontend/ui"
	"github.com/marciodojr/mastersystem-design/internal/smsengine/gui/editor/shell"
)

type importLayout struct {
	controls                       map[string]image.Rectangle
	grid, source, scene, files     image.Rectangle
	swatches                       [16]image.Rectangle
	rail, toolbar, inspector, body image.Rectangle
	panel                          ui.CanvasPanel
	options                        ui.PanelOptions
	bar                            ui.Scrollbar
}

func (a *artImport) layout(size image.Point) importLayout {
	content := ui.LayoutFrame(size, shell.ToolbarHeight, shell.StatusHeight).Content
	toolbar, cols, _ := ui.LayoutArtworkEditor(content.Size(), 0)
	l := importLayout{rail: cols.Left.Add(content.Min), toolbar: toolbar.Bounds.Add(content.Min),
		inspector: cols.Right.Add(content.Min), panel: ui.EditorCanvas.WithScrollbars(false).Layout(cols.Center.Add(content.Min)),
		files: image.Rect(20, 74, size.X-20, size.Y-80)}
	l.body = l.inspector
	l.body.Max.Y -= 56
	a.panel.Visible = true
	l.options = ui.PanelOptions{Scrollable: true, ViewportExtent: l.body.Dy(), ContentExtent: 964}
	l.bar = a.panel.Layout(l.body, l.options).Scrollbar
	l.grid = l.panel.Viewport
	area := l.body.Sub(image.Pt(0, a.panel.Scroll))
	area.Max.X -= 8
	row := func(y, i, n int) image.Rectangle { return ui.PanelButtonBounds(area, y, i, n, 30) }
	l.controls = map[string]image.Rectangle{
		"name": row(30, 0, 1), "columns": row(88, 0, 2), "rows": row(88, 1, 2),
		"columnsSlider": row(122, 0, 2), "rowsSlider": row(122, 1, 2),
		"ratio": row(156, 0, 1), "optimize": row(188, 0, 1), "exact": row(220, 0, 1),
		"palette0": row(257, 0, 2), "palette1": row(257, 1, 2),
		"background": row(368, 0, 2), "reset": row(368, 1, 2),
		"none": row(431, 0, 3), "base": row(431, 1, 3), "scenery": row(431, 2, 3),
		"x": row(489, 0, 2), "y": row(489, 1, 2),
		"grid": l.grid, "up": image.Rect(20, 16, 100, 50), "pickerCancel": image.Rect(size.X-122, 16, size.X-18, 50),
	}
	for i, id := range []string{"preview", "cancel", "apply"} {
		l.controls[id] = ui.PanelButtonBounds(l.inspector, l.inspector.Dy()-44, i, 3, 32)
	}
	for i, id := range swatchIDs {
		l.swatches[i] = row(294+i/8*36, i%8, 8)
		l.controls[id] = l.swatches[i]
	}
	x := area.Min.X + (area.Dx()-256)/2
	y := area.Min.Y + 554
	l.scene = image.Rect(x, y, x+256, y+192)
	l.controls["scene"] = l.scene
	l.source = image.Rect(area.Min.X+12, y+228, area.Max.X-12, y+398)
	return l
}

func inInspector(id string) bool {
	switch id {
	case "grid", "preview", "apply", "cancel":
		return false
	}
	return true
}

func (a *artImport) revealControl(l importLayout, id string) {
	if !inInspector(id) {
		return
	}
	r := l.controls[id].Inset(-5)
	if a.fields[id] != nil || id == "scene" {
		r.Min.Y -= 22
	}
	a.panel.Scroll += min(0, r.Min.Y-l.body.Min.Y) + max(0, r.Max.Y-l.body.Max.Y)
}
