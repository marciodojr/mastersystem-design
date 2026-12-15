package tiles

import (
	"fmt"
	"image"
	"slices"

	editorview "github.com/marciodojr/mastersystem-design/internal/smsengine/gui/editor/view"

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
	art                   artwork
	clip                  patch
	stroke                stroke
	tool                  string
	overflow, edgesHidden bool
	canvasPan             ui.CanvasPan
	pixelOffset           image.Point
	zoomShift             image.Point
	pixelScroll           ui.CanvasScroll
	secondary             byte
	colors                colorPanel
	browser               browserState
	docks                 [3]dock
	setLibrary            tileSetLibraryPanel
	generation            terrainPanel
	previewOffset         image.Point
	showRoom              bool
	selectedTile          int
	tileFilter            editorview.TileSetFilter
	selectedColor         byte
	gesture               edit.Gesture
	gridHidden            bool
	zoomStep              int
	roomZoom              int
	roomScroll            ui.CanvasScroll
	lastCell              image.Point
}

type editor struct {
	arrangementImage *ebiten.Image
	arrangement      *tile.Sheet
	sizing           bool
	sheetName        string
	placeSheet       func(tile.SetID, image.Rectangle, map[image.Point]bool)
	importArtwork    func()
	sheet            *sheetView
	checkSheet       func(tile.Project) (string, error)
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
	notify        func(string, bool)
	cursor        image.Point
	project       tile.Project
	tileSets      assetlibrary.Library
	face          *text.GoTextFaceSource
	previewLayout [][]int
	browserBuffer [tile.MaxTiles]int
	allowTileSwap func(from, to int) bool
	tileLimit     func() int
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

// HasUnsavedChanges reports whether replacing the view could discard edits.
func (editor *editor) HasUnsavedChanges() bool {
	return editor.dirty || editor.setName != nil
}

// UpdateAt routes pointer coordinates relative to the editor surface.
func (editor *editor) UpdateAt(x, y int) error {
	if editor.state != active || editor.changes.Delivering() {
		return nil
	}
	cursor := image.Pt(x, y)
	editor.cursor = cursor
	if editor.arrangement != nil {
		editor.arrangeInput()
		return nil
	}
	if editor.confirmDialog.Open {
		action := editor.confirmDialog.Update(editor.Events, editor.size, cursor, editor.Events.Left.Clicked)
		if d := editor.sheet; d != nil && d.pending != nil {
			if action == ui.DialogConfirm {
				editor.commitSheet(*d.pending)
			} else if action == ui.DialogCancel {
				editor.reloadSheet()
			}
			return nil
		}
		switch action {
		case ui.DialogCancel:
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
	if editor.colors.previews.open {
		editor.previewInput(clicked)
		return nil
	}
	if editor.gesture.Active() {
		if editor.Events.Pressed("cancel") {
			editor.cancelStroke()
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
		editor.gesture.Route(editor.state == active, held, p, inside && (editor.region().occupied(p) || editor.canGrow()) && p != editor.lastCell && editor.module.tools[editor.tool].Drag)
		return nil
	}
	if editor.docks[editor.mode()].resizing {
		editor.dockInput(layout, false)
		return nil
	}
	if editor.mode() == tileModeEditor && editor.browserInput(layout, clicked) {
		return nil
	}
	if editor.overflow {
		editor.toolbarInput(layout, clicked)
		return nil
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

func (editor *editor) moveTile(destination int) {
	tiles := editor.project.Tiles
	if destination < 0 || destination >= len(tiles) {
		return
	}
	from := editor.selectedTile
	if editor.allowTileSwap != nil && !editor.allowTileSwap(from, destination) {
		editor.report("A room tile must stay within the first 448 patterns.", true)
		return
	}
	editor.project.SwapTiles(from, destination)
	for _, row := range editor.previewLayout {
		for column, slot := range row {
			switch slot {
			case from:
				row[column] = destination
			case destination:
				row[column] = from
			}
		}
	}
	editor.selectedTile = destination
	editor.resetArt()
	editor.markDirty()
	editor.report(fmt.Sprintf("Moved tile %d to position %d", from+1, destination+1), false)
}

func (editor *editor) markDirty() { editor.setModified(true) }

func (editor *editor) setModified(dirty bool) {
	editor.dirty = dirty
	editor.confirmDialog.Open = false
	editor.advanceRevision()
}

func (e *editor) advanceRevision() {
	e.editRevision++
	if !e.gesture.Active() {
		e.changes.Commit(e.project, e.editRevision)
	}
}

func (editor *editor) confirmRemovalAccepted() {
	removal := editor.removal
	editor.removal = nil
	editor.confirmDialog.Open = false
	if removal.set && len(removal.slots) == 0 {
		if err := editor.project.RemoveStoredSet(editor.activeSet().ID); err != nil {
			editor.report(err.Error(), true)
			return
		}
		editor.resetArt()
		editor.tileFilter.Set = 0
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

func (editor *editor) browserSlots() []int {
	return editor.project.AppendSetSlots(editor.browserBuffer[:0], editor.tileFilter.Set, tile.MaxTiles)
}

func (editor *editor) selectFilteredTile() {
	slots := editor.browserSlots()
	if len(slots) == 0 {
		editor.tileFilter.Set = 0
		return
	}
	if !slices.Contains(slots, editor.selectedTile) {
		editor.selectedTile = slots[0]
	}
}

func (editor *editor) navigateTiles(delta int, move bool) {
	slots := editor.browserSlots()
	index := slices.Index(slots, editor.selectedTile)
	next := index + delta
	if move {
		if index >= 0 && next >= 0 && next < len(slots) {
			editor.moveTile(slots[next])
		}
	} else if len(slots) > 0 {
		editor.selectedTile = slots[min(max(0, next), len(slots)-1)]
	}
}
