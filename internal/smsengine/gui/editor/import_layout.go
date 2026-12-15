package editor

import (
	"image"
	"slices"

	"github.com/marciodojr/mastersystem-design/internal/frontend/ui"
	"github.com/marciodojr/mastersystem-design/internal/smsengine/gui/editor/shell"
)

var importTools = []string{"undo", "redo", "pencil", "pick", "erase", "reset", "selectPixels", "selectTiles", "fillSelection", "crop", "uncrop", "lines", "origins", "smaller", "fit", "larger"}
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
	{"settings", importOptionsTop + 3*importOptionHeight + ui.PanelButtonGap},
	{"colors", 4 * (ui.PanelButtonHeight + ui.PanelButtonGap)},
	{"destination", 318},
}

type importLayout struct {
	summary                    image.Rectangle
	controls                   map[string]image.Rectangle
	grid, source, scene, files image.Rectangle
	swatches                   [16]image.Rectangle
	rail, inspector, body      image.Rectangle
	toolbar                    ui.EditorToolbar
	tools                      []string
	sectionBodies              [len(importSections)]image.Rectangle
	panel                      ui.CanvasPanel
	options                    ui.PanelOptions
	bar                        ui.Scrollbar
}

func (a *artImport) layout(size image.Point) importLayout {
	content := ui.LayoutFrame(size, shell.ToolbarHeight, shell.StatusHeight).Content
	toolbar, cols, _ := ui.LayoutArtworkEditor(content.Size(), 0)
	toolbar.Bounds = toolbar.Bounds.Add(content.Min)
	l := importLayout{rail: cols.Left.Add(content.Min), toolbar: toolbar, tools: importTools,
		inspector: cols.Right.Add(content.Min), panel: ui.EditorCanvas.WithScrollbars(false).Layout(cols.Center.Add(content.Min)),
		files: image.Rect(20, 74, size.X-20, size.Y-80)}
	l.body = l.inspector
	a.panel.Visible = true
	l.grid = l.panel.Viewport
	l.controls = map[string]image.Rectangle{"grid": l.grid, "up": image.Rect(20, 16, 100, 50), "pickerCancel": image.Rect(size.X-122, 16, size.X-18, 50)}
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
	const headerRow = ui.PanelHeaderHeight + ui.PanelButtonGap
	extent := ui.PanelButtonGap
	for _, s := range sections {
		extent += headerRow
		if !a.collapsed[s.id] {
			extent += ui.PanelPadding + s.height
		}
	}
	l.options = ui.PanelOptions{Scrollable: true, ViewportExtent: l.body.Dy(), ContentExtent: extent}
	l.bar = a.panel.Layout(l.body, l.options).Scrollbar
	area := l.body.Sub(image.Pt(0, a.panel.Scroll))
	area.Max.X -= 8
	row := func(y, i, n int) image.Rectangle { return ui.PanelButtonBounds(area, y, i, n, ui.PanelButtonHeight) }
	option := func(y, i, n int) image.Rectangle { return ui.PanelButtonBounds(area, y, i, n, importOptionHeight) }
	y := ui.PanelButtonGap
	for i, s := range sections {
		header := ui.PanelButtonBounds(area, y, 0, 1, ui.PanelHeaderHeight)
		header.Min.X -= ui.PanelButtonGap
		header.Max.X += ui.PanelButtonGap
		l.controls[s.id] = header
		if a.collapsed[s.id] {
			y += headerRow
			continue
		}
		// The body begins at the title, with padding inside and a gap before the next title.
		y += ui.PanelHeaderHeight + ui.PanelPadding
		l.sectionBodies[i] = image.Rect(header.Min.X, header.Max.Y, header.Max.X, area.Min.Y+y+s.height)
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
			l.controls["optimize"] = option(top+importOptionHeight, 0, 1)
			l.controls["exact"] = option(top+2*importOptionHeight, 0, 1)
		case "colors":
			const stride = ui.PanelButtonHeight + ui.PanelButtonGap
			l.controls["palette0"] = row(y, 0, 2)
			l.controls["palette1"] = row(y, 1, 2)
			for i, id := range swatchIDs {
				l.swatches[i] = row(y+(1+i/8)*stride, i%8, 8)
				l.controls[id] = l.swatches[i]
			}
			l.controls["background"] = row(y+3*stride, 0, 1)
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
		y += s.height + ui.PanelButtonGap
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
