package tileeditor

import (
	"image"
	"image/color"
	"path/filepath"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/text/v2"

	"github.com/marciodojr/mastersystem-design/internal/frontend/ui"
)

var theme = ui.DefaultTheme()

func (editor *editor) Draw(screen *ebiten.Image) {
	layout := editor.layout()
	screen.Fill(theme.Background)
	for _, region := range [...]image.Rectangle{layout.toolbar.Bounds, layout.rail, layout.canvas, layout.inspector, layout.browser} {
		rect(screen, region, theme.Panel)
	}
	editor.tip = ""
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
			func(x, y float32, tint color.Color) {
				ui.DrawModeIcon(screen, [...]string{"editor", "generator", "library"}[control.Icon], x, y, tint)
			})
	}
	if !editor.embedded {
		for _, item := range projectOps {
			bounds := layout.projectAction(item.id)
			if editor.cursor.In(bounds) {
				editor.tip = item.hint
			}
			state := ui.ButtonDefault
			if item.id == "export" || item.id == "save" && editor.dirty {
				state = ui.ButtonSelected
			} else if editor.cursor.In(bounds) {
				state = ui.ButtonHovered
			}
			theme.DrawActionButtonWithIcon(screen, editor.face, bounds, item.label, item.icon, state)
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
	if !layout.browser.Empty() {
		rect(screen, box(layout.browser.Min.X+layout.browser.Dx()/2-25, layout.browser.Min.Y+2, 50, 3), theme.Border)
	}
	for _, component := range [...]tileComponent{layout.modeDefinition.Content, layout.modeDefinition.Inspector, layout.modeDefinition.Bottom} {
		editor.drawComponent(screen, layout, component)
	}
	editor.drawToolbar(screen, layout)
	if editor.mode() == tileModeEditor {
		editor.drawMenus(screen, layout)
	}
	editor.drawTip(screen)
	if editor.confirmDialog.Open {
		theme.DrawConfirmDialog(screen, editor.face, editor.confirmDialog)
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
