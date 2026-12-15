package editor

import (
	"fmt"
	"image"
	"image/color"
	"math"
	"path/filepath"
	"strings"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/text/v2"
	"github.com/hajimehoshi/ebiten/v2/vector"
	"golang.org/x/image/draw"

	"github.com/marciodojr/mastersystem-design/internal/frontend/tilepreview"
	"github.com/marciodojr/mastersystem-design/internal/frontend/ui"
	"github.com/marciodojr/mastersystem-design/internal/smsengine/gui/editor/tiles"
)

func (w *workspace) importText(screen *ebiten.Image, p image.Point, s string, c color.Color) {
	ui.DrawLabel(screen, &text.GoTextFace{Source: w.Face.Source, Size: ui.DropdownFontSize}, s, p, c)
}

func (w *workspace) drawImport(screen *ebiten.Image) {
	a := w.importer
	W, H := w.Size.X, w.Size.Y
	l := a.layout(w.Size)
	label := tiles.ImportLabel
	target := screen
	button := func(id, caption string, selected, enabled bool) {
		r := l.controls[id]
		state := ui.ButtonDefault
		switch {
		case !enabled:
			state = ui.ButtonDisabled
		case selected:
			state = ui.ButtonSelected
		case w.Events.Cursor.In(r.Intersect(target.Bounds())):
			state = ui.ButtonHovered
		}
		theme.DrawCenteredButton(target, w.Face.Source, r, caption, state, 1)
	}
	if a.path == "" {
		ui.FillRect(screen, image.Rect(0, 0, W, 66), theme.Panel)
		ui.FillRect(screen, image.Rect(0, H-80, W, H), theme.Panel)
	}
	if a.picker != nil {
		w.Label(screen, label("title"), 18, 21, theme.Text)
		w.importText(screen, image.Pt(20, 90), "Select a PNG or WebP in the Open artwork window.", theme.Text)
		button("cancel", label("cancel"), false, true)
		importBorder(screen, l.controls["cancel"])
		return
	}
	if a.folder != "" {
		button("up", label("up"), false, true)
		button("pickerCancel", label("cancel"), false, true)
		if a.fileFocus < 2 {
			id := "up"
			if a.fileFocus == 1 {
				id = "pickerCancel"
			}
			importBorder(screen, l.controls[id])
		}
		w.importText(screen.SubImage(image.Rect(110, 12, W-132, 60)).(*ebiten.Image), image.Pt(114, 23), a.folder, theme.Text)
		for i := range min(l.files.Dy()/36, len(a.files)-a.first) {
			file := a.files[i+a.first]
			y := l.files.Min.Y + i*36
			row := image.Rect(20, y, W-20, y+33)
			name := file.Name()
			if file.IsDir() {
				name += "/"
			}
			theme.DrawButton(screen, w.Face.Source, row, name, w.Events.Cursor.In(row))
			if a.fileFocus == 2+i+a.first {
				importBorder(screen, row)
			}
		}
		w.importText(screen, image.Pt(20, H-51), a.browseMessage, theme.Text)
		return
	}
	for _, r := range []image.Rectangle{l.toolbar, l.rail, l.inspector} {
		ui.FillRect(screen, r, theme.Panel)
	}
	w.tiles.DrawImportRail(screen, l.rail, w.Events.Cursor)
	w.drawImportSummary(screen, l)
	w.drawImportCanvas(screen, l)
	button("preview", label("preview"), false, true)
	button("cancel", label("cancel"), false, true)
	button("apply", label("apply"), true, a.canApply())
	theme.DrawScrollbar(screen, l.bar)
	target = screen.SubImage(l.body).(*ebiten.Image)
	button("reset", label("reset"), false, a.enabled("reset"))
	for id, f := range a.fields {
		r := l.controls[id]
		enabled := a.enabled(id)
		w.importText(target, r.Min.Sub(image.Pt(0, 23)), label(id), theme.SecondaryText)
		theme.DrawTextInput(target, w.Face.Source, r, f.TextInput, f.value, "", enabled)
	}
	if a.enabled("ratio") {
		for _, id := range []string{"columns", "rows"} {
			theme.DrawStepSlider(target, a.sizeSlider(l, id), a.number(id)-1)
		}
		theme.DrawCheckbox(target, w.Face.Source, l.controls["ratio"], label("ratio"), a.lockRatio)
	}
	button("palette0", "Palette 0", a.slot == 0, true)
	button("palette1", "Palette 1", a.slot == 1, true)
	theme.DrawCheckbox(target, w.Face.Source, l.controls["optimize"], label("optimize"), a.optimize)
	theme.DrawCheckbox(target, w.Face.Source, l.controls["exact"], label("exact"), a.exact)
	w.importText(target, l.controls["none"].Min.Sub(image.Pt(0, 23)), label("destination"), theme.SecondaryText)
	button("none", label("none"), a.layer == "", true)
	button("base", label("base"), a.layer == "base", true)
	button("scenery", label("scenery"), a.layer == "scenery", true)
	button("background", fmt.Sprintf("%s %02d", label("background"), a.ink), false, true)
	w.drawImportPreviews(target, l)
	pair, _ := w.palettes.Catalog.Resolve()
	for i, box := range l.swatches {
		c := tilepreview.Color(pair[a.slot][i])
		if i == int(a.ink) {
			ui.FillRect(target, box, theme.Text)
			box = box.Inset(3)
		}
		ui.FillRect(target, box, c)
		ui.Pointer(target, box)
		fg := color.White
		if int(c.R)*3+int(c.G)*6+int(c.B) > 1300 {
			fg = color.Black
		}
		w.importText(target, box.Min.Add(image.Pt((box.Dx()-16)/2, (box.Dy()-18)/2)), fmt.Sprintf("%02d", i), fg)
	}
	if r, ok := l.controls[a.focus]; ok && a.enabled(a.focus) {
		if !inInspector(a.focus) {
			target = screen
		}
		importBorder(target, r)
		switch a.focus {
		case "grid":
			b, z := a.gridBounds(l.grid)
			p := b.Min.Add(a.pixel.Mul(z))
			importBorder(screen.SubImage(l.grid).(*ebiten.Image), image.Rectangle{Min: p, Max: p.Add(image.Pt(z, z))})
		case "scene":
			p := l.scene.Min.Add(a.placement.Mul(8))
			importBorder(target, image.Rectangle{Min: p, Max: p.Add(image.Pt(8, 8))})
		}
	}
}

func (w *workspace) drawImportCanvas(screen *ebiten.Image, l importLayout) {
	a := w.importer
	title := tiles.ImportLabel("pixels")
	status := "Wheel to zoom   ·   Right-drag to pan"
	if a.review != nil {
		b, z := a.gridBounds(l.grid)
		title += fmt.Sprintf("    %d × %d tiles    ·    %d× zoom", a.number("columns"), a.number("rows"), z)
		cursor := w.Events.Cursor
		if cursor.In(b.Intersect(l.grid)) {
			p := cursor.Sub(b.Min).Div(z)
			r := a.review.result
			cell := r.Cells[p.Y/8*r.Recipe.Columns+p.X/8]
			id := cell.Transform.Apply(r.Patterns[cell.Pattern])[p.Y%8*8+p.X%8]
			status = fmt.Sprintf("Pixel %d, %d    ·    Index %d    ·    Ink %d", p.X, p.Y, id, a.ink)
		}
	}
	view := theme.DrawCanvas(screen, w.Face.Source, l.panel, title, status)
	if a.review != nil {
		a.drawGrid(view, l.grid, w.Events.Cursor)
	} else {
		theme.DrawCaption(view, w.Face.Source, l.grid.Inset(12), "Preview unavailable.")
	}
}

func (w *workspace) drawImportPreviews(target *ebiten.Image, l importLayout) {
	a := w.importer
	sceneLabel := tiles.ImportLabel("scene") + "   ·   " + w.Map.RoomID(w.Map.Rooms.Active)
	if a.review != nil && !a.canApply() {
		sceneLabel += " · unchanged"
	}
	w.importText(target, l.scene.Min.Sub(image.Pt(0, 23)), sceneLabel, theme.SecondaryText)
	w.importText(target, l.source.Min.Sub(image.Pt(0, 23)), tiles.ImportLabel("source"), theme.SecondaryText)
	ui.FillRect(target, l.scene, theme.Canvas)
	ui.FillRect(target, l.source, theme.Canvas)
	if r := a.review; r != nil {
		if l.source.Overlaps(l.body) {
			a.drawSource(target, l.source, r.source)
		}
		if r.scene != nil {
			if a.images[2] == nil {
				a.images[2] = ebiten.NewImageFromImage(r.scene)
			}
			var opts ebiten.DrawImageOptions
			opts.GeoM.Translate(float64(l.scene.Min.X), float64(l.scene.Min.Y))
			target.DrawImage(a.images[2], &opts)
			if a.layer != "" {
				ui.CursorTarget(target, l.scene, ebiten.CursorShapeCrosshair)
			}
		} else {
			w.importText(target, l.scene.Min.Add(image.Pt(14, 12)), "No map in this project", theme.SecondaryText)
		}
	}
}

func (w *workspace) drawImportSummary(screen *ebiten.Image, l importLayout) {
	a := w.importer
	top := l.toolbar.Min.Y
	split := min(390, w.Size.X/3)
	thumb := image.Rect(14, top+7, 70, top+63)
	ui.FillRect(screen, thumb, theme.Canvas)
	if a.review != nil {
		a.drawSource(screen, thumb, a.review.source)
	}
	w.Label(screen, tiles.ImportLabel("title"), 84, top+10, theme.Text)
	theme.DrawCaption(screen, w.Face.Source, image.Rect(84, top+33, split-8, top+62), filepath.Base(a.path))
	ui.FillRect(screen, image.Rect(split, top+12, split+1, top+58), theme.Border)
	x := split + 16
	if a.canApply() {
		r := a.review
		p, u := r.plan, r.result.Usage
		w.importText(screen, image.Pt(x, top+11), fmt.Sprintf("%d new   ·   %d reused   ·   %d map changes   ·   %d / 448 slots   ·   %d free", p.Added, p.Reused, len(p.Changes), p.Budget.Slots, p.Budget.Remaining), theme.Text)
		w.importText(screen, image.Pt(x, top+39), fmt.Sprintf("Sheet   %d → %d bytes   ·   Color error %.2f   ·   %d ties   ·   %d edits", u.ExactBytes, u.PatternBytes, r.result.ColorRMSE, len(r.result.Ambiguities), len(a.edits)), theme.SecondaryText)
		return
	}
	msg, c := "Choose Preview or press Enter in a field to refresh the preview.", theme.SecondaryText
	if a.message != "" {
		msg, c = a.message, theme.Warning
	}
	chars := []rune(msg)
	for y := top + 6; len(chars) > 0 && y < top+58; y += 19 {
		n := min(len(chars), max(1, (w.Size.X-x-14)/9))
		w.importText(screen, image.Pt(x, y), string(chars[:n]), c)
		chars = []rune(strings.TrimSpace(string(chars[n:])))
	}
}

func importBorder(screen *ebiten.Image, r image.Rectangle) {
	vector.StrokeRect(screen, float32(r.Min.X-1), float32(r.Min.Y-1), float32(r.Dx()+2), float32(r.Dy()+2), 2, theme.Focus, false)
}

func (a *artImport) drawSource(screen *ebiten.Image, r image.Rectangle, src image.Image) {
	if a.images[0] == nil {
		size := src.Bounds().Size()
		if max(size.X, size.Y) > 1024 {
			thumb := image.NewRGBA(image.Rect(0, 0, max(1, 1024*size.X/max(size.X, size.Y)), max(1, 1024*size.Y/max(size.X, size.Y))))
			draw.ApproxBiLinear.Scale(thumb, thumb.Bounds(), src, src.Bounds(), draw.Src, nil)
			src = thumb
		}
		a.images[0] = ebiten.NewImageFromImage(src)
	}
	img := a.images[0]
	size := img.Bounds().Size()
	scale := math.Min(float64(r.Dx())/float64(size.X), float64(r.Dy())/float64(size.Y))
	var op ebiten.DrawImageOptions
	op.GeoM.Scale(scale, scale)
	op.GeoM.Translate(float64(r.Min.X)+(float64(r.Dx())-float64(size.X)*scale)/2, float64(r.Min.Y)+(float64(r.Dy())-float64(size.Y)*scale)/2)
	screen.DrawImage(img, &op)
}

func (a *artImport) drawGrid(screen *ebiten.Image, r image.Rectangle, cursor image.Point) {
	b, z := a.gridBounds(r)
	clip := b.Intersect(r)
	target := screen.SubImage(clip).(*ebiten.Image)
	ui.CursorTarget(screen, clip, ebiten.CursorShapeCrosshair)
	// Draw only visible pixels, even for sheets wider than the GPU texture limit.
	start := clip.Min.Sub(b.Min).Div(z)
	end := clip.Max.Sub(b.Min).Add(image.Pt(z-1, z-1)).Div(z)
	region := image.Rectangle{Min: start, Max: end}
	if a.images[1] == nil || region != a.gridRegion {
		if a.images[1] != nil {
			a.images[1].Dispose()
		}
		a.images[1] = ebiten.NewImageFromImage(a.review.grid.SubImage(region))
		a.gridRegion = region
	}
	var op ebiten.DrawImageOptions
	op.GeoM.Scale(float64(z), float64(z))
	origin := b.Min.Add(start.Mul(z))
	op.GeoM.Translate(float64(origin.X), float64(origin.Y))
	target.DrawImage(a.images[1], &op)
	for axis := range 2 {
		for i := range []int{end.X - start.X, end.Y - start.Y}[axis] {
			n := i + []int{start.X, start.Y}[axis]
			col := color.RGBA{R: 22, G: 22, B: 22, A: 54}
			if n%8 == 0 {
				col = theme.Border
			} else if z < 6 {
				continue
			}
			x, y := b.Min.X+n*z, b.Min.Y+n*z
			if axis == 0 {
				ui.FillRect(target, image.Rect(x, clip.Min.Y, x+1, clip.Max.Y), col)
			} else {
				ui.FillRect(target, image.Rect(clip.Min.X, y, clip.Max.X, y+1), col)
			}
		}
	}
	if cursor.In(clip) {
		p := b.Min.Add(cursor.Sub(b.Min).Div(z).Mul(z))
		ui.FillRect(target, image.Rectangle{Min: p, Max: p.Add(image.Pt(z, z))}, color.NRGBA{255, 255, 255, 80})
	}
}
