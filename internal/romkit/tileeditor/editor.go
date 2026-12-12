package tileeditor

import (
	"fmt"
	"image"
	"path/filepath"
	"slices"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/inpututil"
	"github.com/hajimehoshi/ebiten/v2/text/v2"
	"github.com/marciodojr/mastersystem-design/internal/frontend/ui"
	"github.com/marciodojr/mastersystem-design/internal/romkit/assetlibrary"
	"github.com/marciodojr/mastersystem-design/internal/romkit/tile"
)

type editor struct {
	art                   artwork
	clip                  patch
	stroke                stroke
	history               localHistory
	tool, tip             string
	overflow, edgesHidden bool
	canvasPan             ui.CanvasPan
	pixelOffset           image.Point
	zoomShift             image.Point
	pixelScroll           ui.CanvasScroll
	secondary             byte
	colors                colorPanel
	browser               browserState
	docks                 [3]dock

	editRevision  uint64
	embedded      bool
	size          image.Point
	setName       *setNameEdit
	removal       *tileRemoval
	notify        func(string, bool)
	cursor        image.Point
	project       tile.Project
	projectPath   string
	exportDir     string
	defaultExport bool
	terrainDir    string
	tileSets      assetlibrary.Library
	setLibrary    tileSetLibraryPanel
	generation    terrainPanel
	face          *text.GoTextFaceSource
	previewLayout [][]int
	previewOffset image.Point
	showRoom      bool
	selectedTile  int
	tileFilter    TileSetFilter
	browserBuffer [tile.MaxTiles]int
	allowTileSwap func(from, to int) bool
	tileLimit     func() int
	remapTiles    func(tile.SlotRemap, int) error
	selectedColor byte
	dirty         bool
	confirmClose  bool
	confirmDialog ui.ConfirmDialog
	closeDialog   bool
	painting      bool
	gridHidden    bool
	zoomStep      int
	roomZoom      int
	roomScroll    ui.CanvasScroll
	lastCell      image.Point
	status        string
	failed        bool
}

func (editor *editor) Layout(width, height int) (int, int) {
	editor.size = image.Pt(max(minWidth, width), max(minHeight, height))
	if editor.embedded {
		editor.size.Y = max(520, height)
	}
	return editor.size.X, editor.size.Y
}

// HasUnsavedChanges reports whether replacing the view could discard edits.
func (editor *editor) HasUnsavedChanges() bool {
	return editor.dirty || editor.setName != nil
}

// RequestClose reports whether the view can close. An initial close request
// with unsaved changes prompts the user to save or confirm discarding them.
func (editor *editor) RequestClose() bool {
	if !editor.HasUnsavedChanges() || editor.confirmClose {
		return true
	}
	if !editor.closeDialog {
		editor.removal = nil
		editor.confirmDialog.Open = false
		editor.closeDialog = true
		editor.confirmDialog.Show(closePrompt)
	}
	return false
}

func (editor *editor) Update() error {
	x, y := ebiten.CursorPosition()
	return editor.UpdateAt(x, y)
}

// UpdateAt routes pointer coordinates relative to the editor surface.
func (editor *editor) UpdateAt(x, y int) error {
	cursor := image.Pt(x, y)
	editor.cursor = cursor
	if !editor.embedded {
		editor.beginHistory()
		defer editor.finishHistory()
	}
	if editor.confirmDialog.Open {
		action := editor.confirmDialog.Update(editor.size, cursor, inpututil.IsMouseButtonJustPressed(ebiten.MouseButtonLeft))
		if action == ui.DialogCancel {
			if editor.removal != nil {
				editor.CancelRemoval()
			} else if !editor.closeDialog {
				editor.confirmDialog.Open = false
			}
			editor.confirmClose, editor.closeDialog = false, false
		}
		if action == ui.DialogConfirm {
			if editor.closeDialog {
				editor.confirmClose, editor.closeDialog = true, false
			} else if editor.removal != nil {
				editor.confirmRemovalAccepted()
			} else {
				editor.reopen()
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
	clicked := inpututil.IsMouseButtonJustPressed(ebiten.MouseButtonLeft)
	if editor.painting {
		if inpututil.IsKeyJustPressed(ebiten.KeyEscape) {
			editor.cancelStroke()
			return nil
		}
		held := ebiten.IsMouseButtonPressed(ebiten.MouseButtonLeft)
		if editor.stroke.right {
			held = ebiten.IsMouseButtonPressed(ebiten.MouseButtonRight)
		}
		if !held {
			editor.painting = false
			return nil
		}
		if p, ok := layout.cell(cursor); ok && p != editor.lastCell && editor.tool != "fill" {
			editor.dragStroke(p)
		}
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
	if editor.projectInput(cursor, layout, clicked) {
		return nil
	}
	if editor.toolbarInput(layout, clicked) || editor.dockInput(layout, clicked) {
		return nil
	}
	switch layout.modeDefinition.Inspector {
	case tilesetLibrary:
		editor.updateTileSetLibrary(layout)
	case generationControls:
		editor.updateGeneration(cursor, layout)
	default:
		editor.pixelInput(layout, clicked)
	}
	return nil
}

func (editor *editor) projectInput(cursor image.Point, layout editorLayout, clicked bool) bool {
	if editor.embedded || (!clicked && editor.HasTextFocus()) {
		return false
	}
	modifier := ebiten.IsKeyPressed(ebiten.KeyControl) || ebiten.IsKeyPressed(ebiten.KeyMeta)
	switch {
	case clicked && cursor.In(layout.projectAction("save")) || modifier && inpututil.IsKeyJustPressed(ebiten.KeyS):
		editor.save()
	case clicked && cursor.In(layout.projectAction("reopen")) || modifier && inpututil.IsKeyJustPressed(ebiten.KeyO):
		editor.requestReopen()
	case clicked && cursor.In(layout.projectAction("export")) || modifier && inpututil.IsKeyJustPressed(ebiten.KeyE):
		editor.export()
	default:
		return false
	}
	return true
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

func (editor *editor) markDirty() {
	editor.editRevision++
	editor.dirty = true
	editor.confirmDialog.Open = false
	editor.closeDialog = false
	editor.confirmClose = false
}

func (editor *editor) save() {
	if editor.embedded {
		return
	}
	if err := editor.project.Save(editor.projectPath); err != nil {
		editor.report("Save failed: "+err.Error(), true)
		return
	}
	editor.dirty = false
	editor.confirmDialog.Open = false
	editor.confirmClose = false
	editor.report("Saved "+editor.projectPath, false)
}

func (editor *editor) requestReopen() {
	if editor.dirty {
		editor.closeDialog = false
		editor.confirmDialog.Show(reopenPrompt)
		return
	}
	editor.reopen()
}

func (editor *editor) confirmRemovalAccepted() {
	removal := editor.removal
	editor.removal = nil
	editor.confirmDialog.Open = false
	if err := editor.removeTiles(removal.slots); err != nil {
		editor.report(err.Error(), true)
		return
	}
	editor.report("Removed "+removal.label+".", false)
}

func (editor *editor) reopen() {
	if editor.embedded {
		return
	}

	project, err := tile.Load(editor.projectPath)
	if err != nil {
		editor.report("Reopen failed: "+err.Error(), true)
		return
	}
	project.EnsureCatalog()
	editor.project = project
	editor.resetArt()
	editor.history = localHistory{}
	editor.tileFilter = TileSetFilter{}
	editor.selectedTile = min(editor.selectedTile, len(project.Tiles)-1)
	if editor.setLibrary.open && editor.setLibrary.publish {
		editor.refreshLocalTileSet()
	}
	editor.dirty = false
	editor.confirmDialog.Open = false
	editor.confirmClose = false
	editor.report("Reopened "+editor.projectPath, false)
}

func (editor *editor) export() {
	if editor.embedded {
		return
	}
	path, err := editor.project.Export(editor.exportDir)
	if err != nil {
		editor.report("Export failed: "+err.Error(), true)
		return
	}
	fmt.Println(path)
	editor.report("Exported "+filepath.Base(path), false)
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
