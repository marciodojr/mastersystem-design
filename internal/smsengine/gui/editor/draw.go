package editor

import (
	"github.com/hajimehoshi/ebiten/v2"
	"github.com/marciodojr/mastersystem-design/internal/frontend/ui"
	mapeditor "github.com/marciodojr/mastersystem-design/internal/smsengine/gui/editor/maps"
	"github.com/marciodojr/mastersystem-design/internal/smsengine/gui/editor/shell"
	"github.com/marciodojr/mastersystem-design/internal/smsengine/gui/editor/view"
)

var theme = ui.DefaultTheme()

func (w *workspace) Draw(screen *ebiten.Image) {
	// Let active playback paint its pause badge once before sleeping.
	ebiten.SetRunnableOnUnfocused(w.Tab == shell.PlayTab && w.play != nil && w.Dialog == shell.NoDialog && ebiten.IsFocused())
	defer ui.TrackCursor(w.Events.Cursor)()
	defer theme.DrawHint(screen, w.Face.Source, w.SecondaryToolbar())
	screen.Fill(theme.Background)
	if w.folderBrowser != nil {
		w.drawBrowser(screen, w.folderBrowser)
		return
	}
	if w.placing != nil {
		w.DrawShell(screen, w.statusBar())
		w.drawSheetPlacement(screen)
		w.DrawDialog(screen)
		return
	}
	if w.importVisible() {
		if w.importer.folder == "" {
			w.DrawShell(screen, w.statusBar())
		}
		w.drawImport(screen)
		if a := w.importer; a.replace.Open {
			theme.DrawConfirmDialog(screen, w.Face.Source, a.replace)
			focus := a.replace.Dialog.Confirm
			if a.cancelFocused {
				focus = a.replace.Dialog.Cancel
			}
			importBorder(screen, focus)
		}
		w.DrawDialog(screen)
		return
	}
	w.DrawShell(screen, w.statusBar())
	w.DrawWorkspaceToolbar(screen)
	defer w.DrawDialog(screen)
	defer w.drawWorkspaceHistory(screen)

	if active := w.activeEditor(); active != nil {
		active.Draw(view.Frame{Screen: screen, Cursor: w.Events.Cursor, Content: w.ContentBounds(), Toolbar: w.SecondaryToolbar(), DrawSurface: w.drawSurface})
	}
}

func (w *workspace) drawSurface(screen *ebiten.Image, surface ui.Surface, draw func(*ebiten.Image)) {
	if w.canvas == nil || w.canvas.Bounds().Size() != surface.Size {
		if w.canvas != nil {
			w.canvas.Dispose()
		}
		w.canvas = ebiten.NewImage(surface.Size.X, surface.Size.Y)
	}
	w.canvas.Fill(theme.Background)
	defer ui.CursorSurface(surface)()
	draw(w.canvas)
	mapeditor.DrawScaled(screen, w.canvas, surface.Origin, surface.Scale)
}
