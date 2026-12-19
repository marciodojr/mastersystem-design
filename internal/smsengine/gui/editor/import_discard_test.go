package editor

import (
	"bytes"
	"image"
	"os"
	"testing"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/marciodojr/mastersystem-design/internal/frontend/interaction"
	"github.com/marciodojr/mastersystem-design/internal/smsengine/gui/editor/shell"
)

func TestImportDiscardConfirmation(t *testing.T) {
	for _, size := range []image.Point{{848, 620}, {1160, 820}} {
		w := openGraphicsFixture(t, "gotiles")
		w.Layout(size.X, size.Y)
		w.selectArtwork(importFixture(t, w))
		a := w.importer
		send := func(key string) {
			t.Helper()
			if err := w.dispatch(interaction.Input{Keys: []string{key}}); err != nil {
				t.Fatal(err)
			}
		}
		if a.changed() || w.requestClose() != ebiten.Termination {
			t.Fatal("unchanged preview blocked close")
		}
		a.fields["name"].value += "2"
		if !a.changed() {
			t.Fatal("name edit missed")
		}
		a.fields["name"].value = a.initial.name
		w.usePixelTool(image.Pt(0, 0))
		a.selection = map[image.Point]bool{{1, 1}: true}
		review := a.review
		for i := 0; i < 2; i++ {
			if err := w.requestClose(); err != nil || w.Dialog != shell.CloseImportDialog {
				t.Fatal("missing import warning", err)
			}
		}
		send("Escape")
		if w.importer != a || a.review != review || !a.selection[image.Pt(1, 1)] || len(a.edits) != 1 || w.Dialog != shell.NoDialog {
			t.Fatal("close cancellation lost draft")
		}
		send("Escape")
		if len(a.selection) != 0 || w.Dialog != shell.NoDialog {
			t.Fatal("selection should consume Escape first")
		}
		w.restoreDraft(false)
		if a.changed() || w.requestClose() != ebiten.Termination {
			t.Fatal("fully undone preview blocked close")
		}
		w.restoreDraft(true)
		if !a.changed() {
			t.Fatal("redo lost correction")
		}
		importClick(t, w, a.layout(size).controls["cancel"].Min)
		if w.Dialog != shell.CancelImportDialog || w.importer != a {
			t.Fatal("Cancel skipped confirmation")
		}
		send("Escape")
		if w.importer != a || w.Dialog != shell.NoDialog {
			t.Fatal("lost import after cancelling warning")
		}
		if err := w.applyImport(); err != nil {
			t.Fatal(err)
		}
		if w.importer != nil || !w.hasUnsavedChanges() {
			t.Fatal("Apply did not commit")
		}
		w.restore(false)
		if w.hasUnsavedChanges() {
			t.Fatal("project undo did not restore clean state")
		}
		w.restore(true)
		if !w.hasUnsavedChanges() {
			t.Fatal("redo did not restore import")
		}
	}
}

func TestCloseWithProjectAndImport(t *testing.T) {
	w := openGraphicsFixture(t, "gotiles")
	w.Layout(848, 620)
	w.Map.Room.MarkDirty()
	w.selectArtwork(importFixture(t, w))
	a := w.importer
	if err := w.requestClose(); err != nil || w.Dialog != shell.CloseDialog {
		t.Fatal("untouched preview should only warn for project")
	}
	press := func(k string) error { return w.dispatch(interaction.Input{Keys: []string{k}}) }
	if err := press("Escape"); err != nil || w.importer != a {
		t.Fatal("lost preview")
	}
	w.usePixelTool(image.Pt(1, 1))
	a.hidden = true
	if err := w.requestClose(); err != nil || w.Dialog != shell.CloseBothDialog {
		t.Fatal("hidden draft missing from warning")
	}
	if err := press("Escape"); err != nil || w.importer != a || !a.hidden {
		t.Fatal("changed hidden state")
	}
	a.hidden = false
	if err := press("Escape"); err != nil || w.Dialog != shell.CancelImportDialog {
		t.Fatal("Escape skipped confirmation")
	}
	if err := press("Enter"); err != nil || w.importer != nil || !w.Map.Room.Dirty || w.Dialog != shell.NoDialog {
		t.Fatal("discard should affect only the import")
	}
	w.selectArtwork(importFixture(t, w))
	if err := press("Escape"); err != nil || w.importer != nil {
		t.Fatal("untouched import asked to discard")
	}
}

func confirmImportDiscard(t *testing.T, w *workspace) {
	t.Helper()
	if w.Dialog != shell.CancelImportDialog || w.importer == nil {
		t.Fatal("expected confirmation before losing draft")
	}
	if err := w.dispatch(interaction.Input{Keys: []string{"Enter"}}); err != nil {
		t.Fatal(err)
	}
	if w.Dialog != shell.NoDialog {
		t.Fatal("discard prompt stayed open")
	}
}

func TestCloseDiscardChangesExitsWithoutSaving(t *testing.T) {
	for _, tc := range []struct {
		name   string
		dialog shell.Dialog
	}{{"project", shell.CloseDialog}, {"import", shell.CloseImportDialog}, {"both", shell.CloseBothDialog}} {
		for _, route := range []string{"click", "enter"} {
			t.Run(tc.name+"/"+route, func(t *testing.T) {
				w := openGraphicsFixture(t, "gotiles")
				w.Layout(848, 620)
				manifest := w.project.Manifest
				saved, err := os.ReadFile(manifest)
				if err != nil {
					t.Fatal(err)
				}
				if tc.dialog != shell.CloseImportDialog {
					importClick(t, w, image.Pt(315, 305))
				}
				if tc.dialog != shell.CloseDialog {
					w.selectArtwork(importFixture(t, w))
					w.usePixelTool(image.Pt(0, 0))
				}
				for range 2 {
					if err := w.requestClose(); err != nil || w.Dialog != tc.dialog {
						t.Fatalf("expected prompt %v, got %v, err %v", tc.dialog, w.Dialog, err)
					}
				}
				in := interaction.Input{Keys: []string{"Enter"}}
				if route == "click" {
					in = interaction.Input{Cursor: w.DialogLayout().Confirm.Min, Left: interaction.Button{Clicked: true, Down: true}}
				}
				if err := w.dispatch(in); err != ebiten.Termination {
					t.Fatalf("expected window termination, got %v", err)
				}
				if err := w.finish(nil); err != nil {
					t.Fatal(err)
				}
				if current, err := os.ReadFile(manifest); err != nil || !bytes.Equal(current, saved) {
					t.Fatal("discard changed saved file", err)
				}
			})
		}
	}
}
