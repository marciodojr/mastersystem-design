package shell

import (
	"image"
	"os"
	"path/filepath"
	"testing"

	"github.com/hajimehoshi/ebiten/v2/text/v2"
	"github.com/marciodojr/mastersystem-design/internal/frontend/interaction"
	"github.com/marciodojr/mastersystem-design/internal/frontend/ui"
)

func TestProjectFolderClipboardShortcuts(t *testing.T) {
	// Never replace the developer's clipboard.
	dir := t.TempDir()
	t.Setenv("WAYLAND_DISPLAY", "isolated")
	t.Setenv("PATH", dir)
	t.Setenv("SELECTION", filepath.Join(dir, "selection"))
	for tool, command := range map[string]string{
		"wl-copy":  `/bin/cat > "$SELECTION"`,
		"wl-paste": `/bin/cat "$SELECTION"`,
	} {
		if err := os.WriteFile(filepath.Join(dir, tool), []byte("#!/bin/sh\n"+command+"\n"), 0700); err != nil {
			t.Fatal(err)
		}
	}
	font, err := ui.DefaultFont()
	if err != nil {
		t.Fatal(err)
	}
	w := State{Face: &text.GoTextFace{Source: font, Size: ui.BodyFontSize}, Folder: "/Gémas", Dialog: FolderDialog}
	w.FolderField.SelectAll(w.Folder)
	key := func(name string) {
		t.Helper()
		w.Events = interaction.Input{Keys: []string{name}, Primary: name != "Insert", Shift: name == "Insert"}
		if err := w.UpdateDialog(image.Point{}, false); err != nil {
			t.Fatal(err)
		}
	}
	key("V")
	if w.FolderError == "" || w.Folder != "/Gémas" {
		t.Fatal("missing clipboard should preserve the path and report an error")
	}
	key("C")
	for _, shortcut := range []string{"V", "Insert"} {
		w.Folder = "/old"
		w.FolderField.SelectAll(w.Folder)
		key(shortcut)
		if w.Folder != "/Gémas" || w.FolderError != "" {
			t.Fatal(shortcut, w.Folder, w.FolderError)
		}
	}
}
