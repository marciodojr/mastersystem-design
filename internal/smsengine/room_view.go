package smsengine

import (
	"fmt"
	"image"
	"image/color"
	"math"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/vector"
	"github.com/marciodojr/mastersystem-design/internal/frontend/ui"
	"github.com/marciodojr/mastersystem-design/internal/romkit/tile"
	"github.com/marciodojr/mastersystem-design/internal/romkit/tilemap"
)

const (
	defaultRoomZoom = 4
	maxRoomZoom     = ui.ZoomSteps
)

const (
	artOverlay = iota
	solidOverlay
	entityOverlay
	priorityOverlay
	paletteOverlay
	gameplayOverlay
	normalArtwork
	highArtwork
)

var overlayLabels = [...]string{"Artwork", "Collision", "Entities", "Priority", "Palette", "Sprite preview"}

type roomDrag int

const (
	noRoomDrag roomDrag = iota
	zoomRoomDrag
	horizontalRoomDrag
	verticalRoomDrag
)

type roomViewport struct {
	bounds    image.Rectangle
	zoom      int
	offset    image.Point
	drag      roomDrag
	thumbGrab int
}

func (view roomViewport) cellSize() int { return view.zoom * tile.Side }

func (view roomViewport) contentSize() image.Point {
	return image.Pt(tilemap.Columns, tilemap.Rows).Mul(view.cellSize())
}

func (view roomViewport) contentOrigin() image.Point {
	unused := view.bounds.Size().Sub(view.contentSize())
	inset := image.Pt(max(0, unused.X/2), max(0, unused.Y/2))
	return view.bounds.Min.Add(inset).Sub(view.offset)
}

func (view *roomViewport) setBounds(bounds image.Rectangle) {
	if view.bounds != bounds {
		view.bounds = bounds
		view.drag = noRoomDrag
		view.setOffset(view.offset)
	}
}

func (view roomViewport) scrollLimit() image.Point {
	excess := view.contentSize().Sub(view.bounds.Size())
	return image.Pt(max(excess.X, 0), max(excess.Y, 0))
}

func (view *roomViewport) setOffset(offset image.Point) {
	limit := view.scrollLimit()
	view.offset = image.Pt(min(max(offset.X, 0), limit.X), min(max(offset.Y, 0), limit.Y))
}

func (view *roomViewport) setZoom(zoom int) {
	if view.zoom == zoom {
		return
	}
	offset := view.offset.Mul(zoom).Div(view.zoom)
	view.zoom = zoom
	view.setOffset(offset)
}

func (view *roomViewport) zoomByWheel(cursor image.Point, delta float64) {
	if delta == 0 || !cursor.In(view.bounds) {
		return
	}
	zoom := min(max(view.zoom+int(math.Copysign(1, delta)), 1), maxRoomZoom)
	if zoom == view.zoom {
		return
	}
	position := cursor.Sub(view.contentOrigin()).Mul(zoom).Div(view.zoom)
	view.zoom = zoom
	view.offset = image.Point{}
	view.setOffset(view.contentOrigin().Add(position).Sub(cursor))
}

func (view *roomViewport) scrollBy(x, y float64) {
	if x == 0 && y == 0 {
		return
	}
	step := float64(view.cellSize())
	delta := image.Pt(int(math.Round(-x*step)), int(math.Round(-y*step)))
	view.setOffset(view.offset.Add(delta))
}

func (view roomViewport) cellAt(cursor image.Point) (image.Point, bool) {
	if view.zoom == 0 || !cursor.In(view.bounds) {
		return image.Point{}, false
	}
	position := cursor.Sub(view.contentOrigin())
	if !position.In(image.Rectangle{Max: view.contentSize()}) {
		return image.Point{}, false
	}
	return position.Div(view.cellSize()), true
}

func (view roomViewport) scrollbar(vertical bool) ui.Scrollbar {
	bounds := view.bounds
	limit := view.scrollLimit()
	if vertical {
		track := image.Rect(bounds.Max.X+4, bounds.Min.Y, bounds.Max.X+16, bounds.Max.Y)
		return ui.LayoutScrollbar(track, true, bounds.Dy(), limit.Y, view.offset.Y)
	}
	track := image.Rect(bounds.Min.X, bounds.Max.Y+4, bounds.Max.X, bounds.Max.Y+16)
	return ui.LayoutScrollbar(track, false, bounds.Dx(), limit.X, view.offset.X)
}

func (view *roomViewport) updateViewport(cursor image.Point, clicked, pressed bool, zoomSlider ui.StepSlider) bool {
	if !pressed || clicked {
		view.drag = noRoomDrag
	}
	if clicked {
		switch {
		case cursor.In(zoomSlider.Bounds):
			view.drag = zoomRoomDrag
		default:
			for _, drag := range [...]roomDrag{horizontalRoomDrag, verticalRoomDrag} {
				bar := view.scrollbar(drag == verticalRoomDrag)
				if !bar.Thumb.Empty() && cursor.In(bar.Track) {
					view.drag = drag
					view.thumbGrab = bar.Grab(cursor)
					break
				}
			}
		}
	}
	switch view.drag {
	case zoomRoomDrag:
		view.setZoom(1 + zoomSlider.StepAt(cursor.X))
	case horizontalRoomDrag, verticalRoomDrag:
		vertical := view.drag == verticalRoomDrag
		bar := view.scrollbar(vertical)
		if bar.Thumb.Empty() {
			view.drag = noRoomDrag
			return true
		}
		offset := view.offset
		if vertical {
			offset.Y = bar.OffsetAt(cursor, view.thumbGrab)
		} else {
			offset.X = bar.OffsetAt(cursor, view.thumbGrab)
		}
		view.setOffset(offset)
	default:
		return false
	}
	return true
}

func (w *workspace) drawRoomViewport(screen *ebiten.Image) {
	room := &w.room
	view := screen.SubImage(room.bounds).(*ebiten.Image)
	view.Fill(theme.Canvas)
	origin := room.contentOrigin()
	if room.overlays[artOverlay] {
		drawScaled(view, room.preview, origin, float64(room.zoom))
	}
	if room.overlays[gameplayOverlay] {
		drawScaled(view, room.gameplayPreview, origin, float64(room.zoom))
	}
	if !room.hideGrid {
		drawTileGrid(view, origin, room.cellSize(), tilemap.Columns, tilemap.Rows)
	}
	w.drawRoomOverlays(view, origin)
	room.drawSelection(view, origin)
	for _, vertical := range [...]bool{false, true} {
		theme.DrawScrollbar(screen, room.scrollbar(vertical))
	}

}

func (w *workspace) drawMapToolbar(screen *ebiten.Image, toolbar ui.EditorToolbar) {
	ui.FillRect(screen, toolbar.Bounds, theme.Panel)
	title := *w.face
	title.Size = 22
	ui.DrawLabel(screen, &title, "Map", image.Pt(ui.PanelPadding, 10), theme.Text)
	w.drawRoomHistory(screen, toolbar)
	if w.room.Visual == nil {
		return
	}
	theme.DrawToolbarZoom(screen, w.face.Source, toolbar, w.room.zoom-1, w.room.zoom)
	theme.DrawGridButton(screen, w.face.Source, toolbar.GridButton(), !w.room.hideGrid)
}

func (w *workspace) drawOverlayOptions(screen *ebiten.Image, layout mapLayout) {
	w.label(screen, "Visibility", layout.sidebar.Min.X+12, layout.sidebar.Min.Y+10, theme.Text)
	for index, label := range overlayLabels {
		bounds := layout.overlayOption(index)
		theme.DrawCheckboxMark(screen, bounds.Min.Add(image.Pt(3, 5)), w.room.overlays[index])
		ui.DrawButtonLabel(screen, w.face.Source, label, bounds.Min.Add(image.Pt(23, 3)), theme.Text)
	}
}

func (w *workspace) drawGameplayContext(screen *ebiten.Image, layout mapLayout) {
	room := &w.room
	if room.tool == paintSolid {
		w.label(screen, "Environment properties", layout.context.X, layout.context.Y-24, theme.Text)
		w.button(screen, layout.contextButton(0), "Solid brush", !room.inspectEnvironment)
		w.button(screen, layout.contextButton(1), "Inspect cell", room.inspectEnvironment)
		w.button(screen, layout.contextButton(2), "Clear properties", false)
		if room.hasInspected {
			position := room.inspected
			p := room.Environment[position.Y][position.X].Properties
			w.label(screen, fmt.Sprintf("Row %d, column %d", position.Y, position.X), layout.context.X, layout.context.Y+126, theme.Text)
			for i, label := range [...]string{"Solid", "One-way platform", "Hazard", "Death zone", "Ladder", "Water", "Slippery", "Slow", "Conveyor left", "Conveyor right", "Bounce", "Destructible"} {
				if p&(1<<i) != 0 {
					w.label(screen, label, layout.context.X+(i%2)*125, layout.context.Y+150+(i/2)*22, theme.SecondaryText)
				}
			}
			if p == 0 {
				w.label(screen, "No properties", layout.context.X, layout.context.Y+150, theme.SecondaryText)
			}
		}
		return
	}
	w.label(screen, "Place entities", layout.context.X, layout.context.Y-24, theme.Text)
	w.button(screen, layout.contextButton(0), "Player Spawn", room.tool == placeSpawn)
	w.button(screen, layout.contextButton(1), "Pickup", room.tool == placePickup)
	w.button(screen, layout.contextButton(2), "Remove selected", false)
	w.button(screen, layout.contextButton(3), "Move selected", room.moveEntity)
	budgetColor := theme.SecondaryText
	if room.sceneSprites > 64 || room.peakScanline > 8 {
		budgetColor = theme.Warning
	}
	w.label(screen, fmt.Sprintf("Estimate %d / 64 sprites · %d / 8 per line", room.sceneSprites, room.peakScanline), layout.context.X, layout.context.Y+148, budgetColor)
	hint := "Right-click a placement to select it"
	if room.moveEntity {
		hint = "Click a destination cell"
	}
	w.label(screen, hint, layout.context.X, layout.context.Y+170, theme.SecondaryText)
	graphics, _ := w.tiles.Snapshot()
	for i, definition := range w.actors.library.Entities {
		if i < room.definitionOffset {
			continue
		}
		button := layout.entityOption(i - room.definitionOffset)
		if button.Empty() {
			break
		}
		fill := theme.Panel
		if definition.ID == room.definition {
			fill = theme.Accent
		}
		ui.FillRect(screen, button, fill)
		ui.DrawButtonLabel(screen, w.face.Source, w.short(definition.Name, 190), button.Min.Add(image.Pt(36, 7)), theme.Text)
		if sprite, ok := w.actors.library.Graphic(definition, 0); ok {
			thumb := image.Rectangle{Min: button.Min.Add(image.Pt(4, 3)), Max: button.Min.Add(image.Pt(32, 29))}
			bounds := sprite.Bounds()
			scale := max(1, min(thumb.Dx()/max(1, bounds.Dx()), thumb.Dy()/max(1, bounds.Dy())))
			anchor := thumb.Min.Sub(bounds.Min.Mul(scale)).Sub(image.Pt(sprite.OriginX, sprite.OriginY).Mul(scale))
			canvas := screen.SubImage(thumb).(*ebiten.Image)
			for i := len(sprite.Parts) - 1; i >= 0; i-- {
				part := sprite.Parts[i]
				if part.Tile >= 0 && part.Tile < len(graphics.Tiles) {
					drawSpritePattern(canvas, anchor.Add(image.Pt(part.X, part.Y).Mul(scale)), scale, graphics.Tiles[part.Tile], w.spritePalette(graphics))
				}
			}
		}
	}
	for _, entity := range room.Placements {
		if entity.ID == room.selectedEntity {
			w.label(screen, w.short(entity.ID, layout.sidebar.Dx()-24), layout.context.X, layout.context.Y+192, theme.Text)
			w.label(screen, fmt.Sprintf("Row %d, column %d", entity.Row, entity.Column), layout.context.X, layout.context.Y+212, theme.SecondaryText)
			break
		}
	}
}

func drawTileGrid(screen *ebiten.Image, origin image.Point, cellSize, columns, rows int) {
	end := origin.Add(image.Pt(columns, rows).Mul(cellSize))
	grid := color.NRGBA{R: 125, G: 145, B: 165, A: 85}
	for i := 0; i <= columns; i++ {
		x := float32(origin.X+i*cellSize) + .5
		vector.StrokeLine(screen, x, float32(origin.Y), x, float32(end.Y), 1, grid, false)
	}
	for i := 0; i <= rows; i++ {
		y := float32(origin.Y+i*cellSize) + .5
		vector.StrokeLine(screen, float32(origin.X), y, float32(end.X), y, 1, grid, false)
	}
}

func (w *workspace) drawRoomOverlays(screen *ebiten.Image, origin image.Point) {
	room := &w.room
	size := room.cellSize()
	for row, cells := range room.Visual {
		for column, cell := range cells {
			min := origin.Add(image.Pt(column*size, row*size))
			bounds := image.Rectangle{Min: min, Max: min.Add(image.Pt(size, size))}
			if !bounds.Overlaps(room.bounds) {
				continue
			}
			x, y := float32(min.X), float32(min.Y)
			step := float32(size)
			if room.overlays[solidOverlay] && room.Environment[row][column].Properties&tilemap.Solid != 0 {
				red := color.NRGBA{R: 240, G: 75, B: 65, A: 135}
				vector.StrokeLine(screen, x, y+step*.7, x+step*.7, y, 2.2, red, true)
				vector.StrokeLine(screen, x+step*.2, y+step, x+step, y+step*.2, 2.2, red, true)
				border := color.NRGBA{R: 240, G: 75, B: 65, A: 210}
				vector.StrokeRect(screen, x+1.25, y+1.25, step-2.5, step-2.5, 2.5, border, true)
			}
			scenery := room.Scenery[row][column]
			mark := max(float32(2), step*.22)
			showBase := room.priorityArtworkVisible(cell.Priority)
			showScenery := scenery != nil && room.priorityArtworkVisible(scenery.Priority)
			if room.overlays[priorityOverlay] && (showBase && cell.Priority || showScenery && scenery.Priority) {
				vector.FillRect(screen, x+step-mark, y, mark, mark, color.RGBA{R: 181, G: 112, B: 251, A: 255}, false)
			}
			if room.overlays[paletteOverlay] && (showBase || showScenery) {
				tint := color.RGBA{R: 69, G: 154, B: 245, A: 255}
				if room.previewPalette[row][column] == 1 {
					tint = color.RGBA{R: 243, G: 151, B: 53, A: 255}
				}
				vector.FillRect(screen, x, y+step-mark, mark, mark, tint, false)
			}
		}
	}
	if !room.overlays[entityOverlay] {
		return
	}
	for _, entry := range room.Placements {
		x := float32(origin.X + entry.Column*size)
		y := float32(origin.Y + entry.Row*size)
		step := float32(size)
		if entry.Type == tilemap.Spawn {
			cx, cy, r := x+step*.38, y+step*.38, step*.18
			green := color.RGBA{R: 80, G: 231, B: 154, A: 255}
			vector.FillCircle(screen, cx, cy, r, green, true)
			vector.StrokeLine(screen, cx-r*.7, cy, cx, cy+r*2, 2, green, true)
			vector.StrokeLine(screen, cx+r*.7, cy, cx, cy+r*2, 2, green, true)
		} else {
			cx, cy, r := x+step*.65, y+step*.55, step*.2
			gold := color.RGBA{R: 255, G: 215, B: 78, A: 255}
			vector.StrokeLine(screen, cx-r, cy, cx, cy-r, 2, gold, true)
			vector.StrokeLine(screen, cx, cy-r, cx+r, cy, 2, gold, true)
			vector.StrokeLine(screen, cx+r, cy, cx, cy+r, 2, gold, true)
			vector.StrokeLine(screen, cx, cy+r, cx-r, cy, 2, gold, true)
		}
	}
}

func (room *roomEditor) priorityArtworkVisible(priority bool) bool {
	if priority {
		return room.overlays[highArtwork]
	}
	return room.overlays[normalArtwork]
}
