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
	// Give Update a chance to cancel a live gesture before the window sleeps.
	// Otherwise a release in another window can commit the preview on return.
	gesture := (w.Tab == shell.SpritesTab || w.Tab == shell.EntitiesTab) && (w.actors.HitDrag != nil || w.actors.Dragging || w.actorNavigating(w.actorView().Kind) || w.actors.GraphicPicker.Open || w.actors.Field != "")
	playback := w.Tab == shell.PlayTab && w.play != nil && w.Dialog == shell.NoDialog && ebiten.IsFocused()
	ebiten.SetRunnableOnUnfocused(gesture || playback)
	defer ui.TrackCursor(w.Events.Cursor)()
	defer theme.DrawHint(screen, w.Face.Source, w.SecondaryToolbar())
	screen.Fill(theme.Background)
	if w.folderBrowser != nil {
		w.drawBrowser(screen, w.folderBrowser)
		return
	}
	if w.hub != nil {
		w.drawHub(screen)
		return
	}
	if w.help.open {
		defer w.drawHelp(screen)
	}
	w.StatusInset = 0
	if w.desktop != nil && !w.importVisible() {
		w.StatusInset = w.desktopInset()
		defer w.drawDesktopActions(screen)
	}
	if w.helpAvailable() {
		w.StatusInset += helpButtonWidth
		defer w.drawHelpButton(screen)
	}
	generatorDraft := w.tiles != nil && len(w.tiles.GeneratorDraft()) > 0
	if w.importVisible() {
		if w.importer.folder == "" {
			w.DrawShell(screen, w.statusBar(), w.saveHint())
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
		w.DrawDialog(screen, generatorDraft)
		return
	}
	w.DrawShell(screen, w.statusBar(), w.saveHint())
	w.DrawWorkspaceToolbar(screen)
	defer w.DrawDialog(screen, generatorDraft)
	if w.entitySave.Open {
		defer theme.DrawConfirmDialog(screen, w.Face.Source, w.entitySave)
	}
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
