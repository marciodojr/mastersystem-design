package editor

import (
	"image"
	"testing"

	"github.com/marciodojr/mastersystem-design/internal/smsengine/gui/editor/logs"
	"github.com/marciodojr/mastersystem-design/internal/smsengine/gui/editor/shell"
	"github.com/marciodojr/mastersystem-design/internal/smsengine/history"
)

func TestWorkspaceTileHistoryKeepsIndependentSnapshots(t *testing.T) {
	w, err := newWorkspace()
	if err != nil {
		t.Fatal(err)
	}
	if err := w.open(t.TempDir()); err != nil {
		t.Fatal(err)
	}
	w.selectTab(shell.TilesTab)
	before := w.History.Checkpoint(history.Tiles)
	project := w.tiles.Snapshot()
	project.Tiles[0][0] = 4
	w.History.Record(history.Tiles, *before)
	for _, redo := range []bool{false, true, false, true} {
		w.restore(redo)
		project = w.tiles.Snapshot()
		want := byte(0)
		if redo {
			want = 4
		}
		if project.Tiles[0][0] != want {
			t.Fatalf("redo %v restored %d, want %d", redo, project.Tiles[0][0], want)
		}
	}
	project.Tiles[0][0] = 3
	w.restore(false)
	w.restore(true)
	project = w.tiles.Snapshot()
	if project.Tiles[0][0] != 4 {
		t.Fatal("editing restored data mutated a history snapshot")
	}
}

func TestFolderDialogRequiresDiscardConfirmation(t *testing.T) {
	w, err := newWorkspace()
	if err != nil {
		t.Fatal(err)
	}
	current, destination := t.TempDir(), t.TempDir()
	if err := w.open(current); err != nil {
		t.Fatal(err)
	}
	w.Map.Room.MarkDirty()
	w.Tab = shell.MapTab
	w.Folder = destination
	w.showDialog(shell.FolderDialog)
	dialog := w.DialogLayout()
	click := func(bounds image.Rectangle) {
		t.Helper()
		if err := w.UpdateDialog(bounds.Min, true); err != nil {
			t.Fatal(err)
		}
	}
	click(dialog.Confirm)
	if w.Dialog != shell.ReplaceDialog || w.project.Root != current {
		t.Fatal("dirty workspace switched without confirmation")
	}
	click(w.DialogLayout().Cancel)
	click(dialog.Cancel)
	if w.Dialog != shell.NoDialog || w.Tab != shell.MapTab || w.project.Root != current || !w.Map.Room.Dirty {
		t.Fatal("cancel should return to Map and preserve unsaved changes")
	}
	w.showDialog(shell.FolderDialog)
	click(dialog.Confirm)
	click(w.DialogLayout().Confirm)
	if w.Dialog != shell.NoDialog || w.project.Root != destination || w.Map.Room.Dirty || w.Tab != shell.PalettesTab {
		t.Fatal("confirmed switch should load the destination workspace")
	}
}

func TestSessionViewBindings(t *testing.T) {
	w, err := newWorkspace()
	if err != nil {
		t.Fatal(err)
	}
	w.Layout(minWidth, minHeight)
	if w.Logs.LogFilter != shell.DefaultLogFilter {
		t.Fatal("default severity not applied")
	}
	menu := w.Logs.LogFilterMenu()
	if menu.MultiSelect != shell.LogMultiSelect || !w.Logs.UpdateLogFilter(menu.Trigger().Min, true) {
		t.Fatal("severity menu failed to open")
	}
	row := len(shell.LogFilters)
	if !w.Logs.UpdateLogFilter(menu.Row(row).Min, true) || w.Logs.LogFilterOpen != menu.MultiSelect || w.Logs.LogFilter != logs.Selection(shell.DefaultLogFilter).Choose(row, menu.MultiSelect) {
		t.Fatal("severity selection failed")
	}
	if w.Logs.LogFilterOpen && (!w.Logs.UpdateLogFilter(image.Point{}, true) || w.Logs.LogFilterOpen) {
		t.Fatal("outside click did not dismiss severity menu")
	}
	if b := w.PlaybackBounds(); !b.In(w.ContentBounds()) || b.Min.Y != w.SecondaryToolbar().Bounds.Max.Y+shell.PlaybackPadding || b.Min.X != shell.PlaybackPadding {
		t.Fatal(b)
	}
	if !w.FolderBounds().In(w.DialogLayout().Body) {
		t.Fatal("folder input outside modal")
	}
}
