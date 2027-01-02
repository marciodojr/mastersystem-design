package tiles

import (
	"image"
	"time"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/text/v2"
	"github.com/marciodojr/mastersystem-design/internal/command"
	"github.com/marciodojr/mastersystem-design/internal/edit"
	"github.com/marciodojr/mastersystem-design/internal/frontend/interaction"
	"github.com/marciodojr/mastersystem-design/internal/frontend/ui"
	"github.com/marciodojr/mastersystem-design/internal/romkit/assetlibrary"
	"github.com/marciodojr/mastersystem-design/internal/romkit/projectassets"
	"github.com/marciodojr/mastersystem-design/internal/romkit/tile"
)

// tileSession holds one view's interaction state across mode switches.
// Generated definitions are shared. Project data and undo history belong to the editor.
type tileSession struct {
	tileSelection bool
	brushSize     int
	art           artwork
	clip          patch
	stroke        stroke
	tool          string
	sheetGuides
	canvasPan     ui.CanvasPan
	pixelOffset   image.Point
	growth        map[tile.SetID]image.Rectangle
	panned        bool
	zoomShift     image.Point
	zoomAnchor    zoomAnchor
	pixelScroll   ui.CanvasScroll
	secondary     byte
	colors        colorPanel
	browser       browserState
	tabs          sheetTabs
	docks         [3]dock
	setLibrary    tileSetLibraryPanel
	generation    generatorPanel
	selectedTile  int
	selectedColor byte
	gesture       edit.Gesture
	zoomStep      int
	lastCell      image.Point
}

type editor struct {
	arrangementImage *ebiten.Image
	arrangement      *tile.Sheet
	resizeRejected   bool
	resizeAtLimit    bool
	resizeDrag       resizeDrag
	openPalette      func(slot, ink int)
	palettes         *projectassets.Palettes
	importArtwork    func()
	canResumeImport  func() bool
	recordSearch     func(func(bool))
	recordDraft      func(func(bool))
	typing           interaction.TextRun
	groups           groupBrowser
	sheet            *sheetView
	Events           interaction.Input
	tileSession
	module        *Module
	panels        map[tileComponent]tilePanel
	state         viewState
	commands      command.Registry[*editorLayout]
	editRevision  uint64
	changes       *projectassets.TileChanges
	size          image.Point
	setName       *setNameEdit
	removal       *tileRemoval
	removalCancel interaction.DismissClick
	notify        func(string, bool)
	cursor        image.Point
	project       tile.Project
	tileSets      assetlibrary.Library
	face          *text.GoTextFaceSource

	remapTiles    func(projectassets.Removal) error
	dirty         bool
	confirmDialog ui.ConfirmDialog
	status        string
	failed        bool
}

func (editor *editor) Layout(width, height int) (int, int) {
	editor.size = image.Pt(max(minWidth, width), max(minHeight, height))
	return editor.size.X, editor.size.Y
}

// HasProjectEdits excludes uncommitted text drafts from Save eligibility.
func (e *editor) HasProjectEdits() bool { return e.dirty }

// HasUnsavedChanges reports whether replacing the view could discard edits.
func (editor *editor) HasUnsavedChanges() bool {
	return editor.dirty || len(editor.generation.draft) > 0 || editor.setName != nil || (editor.sheet != nil && editor.sheet.pendingPrefix != nil)
}

// UpdateAt routes pointer coordinates relative to the editor surface.
func (editor *editor) UpdateAt(x, y int) error {
	if editor.state != active || editor.changes.Delivering() {
		return nil
	}
	editor.Events = editor.removalCancel.Filter(time.Now(), editor.Events)
	cursor := image.Pt(x, y)
	editor.cursor = cursor
	if editor.arrangement != nil {
		editor.arrangeInput()
		return nil
	}
	if editor.confirmDialog.Open {
		var action ui.DialogAction
		if editor.sheet != nil && editor.sheet.palettePreview != nil {
			action = editor.paletteDialog(editor.layout()).Action(editor.Events, cursor, editor.Events.Left.Clicked)
			if action != ui.DialogPending {
				editor.confirmDialog.Open = false
			}
		} else {
			action = editor.confirmDialog.Update(editor.Events, editor.size, cursor, editor.Events.Left.Clicked)
		}
		if d := editor.sheet; d != nil && d.pending != nil {
			if action == ui.DialogConfirm {
				if d.pendingStatus != "" {
					editor.commitSheetWithStatus(*d.pending, d.pendingStatus)
				} else {
					editor.commitSheet(*d.pending)
				}
			} else if action == ui.DialogCancel {
				editor.cancelSheetPreview()
			}
			return nil
		}
		switch action {
		case ui.DialogCancel:
			if editor.removal != nil && editor.Events.Left.Clicked && cursor.In(editor.confirmDialog.Dialog.Cancel) {
				editor.removalCancel.Start(time.Now(), editor.Events.Cursor)
			}
			editor.CancelRemoval()
		case ui.DialogConfirm:
			if editor.removal != nil {
				editor.confirmRemovalAccepted()
			}
		}
		return nil
	}
	if editor.setName != nil {
		editor.updateSetName()
		return nil
	}
	if editor.removal != nil {
		return nil
	}
	layout := editor.layout()
	clicked := editor.Events.Left.Clicked
	if editor.generation.open && (editor.generation.stroke.Active() || editor.generation.inspector.menuID != "") {
		editor.updateGeneration(layout, clicked)
		return nil
	}
	if editor.colors.choices.open {
		editor.updateChoices(clicked)
		return nil
	}
	if editor.gesture.Active() {
		cancel := editor.Events.Pressed("cancel")
		if editor.stroke.rangeSelection {
			cancel = editor.Events.CancelGesture("tile.range_selection")
		} else if editor.selecting() {
			cancel = editor.Events.CancelGesture("tile.toggle_selection")
		}
		if cancel {
			editor.cancelStroke()
			if editor.tool == "pencil" {
				editor.report(tileLabels["stroke_cancelled"], false)
			}
			return nil
		}
		held := editor.Events.Left.Down
		if editor.stroke.right {
			held = editor.Events.Right.Down
		}
		if held && editor.actionShortcut(layout, editor.Events.Pressed) {
			return nil
		}
		p, inside := layout.cell(cursor)
		drag := inside && (editor.region().occupied(p) || editor.canGrow()) && p != editor.lastCell && editor.module.tools[editor.tool].Drag
		// The release frame may be the first sample at the final cell.
		if !held && drag {
			editor.dragStroke(p)
		}
		editor.gesture.Route(editor.state == active, held, p, drag)
		return nil
	}
	if editor.docks[editor.mode()].resizing {
		editor.dockInput(layout, false)
		return nil
	}
	if editor.mode() == tileModeEditor && editor.browser.menu == "" && editor.groupInput(layout, clicked) {
		return nil
	}
	if editor.mode() == tileModeEditor && editor.browserInput(layout, clicked) {
		return nil
	}
	if clicked && editor.generation.typing && !cursor.In(layout.inspector) {
		editor.generation.blur()
	}
	if clicked && editor.clickMode(cursor, layout) {
		return nil
	}
	if editor.toolbarInput(layout, clicked) || editor.dockInput(layout, clicked) {
		return nil
	}
	editor.panels[layout.modeDefinition.Inspector].update(layout, clicked)
	return nil
}

func (editor *editor) markDirty() {
	if editor.palettes != nil {
		editor.palettes.BindSets(&editor.project)
	}
	editor.setModified(true)
}

func (editor *editor) setModified(dirty bool) {
	editor.dirty = dirty
	editor.confirmDialog.Open = false
	editor.advanceRevision()
}

func (e *editor) advanceRevision() {
	e.typing.End()
	e.editRevision++
	if !e.gesture.Active() {
		e.changes.Commit(e.project, e.editRevision)
	}
}

func (editor *editor) confirmRemovalAccepted() {
	removal := editor.removal
	editor.removal = nil
	editor.confirmDialog.Open = false
	if len(removal.slots) == 0 {
		if err := editor.project.RemoveStoredSet(editor.activeSet().ID); err != nil {
			editor.report(err.Error(), true)
			return
		}
		editor.resetArt()
		editor.chooseSet(editor.project.Catalog.Sets[0].ID)
		editor.markDirty()
	} else if err := editor.removeTiles(removal.slots); err != nil {
		editor.report(err.Error(), true)
		return
	}
	editor.report("Removed "+removal.label+".", false)
}

func (editor *editor) report(message string, failed bool) {
	editor.status = message
	editor.failed = failed
	if editor.notify != nil && message != "" {
		editor.notify(message, failed)
	}
}
