package smsengine

import (
	"image"
	"os"
	"path/filepath"
	"testing"
)

func TestWorkspaceTileSessionLifetime(t *testing.T) {
	w, err := newWorkspace()
	if err != nil {
		t.Fatal(err)
	}
	if err := w.open(t.TempDir()); err != nil {
		t.Fatal(err)
	}
	first := w.tiles
	if !first.Active() {
		t.Fatal("initial project is inactive")
	}
	edit := first.CaptureHistory()
	edit.Project.Tiles[0][0] = 3
	first.RestoreHistory(edit)
	w.selectTab(logTab)
	if first.Active() {
		t.Fatal("hidden editor still accepts input")
	}
	w.selectTab(tilesTab)
	if first != w.tiles || !first.Active() || !first.HasUnsavedChanges() {
		t.Fatal("return did not resume the edited session")
	}

	bad := t.TempDir()
	if err := os.WriteFile(filepath.Join(bad, workspaceManifest), []byte("{"), 0600); err != nil {
		t.Fatal(err)
	}
	if err := w.open(bad); err == nil || first != w.tiles || !first.Active() {
		t.Fatal("failed replacement detached current view")
	}

	w.folder = t.TempDir()
	w.showDialog(folderDialog)
	dialog := w.dialogLayout()
	click := func(r image.Rectangle) {
		t.Helper()
		if err := w.updateDialog(r.Min, true); err != nil {
			t.Fatal(err)
		}
	}
	click(dialog.Confirm)
	if w.dialog != replaceDialog {
		t.Fatal("did not request discard confirmation")
	}
	click(dialog.Cancel)
	click(dialog.Cancel)
	project, _ := w.tiles.Snapshot()
	if w.tiles != first || !first.Active() || project.Tiles[0][0] != 3 {
		t.Fatal("cancel lost the active edit")
	}
	w.showDialog(folderDialog)
	click(dialog.Confirm)
	click(dialog.Confirm)
	second := w.tiles
	first.Activate()
	if first.Active() || first == second || !second.Active() || second.HasUnsavedChanges() {
		t.Fatal("replacement did not transfer ownership")
	}
	if err := w.closePlayback(); err != nil || !second.Active() {
		t.Fatal("playback cleanup detached the editor")
	}
	if err := w.finish(nil); err != nil {
		t.Fatal(err)
	}
	second.Activate()
	if second.Active() {
		t.Fatal("closed workspace still owns an active view")
	}
}
