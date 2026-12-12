package tileeditor

import (
	"fmt"
	"image"
	"image/color"
	"path/filepath"
	"slices"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/text/v2"
	"github.com/hajimehoshi/ebiten/v2/vector"
	"github.com/marciodojr/mastersystem-design/internal/frontend/tilepreview"
	"github.com/marciodojr/mastersystem-design/internal/frontend/ui"
	"github.com/marciodojr/mastersystem-design/internal/romkit/tile"
)

var theme = ui.DefaultTheme()

func (editor *editor) Draw(screen *ebiten.Image) {
	layout := editor.layout()
	screen.Fill(theme.Background)
	for _, region := range [...]image.Rectangle{layout.toolbar.Bounds, layout.rail, layout.canvas, layout.inspector, layout.browser} {
		rect(screen, region, theme.Panel)
	}
	editor.label(screen, "Tiles", ui.PanelPadding, 10, ui.TitleFontSize, theme.Text)
	if editor.dirty {
		editor.label(screen, "Unsaved", 86, 16, ui.CompactFontSize, theme.Warning)
	}
	for index, control := range generatedTileModes {
		bounds := layout.mode(index)
		state := ui.ButtonDefault
		switch {
		case editor.mode() == control.Mode:
			state = ui.ButtonSelected
		case editor.cursor.In(bounds):
			state = ui.ButtonHovered
		}
		theme.DrawIconButton(screen, editor.face, bounds, control.Label, state,
			func(x, y float32, tint color.Color) { drawTileModeIcon(screen, control.Icon, x, y, tint) })
	}
	if !editor.embedded {
		for index, label := range [...]string{"Save", "Reopen", "Export"} {
			state := ui.ButtonDefault
			if index == 2 || index == 0 && editor.dirty {
				state = ui.ButtonSelected
			} else if editor.cursor.In(layout.projectAction(index)) {
				state = ui.ButtonHovered
			}
			theme.DrawActionButton(screen, editor.face, layout.projectAction(index), label, state)
		}
		rect(screen, layout.status, theme.Panel)
		tint := theme.SecondaryText
		if editor.failed {
			tint = theme.Warning
		}
		text := editor.status
		if text == "" {
			text = filepath.Base(editor.projectPath)
		}
		editor.label(screen, text, 12, layout.status.Min.Y+4, ui.CompactFontSize, tint)
	}
	for _, component := range [...]tileComponent{layout.modeDefinition.Canvas, layout.modeDefinition.Inspector, layout.modeDefinition.Bottom} {
		editor.drawComponent(screen, layout, component)
	}
	if layout.modeDefinition.Canvas == tileCanvas {
		grid := layout.toolbar.GridButton()
		theme.DrawGridButtonWithHover(screen, editor.face, grid, !editor.gridHidden, editor.cursor.In(grid))
		editor.tileFilter.Draw(screen, editor.face, layout.toolbar, editor.project)
	}
	if editor.confirmDialog.Open {
		theme.DrawConfirmDialog(screen, editor.face, editor.confirmDialog)
	}
}

func drawTileModeIcon(screen *ebiten.Image, mode tileMode, x, y float32, tint color.Color) {
	const scale = ui.ButtonIconSize / 20.0
	line := func(x1, y1, x2, y2 float32) {
		vector.StrokeLine(screen, x+x1*scale, y+y1*scale, x+x2*scale, y+y2*scale, ui.ButtonIconStroke, tint, true)
	}
	outline := func(left, top, width, height float32) {
		vector.StrokeRect(screen, x+left*scale, y+top*scale, width*scale, height*scale, ui.ButtonIconStroke, tint, true)
	}
	switch mode {
	case tileModeEditor:
		outline(-9, -9, 18, 18)
		line(-9, 0, 9, 0)
		line(0, -9, 0, 9)
	case tileModeGenerator:
		line(-7, 8, 6, -5)
		line(-4, -9, -4, -3)
		line(-7, -6, -1, -6)
		line(7, 1, 7, 7)
		line(4, 4, 10, 4)
	case tileModeLibrary:
		outline(-10, -8, 20, 16)
		line(-5, -5, -5, 5)
		line(0, -5, 0, 5)
		line(4, -5, 7, 5)
	}
}

func (editor *editor) drawComponent(screen *ebiten.Image, layout editorLayout, component tileComponent) {
	switch component {
	case tileCanvas:
		editor.drawTileCanvas(screen, layout)
	case tilePalette:
		editor.drawTileInspector(screen, layout)
	case tileBrowser:
		editor.drawTileList(screen, layout)
	case generatedRoomPreview:
		editor.drawGenerationPreview(screen, layout)
	case generationControls:
		editor.drawGenerationInspector(screen, layout)
	case candidateBrowser:
		editor.drawCandidateBrowser(screen, layout)
	case tilesetPreview:
		editor.drawLibraryPreview(screen, layout)
	case tilesetLibrary:
		editor.drawLibraryInspector(screen, layout)
	}
}

func (editor *editor) drawTileCanvas(screen *ebiten.Image, layout editorLayout) {
	pattern := editor.project.Tiles[editor.selectedTile]
	editor.label(screen, fmt.Sprintf("Tile %d", editor.selectedTile+1), layout.canvas.Min.X+12, layout.canvas.Min.Y+9, ui.HeadingFontSize, theme.Text)
	if editor.previewLayout != nil {
		editor.button(screen, layout.viewButton(0), "Pixels", !editor.showRoom)
		editor.button(screen, layout.viewButton(1), "Room", editor.showRoom)
	}
	if editor.showRoom && editor.previewLayout != nil {
		drawRoom(screen, layout.roomPreview(), editor.previewLayout, editor.project, editor.previewOffset, editor.roomPreviewZoom(layout.roomPreview()))
	} else {
		tilepreview.Draw(screen, layout.grid.Min, layout.pixelSize, pattern, editor.project.Palette, false)
		if !editor.gridHidden {
			tilepreview.Grid(screen, layout.grid.Min, layout.pixelSize, tile.Side, tile.Side, false,
				color.RGBA{102, 116, 137, 255})
		}
		if editor.cursor.In(layout.grid) {
			cell := editor.cursor.Sub(layout.grid.Min).Div(layout.pixelSize).Mul(layout.pixelSize).Add(layout.grid.Min)
			border(screen, box(cell.X, cell.Y, layout.pixelSize, layout.pixelSize), 2, theme.Text)
		}
	}

}

func (editor *editor) drawTileInspector(screen *ebiten.Image, layout editorLayout) {
	pattern := editor.project.Tiles[editor.selectedTile]
	x, y := layout.inspector.Min.X+12, layout.inspector.Min.Y
	editor.label(screen, "Preview", x, y+9, ui.BodyFontSize, theme.Text)
	tilepreview.Draw(screen, image.Pt(x, y+38), 9, pattern, editor.project.Palette, false)
	editor.label(screen, "Tiled preview", x+93, y+9, ui.BodyFontSize, theme.SecondaryText)
	for row := range 2 {
		for column := range 3 {
			tilepreview.Draw(screen, image.Pt(x+93+column*32, y+38+row*32), 4, pattern, editor.project.Palette, false)
		}
	}
	editor.drawTileTransforms(screen, layout, generatedTileTransforms)
	editor.drawPalette(screen, layout)
	if editor.setName != nil {
		bounds := layout.setNameBounds()
		caption := editor.setName.name + "▏"
		face := &text.GoTextFace{Source: editor.face, Size: ui.CompactFontSize}
		for runes := []rune(caption); len(runes) > 1; {
			width, _ := text.Measure(string(runes), face, 0)
			if width <= float64(bounds.Dx()-16) {
				caption = string(runes)
				break
			}
			runes = runes[1:]
		}
		ui.FillRect(screen, bounds, theme.Accent)
		ui.DrawLabel(screen, face, caption, bounds.Min.Add(image.Pt(8, 3)), theme.Text)
	} else {
		editor.button(screen, layout.setAction(0), "New set", false)
		editor.button(screen, layout.setAction(1), "Rename set", false)
		editor.button(screen, layout.setAction(2), "Duplicate set", false)
		editor.button(screen, layout.setAction(3), "Remove set", editor.removal != nil && editor.removal.set)
	}
}

func (editor *editor) drawPalette(screen *ebiten.Image, layout editorLayout) {
	value := editor.project.Palette[editor.selectedColor]
	x, y := layout.inspector.Min.X+12, layout.inspector.Min.Y
	editor.label(screen, "Palette", x, y+117, ui.HeadingFontSize, theme.Text)
	editor.label(screen, fmt.Sprintf("Color %02X  ·  $%02X", editor.selectedColor, value), x+112, y+123, ui.CompactFontSize, theme.SecondaryText)
	for index, packed := range editor.project.Palette {
		bounds := layout.swatch(index)
		rect(screen, bounds, tilepreview.Color(packed))
		if byte(index) == editor.selectedColor {
			border(screen, bounds.Inset(-2), 2, theme.Focus)
		}
		rect(screen, box(bounds.Min.X, bounds.Max.Y-15, 16, 15), theme.Background)
		editor.label(screen, fmt.Sprintf("%X", index), bounds.Min.X+4, bounds.Max.Y-15, ui.ButtonFontSize, theme.Text)
	}
	for channel, name := range [...]string{"R", "G", "B"} {
		editor.label(screen, name, layout.level(channel, 0).Min.X, y+228, ui.BodyFontSize, theme.Text)
		for level := range 4 {
			editor.button(screen, layout.level(channel, level), fmt.Sprint(level), int(value>>(channel*2)&3) == level)
		}
	}
}

func (editor *editor) drawTileList(screen *ebiten.Image, layout editorLayout) {
	slots := editor.browserSlots()
	selected := slices.Index(slots, editor.selectedTile)
	titleBounds := image.Rect(layout.browser.Min.X+12, layout.browser.Min.Y+10, layout.tileAction(0).Min.X-8, layout.browser.Min.Y+40)
	editor.label(screen.SubImage(titleBounds).(*ebiten.Image), fmt.Sprintf("%s  ·  %d / %d", editor.project.SetForSlot(editor.selectedTile).Name, selected+1, len(slots)), titleBounds.Min.X, titleBounds.Min.Y, ui.BodyFontSize, theme.Text)
	editor.moveButton(screen, layout.tileAction(0), "Move left", selected > 0)
	editor.moveButton(screen, layout.tileAction(1), "Move right", selected >= 0 && selected+1 < len(slots))
	editor.button(screen, layout.tileAction(2), "<", false)
	editor.button(screen, layout.tileAction(3), ">", false)
	editor.button(screen, layout.tileAction(4), "Add tile", false)
	editor.button(screen, layout.tileAction(5), "Remove", editor.removal != nil && !editor.removal.set)
	start := editor.pageStart(layout, slots)
	for row, index := range slots[start:min(start+layout.thumbnailCount(), len(slots))] {
		bounds := layout.thumbnail(row)
		rect(screen, bounds, theme.Control)
		if index == editor.selectedTile {
			border(screen, bounds, 2, theme.Focus)
		}
		tilepreview.Draw(screen, bounds.Min.Add(image.Pt(5, 5)), 5, editor.project.Tiles[index], editor.project.Palette, false)
		ui.DrawButtonLabel(screen, editor.face, fmt.Sprint(index+1), bounds.Min.Add(image.Pt(49, 17)), theme.Text)
	}
}

func (editor *editor) moveButton(screen *ebiten.Image, bounds image.Rectangle, caption string, enabled bool) {
	if enabled {
		editor.button(screen, bounds, caption, false)
		return
	}
	theme.DrawCenteredButton(screen, editor.face, bounds, caption, ui.ButtonDisabled, 1)
}

func (editor *editor) button(screen *ebiten.Image, bounds image.Rectangle, caption string, highlighted bool) {
	state := ui.ButtonDefault
	switch {
	case highlighted:
		state = ui.ButtonSelected
	case editor.cursor.In(bounds):
		state = ui.ButtonHovered
	}
	theme.DrawCenteredButton(screen, editor.face, bounds, caption, state, 1)
}

func (editor *editor) label(screen *ebiten.Image, caption string, x, y int, size float64, foreground color.RGBA) {
	ui.DrawLabel(screen, &text.GoTextFace{Source: editor.face, Size: size}, caption, image.Pt(x, y), foreground)
}

func rect(screen *ebiten.Image, bounds image.Rectangle, fill color.RGBA) {
	ui.FillRect(screen, bounds, fill)
}

func border(screen *ebiten.Image, bounds image.Rectangle, width int, fill color.RGBA) {
	rect(screen, image.Rect(bounds.Min.X, bounds.Min.Y, bounds.Max.X, bounds.Min.Y+width), fill)
	rect(screen, image.Rect(bounds.Min.X, bounds.Max.Y-width, bounds.Max.X, bounds.Max.Y), fill)
	rect(screen, image.Rect(bounds.Min.X, bounds.Min.Y+width, bounds.Min.X+width, bounds.Max.Y-width), fill)
	rect(screen, image.Rect(bounds.Max.X-width, bounds.Min.Y+width, bounds.Max.X, bounds.Max.Y-width), fill)
}
