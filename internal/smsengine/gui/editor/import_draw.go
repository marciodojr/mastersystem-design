package editor

import (
	"fmt"
	"image"
	"image/color"
	"path/filepath"
	"strings"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/text/v2"
	"github.com/hajimehoshi/ebiten/v2/vector"
	"golang.org/x/image/draw"
	"golang.org/x/image/math/f64"

	"github.com/marciodojr/mastersystem-design/internal/frontend/tilepreview"
	"github.com/marciodojr/mastersystem-design/internal/frontend/ui"
	"github.com/marciodojr/mastersystem-design/internal/smsengine/gui/editor/shell"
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
		switch id {
		case "pickerCancel":
			ui.Hint(target, r, "Close the file picker")
		case "palette0", "palette1":
			ui.Hint(target, r, "Convert the artwork using "+caption)
		default:
			ui.Hint(target, r, tiles.ImportHint(id))
		}
	}
	if a.folder != "" {
		ui.FillRect(screen, image.Rect(0, 0, W, 66), theme.Panel)
		ui.FillRect(screen, image.Rect(0, H-80, W, H), theme.Panel)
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
	for _, r := range []image.Rectangle{l.toolbar.Bounds, l.rail, l.inspector} {
		ui.FillRect(screen, r, theme.Panel)
	}
	w.tiles.DrawImportRail(screen, l.rail, w.Events.Cursor)
	for i, id := range l.tools {
		r := l.controls[id]
		selected := id == a.tool || id == "lines" && !a.hideGrid || id == "origins" && a.showOrigins || id == "useCrop"
		hovered := w.Events.Cursor.In(r) && !a.replace.Open && w.Dialog == shell.NoDialog
		state := ui.SelectionState(selected, hovered)
		if !a.enabled(id) {
			state = ui.ButtonDisabled
		}
		if id == "cancelCrop" {
			id = "cancel"
		}
		w.tiles.DrawImportTool(screen, r, l.toolbar.Format, id, state)
		if a.cropping != nil && i == a.cropping.focus {
			importBorder(screen, r)
		}
	}
	if a.cropping != nil {
		w.drawCrop(screen, l)
		return
	}
	w.drawImportCanvas(screen, l)
	button("original", label("original"), a.showOriginal, a.enabled("original"))
	button("indexed", label("indexed"), !a.showOriginal, a.enabled("indexed"))
	button("preview", label("preview"), false, true)
	button("cancel", label("cancel"), false, true)
	button("apply", label("apply"), true, a.canApply())
	theme.DrawScrollbar(screen, l.bar)
	target = screen.SubImage(l.body).(*ebiten.Image)
	for i, section := range importSections {
		r := l.controls[section.id]
		marker := "−  "
		if a.collapsed[section.id] {
			marker = "+  "
		} else {
			ui.FillRect(target, l.sectionBodies[i], theme.Background)
		}
		ui.FillRect(target, r, theme.Control)
		ui.Pointer(target, r)
		ui.SectionHint(target, r, label(section.id), a.collapsed[section.id])
		w.Label(target, marker+label(section.id), r.Min.X+ui.PanelButtonGap, r.Min.Y+4, theme.Text)
	}
	if !a.collapsed["info"] {
		w.drawImportSummary(target, l)
	}
	for id, f := range a.fields {
		r := l.controls[id]
		if r.Empty() {
			continue
		}
		enabled := a.enabled(id)
		w.importText(target, r.Min.Sub(image.Pt(0, 23)), label(id), theme.SecondaryText)
		theme.DrawTextInput(target, w.Face.Source, r, f.TextInput, f.value, "", enabled)
		ui.Hint(target, r, tiles.ImportHint(id))
	}
	if !a.collapsed["settings"] {
		if a.enabled("ratio") {
			for _, id := range []string{"columns", "rows"} {
				slider := a.sizeSlider(l, id)
				theme.DrawStepSlider(target, slider, a.number(id)-1)
				ui.Hint(target, slider.Bounds, tiles.ImportHint(id))
			}
			theme.DrawCheckbox(target, w.Face.Source, l.controls["ratio"], label("ratio"), a.lockRatio)
			ui.Hint(target, l.controls["ratio"], tiles.ImportHint("ratio"))
		} else {
			w.importText(target, l.controls["columnsSlider"].Min.Add(image.Pt(2, 5)), "Pad edges to 8 × 8 with backdrop", theme.SecondaryText)
		}
		theme.DrawCheckbox(target, w.Face.Source, l.controls["optimize"], label("optimize"), a.optimize)
		ui.Hint(target, l.controls["optimize"], tiles.ImportHint("optimize"))
		theme.DrawCheckbox(target, w.Face.Source, l.controls["native"], label("native"), a.native)
		ui.Hint(target, l.controls["native"], tiles.ImportHint("native"))
		if !a.native {
			theme.DrawCheckbox(target, w.Face.Source, l.controls["exact"], label("exact"), a.exact)
			ui.Hint(target, l.controls["exact"], tiles.ImportHint("exact"))
		}
	}
	if !a.collapsed["destination"] {
		button("none", label("none"), a.layer == "", true)
		button("base", label("base"), a.layer == "base", true)
		button("scenery", label("scenery"), a.layer == "scenery", true)
		w.drawImportPreviews(target, l)
	}
	if !a.collapsed["colors"] {
		button("palette0", "Palette 0", a.slot == 0, true)
		button("palette1", "Palette 1", a.slot == 1, true)
		pair, _ := w.palettes.Catalog.Resolve()
		button("background", fmt.Sprintf("%s %02d", label("background"), a.background), false, true)
		r := l.controls["background"]
		chip := r.Inset(6)
		chip.Min.X = chip.Max.X - chip.Dy()
		ui.FillRect(target, chip, theme.Text)
		ui.FillRect(target, chip.Inset(1), tilepreview.Color(pair[a.slot][a.background]))
		if ui.Hovered(target, r) {
			ui.Hint(target, r, fmt.Sprintf("Use ink %02d for transparent pixels and tile padding", a.ink))
		}
		for i, box := range l.swatches {
			ui.Pointer(target, box)
			if ui.Hovered(target, box) {
				ui.Hint(target, box, fmt.Sprintf("Select ink %02d for painting", i))
			}
			c := tilepreview.Color(pair[a.slot][i])
			if i == int(a.ink) {
				ui.FillRect(target, box, theme.Text)
				box = box.Inset(3)
			}
			ui.FillRect(target, box, c)
			fg := color.White
			if int(c.R)*3+int(c.G)*6+int(c.B) > 1300 {
				fg = color.Black
			}
			w.importText(target, box.Min.Add(image.Pt((box.Dx()-16)/2, (box.Dy()-18)/2)), fmt.Sprintf("%02d", i), fg)
		}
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
	var title string
	status := "Wheel to zoom   ·   Right-drag to pan"
	if a.review != nil && a.showOriginal {
		crop := a.review.Result.Recipe.Crop
		title = fmt.Sprintf("%d × %d px    ·    %s", crop.Dx(), crop.Dy(), tiles.ImportLabel("readOnly"))
	} else if a.review != nil {
		b, z := a.gridBounds(l.grid)
		size := a.review.Grid.Bounds().Size()
		title = fmt.Sprintf("%d × %d px    ·    %d× zoom", size.X, size.Y, z)
		cursor := w.Events.Cursor
		if cursor.In(b.Intersect(l.grid)) {
			p := cursor.Sub(b.Min).Div(z)
			id := a.pixelIndex(p)
			status = a.pixelStatus(p, id)
		}
	}
	if r := a.selectionPreview; !a.showOriginal && !r.Empty() {
		unit := "pixels"
		if a.tool == "selectTiles" {
			unit = "tiles"
		}
		status = fmt.Sprintf("%d × %d %s · Release to select", r.Dx(), r.Dy(), unit)
	} else if !a.showOriginal && len(a.selection) > 0 {
		status = fmt.Sprintf("%d selected · Fill with %02d · Esc clears", len(a.selection), a.background)
	}
	if a.message != "" {
		status = a.message
	}
	if a.review == nil && a.message == "" {
		status = "Choose Preview to refresh the sheet."
	}
	view := theme.DrawCanvas(screen, w.Face.Source, l.panel, title, status)
	switch {
	case a.review == nil:
		w.drawUnavailablePreview(view, l.grid)
	case a.showOriginal:
		a.drawOriginal(view, l.grid)
	default:
		a.drawGrid(view, l.grid, w.Events.Cursor)
	}
}

// The source covers the same area as the indexed sheet, excluding native
// padding, which has no corresponding source pixels.
func (a *artImport) originalBounds(view image.Rectangle) image.Rectangle {
	bounds, zoom := a.gridBounds(view)
	recipe := a.review.Result.Recipe
	if recipe.Native {
		bounds.Max = bounds.Min.Add(recipe.Crop.Size().Mul(zoom))
	}
	return bounds
}

// Rasterize only the visible part so a large source never needs a full-size
// GPU texture. Reuse the frame until pan, zoom, resize or a fresh review.
func (a *artImport) drawOriginal(view *ebiten.Image, viewport image.Rectangle) {
	bounds := a.originalBounds(viewport)
	clip := bounds.Intersect(viewport)
	if clip.Empty() {
		return
	}
	img := a.images[importOriginalImage]
	if img == nil || bounds != a.sourceBounds || clip != a.sourceClip {
		if img != nil {
			img.Dispose()
		}
		img = ebiten.NewImageFromImage(a.originalPixels(bounds, clip))
		a.images[importOriginalImage] = img
		a.sourceBounds, a.sourceClip = bounds, clip
	}
	var op ebiten.DrawImageOptions
	op.GeoM.Translate(float64(clip.Min.X), float64(clip.Min.Y))
	view.DrawImage(img, &op)
}

// Keep enlarged source pixels sharp. Scaling for display never feeds the recipe.
func (a *artImport) originalPixels(bounds, clip image.Rectangle) *image.RGBA {
	pixels := image.NewRGBA(clip)
	crop := a.review.Result.Recipe.Crop
	sx, sy := float64(bounds.Dx())/float64(crop.Dx()), float64(bounds.Dy())/float64(crop.Dy())
	transform := f64.Aff3{sx, 0, float64(bounds.Min.X) - float64(crop.Min.X)*sx,
		0, sy, float64(bounds.Min.Y) - float64(crop.Min.Y)*sy}
	var filter draw.Transformer = draw.BiLinear
	if sx >= 1 && sy >= 1 {
		filter = draw.NearestNeighbor
	}
	filter.Transform(pixels, transform, a.review.Source.Original, crop, draw.Src, nil)
	return pixels
}

func (w *workspace) drawUnavailablePreview(view *ebiten.Image, bounds image.Rectangle) {
	const label = "Preview unavailable."
	face := &text.GoTextFace{Source: w.Face.Source, Size: ui.DropdownFontSize}
	width, height := text.Measure(label, face, 0)
	const iconSize, gap = 36, 12
	center := bounds.Min.Add(bounds.Size().Div(2))
	top := center.Y - (iconSize+gap+int(height))/2
	x, y := float32(center.X), float32(top+iconSize/2)
	tint := theme.SecondaryText

	// A crossed-out picture distinguishes a missing preview from a blank sheet.
	vector.StrokeRect(view, x-18, y-14, 36, 28, 2, tint, true)
	vector.FillCircle(view, x+8, y-6, 3, tint, true)
	vector.StrokeLine(view, x-18, y+8, x-6, y-4, 2, tint, true)
	vector.StrokeLine(view, x-18, y-18, x+18, y+18, 6, theme.Canvas, true)
	vector.StrokeLine(view, x-18, y-18, x+18, y+18, 2, tint, true)

	ui.DrawLabel(view, face, label, image.Pt(center.X-int(width/2), top+iconSize+gap), theme.Text)
}

func (w *workspace) drawImportPreviews(target *ebiten.Image, l importLayout) {
	a := w.importer
	sceneLabel := tiles.ImportLabel("scene") + "   ·   " + w.Map.RoomID(w.Map.Rooms.Active)
	if a.review != nil && !a.canApply() {
		sceneLabel += " · unchanged"
	}
	w.importText(target, l.scene.Min.Sub(image.Pt(0, 23)), sceneLabel, theme.SecondaryText)
	ui.FillRect(target, l.scene, theme.Canvas)
	if r := a.review; r != nil {
		if r.scene != nil {
			if a.images[importSceneImage] == nil {
				a.images[importSceneImage] = ebiten.NewImageFromImage(r.scene)
			}
			var opts ebiten.DrawImageOptions
			opts.GeoM.Translate(float64(l.scene.Min.X), float64(l.scene.Min.Y))
			target.DrawImage(a.images[importSceneImage], &opts)
			if a.layer != "" {
				ui.CursorTarget(target, l.scene, ebiten.CursorShapeCrosshair)
				ui.Hint(target, l.scene, tiles.ImportHint("scene"))
			}
		} else {
			w.importText(target, l.scene.Min.Add(image.Pt(14, 12)), "No map in this project", theme.SecondaryText)
		}
	}
}

func (w *workspace) drawImportSummary(screen *ebiten.Image, l importLayout) {
	a := w.importer
	if !l.summary.Overlaps(l.body) {
		return
	}
	box := screen.SubImage(l.summary).(*ebiten.Image)
	x, y := l.summary.Min.X, l.summary.Min.Y
	w.importText(box, image.Pt(x, y), filepath.Base(a.path), theme.Text)
	w.importText(box, image.Pt(x, y+21), fmt.Sprintf("SMS 64   ·   %d × %d   ·   Crop %d × %d", a.sourceSize.X, a.sourceSize.Y, a.crop.Dx(), a.crop.Dy()), theme.SecondaryText)
	if r := a.review; r != nil {
		u := r.Result.Usage
		w.importText(box, image.Pt(x, y+42), fmt.Sprintf("Sheet %d → %d bytes", u.ExactBytes, u.PatternBytes), theme.Text)
		w.importText(box, image.Pt(x, y+63), fmt.Sprintf("Color error %.2f   ·   %d ties   ·   %d edits", r.Result.ColorRMSE, len(r.Result.Ambiguities), len(a.edits)), theme.SecondaryText)
	}
	if a.canApply() {
		p := a.review.Plan
		w.importText(box, image.Pt(x, y+84), fmt.Sprintf("%d new   ·   %d reused   ·   %d map changes", p.Added, p.Reused, len(p.Changes)), theme.Text)
		w.importText(box, image.Pt(x, y+105), fmt.Sprintf("%d / 448 slots · %d free · %d stored", p.Budget.Slots, p.Budget.Remaining, p.Stored), theme.Text)
	} else {
		msg := a.message
		if msg == "" {
			msg = "Choose Preview to refresh."
		}
		chars := []rune(msg)
		for line := 0; line < 3 && len(chars) > 0; line++ {
			n := min(len(chars), l.summary.Dx()/9)
			w.importText(box, image.Pt(x, y+84+line*19), string(chars[:n]), theme.Warning)
			chars = []rune(strings.TrimSpace(string(chars[n:])))
		}
	}
	ui.FillRect(box, l.source, theme.Canvas)
	if a.sampledSource != nil {
		a.drawSource(box, l.source, a.sampledSource)
	}
}

func importBorder(screen *ebiten.Image, r image.Rectangle) {
	vector.StrokeRect(screen, float32(r.Min.X-1), float32(r.Min.Y-1), float32(r.Dx()+2), float32(r.Dy()+2), 2, theme.Focus, false)
}

func (a *artImport) drawSource(screen *ebiten.Image, r image.Rectangle, src image.Image) {
	bounds := sourceBounds(r, src.Bounds().Size())
	if a.images[importSampledImage] == nil {
		size := src.Bounds().Size()
		if max(size.X, size.Y) > 1024 {
			thumb := image.NewRGBA(image.Rect(0, 0, max(1, 1024*size.X/max(size.X, size.Y)), max(1, 1024*size.Y/max(size.X, size.Y))))
			draw.NearestNeighbor.Scale(thumb, thumb.Bounds(), src, src.Bounds(), draw.Src, nil)
			src = thumb
		}
		a.images[importSampledImage] = ebiten.NewImageFromImage(src)
	}
	img := a.images[importSampledImage]
	size := img.Bounds().Size()
	var op ebiten.DrawImageOptions
	op.GeoM.Scale(float64(bounds.Dx())/float64(size.X), float64(bounds.Dy())/float64(size.Y))
	op.GeoM.Translate(float64(bounds.Min.X), float64(bounds.Min.Y))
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
	overlayZoom := 0
	if a.showOrigins {
		overlayZoom = z
	}
	if a.images[importGridImage] == nil || region != a.gridRegion || overlayZoom != a.gridOverlayZoom {
		if a.images[importGridImage] != nil {
			a.images[importGridImage].Dispose()
		}
		pixels := a.review.Grid.SubImage(region)
		if a.showOrigins {
			pixels = a.originPreview(region, z)
		}
		a.images[importGridImage] = ebiten.NewImageFromImage(pixels)
		a.gridOverlayZoom = overlayZoom
		a.gridRegion = region
	}
	var op ebiten.DrawImageOptions
	if !a.showOrigins {
		op.GeoM.Scale(float64(z), float64(z))
	}
	origin := b.Min.Add(start.Mul(z))
	op.GeoM.Translate(float64(origin.X), float64(origin.Y))
	target.DrawImage(a.images[importGridImage], &op)
	if !a.hideGrid {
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
	}
	a.drawSelection(target, b, z)
	if cursor.In(clip) {
		p := b.Min.Add(cursor.Sub(b.Min).Div(z).Mul(z))
		ui.FillRect(target, image.Rectangle{Min: p, Max: p.Add(image.Pt(z, z))}, color.NRGBA{255, 255, 255, 80})
	}
}

func (a *artImport) drawSelection(target *ebiten.Image, b image.Rectangle, z int) {
	size := a.selectionStep() * z
	for p := range a.selection {
		start := b.Min.Add(p.Mul(size))
		r := image.Rectangle{Min: start, Max: start.Add(image.Pt(size, size))}
		if !r.Overlaps(target.Bounds()) {
			continue
		}
		ui.FillRect(target, r, color.NRGBA{60, 176, 255, 95})
		if size >= 4 {
			importBorder(target, r.Inset(1))
		}
	}
	if r := a.selectionPreview; !r.Empty() {
		preview := image.Rectangle{Min: r.Min.Mul(size), Max: r.Max.Mul(size)}.Add(b.Min)
		ui.FillRect(target, preview, color.NRGBA{60, 176, 255, 95})
		importBorder(target, preview.Inset(1))
	}
}
