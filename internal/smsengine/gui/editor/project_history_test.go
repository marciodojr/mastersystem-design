package editor

import (
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"github.com/marciodojr/mastersystem-design/internal/frontend/interaction"
	"github.com/marciodojr/mastersystem-design/internal/romkit/projectassets"
	"github.com/marciodojr/mastersystem-design/internal/smsengine/gui/editor/shell"
	"github.com/marciodojr/mastersystem-design/internal/smsengine/history"
)

func TestWorkspaceSavePoints(t *testing.T) {
	w := openGraphicsFixture(t, "gopickuproom")
	paint := func(pixel int) {
		w.History.Begin(w.historyKind())
		state := w.tiles.CaptureHistory()
		state.Project.Tiles[0][pixel] ^= 1
		w.tiles.RestoreHistory(state)
	}
	paint(0)
	w.History.Finish(w.historyKind())
	w.restore(false)
	if w.hasUnsavedChanges() {
		t.Fatal("undo to opened project stayed dirty")
	}
	w.restore(true)
	if !w.hasUnsavedChanges() {
		t.Fatal("redo lost dirty state")
	}
	w.Map.Room.RecordEdit()
	w.Map.Room.Visual[0][0].Priority = true
	paint(1)
	if err := w.save(); err != nil {
		t.Fatal(err)
	}
	if w.hasUnsavedChanges() {
		t.Fatal("save did not commit pending gesture")
	}
	w.restore(false)
	w.Map.Room.RestoreHistory(false)
	if !w.tiles.HasUnsavedChanges() || !w.Map.Room.Dirty {
		t.Fatal("undo away from save point stayed clean")
	}
	w.Map.Room.RestoreHistory(true)
	w.restore(true)
	if w.hasUnsavedChanges() {
		t.Fatal("redo missed saved position")
	}
	w.restore(false)
	paint(2)
	w.History.Finish(w.historyKind())
	if !w.hasUnsavedChanges() || w.canRestore(true) {
		t.Fatal("branch kept redo or reused saved position")
	}
	w.restore(false)
	if err := w.save(); err != nil {
		t.Fatal(err)
	}
	w.restore(true)
	root := w.project.Root
	w.project.Root = w.project.Manifest
	if err := w.save(); err == nil || !w.hasUnsavedChanges() {
		t.Fatal("failed save moved save point")
	}
	w.project.Root = root
	w.restore(false)
	if w.hasUnsavedChanges() {
		t.Fatal("failed save lost previous save point")
	}
}

func TestProjectTransactionRestoresReferencesAndPositions(t *testing.T) {
	w := pickupRoomWithUnusedSlot(t)
	w.Map.Room.Visual[0][0].Tile = 3
	if err := w.Map.CreateRoom(); err != nil {
		t.Fatal(err)
	}
	w.Map.Room.Visual[1][1].Tile = 3
	w.Map.SelectRoom(0)
	if err := w.save(); err != nil {
		t.Fatal(err)
	}
	before := w.History.Checkpoint(history.Tiles)
	w.History.Record(history.Sprites, *w.History.Checkpoint(history.Sprites))
	w.History.Record(history.Entities, *w.History.Checkpoint(history.Entities))
	plan, err := projectassets.PlanRemoval(before.Tiles.Project, []int{2}, nil)
	if err != nil {
		t.Fatal(err)
	}
	if err := w.remapRemovedTiles(plan); err != nil {
		t.Fatal(err)
	}
	state := w.tiles.CaptureHistory()
	state.Project = plan.Project
	w.tiles.RestoreHistory(state)
	w.History.Record(history.Tiles, *before)
	after := w.History.Checkpoint(history.Tiles)
	if !w.actors.Dirty || !w.Map.Room.Dirty || w.Map.Room.Visual[0][0].Tile != 2 {
		t.Fatal("fixture did not remap Map and sprite references")
	}
	if w.History.CanRestore(history.Sprites, false) || w.History.CanRestore(history.Entities, false) {
		t.Fatal("obsolete slot references survived removal")
	}
	w.Map.SelectRoom(1)
	if w.Map.Room.Visual[1][1].Tile != 2 || !w.Map.Room.Dirty {
		t.Fatal("inactive room was not remapped")
	}
	calls := 0
	w.tiles.OnTilesChanged(func(projectassets.TileChange) {
		calls++
		want := before
		if calls%2 == 0 {
			want = after
		}
		if !reflect.DeepEqual(w.actors.Library, want.Actors) || !history.MatchesRooms(w.History.Source.RoomSnapshots(), want.Rooms) {
			t.Error("observer saw partial transaction")
		}
	})
	w.restore(false)
	if calls != 1 || w.hasUnsavedChanges() {
		t.Fatal("undo did not restore original project")
	}
	w.actors.Library.Sprites[0].Name += " changed"
	w.restore(true)
	if calls != 1 || !w.canRestore(true) || w.tiles.HasUnsavedChanges() || !reflect.DeepEqual(w.tiles.CaptureHistory(), before.Tiles) {
		t.Fatal("conflict partially committed redo")
	}
	w.actors.Library = history.CloneActors(before.Actors)
	w.restore(true)
	if calls != 2 || !w.actors.Dirty {
		t.Fatal("retry failed")
	}
	if err := w.save(); err != nil {
		t.Fatal(err)
	}
	w.restore(false)
	if !w.Map.Room.Dirty || !w.actors.Dirty || !w.tiles.HasUnsavedChanges() {
		t.Fatal("undo forgot saved remap")
	}
	w.restore(true)
	if w.hasUnsavedChanges() {
		t.Fatal("redo did not restore saved project")
	}
}

func TestInvalidHistoryTargetPreservesProject(t *testing.T) {
	w := openGraphicsFixture(t, "gopickuproom")
	before := w.History.Checkpoint(history.Tiles)
	before.Tiles.Project.Tiles[0][0] = 255
	w.History.Record(history.Tiles, *before)
	current := w.History.Checkpoint(history.Tiles)
	calls := 0
	w.tiles.OnTilesChanged(func(projectassets.TileChange) { calls++ })
	w.restore(false)
	if !strings.Contains(w.Logs.Latest.Text, "Action unavailable") {
		t.Fatal("lost rejection warning", w.Logs.Latest.Text)
	}
	if calls != 0 || w.hasUnsavedChanges() || !w.canRestore(false) || w.canRestore(true) || !reflect.DeepEqual(current, w.History.Checkpoint(history.Tiles)) {
		t.Fatal("invalid undo changed data, notifications, dirty state or cursor")
	}
}

func TestSoundWorkspaceTransaction(t *testing.T) {
	w := openGraphicsFixture(t, "gopickuproom")
	w.selectTab(shell.SoundTab)
	before := w.History.Checkpoint(history.Sound)
	library, err := w.sound.Snapshot()
	if err != nil {
		t.Fatal(err)
	}
	if err := library.Effects[0].InsertStepAfter(0, true); err != nil {
		t.Fatal(err)
	}
	w.sound.RestoreHistory(w.sound.CaptureHistory())
	w.History.Record(history.Sound, *before)
	after := w.sound.CaptureHistory()
	if err := w.save(); err != nil {
		t.Fatal(err)
	}
	w.History.Bindings["Other"] = "Changed"
	w.restore(false)
	if !reflect.DeepEqual(after, w.sound.CaptureHistory()) || !w.canRestore(false) || w.canRestore(true) || w.sound.HasUnsavedChanges() {
		t.Fatal("binding conflict moved Sound history")
	}
	delete(w.History.Bindings, "Other")
	w.restore(false)
	if !w.sound.HasUnsavedChanges() || !reflect.DeepEqual(before.Sound, w.sound.CaptureHistory()) {
		t.Fatal("undo missed initial steps")
	}
	w.restore(true)
	if w.hasUnsavedChanges() || !reflect.DeepEqual(after, w.sound.CaptureHistory()) {
		t.Fatal("redo missed saved steps")
	}
}

func TestProjectSaveReopensBothEditors(t *testing.T) {
	w := openGraphicsFixture(t, "gopickuproom")
	artwork := w.tiles.CaptureHistory()
	artwork.Project.Tiles[0][0] ^= 1
	w.tiles.RestoreHistory(artwork)
	w.selectTab(shell.SoundTab)
	effects, err := w.sound.Snapshot()
	if err != nil {
		t.Fatal(err)
	}
	if err := effects.Effects[0].InsertStepAfter(0, true); err != nil {
		t.Fatal(err)
	}
	steps := w.sound.CaptureHistory()
	w.sound.RestoreHistory(steps)
	if err := w.save(); err != nil {
		t.Fatal(err)
	}
	if w.hasUnsavedChanges() {
		t.Fatal("save left project edits pending")
	}
	if err := w.open(w.project.Root); err != nil {
		t.Fatal(err)
	}
	if w.hasUnsavedChanges() || !reflect.DeepEqual(w.tiles.CaptureHistory(), artwork) || !reflect.DeepEqual(w.sound.CaptureHistory(), steps) {
		t.Fatal("workspace did not reopen saved artwork and sound together")
	}
}

func TestLogHasNoHistory(t *testing.T) {
	var w workspace
	w.Tab = shell.LogTab
	if w.historyKind() != history.None || w.canRestore(false) || w.canRestore(true) {
		t.Fatal("Log history must be disabled")
	}
}

func TestTextFocusBlocksProjectHistory(t *testing.T) {
	w := openGraphicsFixture(t, "gopickuproom")
	w.selectTab(shell.SpritesTab)
	w.History.Record(history.Sprites, *w.History.Checkpoint(history.Sprites))
	w.actors.Field = "name"
	if w.canRestore(false) {
		t.Fatal("undo enabled while editing a name")
	}
	w.restore(false)
	w.actors.Field = ""
	if !w.canRestore(false) || w.canRestore(true) {
		t.Fatal("text editing moved the project cursor")
	}
}

func TestTilesTabPreservesSelectionAndHistory(t *testing.T) {
	w := openGraphicsFixture(t, "gopickuproom")
	visit := func(tab shell.Tab) {
		t.Helper()
		for i, item := range shell.Navigation {
			if item.Tab == tab {
				if !w.click(shell.NavRect(w.Size.X, i).Min) || w.Tab != tab || w.tiles.Active() != (tab == shell.TilesTab) {
					t.Fatalf("failed to activate %v", tab)
				}
				return
			}
		}
		t.Fatalf("missing tab %v", tab)
	}
	paint := func(pixel int) {
		w.History.Begin(w.historyKind())
		state := w.tiles.CaptureHistory()
		state.Selected = 1
		state.Project.Tiles[1][pixel] = 1
		w.tiles.RestoreHistory(state)
		w.History.Finish(w.historyKind())
	}
	paint(0)
	first := w.tiles.CaptureHistory()
	visit(shell.MapTab)
	visit(shell.TilesTab)
	visit(shell.TilesTab)
	if !reflect.DeepEqual(first, w.tiles.CaptureHistory()) || !w.hasUnsavedChanges() {
		t.Fatal("tab changed the selection, pixels or dirty state")
	}
	paint(7)
	second := w.tiles.CaptureHistory()
	w.restore(false)
	if !reflect.DeepEqual(first, w.tiles.CaptureHistory()) {
		t.Fatal("undo did not recover the first stroke")
	}
	visit(shell.MapTab)
	visit(shell.TilesTab)
	w.restore(true)
	if !reflect.DeepEqual(second, w.tiles.CaptureHistory()) {
		t.Fatal("tab switch lost redo")
	}
	w.restore(false)
	w.restore(false)
	if w.canRestore(false) || w.hasUnsavedChanges() {
		t.Fatal("tab switch added a history entry")
	}
}

func TestTilesHistoryStatusAtSavePoint(t *testing.T) {
	w := openGraphicsFixture(t, "gotiles")
	opened := w.Logs.Latest
	w.restore(false)
	if w.Logs.Latest != opened {
		t.Fatal("empty Undo replaced the current status")
	}
	w.History.Begin(history.Tiles)
	state := w.tiles.CaptureHistory()
	state.Project.Tiles[0][0] ^= 1
	w.tiles.RestoreHistory(state)
	w.History.Finish(history.Tiles)
	w.reportSave()
	if w.hasUnsavedChanges() || !strings.Contains(w.Logs.Latest.Text, "Project saved") {
		t.Fatal(w.Logs.Latest)
	}
	saved, err := os.ReadFile(w.project.Manifest)
	if err != nil {
		t.Fatal(err)
	}
	index := len(w.Logs.Lines) - 1
	for _, step := range []struct {
		redo  bool
		want  string
		dirty bool
	}{{false, "Undid tile edit", true}, {true, "Redid tile edit", false}} {
		w.restore(step.redo)
		if !strings.Contains(w.Logs.Latest.Text, step.want) || w.hasUnsavedChanges() != step.dirty {
			t.Fatalf("want %q dirty=%t, got %q dirty=%t", step.want, step.dirty, w.Logs.Latest.Text, w.hasUnsavedChanges())
		}
		if !strings.Contains(w.Logs.Lines[index].Text, "Project saved") {
			t.Fatal("lost save log entry")
		}
		if data, err := os.ReadFile(w.project.Manifest); err != nil || !reflect.DeepEqual(saved, data) {
			t.Fatal("history move changed saved file", err)
		}
	}
}

func TestTilesSaveFailureRetryAndCleanRepeat(t *testing.T) {
	w := openGraphicsFixture(t, "gotiles")
	read := func() []byte {
		t.Helper()
		data, err := os.ReadFile(w.project.Manifest)
		if err != nil {
			t.Fatal(err)
		}
		return data
	}
	original := read()
	w.History.Begin(history.Tiles)
	state := w.tiles.CaptureHistory()
	state.Project.Tiles[0][0] ^= 1
	w.tiles.RestoreHistory(state)
	w.History.Finish(history.Tiles)

	// Keep the manifest readable but make temporary file creation fail
	// even when the test process can bypass directory permissions.
	root := w.project.Root
	w.project.Root = w.project.Manifest
	click := func() { w.click(shell.ActionRects(w.Size.X)[0].Min) }
	shortcut := func() {
		t.Helper()
		if err := w.dispatch(interaction.Input{Primary: true, Keys: []string{"S"}}); err != nil {
			t.Fatal(err)
		}
	}
	click()
	if !strings.Contains(w.Logs.Latest.Text, "Project save failed") || !w.hasUnsavedChanges() || !reflect.DeepEqual(read(), original) || !reflect.DeepEqual(w.tiles.CaptureHistory(), state) {
		t.Fatal("failed Save lost the edit or changed disk", w.Logs.Latest)
	}
	w.project.Root = root
	shortcut()
	if !strings.Contains(w.statusBar().Message, w.project.Manifest) || !strings.Contains(w.Logs.Lines[len(w.Logs.Lines)-1].Text, w.project.Manifest) {
		t.Fatal("missing full save destination")
	}
	saved := read()
	if w.hasUnsavedChanges() || reflect.DeepEqual(original, saved) || !strings.Contains(w.Logs.Latest.Text, "Project saved") {
		t.Fatal("shortcut retry", w.Logs.Latest)
	}
	count := len(w.Logs.Lines)
	w.project.Root = w.project.Manifest
	click()
	shortcut()
	w.project.Root = root
	if len(w.Logs.Lines) != count || !reflect.DeepEqual(read(), saved) {
		t.Fatal("clean Save attempted another write")
	}
	w.restore(false)
	if !w.hasUnsavedChanges() || w.canRestore(false) {
		t.Fatal("Save added a step or lost Undo")
	}
	w.restore(true)
	if w.hasUnsavedChanges() || !reflect.DeepEqual(read(), saved) {
		t.Fatal("Redo missed saved position")
	}
}

func TestReplacementDiscardCommitsOnlyAfterOpen(t *testing.T) {
	w := openGraphicsFixture(t, "gotiles")
	w.Layout(848, 620)
	a, view := w.project, w.tiles
	paint := func(index int) {
		w.History.Begin(history.Tiles)
		state := w.tiles.CaptureHistory()
		state.Project.Tiles[0][index] ^= 1
		w.tiles.RestoreHistory(state)
		w.History.Finish(history.Tiles)
	}
	paint(2)
	if err := w.save(); err != nil {
		t.Fatal(err)
	}
	saved := view.CaptureHistory().Project
	disk, err := os.ReadFile(a.Manifest)
	if err != nil {
		t.Fatal(err)
	}
	paint(63)
	dirty := view.CaptureHistory().Project
	bad := t.TempDir()
	if err := os.WriteFile(filepath.Join(bad, "smsengine.json"), []byte("{"), 0600); err != nil {
		t.Fatal(err)
	}
	send := func(in interaction.Input) {
		t.Helper()
		if err := w.dispatch(in); err != nil {
			t.Fatal(err)
		}
	}
	enter := interaction.Input{Keys: []string{"Enter"}}
	w.Folder = bad
	w.showDialog(shell.FolderDialog)
	send(enter)
	if w.Dialog != shell.ReplaceDialog {
		t.Fatal("missing discard prompt")
	}
	send(enter)
	if w.Dialog != shell.FolderDialog || w.FolderError == "" || !w.FolderField.Focused() || w.tiles != view || w.project.Root != a.Root || !w.hasUnsavedChanges() || !reflect.DeepEqual(dirty, view.CaptureHistory().Project) {
		t.Fatal("failed open lost the drawing or recovery prompt")
	}
	send(interaction.Input{Keys: []string{"Escape"}})
	send(interaction.Input{Primary: true, Keys: []string{"Z"}})
	if w.hasUnsavedChanges() || !reflect.DeepEqual(saved, view.CaptureHistory().Project) {
		t.Fatal("undo lost save point")
	}
	send(interaction.Input{Primary: true, Keys: []string{"Y"}})
	if !reflect.DeepEqual(dirty, view.CaptureHistory().Project) {
		t.Fatal("redo lost pending stroke")
	}
	b := t.TempDir()
	if err := os.CopyFS(b, os.DirFS("../../../../romkit/examples/gopickuproom")); err != nil {
		t.Fatal(err)
	}
	w.ConfirmFolder(b)
	if w.Dialog != shell.ReplaceDialog {
		t.Fatal("retry skipped discard prompt")
	}
	send(interaction.Input{Cursor: w.DialogLayout().Confirm.Min, Left: interaction.Button{Clicked: true, Down: true}})
	send(interaction.Input{})
	if w.project.Root != b || w.Dialog != shell.NoDialog || w.hasUnsavedChanges() || w.canRestore(false) || w.canRestore(true) {
		t.Fatal("replacement retained history or failed to open B")
	}
	if data, err := os.ReadFile(a.Manifest); err != nil || !reflect.DeepEqual(data, disk) {
		t.Fatal("discard changed A on disk", err)
	}
	if err := w.open(a.Root); err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(saved, w.tiles.CaptureHistory().Project) {
		t.Fatal("reopened drawing differs from save point")
	}
}

func TestCloseCancelKeepsUndoAndRedo(t *testing.T) {
	w := openGraphicsFixture(t, "gotiles")
	w.Layout(848, 620)
	paint := func(index int) {
		w.History.Begin(history.Tiles)
		state := w.tiles.CaptureHistory()
		state.Project.Tiles[0][index] ^= 1
		w.tiles.RestoreHistory(state)
		w.History.Finish(history.Tiles)
	}
	send := func(in interaction.Input) {
		t.Helper()
		if err := w.dispatch(in); err != nil {
			t.Fatal(err)
		}
	}
	undo := interaction.Input{Primary: true, Keys: []string{"Z"}}
	redo := interaction.Input{Primary: true, Keys: []string{"Y"}}
	paint(2)
	first := w.tiles.CaptureHistory().Project
	paint(63)
	second := w.tiles.CaptureHistory().Project
	send(undo)
	for _, cancel := range []interaction.Input{{Keys: []string{"Escape"}}, {Cursor: w.DialogLayout().Cancel.Min, Left: interaction.Button{Clicked: true, Down: true}}} {
		if err := w.requestClose(); err != nil || w.Dialog != shell.CloseDialog {
			t.Fatal("missing project close question", err)
		}
		send(cancel)
		send(interaction.Input{Cursor: cancel.Cursor})
		if w.Dialog != shell.NoDialog || !w.hasUnsavedChanges() || !reflect.DeepEqual(first, w.tiles.CaptureHistory().Project) {
			t.Fatal("cancellation changed pending stroke")
		}
		send(redo)
		if !reflect.DeepEqual(second, w.tiles.CaptureHistory().Project) {
			t.Fatal("lost pending redo")
		}
		send(undo)
		send(undo)
		if w.hasUnsavedChanges() || w.canRestore(false) {
			t.Fatal("could not reach clean baseline")
		}
		send(redo)
	}
}
