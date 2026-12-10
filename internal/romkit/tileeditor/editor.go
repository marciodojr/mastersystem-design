package tileeditor

import (
	"fmt"
	"image"
	"path/filepath"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/inpututil"
	"github.com/hajimehoshi/ebiten/v2/text/v2"
	"github.com/marciodojr/mastersystem-design/internal/romkit/assetlibrary"
	"github.com/marciodojr/mastersystem-design/internal/romkit/tile"
)

const (
	canvasWidth  = 980
	canvasHeight = 716
	pixelSize    = 45
	tilesPerPage = 8
)

var (
	gridBounds      = image.Rect(42, 144, 402, 504)
	saveBounds      = image.Rect(568, 28, 686, 67)
	reopenBounds    = image.Rect(696, 28, 814, 67)
	exportBounds    = image.Rect(824, 28, 956, 67)
	previousBounds  = image.Rect(772, 552, 808, 582)
	nextBounds      = image.Rect(816, 552, 852, 582)
	addBounds       = image.Rect(860, 552, 938, 582)
	moveLeftBounds  = image.Rect(536, 552, 644, 582)
	moveRightBounds = image.Rect(652, 552, 764, 582)
)

type editor struct {
	embedded      bool
	notify        func(string, bool)
	cursor        image.Point
	project       tile.Project
	projectPath   string
	exportDir     string
	defaultExport bool
	terrainDir    string
	library       assetlibrary.Library
	generation    terrainPanel
	face          *text.GoTextFaceSource
	previewLayout [][]int
	showRoom      bool
	selectedTile  int
	allowTileSwap func(from, to int) bool
	tileLimit     func() int
	selectedColor byte
	dirty         bool
	confirmReopen bool
	confirmClose  bool
	painting      bool
	lastCell      image.Point
	status        string
	failed        bool
}

func (editor *editor) Layout(_, _ int) (int, int) {
	return canvasWidth, canvasHeight
}

// RequestClose reports whether the view can close. An initial close request
// with unsaved changes prompts the user to save or confirm discarding them.
func (editor *editor) RequestClose() bool {
	if !editor.dirty || editor.confirmClose {
		return true
	}
	editor.confirmClose = true
	editor.report("Unsaved changes. Save, or close again to discard.", false)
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
	if editor.generation.open {
		editor.updateGeneration(cursor)
		return nil
	}
	if ebiten.IsMouseButtonPressed(ebiten.MouseButtonLeft) && cursor.In(gridBounds) {
		cell := cursor.Sub(gridBounds.Min).Div(pixelSize)
		if !editor.painting {
			editor.lastCell = cell
		}
		editor.paint(cell)
		editor.painting = true
	} else {
		editor.painting = false
		if inpututil.IsMouseButtonJustPressed(ebiten.MouseButtonLeft) {
			editor.click(cursor)
		}
	}
	if cursor.In(gridBounds) && inpututil.IsMouseButtonJustPressed(ebiten.MouseButtonRight) {
		cell := cursor.Sub(gridBounds.Min).Div(pixelSize)
		editor.selectedColor = editor.project.Tiles[editor.selectedTile][cell.Y*tile.Side+cell.X]
	}

	if !editor.embedded && (ebiten.IsKeyPressed(ebiten.KeyControl) || ebiten.IsKeyPressed(ebiten.KeyMeta)) {
		switch {
		case inpututil.IsKeyJustPressed(ebiten.KeyS):
			editor.save()
		case inpututil.IsKeyJustPressed(ebiten.KeyO):
			editor.reopen()
		case inpututil.IsKeyJustPressed(ebiten.KeyE):
			editor.export()
		}
	}
	return nil
}

func (editor *editor) click(cursor image.Point) {
	if !cursor.In(reopenBounds) {
		editor.confirmReopen = false
	}
	switch {
	case editor.previewLayout != nil && cursor.In(roomPreviewButton):
		editor.showRoom = true
	case editor.previewLayout != nil && cursor.In(tilePreviewButton):
		editor.showRoom = false
	case editor.clickRoomPreview(cursor):
		return
	case cursor.In(generateBounds):
		editor.openGeneration()
	case cursor.In(saveBounds):
		editor.save()
	case cursor.In(reopenBounds):
		editor.reopen()
	case cursor.In(exportBounds):
		editor.export()
	case cursor.In(previousBounds):
		editor.selectedTile = max(0, editor.selectedTile-1)
	case cursor.In(nextBounds):
		editor.selectedTile = min(len(editor.project.Tiles)-1, editor.selectedTile+1)
	case cursor.In(moveLeftBounds):
		editor.moveTile(editor.selectedTile - 1)
	case cursor.In(moveRightBounds):
		editor.moveTile(editor.selectedTile + 1)
	case cursor.In(addBounds):
		if len(editor.project.Tiles) == tile.MaxTiles {
			editor.report("The project has reached 512 tiles.", true)
			return
		}
		editor.project.Tiles = append(editor.project.Tiles, tile.Tile{})
		editor.selectedTile = len(editor.project.Tiles) - 1
		editor.markDirty()
	default:
		editor.selectOrSetColor(cursor)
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
	tiles[from], tiles[destination] = tiles[destination], tiles[from]
	editor.selectedTile = destination
	editor.markDirty()
	editor.report(fmt.Sprintf("Moved tile %d to position %d", from+1, destination+1), false)
}

func (editor *editor) selectOrSetColor(cursor image.Point) {
	for index := range editor.project.Palette {
		if cursor.In(swatchBounds(index)) {
			editor.selectedColor = byte(index)
			return
		}
	}
	for channel := range 3 {
		for level := range 4 {
			if cursor.In(levelBounds(channel, level)) {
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
	start := editor.pageStart()
	for index := start; index < min(start+tilesPerPage, len(editor.project.Tiles)); index++ {
		if cursor.In(thumbnailBounds(index - start)) {
			editor.selectedTile = index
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
	editor.dirty = true
	editor.confirmReopen = false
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
	editor.confirmReopen = false
	editor.confirmClose = false
	editor.report("Saved "+editor.projectPath, false)
}

func (editor *editor) reopen() {
	if editor.embedded {
		return
	}
	if editor.dirty && !editor.confirmReopen {
		editor.confirmReopen = true
		editor.report("Unsaved changes. Reopen again to discard.", false)
		return
	}
	project, err := tile.Load(editor.projectPath)
	if err != nil {
		editor.report("Reopen failed: "+err.Error(), true)
		return
	}
	editor.project = project
	editor.selectedTile = min(editor.selectedTile, len(project.Tiles)-1)
	editor.dirty = false
	editor.confirmReopen = false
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

func (editor *editor) pageStart() int {
	return editor.selectedTile / tilesPerPage * tilesPerPage
}

func swatchBounds(index int) image.Rectangle {
	return image.Rect(482, 338, 532, 379).Add(image.Pt((index%8)*56, (index/8)*46))
}

func levelBounds(channel, level int) image.Rectangle {
	return image.Rect(514, 451, 536, 475).Add(image.Pt(channel*150+level*27, 0))
}

func thumbnailBounds(index int) image.Rectangle {
	return image.Rect(42, 593, 142, 650).Add(image.Pt(index*112, 0))
}
