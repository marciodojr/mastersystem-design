package tileeditor

import (
	"errors"
	"fmt"
	"image"
	"os"
	"path/filepath"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/marciodojr/mastersystem-design/internal/frontend/ui"
	"github.com/marciodojr/mastersystem-design/internal/romkit/assetlibrary"
	"github.com/marciodojr/mastersystem-design/internal/romkit/tile"
)

// Run opens the given tile project and starts the desktop editor.
func Run(projectPath, exportDir, previewPath, libraryDir string) error {
	view, err := Open(projectPath, exportDir, previewPath, libraryDir)
	if err != nil {
		return err
	}
	ebiten.SetWindowSize(canvasWidth, canvasHeight)
	ebiten.SetWindowSizeLimits(minWidth, minHeight, -1, -1)
	ebiten.SetWindowResizingMode(ebiten.WindowResizingModeEnabled)
	ebiten.SetWindowTitle("SMS Tile Editor")
	ebiten.SetWindowClosingHandled(true)
	return ebiten.RunGame(windowGame{view})
}

// View is a tile editor that can use a host application's Ebitengine loop.
type View struct{ *editor }

// Open loads a tile editor view without opening a window.
func Open(projectPath, exportDir, previewPath, libraryDir string) (*View, error) {
	if previewPath == "" {
		path := projectPath + ".layout.json"
		if _, err := os.Stat(path); !errors.Is(err, os.ErrNotExist) {
			previewPath = path
		}
	}
	layout, err := loadPreviewLayout(previewPath)
	if err != nil {
		return nil, fmt.Errorf("open preview layout: %w", err)
	}
	project, err := tile.Load(projectPath)
	if errors.Is(err, os.ErrNotExist) {
		project = tile.NewProject()
	} else if err != nil {
		return nil, fmt.Errorf("open tile project: %w", err)
	}
	project.EnsureCatalog()
	if libraryDir == "" {
		libraryDir = assetlibrary.DefaultDir
	}
	defaultExport := exportDir == ""
	if defaultExport {
		exportDir = filepath.Dir(projectPath)
	}
	face, err := ui.DefaultFont()
	if err != nil {
		return nil, err
	}
	return newTileView(&editor{
		project: project, projectPath: projectPath, exportDir: exportDir,
		selectedColor: 1, face: face, previewLayout: layout, showRoom: layout != nil,
		tileSets: assetlibrary.Library{Dir: libraryDir}, defaultExport: defaultExport, terrainDir: filepath.Join(filepath.Dir(projectPath), "terrain"),
	}), nil
}

// NewEmbedded opens editable workspace tiles without a separate project file.
func NewEmbedded(project tile.Project, layout [][]int, sharedDir string, report func(string, bool)) (*View, error) {
	if _, _, err := project.Encode(); err != nil {
		return nil, err
	}
	if len(layout) > 0 {
		if _, err := validatePreviewLayout(layout); err != nil {
			return nil, err
		}
	}
	face, err := ui.DefaultFont()
	if err != nil {
		return nil, err
	}
	project.EnsureCatalog()
	return newTileView(&editor{project: project, selectedColor: 1, face: face, tileSets: assetlibrary.Library{Dir: sharedDir}, embedded: true, notify: report, previewLayout: layout, showRoom: len(layout) > 0}), nil
}

func newTileView(editor *editor) *View {
	editor.tool = "pencil"
	editor.browser.reveal = true
	editor.browser.zoom = 5
	if generatedDefaultTileMode != tileModeEditor {
		editor.selectMode(generatedDefaultTileMode)
	}
	return &View{editor}
}

// Snapshot returns the current editable data for workspace Save.
func (view *View) Snapshot() (tile.Project, [][]int) { return view.project, view.previewLayout }

// SetTileChangeHandlers coordinates edits with an embedded workspace.
func (view *View) SetTileChangeHandlers(swap func(int, int) bool, limit func() int, remap func(tile.SlotRemap, int) error) {
	view.allowTileSwap = swap
	view.tileLimit = limit
	view.remapTiles = remap
}

// SelectedTile returns the tile selected in the editor.
func (view *View) SelectedTile() int { return view.selectedTile }

// MarkSaved clears pending edits after the workspace has saved.
func (view *View) HasUnsavedChanges() bool { return view.dirty || view.setName != nil }

func (view *View) MarkSaved() {
	view.dirty, view.confirmClose = false, false
}

type windowGame struct{ *View }

func (game windowGame) Update() error {
	if ebiten.IsWindowBeingClosed() {
		if game.RequestClose() {
			return ebiten.Termination
		}
	}
	if err := game.View.Update(); err != nil {
		return err
	}
	if game.confirmClose {
		return ebiten.Termination
	}
	return nil
}

// HistoryButton returns a workspace-local Undo or Redo button bound.
func (view *View) HistoryButton(index int) image.Rectangle {
	toolbar, _ := view.editorToolbar(view.editor.size)
	slot := historyIndex(index == 1)
	var bounds image.Rectangle
	view.visitTools(toolbar, false, func(i int, r image.Rectangle, _ bool) {
		if i == slot {
			bounds = r
		}
	})
	return bounds
}

func historyIndex(redo bool) int {
	if redo {
		return historyOps.index("redo")
	}
	return historyOps.index("undo")
}

func (view *View) HistoryLabel(redo bool) string {
	return historyOps[historyIndex(redo)].label
}
