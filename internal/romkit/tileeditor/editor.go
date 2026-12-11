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
	zoomDragging  bool
	lastCell      image.Point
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

// RequestClose reports whether the view can close. An initial close request
// with unsaved changes prompts the user to save or confirm discarding them.
func (editor *editor) RequestClose() bool {
	if !editor.dirty || editor.confirmClose {
		return true
	}
	editor.confirmClose = true
	editor.closeDialog = true
	editor.confirmDialog.Request("Unsaved tile changes", "Close and discard unsaved tile edits?", "Discard")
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
	if clicked && editor.clickMode(cursor, layout) {
		editor.painting, editor.zoomDragging = false, false
		return nil
	}
	if editor.projectInput(cursor, layout, clicked) {
		return nil
	}
	if editor.setLibrary.open {
		editor.updateTileSetLibrary(layout)
		return nil
	}
	if editor.generation.open {
		editor.updateGeneration(cursor, layout)
		return nil
	}
	if inpututil.IsKeyJustPressed(ebiten.KeyEscape) {
		editor.tileFilter.Open = false
	}
	if clicked && editor.tileFilter.Captures(cursor, layout.toolbar) {
		if editor.tileFilter.Click(cursor, layout.toolbar, editor.project) {
			editor.selectFilteredTile()
		}
		editor.painting = false
		return nil
	}
	if editor.tileFilter.Open {
		_, wheel := ebiten.Wheel()
		editor.tileFilter.Scroll(layout.toolbar, cursor, editor.project, wheel)
		return nil
	}
	pressed := ebiten.IsMouseButtonPressed(ebiten.MouseButtonLeft)
	if !pressed || clicked {
		editor.zoomDragging = false
	}
	slider := layout.toolbar.ZoomSlider()
	if clicked && cursor.In(slider.Bounds) {
		editor.zoomDragging = true
	}
	if editor.zoomDragging {
		if editor.showRoom && len(editor.previewLayout) > 0 {
			editor.roomZoom = slider.StepAt(cursor.X) + 1
		} else {
			editor.zoomStep = slider.StepAt(cursor.X) + 1
		}
		editor.painting = false
		return nil
	}
	if editor.showRoom && len(editor.previewLayout) > 0 &&
		updateRoomScroll(layout.roomPreview(), editor.previewLayout, &editor.roomZoom, &editor.previewOffset, &editor.roomScroll, cursor, clicked, pressed) {
		return nil
	}
	if !editor.showRoom && pressed && (clicked || editor.painting) && cursor.In(layout.grid) {
		cell := cursor.Sub(layout.grid.Min).Div(layout.pixelSize)
		if !editor.painting {
			editor.lastCell = cell
		}
		editor.paint(cell)
		editor.painting = true
	} else {
		editor.painting = false
		if clicked {
			editor.click(cursor, layout)
		}
	}
	if !editor.showRoom && cursor.In(layout.grid) && inpututil.IsMouseButtonJustPressed(ebiten.MouseButtonRight) {
		cell := cursor.Sub(layout.grid.Min).Div(layout.pixelSize)
		editor.selectedColor = editor.project.Tiles[editor.selectedTile][cell.Y*tile.Side+cell.X]
	}
	_, wheelY := ebiten.Wheel()
	if !editor.showRoom && cursor.In(layout.canvas) && !pressed {
		_, _, zoom := ui.CanvasWheel()
		if zoom != 0 {
			editor.zoomStep = ui.ZoomByWheel(editor.selectedZoomStep()+1, zoom)
		}
	} else if cursor.In(layout.browser) && wheelY != 0 {
		editor.navigateTiles(-int(wheelY)*layout.thumbnailCount(), false)
	}

	return nil
}

func (editor *editor) projectInput(cursor image.Point, layout editorLayout, clicked bool) bool {
	if editor.embedded {
		return false
	}
	modifier := ebiten.IsKeyPressed(ebiten.KeyControl) || ebiten.IsKeyPressed(ebiten.KeyMeta)
	switch {
	case clicked && cursor.In(layout.projectAction(0)) || modifier && inpututil.IsKeyJustPressed(ebiten.KeyS):
		editor.save()
	case clicked && cursor.In(layout.projectAction(1)) || modifier && inpututil.IsKeyJustPressed(ebiten.KeyO):
		editor.requestReopen()
	case clicked && cursor.In(layout.projectAction(2)) || modifier && inpututil.IsKeyJustPressed(ebiten.KeyE):
		editor.export()
	default:
		if clicked {
		}
		return false
	}
	return true
}

func (editor *editor) click(cursor image.Point, layout editorLayout) {
	switch {
	case editor.previewLayout != nil && cursor.In(layout.viewButton(1)):
		editor.showRoom = true
	case editor.previewLayout != nil && cursor.In(layout.viewButton(0)):
		editor.showRoom = false
	case editor.clickRoomPreview(cursor):
		return
	case cursor.In(layout.toolbar.GridButton()):
		editor.gridHidden = !editor.gridHidden
	case cursor.In(layout.setAction(0)):
		editor.setName = &setNameEdit{}
		editor.report("Enter a name for the new tile set.", false)
	case cursor.In(layout.setAction(1)):
		set := editor.project.SetForSlot(editor.selectedTile)
		editor.setName = &setNameEdit{id: set.ID, name: set.Name}
		editor.report("Edit the tile set name, then press Enter.", false)
	case cursor.In(layout.setAction(2)):
		set := editor.project.SetForSlot(editor.selectedTile)
		editor.setName = &setNameEdit{copyFrom: set.ID, name: set.Name + " Copy"}
		editor.report("Name the duplicate, then press Enter.", false)
	case cursor.In(layout.setAction(3)):
		editor.confirmRemoval(true)
	case cursor.In(layout.tileAction(5)):
		editor.confirmRemoval(false)
	case cursor.In(layout.tileAction(2)):
		editor.navigateTiles(-1, false)
	case cursor.In(layout.tileAction(3)):
		editor.navigateTiles(1, false)
	case cursor.In(layout.tileAction(0)):
		editor.navigateTiles(-1, true)
	case cursor.In(layout.tileAction(1)):
		editor.navigateTiles(1, true)
	case cursor.In(layout.tileAction(4)):
		if len(editor.project.Tiles) == tile.MaxTiles {
			editor.report("The project has reached 512 tiles.", true)
			return
		}
		set := editor.project.SetForSlot(editor.selectedTile)
		if err := editor.project.AddTiles(set.ID, []tile.Tile{{}}); err != nil {
			editor.report(err.Error(), true)
			return
		}
		editor.selectedTile = len(editor.project.Tiles) - 1
		editor.markDirty()
	default:
		editor.selectOrSetColor(cursor, layout)
	}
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
	editor.markDirty()
	editor.report(fmt.Sprintf("Moved tile %d to position %d", from+1, destination+1), false)
}

func (editor *editor) selectOrSetColor(cursor image.Point, layout editorLayout) {
	for index := range editor.project.Palette {
		if cursor.In(layout.swatch(index)) {
			editor.selectedColor = byte(index)
			return
		}
	}
	for channel := range 3 {
		for level := range 4 {
			if cursor.In(layout.level(channel, level)) {
				shift := channel * 2
				previous := editor.project.Palette[editor.selectedColor]
				value := previous&^(3<<shift) | byte(level<<shift)
				if previous != value {
					editor.project.Palette[editor.selectedColor] = value
					editor.markDirty()
				}
				return
			}
		}
	}
	slots := editor.browserSlots()
	start := editor.pageStart(layout, slots)
	for index, slot := range slots[start:min(start+layout.thumbnailCount(), len(slots))] {
		if cursor.In(layout.thumbnail(index)) {
			editor.selectedTile = slot
			return
		}
	}
}

func (editor *editor) paint(cell image.Point) {
	delta := cell.Sub(editor.lastCell)
	steps := max(1, delta.X, -delta.X, delta.Y, -delta.Y)
	pixels := &editor.project.Tiles[editor.selectedTile]
	for step := 0; step <= steps; step++ {
		x := editor.lastCell.X + delta.X*step/steps
		y := editor.lastCell.Y + delta.Y*step/steps
		index := y*tile.Side + x
		if pixels[index] != editor.selectedColor {
			pixels[index] = editor.selectedColor
			editor.markDirty()
		}
	}
	editor.lastCell = cell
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
		editor.confirmDialog.Request("Unsaved tile changes", "Reopen and discard unsaved tile edits?", "Discard")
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
	editor.tileFilter = TileSetFilter{}
	editor.selectedTile = min(editor.selectedTile, len(project.Tiles)-1)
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

func (editor *editor) pageStart(layout editorLayout, slots []int) int {
	count := layout.thumbnailCount()
	return max(0, slices.Index(slots, editor.selectedTile)) / count * count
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

func (editor *editor) selectedZoomStep() int {
	if editor.zoomStep == 0 {
		return ui.ZoomSteps - 1
	}
	return editor.zoomStep - 1
}
