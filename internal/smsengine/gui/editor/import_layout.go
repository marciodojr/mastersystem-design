package editor

import (
	"image"
	"slices"

	"github.com/marciodojr/mastersystem-design/internal/frontend/ui"
	"github.com/marciodojr/mastersystem-design/internal/smsengine/gui/editor/shell"
)

var importTools = []string{"pencil", "pick", "erase", "reset", "crop", "uncrop", "lines", "smaller", "fit", "larger"}
var cropTools = []string{"full", "cancelCrop", "useCrop"}
var importSections = []struct {
	id     string
	height int
}{{"info", 298}, {"settings", 236}, {"colors", 146}, {"destination", 318}}

type importLayout struct {
	summary                        image.Rectangle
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
	l.grid = l.panel.Viewport
	l.controls = map[string]image.Rectangle{"grid": l.grid, "up": image.Rect(20, 16, 100, 50), "pickerCancel": image.Rect(size.X-122, 16, size.X-18, 50)}
	toolbar.Format = ui.IconName
	toolbar.Bounds = l.toolbar
	tools := importTools
	if a.cropping != nil {
		tools = cropTools
	}
	for i, id := range tools {
		l.controls[id] = toolbar.CenteredButton(i, len(tools))
	}
	for i, id := range []string{"preview", "cancel", "apply"} {
		l.controls[id] = ui.PanelButtonBounds(l.inspector, l.inspector.Dy()-44, i, 3, 32)
	}
	sections := slices.Clone(importSections)
	stacked := l.body.Dx() < 352
	if stacked {
		for i := range sections {
			if sections[i].id == "settings" {
				sections[i].height += 30
			}
		}
	}
	extent := 8
	for _, s := range sections {
		extent += 36
		if !a.collapsed[s.id] {
			extent += s.height
		}
	}
	l.options = ui.PanelOptions{Scrollable: true, ViewportExtent: l.body.Dy(), ContentExtent: extent}
	l.bar = a.panel.Layout(l.body, l.options).Scrollbar
	area := l.body.Sub(image.Pt(0, a.panel.Scroll))
	area.Max.X -= 8
	row := func(y, i, n int) image.Rectangle { return ui.PanelButtonBounds(area, y, i, n, 30) }
	y := 8
	for _, s := range sections {
		l.controls[s.id] = row(y, 0, 1)
		y += 36
		if a.collapsed[s.id] {
			continue
		}
		switch s.id {
		case "info":
			l.summary = image.Rect(area.Min.X+12, area.Min.Y+y, area.Max.X-12, area.Min.Y+y+s.height-8)
			l.source = l.summary
			l.source.Min.Y += 144
		case "settings":
			l.controls["name"] = row(y+22, 0, 1)
			for i, id := range []string{"columns", "rows"} {
				l.controls[id] = row(y+78, i, 2)
				l.controls[id+"Slider"] = row(y+111, i, 2)
			}
			top := y + 142
			if stacked {
				l.controls["native"] = row(top, 0, 1)
				top += 30
				l.controls["ratio"] = row(top, 0, 1)
			} else {
				l.controls["native"] = row(top, 0, 2)
				l.controls["ratio"] = row(top, 1, 2)
			}
			l.controls["optimize"] = row(top+30, 0, 1)
			l.controls["exact"] = row(top+60, 0, 1)
		case "colors":
			l.controls["palette0"] = row(y, 0, 2)
			l.controls["palette1"] = row(y, 1, 2)
			for i, id := range swatchIDs {
				l.swatches[i] = row(y+36+i/8*36, i%8, 8)
				l.controls[id] = l.swatches[i]
			}
			l.controls["background"] = row(y+108, 0, 1)
		case "destination":
			for i, id := range []string{"none", "base", "scenery"} {
				l.controls[id] = row(y, i, 3)
			}
			l.controls["x"] = row(y+56, 0, 2)
			l.controls["y"] = row(y+56, 1, 2)
			x := (area.Min.X + area.Max.X - 256) / 2
			top := area.Min.Y + y + 116
			l.scene = image.Rect(x, top, x+256, top+192)
			l.controls["scene"] = l.scene
		}
		y += s.height
	}
	return l
}

func inInspector(id string) bool {
	if slices.Contains(importTools, id) {
		return false
	}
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
