package editor

import (
	"image"
	"slices"

	"github.com/marciodojr/mastersystem-design/internal/frontend/tilepreview"
	"github.com/marciodojr/mastersystem-design/internal/frontend/ui"
	"github.com/marciodojr/mastersystem-design/internal/smsengine/gui/editor/shell"
)

var importTools = []string{"undo", "redo", "pencil", "pick", "erase", "reset", "selectPixels", "selectTiles", "line", "wand", "fillSelection", "crop", "uncrop", "lines", "origins", "smaller", "fit", "larger"}
var importViews = []string{"original", "indexed"}
var cropTools = []string{"full", "cancelCrop", "useCrop"}

const (
	importOptionsTop   = 142
	importOptionHeight = ui.CheckboxRowHeight + ui.ButtonMargin
)

var importSections = [...]struct {
	id     string
	height int
}{
	{"info", 298},
	{"settings", importOptionsTop + importOptionHeight + ui.PanelButtonGap},
	{"colors", 4 * (ui.PanelButtonHeight + ui.PanelButtonGap)},
	{"destination", 318},
}

type importLayout struct {
	summary               image.Rectangle
	controls              map[string]image.Rectangle
	grid, source, scene   image.Rectangle
	swatches              [16]image.Rectangle
	rail, inspector, body image.Rectangle
	toolbar               ui.EditorToolbar
	tools                 []string
	sections              [len(importSections)]ui.Expansion
	panel                 ui.CanvasPanel
	options               ui.PanelOptions
	bar                   ui.Scrollbar
}

func (a *artImport) layout(size image.Point) importLayout {
	content := ui.LayoutFrame(size, shell.ToolbarHeight, shell.StatusHeight).Content
	toolbar, cols, _ := ui.LayoutArtworkEditor(content.Size(), 0)
	toolbar.Bounds = toolbar.Bounds.Add(content.Min)
	l := importLayout{rail: cols.Left.Add(content.Min), toolbar: toolbar, tools: importTools,
		inspector: cols.Right.Add(content.Min), panel: ui.EditorCanvas.WithScrollbars(false).Layout(cols.Center.Add(content.Min))}
	l.body = l.inspector
	a.panel.Visible = true
	l.grid = l.panel.Viewport
	l.controls = map[string]image.Rectangle{"grid": l.grid}
	if a.cropping != nil {
		l.tools = cropTools
	} else {
		for i, id := range importViews {
			p := l.panel.Header.Min.Add(image.Pt(i*ui.ToolbarButtonStride, ui.PanelButtonGap))
			l.controls[id] = image.Rectangle{Min: p, Max: p.Add(image.Pt(ui.ButtonWidth, ui.PanelButtonHeight))}
		}
		l.panel.Header.Min.X += len(importViews)*ui.ToolbarButtonStride + ui.PanelPadding
	}
	for i, id := range l.tools {
		l.controls[id] = toolbar.CenteredButton(i, len(l.tools))
	}
	for i, id := range []string{"preview", "cancel", "apply"} {
		l.controls[id] = ui.PanelButtonBounds(l.inspector, l.inspector.Dy()-44, i, 3, 32)
	}
	l.body.Max.Y = l.controls["preview"].Min.Y - ui.PanelButtonGap
	sections := importSections
	stacked := l.body.Dx() < 352
	if stacked {
		for i := range sections {
			if sections[i].id == "settings" {
				sections[i].height += importOptionHeight
			}
		}
	}
	extent := ui.PanelButtonGap
	for _, s := range sections {
		extent += ui.ExpansionHeight(s.height, a.collapsed[s.id]) + ui.PanelButtonGap
	}
	l.options = ui.PanelOptions{Scrollable: true, ViewportExtent: l.body.Dy(), ContentExtent: extent}
	l.bar = a.panel.Layout(l.body, l.options).Scrollbar
	area := l.body.Sub(image.Pt(0, a.panel.Scroll))
	area.Max.X -= tilepreview.PaletteScrollGutter
	row := func(y, i, n int) image.Rectangle { return ui.PanelButtonBounds(area, y, i, n, ui.PanelButtonHeight) }
	option := func(y, i, n int) image.Rectangle { return ui.PanelButtonBounds(area, y, i, n, importOptionHeight) }
	y := ui.PanelButtonGap
	for i, s := range sections {
		bounds := ui.PanelButtonBounds(area, y, 0, 1, ui.ExpansionHeight(s.height, a.collapsed[s.id]))
		bounds.Min.X -= ui.PanelButtonGap
		bounds.Max.X += ui.PanelButtonGap
		panel := ui.LayoutExpansion(bounds)
		l.controls[s.id] = panel.Header
		l.sections[i] = panel
		if panel.Body.Empty() {
			y += bounds.Dy() + ui.PanelButtonGap
			continue
		}
		y = panel.Content.Min.Y - area.Min.Y
		switch s.id {
		case "info":
			l.summary = image.Rect(area.Min.X+ui.PanelPadding, area.Min.Y+y, area.Max.X-ui.PanelPadding, area.Min.Y+y+s.height-8)
			l.source = l.summary
			l.source.Min.Y += 144
		case "settings":
			l.controls["name"] = row(y+22, 0, 1)
			for i, id := range []string{"columns", "rows"} {
				l.controls[id] = row(y+78, i, 2)
				l.controls[id+"Slider"] = row(y+111, i, 2)
			}
			top := y + importOptionsTop
			if stacked {
				l.controls["native"] = option(top, 0, 1)
				top += importOptionHeight
				l.controls["ratio"] = option(top, 0, 1)
			} else {
				l.controls["native"] = option(top, 0, 2)
				l.controls["ratio"] = option(top, 1, 2)
			}
		case "colors":
			const stride = ui.PanelButtonHeight + ui.PanelButtonGap
			l.controls["palette0"] = row(y, 0, 2)
			l.controls["palette1"] = row(y, 1, 2)
			grid := tilepreview.PaletteBounds(area, area.Min.Y+y+stride, l.inspector.Dx())
			for i, id := range swatchIDs {
				l.swatches[i] = tilepreview.PaletteCell(grid, i)
				l.controls[id] = l.swatches[i]
			}
			l.controls["sprite"] = row(y+3*stride, 0, 1)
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
		y = bounds.Max.Y - area.Min.Y + ui.PanelButtonGap
	}
	return l
}

func inInspector(id string) bool {
	if slices.Contains(importTools, id) || slices.Contains(importViews, id) {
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
