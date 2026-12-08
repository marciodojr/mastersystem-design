package tileeditor

import (
	"bytes"
	"errors"
	"fmt"
	"os"
	"path/filepath"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/text/v2"
	"github.com/marciodojr/mastersystem-design/internal/romkit/tile"
	"golang.org/x/image/font/gofont/goregular"
)

// Run opens the given tile project and starts the desktop editor.
func Run(projectPath, exportDir string) error {
	project, err := tile.Load(projectPath)
	if errors.Is(err, os.ErrNotExist) {
		project = tile.NewProject()
	} else if err != nil {
		return fmt.Errorf("open tile project: %w", err)
	}
	if exportDir == "" {
		exportDir = filepath.Dir(projectPath)
	}
	face, err := text.NewGoTextFaceSource(bytes.NewReader(goregular.TTF))
	if err != nil {
		return err
	}
	editor := &editor{
		project: project, projectPath: projectPath, exportDir: exportDir,
		selectedColor: 1, face: face,
	}
	ebiten.SetWindowSize(canvasWidth, canvasHeight)
	ebiten.SetWindowTitle("SMS Tile Editor")
	ebiten.SetWindowClosingHandled(true)
	return ebiten.RunGame(editor)
}
