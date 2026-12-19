package editor

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/marciodojr/mastersystem-design/internal/frontend/interaction"
	"github.com/marciodojr/mastersystem-design/internal/smsengine/gui/editor/shell"
)

func TestProjectFolderChooser(t *testing.T) {
	w := openGraphicsFixture(t, "gotiles")
	current := w.project.Root
	bin := t.TempDir()
	target := filepath.Join(t.TempDir(), "Other project")
	if err := os.Mkdir(target, 0755); err != nil {
		t.Fatal(err)
	}
	const script = `#!/bin/sh
printf '%s\n' "$@" > "$PICKER_ARGS"
printf '%s\n' "$PICKER_PATH"
exit "$PICKER_STATUS"
`
	if err := os.WriteFile(filepath.Join(bin, "zenity"), []byte(script), 0755); err != nil {
		t.Fatal(err)
	}
	args := filepath.Join(bin, "args")
	t.Setenv("PICKER_ARGS", args)
	t.Setenv("PATH", bin)
	choose := func(status, path string) {
		t.Helper()
		t.Setenv("PICKER_PATH", path)
		t.Setenv("PICKER_STATUS", status)
		if !w.click(shell.ActionRects(w.Size.X)[1].Min) || w.folderPicker == nil {
			t.Fatal("chooser did not start")
		}
		deadline := time.Now().Add(3 * time.Second)
		for w.folderPicker != nil {
			if time.Now().After(deadline) {
				t.Fatal("chooser timed out")
			}
			if err := w.dispatch(interaction.Input{Keys: []string{"Enter"}}); err != nil {
				t.Fatal(err)
			}
			time.Sleep(time.Millisecond)
		}
		got, err := os.ReadFile(args)
		if err != nil || !strings.Contains(string(got), "--directory\n") || !strings.Contains(string(got), "--filename="+current+"/\n") || strings.Contains(string(got), "file-filter") {
			t.Fatalf("unexpected chooser arguments %q: %v", got, err)
		}
	}
	w.Map.Room.MarkDirty()
	choose("1", target)
	if w.Dialog != shell.NoDialog || !w.Map.Room.Dirty || w.project.Root != current {
		t.Fatal("cancel changed current project")
	}
	choose("2", "")
	if w.folderBrowser == nil || w.folderBrowser.folder != current {
		t.Fatal("missing folder browser")
	}
	if err := w.dispatch(interaction.Input{Cursor: layoutBrowser(w.Size).enter.Min, Left: interaction.Button{Clicked: true}}); err != nil {
		t.Fatal(err)
	}
	if w.Dialog != shell.FolderDialog || w.Folder != current {
		t.Fatal("missing path fallback")
	}
	dialog := w.DialogLayout()
	if err := w.UpdateDialog(dialog.Cancel.Min, true); err != nil {
		t.Fatal(err)
	}
	choose("0", target)
	if w.Dialog != shell.ReplaceDialog || w.project.Root != current {
		t.Fatal("no discard guard")
	}
	if err := w.UpdateDialog(dialog.Cancel.Min, true); err != nil {
		t.Fatal(err)
	}
	if w.Dialog != shell.NoDialog || !w.Map.Room.Dirty {
		t.Fatal("cancel did not resume editor")
	}
	if _, err := os.Stat(filepath.Join(target, "smsengine.json")); !os.IsNotExist(err) {
		t.Fatal("created project before confirmation")
	}
	choose("0", args)
	if err := w.UpdateDialog(dialog.Confirm.Min, true); err != nil {
		t.Fatal(err)
	}
	if w.Dialog != shell.FolderDialog || w.FolderError == "" || w.project.Root != current || !w.Map.Room.Dirty {
		t.Fatal("invalid path lost edits or error")
	}
	if err := w.UpdateDialog(dialog.Cancel.Min, true); err != nil {
		t.Fatal(err)
	}
	choose("0", target)
	if err := w.UpdateDialog(dialog.Confirm.Min, true); err != nil {
		t.Fatal(err)
	}
	if w.Dialog != shell.NoDialog || w.project.Root != target || w.hasUnsavedChanges() {
		t.Fatal("failed to open selected folder")
	}
}
