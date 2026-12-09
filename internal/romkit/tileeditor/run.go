package tileeditor

import (
	"bytes"
	"errors"
	"fmt"
	"os"
	"path/filepath"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/text/v2"
	"github.com/marciodojr/mastersystem-design/internal/romkit/assetlibrary"
	"github.com/marciodojr/mastersystem-design/internal/romkit/tile"
	"golang.org/x/image/font/gofont/goregular"
)

// Run opens the given tile project and starts the desktop editor.
func Run(projectPath, exportDir, previewPath, libraryDir string) error {
	view, err := Open(projectPath, exportDir, previewPath, libraryDir)
	if err != nil {
		return err
	}
	ebiten.SetWindowSize(canvasWidth, canvasHeight)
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
	defaultExport := exportDir == ""
	if defaultExport {
		exportDir = filepath.Dir(projectPath)
	}
	face, err := text.NewGoTextFaceSource(bytes.NewReader(goregular.TTF))
	if err != nil {
		return nil, err
	}
	return &View{&editor{
		project: project, projectPath: projectPath, exportDir: exportDir,
		selectedColor: 1, face: face, previewLayout: layout, showRoom: layout != nil,
		library: assetlibrary.Library{Dir: libraryDir}, defaultExport: defaultExport, terrainDir: filepath.Join(filepath.Dir(projectPath), "terrain"),
	}}, nil
}

type windowGame struct{ *View }

func (game windowGame) Update() error {
	if ebiten.IsWindowBeingClosed() {
		if game.RequestClose() {
			return ebiten.Termination
		}
		return nil
	}
	return game.View.Update()
}
