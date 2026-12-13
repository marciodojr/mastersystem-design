package smsengine

import (
	"fmt"
	"image"
	"slices"
	"strconv"
	"strings"
	"unicode/utf8"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/inpututil"
	"github.com/hajimehoshi/ebiten/v2/vector"
	"github.com/marciodojr/mastersystem-design/internal/edit"
	"github.com/marciodojr/mastersystem-design/internal/frontend/tilepreview"
	"github.com/marciodojr/mastersystem-design/internal/frontend/ui"
	"github.com/marciodojr/mastersystem-design/internal/romkit/actor"
	"github.com/marciodojr/mastersystem-design/internal/romkit/projectassets"
	"github.com/marciodojr/mastersystem-design/internal/romkit/tile"
)

type actorEditor struct {
	previewPalette                      projectassets.PaletteID
	patternColors                       [tile.Colors]byte
	versions                            edit.SavePoint
	patterns                            map[tile.TileID]tilepreview.SpritePattern
	spritePan, entityPan                image.Point
	canvasScroll                        ui.CanvasScroll
	canvasPan                           ui.CanvasPan
	graphicPicker                       entityGraphicPicker
	editRevision                        uint64
	animationMode, playing              bool
	animation, frame                    int
	previewTicks                        uint32
	library                             actor.Library
	sprite, entity, pattern, page, part int
	listOffset                          int
	zoom, entityZoom                    int

	snap, origin, dragging, hideGrid, entityGridHidden bool
	grab                                               image.Point
	field                                              string
	input                                              string
	dirty                                              bool
}

func (editor *actorEditor) changed() {
	editor.versions.Advance()
	editor.editRevision++
	editor.dirty = true
}

func (editor *actorEditor) swap(from, to int) {
	for i := range editor.library.Sprites {
		for j := range editor.library.Sprites[i].Parts {
			part := &editor.library.Sprites[i].Parts[j]
			switch part.Tile {
			case from:
				part.Tile = to
				editor.changed()
			case to:
				part.Tile = from
				editor.changed()
			}
		}
	}
}

type actorLayout struct {
	view        *actorViewDefinition
	canvas      ui.CanvasPanel
	toolbar     ui.EditorToolbar
	list, right image.Rectangle
}

func (w *workspace) actorLayout() actorLayout {
	toolbar, columns := w.workspaceColumns(ui.AssetListWidth, workspaceInspectorWidth(w.contentBounds().Dx()))
	switch w.tab {
	case spritesTab:
		toolbar = toolbar.WithZoomActions().WithoutZoom()
	case entitiesTab:
		toolbar = toolbar.WithZoomGrid().WithoutZoom()
	}
	view := w.actorView()
	panel := view.Canvas.Layout(columns.Center)
	return actorLayout{view: view, canvas: panel, toolbar: toolbar, list: columns.Left, right: columns.Right}
}

func actorPanelButton(area image.Rectangle, top, column, columns int) image.Rectangle {
	return ui.PanelButtonBounds(area, top, column, columns, ui.PanelButtonHeight)
}

func actorListRow(layout actorLayout, index int) image.Rectangle {
	return actorPanelButton(layout.list, 36+index*(ui.PanelButtonHeight+ui.PanelButtonGap), 0, 1)
}

func actorListAction(layout actorLayout, index int) image.Rectangle {
	top := layout.list.Dy() - ui.PanelPadding - (2-index/2)*ui.PanelButtonHeight - (1-index/2)*ui.PanelButtonGap
	return actorPanelButton(layout.list, top, index%2, 2)
}

func nextAssetID(prefix string, exists func(string) bool) string {
	for i := 1; ; i++ {
		id := fmt.Sprintf("%s-%d", prefix, i)
		if !exists(id) {
			return id
		}
	}
}

func (editor *actorEditor) selectedSprite() *actor.Sprite {
	if editor.sprite >= len(editor.library.Sprites) {
		return nil
	}
	return &editor.library.Sprites[editor.sprite]
}

func (editor *actorEditor) selectedDefinition() *actor.Definition {
	if editor.entity >= len(editor.library.Entities) {
		return nil
	}
	return &editor.library.Entities[editor.entity]
}

func (w *workspace) updateActors(cursor image.Point) {
	editor, layout := &w.actors, w.actorLayout()
	if editor.playing && w.tab == spritesTab && editor.animationMode ||
		w.tab == entitiesTab {
		editor.previewTicks++
	}
	clicked := inpututil.IsMouseButtonJustPressed(ebiten.MouseButtonLeft)
	pressed := ebiten.IsMouseButtonPressed(ebiten.MouseButtonLeft)
	_, wheel := ebiten.Wheel()
	if w.tab == spritesTab && !editor.animationMode && editor.field == "" && w.spritePaletteMenu(nil, layout, cursor, clicked) {
		return
	}
	if w.tab == entitiesTab && w.updateEntityGraphicPicker(cursor, layout, clicked, wheel) {
		return
	}
	if editor.field == "" {
		zoom, hidden := &editor.zoom, &editor.hideGrid
		if w.tab == entitiesTab {
			zoom, hidden = &editor.entityZoom, &editor.entityGridHidden
		}
		if *zoom == 0 {
			*zoom = defaultActorZoom
		}
		if clicked && cursor.In(layout.toolbar.GridButton()) {
			*hidden = !*hidden
			return
		}
		var scrollX, scrollY float64
		if cursor.In(layout.canvas.Viewport) && !pressed {
			var zoomWheel float64
			scrollX, scrollY, zoomWheel = ui.CanvasWheel()
			*zoom = ui.ZoomByWheel(*zoom, zoomWheel)
		}
		if w.updateActorPan(layout.canvas, *zoom, cursor, clicked, pressed, scrollX, scrollY) {
			editor.dragging = false
			return
		}
	}
	if w.tab == spritesTab && inpututil.IsMouseButtonJustPressed(ebiten.MouseButtonLeft) && cursor.In(animationSwitch(layout)) {
		editor.animationMode = !editor.animationMode
		editor.listOffset = 0
		editor.field = ""
		return
	}
	if editor.field != "" {
		switch {
		case inpututil.IsKeyJustPressed(ebiten.KeyEscape):
			editor.field = ""
		case inpututil.IsKeyJustPressed(ebiten.KeyEnter):
			w.finishActorField()
		default:
			if inpututil.IsKeyJustPressed(ebiten.KeyBackspace) && len(editor.input) > 0 {
				_, size := utf8.DecodeLastRuneInString(editor.input)
				editor.input = editor.input[:len(editor.input)-size]
			}
			if len(editor.input) < 96 {
				editor.input += string(ebiten.AppendInputChars(nil))
			}
		}
		return
	}
	if cursor.In(layout.list) {
		count := len(editor.library.Sprites)
		if w.tab == spritesTab && editor.animationMode {
			count = len(editor.library.Animations)
		}
		if w.tab == entitiesTab {
			count = len(editor.library.Entities)
		}
		editor.listOffset = min(max(0, editor.listOffset-int(wheel)), max(0, count-actorListHeight(layout)))
	}
	if !pressed {
		editor.dragging = false
	}
	if clicked && cursor.In(layout.list) {
		w.clickActorLibrary(cursor, layout)
		return
	}
	if w.tab == entitiesTab {
		if clicked {
			w.clickEntityFields(cursor, layout)
		}
		return
	}
	if editor.animationMode {
		if clicked {
			w.clickAnimation(cursor, layout)
		}
		return
	}
	graphics, _ := w.tiles.Snapshot()
	if clicked && w.clickSpriteControls(cursor, layout, len(graphics.Tiles)) {
		return
	}
	sprite := editor.selectedSprite()
	if sprite == nil || !cursor.In(layout.canvas.Viewport) {
		return
	}
	center, _ := w.actorViewport(layout.canvas, editor.zoom)
	point := spritePoint(cursor, center, editor.zoom)
	if clicked {
		if editor.origin {
			x, y := actorPosition(point, editor.snap)
			sprite.OriginX, sprite.OriginY = x, y
			editor.changed()
			return
		}
		editor.part = -1
		for i, part := range sprite.Parts {
			if point.In(image.Rect(part.X, part.Y, part.X+8, part.Y+8)) {
				editor.part = i
			}
		}
		if editor.part < 0 {
			if len(sprite.Parts) >= 64 {
				return
			}
			x, y := actorPosition(point, editor.snap)
			sprite.Parts = append(sprite.Parts, actor.Part{Tile: editor.pattern, X: x, Y: y})
			editor.part = len(sprite.Parts) - 1
			editor.changed()
		}
		editor.dragging = true
		part := sprite.Parts[editor.part]
		editor.grab = point.Sub(image.Pt(part.X, part.Y))
	}
	if editor.dragging && editor.part >= 0 {
		part := &sprite.Parts[editor.part]
		x, y := actorPosition(point.Sub(editor.grab), editor.snap)
		if part.X != x || part.Y != y {
			part.X, part.Y = x, y
			editor.changed()
		}
	}
	if editor.part >= 0 && len(sprite.Parts) > 1 && (inpututil.IsKeyJustPressed(ebiten.KeyDelete) || inpututil.IsMouseButtonJustPressed(ebiten.MouseButtonRight)) {
		sprite.Parts = slices.Delete(sprite.Parts, editor.part, editor.part+1)
		editor.part = -1
		editor.changed()
	}
}

func actorPosition(point image.Point, snap bool) (int, int) {
	if snap {
		point = image.Pt(point.X&^7, point.Y&^7)
	}
	return min(max(point.X, -128), 127), min(max(point.Y, -128), 127)
}

func spritePoint(cursor, origin image.Point, zoom int) image.Point {
	delta := cursor.Sub(origin)
	x, y := delta.X, delta.Y
	if x < 0 {
		x -= zoom - 1
	}
	if y < 0 {
		y -= zoom - 1
	}
	return image.Pt(x/zoom, y/zoom)
}

func actorListHeight(layout actorLayout) int {
	available := actorListAction(layout, 0).Min.Y - actorListRow(layout, 0).Min.Y
	return max(1, available/(ui.PanelButtonHeight+ui.PanelButtonGap))
}

func (w *workspace) clickActorLibrary(point image.Point, layout actorLayout) {
	editor := &w.actors
	index := (point.Y-actorListRow(layout, 0).Min.Y)/(ui.PanelButtonHeight+ui.PanelButtonGap) + editor.listOffset
	count := len(editor.library.Sprites)
	if w.tab == spritesTab && editor.animationMode {
		count = len(editor.library.Animations)
	}
	if w.tab == entitiesTab {
		count = len(editor.library.Entities)
	}
	if index >= editor.listOffset && index < count && index < editor.listOffset+actorListHeight(layout) && point.In(actorListRow(layout, index-editor.listOffset)) {
		if w.tab == entitiesTab {
			editor.entity = index
		} else if editor.animationMode {
			editor.animation = index
			editor.frame = 0
			editor.previewTicks = 0
		} else {
			editor.sprite = index
			editor.part = -1
		}
		return
	}
	action := ""
	for i, button := range generatedActorLibrary {
		if point.In(actorListAction(layout, i)) {
			action = button.Action
		}
	}
	if action == "" {
		return
	}
	if w.tab == entitiesTab {
		w.editEntityLibrary(action)
		return
	}
	if editor.animationMode {
		w.editAnimationLibrary(action)
		return
	}
	sprite := editor.selectedSprite()
	switch action {
	case "create", "copy":
		id := nextAssetID("sprite", func(id string) bool { _, ok := editor.library.Sprite(id); return ok })
		newSprite := actor.Sprite{ID: id, Name: "New sprite", Parts: []actor.Part{{Tile: editor.pattern}}}
		if action == "copy" && sprite != nil {
			newSprite = *sprite
			newSprite.ID = id
			newSprite.Name += " copy"
			newSprite.Parts = slices.Clone(sprite.Parts)
		}
		editor.library.Sprites = append(editor.library.Sprites, newSprite)
		editor.sprite = len(editor.library.Sprites) - 1
		editor.listOffset = max(0, editor.sprite-actorListHeight(layout)+1)
		editor.part = -1
		editor.changed()
	case "rename":
		if sprite != nil {
			editor.field = "sprite name"
			editor.input = sprite.Name
		}
	case "delete":
		if sprite == nil {
			return
		}
		if err := editor.library.RemoveSprite(sprite.ID); err != nil {
			w.warn(err)
			return
		}
		editor.sprite = max(0, min(editor.sprite, len(editor.library.Sprites)-1))
		editor.listOffset = min(editor.listOffset, editor.sprite)
		editor.part = -1
		editor.changed()
	}
}

func spriteGridButton(layout actorLayout) image.Rectangle {
	return layout.toolbar.WithZoomActions().WithoutZoom().GridButton()
}

func spritePatternGrid(layout actorLayout) image.Rectangle {
	origin := layout.right.Min.Add(image.Pt(ui.PanelPadding, 72))
	return image.Rectangle{Min: origin, Max: origin.Add(image.Pt(12*16, 4*16))}
}

func (w *workspace) clickSpriteControls(point image.Point, layout actorLayout, count int) bool {
	editor := &w.actors
	switch layout.actionAt(point) {
	case "snap":
		editor.snap = !editor.snap
	case "set_origin":
		editor.origin = !editor.origin
	case "previous":
		editor.page = max(0, editor.page-1)
	case "next":
		if (editor.page+1)*48 < count {
			editor.page++
		}
	case "":
		if !point.In(spritePatternGrid(layout)) {
			return false
		}
		cell := point.Sub(spritePatternGrid(layout).Min).Div(16)
		index := editor.page*48 + cell.Y*12 + cell.X
		// The sheet has four rows of twelve 16-pixel thumbnails.
		if cell.Y < 4 && index < count {
			editor.pattern = index
		}
	case "offset":
		if sprite := editor.selectedSprite(); sprite != nil && editor.part >= 0 {
			part := sprite.Parts[editor.part]
			editor.field = "part offset"
			editor.input = fmt.Sprintf("%d %d", part.X, part.Y)
		}
	case "origin":
		if sprite := editor.selectedSprite(); sprite != nil {
			editor.field = "sprite origin"
			editor.input = fmt.Sprintf("%d %d", sprite.OriginX, sprite.OriginY)
		}
	default:
		return false
	}
	return true
}

func (w *workspace) finishActorField() {
	e := &w.actors
	value := strings.TrimSpace(e.input)
	field := e.field
	e.field = ""
	if field == "sprite name" && value != "" && e.selectedSprite() != nil {
		e.selectedSprite().Name = value
		e.changed()
		return
	}
	fields := strings.Fields(value)
	if (field == "sprite origin" || field == "part offset") && len(fields) == 2 && e.selectedSprite() != nil {
		x, xerr := strconv.ParseInt(fields[0], 10, 8)
		y, yerr := strconv.ParseInt(fields[1], 10, 8)
		if xerr == nil && yerr == nil {
			sprite := e.selectedSprite()
			if field == "sprite origin" {
				sprite.OriginX, sprite.OriginY = int(x), int(y)
			} else {
				sprite.Parts[e.part].X, sprite.Parts[e.part].Y = int(x), int(y)
			}
			e.changed()
			return
		}
	}
	if w.finishAnimationField(field, value) || w.finishEntityField(field, value) {
		return
	}
	w.warn(fmt.Errorf("invalid value for %s", field))
}

func (w *workspace) drawActors(screen *ebiten.Image) {
	e, layout := &w.actors, w.actorLayout()
	ui.FillRect(screen, layout.toolbar.Bounds, theme.Panel)
	ui.FillRect(screen, layout.list, theme.Panel)
	ui.FillRect(screen, layout.right, theme.Panel)
	view := theme.DrawCanvas(screen, w.face.Source, layout.canvas, layout.view.Title, layout.view.Status)
	if w.tab != spritesTab || !e.animationMode {
		e.canvasPan.Cursor(screen, layout.canvas.Viewport)
		if e.dragging && w.tab == spritesTab {
			ui.CaptureCursor(ebiten.CursorShapePointer)
		}
	}
	w.label(screen, layout.view.Title, layout.list.Min.X+ui.PanelPadding, layout.list.Min.Y+ui.PanelPadding, theme.Text)
	count, selected := len(e.library.Sprites), e.sprite
	if w.tab == spritesTab {
		label := generatedAnimationView.Title
		if e.animationMode {
			label = generatedSpriteView.Title
			count, selected = len(e.library.Animations), e.animation
		}
		state := ui.ButtonDefault
		if e.animationMode {
			state = ui.ButtonSelected
		}
		grid := spriteGridButton(layout)
		theme.DrawGridFormat(screen, w.face.Source, grid, ui.IconOnly, !e.hideGrid, w.drawCursor(screen).In(grid))
		icon := "Animations"
		if e.animationMode {
			icon = "Sprites"
		}
		bounds := animationSwitch(layout)
		theme.DrawActionFormat(screen, w.face.Source, bounds, ui.IconOnly, label, icon, workspaceButtonState(state == ui.ButtonSelected, w.drawCursor(screen).In(bounds)))
	}
	if w.tab == entitiesTab {
		count, selected = len(e.library.Entities), e.entity
		grid := layout.toolbar.GridButton()
		theme.DrawGridFormat(screen, w.face.Source, grid, ui.IconOnly, !e.entityGridHidden, w.drawCursor(screen).In(grid))
	}
	for i := e.listOffset; i < min(count, e.listOffset+actorListHeight(layout)); i++ {
		name := ""
		if w.tab == entitiesTab {
			name = e.library.Entities[i].Name
		} else if e.animationMode {
			name = e.library.Animations[i].Name
		} else {
			name = e.library.Sprites[i].Name
		}
		w.button(screen, actorListRow(layout, i-e.listOffset), w.short(name, 140), i == selected)
	}
	for i, button := range generatedActorLibrary {
		w.button(screen, actorListAction(layout, i), button.Label, false)
	}
	if w.tab == entitiesTab {
		w.drawEntityFields(screen, view, layout)
	} else if e.animationMode {
		w.drawAnimation(screen, view, layout)
	} else {
		w.drawSpriteEditor(screen, view, layout)
		w.spritePaletteMenu(screen, layout, image.Point{}, false)
	}
	fieldArea := layout.canvas.Viewport.Inset(ui.PanelPadding)
	if e.field != "" {
		field := image.Rect(fieldArea.Min.X, fieldArea.Min.Y, min(fieldArea.Min.X+360, fieldArea.Max.X), fieldArea.Min.Y+36)
		w.textBox(screen, field, e.input)
	}
}

func (w *workspace) spritePalette(graphics tile.Project) [tile.Colors]byte {
	return w.room.mapPalettes(graphics)[1]
}

func (w *workspace) drawSpriteEditor(screen, canvas *ebiten.Image, layout actorLayout) {
	e := &w.actors
	sprite := e.selectedSprite()
	graphics, _ := w.tiles.Snapshot()
	palette := w.spritePreviewColors(graphics)

	center, content := w.actorViewport(layout.canvas, e.zoom)
	defer theme.DrawCanvasScrollbars(screen, content)
	if !e.hideGrid {
		drawActorGrid(canvas, layout.canvas.Viewport, center, e.zoom)
	}
	if sprite != nil {
		w.actors.drawSpriteComposition(canvas, center, e.zoom, *sprite, graphics, palette, e.part)
		bounds := sprite.Bounds()
		unique := make(map[int]bool)
		for _, part := range sprite.Parts {
			unique[part.Tile] = true
		}
		w.label(screen, fmt.Sprintf("%d × %d · %d parts", bounds.Dx(), bounds.Dy(), len(sprite.Parts)), layout.right.Min.X+ui.PanelPadding, layout.right.Min.Y+324, theme.Text)
		w.label(screen, fmt.Sprintf("%d patterns · %d bytes", len(unique), len(unique)*32), layout.right.Min.X+ui.PanelPadding, layout.right.Min.Y+349, theme.SecondaryText)
	}
	r := layout.right
	w.label(screen, layout.view.Inspector, r.Min.X+ui.PanelPadding, r.Min.Y+ui.PanelPadding, theme.Text)
	for i := e.page * 48; i < min(len(graphics.Tiles), (e.page+1)*48); i++ {
		slot := i - e.page*48
		at := spritePatternGrid(layout).Min.Add(image.Pt(slot%12*16, slot/12*16))
		ui.Pointer(screen, image.Rectangle{Min: at, Max: at.Add(image.Pt(16, 16))})
		tilepreview.Draw(screen, at, 2, graphics.Tiles[i], palette, true)
		if i == e.pattern {
			vector.StrokeRect(screen, float32(at.X), float32(at.Y), 16, 16, 1, theme.Text, false)
		}
	}
	if e.pattern < len(graphics.Tiles) {
		tilepreview.Draw(screen, r.Min.Add(image.Pt(ui.PanelPadding, 144)), 6, graphics.Tiles[e.pattern], palette, true)
		w.label(screen, fmt.Sprintf("Tile %d", e.pattern), r.Min.X+64, r.Min.Y+156, theme.SecondaryText)
	}
	for i, button := range layout.view.Controls {
		label := button.Label
		selected := false
		switch button.Action {
		case "snap":
			selected = e.snap
		case "set_origin":
			selected = e.origin
		case "origin":
			if sprite != nil {
				label += fmt.Sprintf(" %d, %d", sprite.OriginX, sprite.OriginY)
			}
		case "offset":
			if sprite != nil && e.part >= 0 && e.part < len(sprite.Parts) {
				part := sprite.Parts[e.part]
				label += fmt.Sprintf(" %d, %d", part.X, part.Y)
			}
		}
		w.button(screen, layout.controlBounds(i), label, selected)
	}
	for index, value := range palette {
		x, y := float32(r.Min.X+ui.PanelPadding+index*12), float32(r.Min.Y+378)
		if index == 0 {
			vector.StrokeRect(screen, x, y, 11, 14, 1, theme.SecondaryText, false)
			vector.StrokeLine(screen, x, y+14, x+11, y, 1, theme.SecondaryText, false)
			continue
		}
		vector.FillRect(screen, x, y, 11, 14, tilepreview.Color(value), false)
	}

}

func (editor *actorEditor) entityPreviewZoom() int {
	if editor.entityZoom == 0 {
		return defaultActorZoom
	}
	return editor.entityZoom
}

func drawActorGrid(canvas *ebiten.Image, bounds image.Rectangle, center image.Point, zoom int) {
	for y := center.Y - (center.Y-bounds.Min.Y)/(8*zoom)*(8*zoom); y < bounds.Max.Y; y += 8 * zoom {
		vector.StrokeLine(canvas, float32(bounds.Min.X), float32(y), float32(bounds.Max.X), float32(y), 1, theme.Panel, false)
	}
	for x := center.X - (center.X-bounds.Min.X)/(8*zoom)*(8*zoom); x < bounds.Max.X; x += 8 * zoom {
		vector.StrokeLine(canvas, float32(x), float32(bounds.Min.Y), float32(x), float32(bounds.Max.Y), 1, theme.Panel, false)
	}
}

func (e *actorEditor) spritePattern(graphics tile.Project, slot int, palette [tile.Colors]byte) tilepreview.SpritePattern {
	if graphics.Catalog == nil {
		return tilepreview.DecodeSprite(graphics.Tiles[slot], palette)
	}
	// The same pattern can appear in Sprites and Entities with different colors.
	if e.patternColors != palette {
		clear(e.patterns)
		e.patternColors = palette
	}
	id := graphics.Catalog.Slots[slot].ID
	if pattern, ok := e.patterns[id]; ok {
		return pattern
	}
	if e.patterns == nil {
		e.patterns = make(map[tile.TileID]tilepreview.SpritePattern)
	}
	pattern := tilepreview.DecodeSprite(graphics.Tiles[slot], palette)
	e.patterns[id] = pattern
	return pattern
}

func (e *actorEditor) drawSpriteComposition(screen *ebiten.Image, origin image.Point, zoom int, sprite actor.Sprite, graphics tile.Project, palette [tile.Colors]byte, selected int) {
	for i, part := range sprite.Parts {
		at := origin.Add(image.Pt(part.X*zoom, part.Y*zoom))
		if part.Tile >= 0 && part.Tile < len(graphics.Tiles) {
			e.spritePattern(graphics, part.Tile, palette).Draw(screen, at, zoom)
		}
		if i == selected {
			vector.StrokeRect(screen, float32(at.X), float32(at.Y), float32(8*zoom), float32(8*zoom), 2, theme.Text, false)
		}
	}
	anchor := origin.Add(image.Pt(sprite.OriginX*zoom, sprite.OriginY*zoom))
	bounds := sprite.Bounds()
	top := anchor.Add(bounds.Min.Mul(zoom))
	if !bounds.Empty() {
		vector.StrokeRect(screen, float32(top.X), float32(top.Y), float32(bounds.Dx()*zoom), float32(bounds.Dy()*zoom), 1, theme.SecondaryText, false)
	}
	x, y := float32(anchor.X), float32(anchor.Y)
	vector.StrokeLine(screen, x-6, y, x+6, y, 2, theme.Warning, true)
	vector.StrokeLine(screen, x, y-6, x, y+6, 2, theme.Warning, true)
}
