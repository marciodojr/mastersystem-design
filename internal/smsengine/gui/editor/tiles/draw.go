package tiles

import (
	"image"
	"image/color"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/text/v2"

	"github.com/marciodojr/mastersystem-design/internal/frontend/interaction"
	"github.com/marciodojr/mastersystem-design/internal/frontend/ui"
)

var theme = ui.DefaultTheme()

func (editor *editor) Draw(screen *ebiten.Image) {
	if editor.state == disposed {
		return
	}
	layout := editor.layout()
	screen.Fill(theme.Background)
	for _, region := range [...]image.Rectangle{layout.toolbar.Bounds, layout.rail, layout.canvas, layout.inspector, layout.browser} {
		rect(screen, region, theme.Panel)
	}

	editor.sheetTabBar(screen, layout, false)
	editor.drawRail(screen, layout.rail, editor.cursor, false)
	if !layout.browser.Empty() {
		ui.CursorTarget(screen, layout.browserGrip(), ebiten.CursorShapeNSResize)
		if editor.docks[editor.mode()].resizing {
			ui.CaptureCursor(ebiten.CursorShapeNSResize)
		} else {
			ui.Hint(screen, layout.browserGrip(), interaction.ConfirmationHelp(tileLabels["resize_browser"]))
		}
		rect(screen, box(layout.browser.Min.X+layout.browser.Dx()/2-25, layout.browser.Min.Y+2, 50, 3), theme.Border)
	}
	for _, component := range [...]tileComponent{layout.modeDefinition.Content, layout.modeDefinition.Inspector, layout.modeDefinition.Bottom} {
		if component != noTileComponent {
			editor.panels[component].draw(screen, layout)
		}
	}
	editor.drawToolbar(screen, layout)
	if editor.mode() == tileModeGenerator {
		editor.drawGeneratorActions(screen, layout)
	}
	if editor.mode() == tileModeEditor {
		editor.drawMenus(screen, layout)
	}

	if editor.arrangement != nil {
		editor.drawArrangement(screen)
	}
	if editor.confirmDialog.Open && editor.sheet != nil && editor.sheet.palettePreview != nil {
		editor.drawPaletteDialog(screen, layout)
	} else if editor.confirmDialog.Open {
		theme.DrawConfirmDialog(screen, editor.face, editor.confirmDialog)
		if editor.sheet != nil && editor.sheet.pendingPrefix != nil {
			editor.drawSliceNames(screen, editor.confirmDialog.Dialog.Body)
			ui.Hint(screen, editor.confirmDialog.Dialog.Cancel, tileLabels["prefix_cancel"])
		}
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

// DrawImportRail keeps the workspace review aligned with the other Tiles tools.
func (v *View) DrawImportRail(screen *ebiten.Image, rail image.Rectangle, cursor image.Point) {
	v.drawRail(screen, rail, cursor, true)
}

func (editor *editor) drawRail(screen *ebiten.Image, rail image.Rectangle, cursor image.Point, importing bool) {
	for index, control := range generatedTileModes {
		bounds := ui.ToolButtonBounds(rail, index)
		state := ui.ButtonDefault
		switch {
		case !importing && editor.mode() == control.Mode:
			state = ui.ButtonSelected
		case cursor.In(bounds):
			state = ui.ButtonHovered
		}
		theme.DrawIconButton(screen, editor.face, bounds, control.Label, state,
			func(x, y float32, tint color.Color) {
				ui.DrawModeIcon(screen, [...]string{"editor", "generator", "library"}[control.Icon], x, y, tint)
			})
		ui.Hint(screen, bounds, control.Hint)
	}

	if editor.importArtwork != nil {
		bounds := ImportButton(rail)
		theme.DrawActionButtonWithIcon(screen, editor.face, bounds, ImportLabel("tool"), "Import", ui.SelectionState(importing, cursor.In(bounds)))
		ui.Hint(screen, bounds, editor.importArtworkHint())
	}
}
