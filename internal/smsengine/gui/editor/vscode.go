package editor

import (
	"fmt"
	"log/slog"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
)

// Desktop launchers do not always inherit the user's terminal PATH. On
// Windows, run Code.exe directly instead of passing project paths to cmd.exe.
func findVSCode() string {
	var candidates []string
	switch runtime.GOOS {
	case "windows":
		candidates = append(candidates, "Code.exe")
		if script, err := exec.LookPath("code.cmd"); err == nil {
			candidates = append(candidates, filepath.Join(filepath.Dir(script), "..", "Code.exe"))
		}
		if local := os.Getenv("LOCALAPPDATA"); local != "" {
			candidates = append(candidates, filepath.Join(local, "Programs", "Microsoft VS Code", "Code.exe"))
		}
		for _, key := range []string{"ProgramFiles", "ProgramFiles(x86)"} {
			if dir := os.Getenv(key); dir != "" {
				candidates = append(candidates, filepath.Join(dir, "Microsoft VS Code", "Code.exe"))
			}
		}
	case "darwin":
		const app = "Applications/Visual Studio Code.app/Contents/Resources/app/bin/code"
		candidates = append(candidates, "code", "/"+app)
		if home, err := os.UserHomeDir(); err == nil {
			candidates = append(candidates, filepath.Join(home, app))
		}
	default:
		candidates = []string{"code", "/snap/bin/code"}
	}
	for _, candidate := range candidates {
		if path, err := exec.LookPath(candidate); err == nil && filepath.IsAbs(path) {
			return path
		}
	}
	return ""
}

func (w *workspace) openVSCode() error {
	file, err := w.project.GoSource()
	if err != nil {
		return err
	}
	path := findVSCode()
	if path == "" {
		name, err := filepath.Rel(w.project.Root, file)
		if err != nil {
			return err
		}
		return fmt.Errorf("VS Code not found. Install it or open %s in a text editor.", name)
	}
	cmd := exec.Command(path, "--new-window", w.project.Root, file)
	if err := cmd.Start(); err != nil {
		return fmt.Errorf("could not start VS Code: %w", err)
	}
	// A direct application launch may stay alive until VS Code closes.
	done := make(chan error, 1)
	go func() { done <- cmd.Wait() }()
	w.codeExit = done
	w.hub = nil
	w.Logs.Event(slog.LevelInfo, "PROJECT", "Save in VS Code, then choose Build & Play.", slog.String("file", file))
	return nil
}
