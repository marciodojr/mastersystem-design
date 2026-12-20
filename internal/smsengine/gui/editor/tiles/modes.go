package tiles

//go:generate go run ../../../../uigen -all -root ../../../../..

import (
	"image"

	"github.com/marciodojr/mastersystem-design/internal/frontend/interaction"
	"github.com/marciodojr/mastersystem-design/internal/frontend/ui"
	"github.com/marciodojr/mastersystem-design/internal/romkit/tileui"
)

type tileMode uint8

const (
	tileModeEditor tileMode = iota
	tileModeGenerator
	tileModeLibrary
)

type tileModeControl struct {
	Mode, Icon                 tileMode
	Label, Hint                string
	Content, Inspector, Bottom tileComponent
	BottomHeight               int
	Canvas                     ui.CanvasDefinition
}

type tileComponent = tileui.Panel

const noTileComponent tileComponent = ""

func (mode tileMode) scope() tileui.Scope {
	return [...]tileui.Scope{tileModeEditor: tileui.Editor, tileModeGenerator: tileui.Generator, tileModeLibrary: tileui.Library}[mode]
}

func tileModeDefinition(mode tileMode) tileModeControl {
	for _, control := range generatedTileModes {
		if control.Mode == mode {
			return control
		}
	}
	panic("missing generated Tile Editor mode")
}

func (editor *editor) mode() tileMode {
	if editor.setLibrary.open {
		return tileModeLibrary
	}
	if editor.generation.open {
		return tileModeGenerator
	}
	return tileModeEditor
}

func (editor *editor) selectMode(mode tileMode) {
	if editor.mode() == mode {
		return
	}
	editor.setLibrary.open = false
	editor.cancelStroke()
	editor.releaseInput()
	switch mode {
	case tileModeEditor:
		editor.closeGeneration()
	case tileModeGenerator:
		editor.openGeneration()
	case tileModeLibrary:
		editor.openTileSetLibrary()
	}
}

func ImportButton(rail image.Rectangle) image.Rectangle {
	return ui.ToolButtonBounds(rail, len(generatedTileModes))
}

func ReplaceImportPrompt() ui.DialogPrompt { return replaceImportPrompt }

func (editor *editor) clickMode(cursor image.Point, layout editorLayout) bool {
	if editor.importArtwork != nil && cursor.In(ImportButton(layout.rail)) {
		editor.openImport()
		return true
	}
	return editor.SelectRailMode(cursor, layout.rail)
}

func (editor *editor) importArtworkHint() string {
	if editor.canResumeImport != nil && editor.canResumeImport() {
		return tileLabels["resume_import"]
	}
	return ImportHint("tool")
}

func (editor *editor) openImport() {
	if editor.importArtwork != nil {
		editor.cancelStroke()
		editor.releaseInput()
		editor.cursor = image.Pt(-1, -1)
		editor.importArtwork()
	}
}

// SelectRailMode routes clicks on the three persistent Tiles modes.
func (editor *editor) SelectRailMode(cursor image.Point, rail image.Rectangle) bool {
	for index, control := range generatedTileModes {
		if cursor.In(ui.ToolButtonBounds(rail, index)) {
			editor.selectMode(control.Mode)
			return true
		}
	}
	return false
}

type tileControls []struct{ id, label, hint string }

func (items tileControls) index(id string) int {
	for i, b := range items {
		if b.id == id {
			return i
		}
	}
	panic("unregistered tile action: " + id)
}

func (editor *editor) releaseInput() {
	editor.removalCancel = interaction.DismissClick{}
	editor.typing.End()
	editor.setLibrary.nameInput.Blur()
	editor.setLibrary.browse.search.Blur()
	editor.setLibrary.publishBrowser.search.Blur()
	editor.setLibrary.pan = ui.CanvasPan{}
	editor.setLibrary.previewScroll = ui.CanvasScroll{}
	editor.setLibrary.inspector.drag = ui.CanvasScroll{}
	editor.generation.blur()
	editor.generation.stroke.Cancel()
	editor.generation.inspector.menuID = ""
	editor.generation.inspector.drag = ui.CanvasScroll{}
	editor.generation.pan = ui.CanvasPan{}
	editor.setLibrary.review = false
	for i := range editor.docks {
		editor.docks[i].resizing = false
	}
	editor.browser.menu = ""
	editor.browser.sheets.search.Blur()
	editor.browser.sheets.wheelRows = 0
	editor.groups.search.Blur()
	editor.groups.Dragging = false
	editor.canvasPan = ui.CanvasPan{}
	editor.pixelScroll = ui.CanvasScroll{}
	editor.generation.previewScroll = ui.CanvasScroll{}
}
