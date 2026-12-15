package editor

import (
	"bytes"
	"context"
	"errors"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
)

// The desktop chooser owns its window. Only the workspace update loop touches
// the review, even if the user closes the workspace while the chooser is open.
type artworkPicker struct {
	cancel context.CancelFunc
	done   <-chan artworkChoice
	folder string
}

type artworkChoice struct {
	path string
	err  error
}

func (a *artImport) chooseArtwork(folder string) {
	if runtime.GOOS != "linux" {
		a.browse(folder)
		return
	}
	ctx, cancel := context.WithCancel(context.Background())
	cmd := exec.CommandContext(ctx, "zenity", "--file-selection", "--modal", "--title=Open artwork",
		"--filename="+filepath.Clean(folder)+string(filepath.Separator),
		"--file-filter=Artwork | *.png *.PNG *.webp *.WEBP")
	var output bytes.Buffer
	cmd.Stdout = &output
	if err := cmd.Start(); err != nil {
		cancel()
		a.browse(folder)
		return
	}
	done := make(chan artworkChoice, 1)
	a.picker = &artworkPicker{cancel: cancel, done: done, folder: folder}
	go func() {
		err := cmd.Wait()
		var exit *exec.ExitError
		if errors.As(err, &exit) && exit.ExitCode() == 1 {
			// Zenity uses exit status 1 for Cancel and window close.
			done <- artworkChoice{}
			return
		}
		done <- artworkChoice{path: strings.TrimSuffix(output.String(), "\n"), err: err}
	}()
}

func (w *workspace) pollArtworkPicker(cancel bool) {
	a := w.importer
	picker := a.picker
	if !cancel {
		select {
		case choice := <-picker.done:
			if choice.err != nil {
				a.browse(picker.folder)
			} else if choice.path != "" {
				w.selectArtwork(choice.path)
			}
		default:
			return
		}
	}
	picker.cancel()
	a.picker = nil
}

func (w *workspace) selectArtwork(path string) {
	a := w.importer
	if path != w.importPath() {
		a.resetGrid()
	}
	a.fields["path"].value = path
	w.previewImport()
}
