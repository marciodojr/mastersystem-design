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
// the result, even if the user closes the workspace while the chooser is open.
type desktopPicker struct {
	cancel context.CancelFunc
	done   <-chan desktopChoice
	folder string
}

type desktopChoice struct {
	path string
	err  error
}

// startDesktopPicker returns nil when the caller should use its built-in fallback.
func startDesktopPicker(folder, title string, options ...string) *desktopPicker {
	if runtime.GOOS != "linux" {
		return nil
	}
	ctx, cancel := context.WithCancel(context.Background())
	args := []string{"--file-selection", "--modal", "--title=" + title, "--filename=" + filepath.Clean(folder) + string(filepath.Separator)}
	cmd := exec.CommandContext(ctx, "zenity", append(args, options...)...)
	var output bytes.Buffer
	cmd.Stdout = &output
	if err := cmd.Start(); err != nil {
		cancel()
		return nil
	}
	done := make(chan desktopChoice, 1)
	picker := &desktopPicker{cancel: cancel, done: done, folder: folder}
	go func() {
		err := cmd.Wait()
		var exit *exec.ExitError
		if errors.As(err, &exit) && exit.ExitCode() == 1 {
			// Zenity uses exit status 1 for Cancel and window close.
			done <- desktopChoice{}
			return
		}
		done <- desktopChoice{path: strings.TrimSuffix(output.String(), "\n"), err: err}
	}()
	return picker
}
