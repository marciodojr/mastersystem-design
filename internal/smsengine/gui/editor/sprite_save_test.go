package editor

import (
	"image"
	"os"
	"reflect"
	"strings"
	"testing"

	"github.com/marciodojr/mastersystem-design/internal/frontend/interaction"
	"github.com/marciodojr/mastersystem-design/internal/frontend/ui"
	"github.com/marciodojr/mastersystem-design/internal/smsengine/gui/editor/actorview"
	"github.com/marciodojr/mastersystem-design/internal/smsengine/gui/editor/shell"
)

func TestSaveWithSuspendedFrameDuration(t *testing.T) {
	w := openGraphicsFixture(t, "gopickuproom")
	w.Layout(1160, 820)
	w.selectTab(shell.SpritesTab)
	e := &w.actors
	e.AnimationMode = true
	w.History.Begin(w.historyKind())
	e.SelectedAnimation().Loop = false
	e.Changed()
	w.History.Finish(w.historyKind())
	e.Field, e.Input = "frame duration", "12"
	e.InputField.Focus(e.Input)

	w.selectTab(shell.TilesTab)
	if hint := w.saveHint(); !strings.Contains(hint, "Return to Sprites") || !strings.Contains(hint, "frame duration") {
		t.Fatal(hint)
	}
	if err := w.dispatch(interaction.Input{Primary: true, Keys: []string{"S"}}); err != nil {
		t.Fatal(err)
	}
	cfg, err := w.project.ReadConfig()
	if err != nil || !reflect.DeepEqual(cfg.ActorLibrary, &e.Library) {
		t.Fatal("save did not persist the confirmed animation alone", err)
	}
	if w.hasProjectEdits() || !w.hasUnsavedChanges() || !strings.Contains(w.statusBar().Message, "without pending frame duration") {
		t.Fatal(w.statusBar())
	}
	w.selectTab(shell.SpritesTab)
	if e.Field != "frame duration" || e.Input != "12" || !e.InputField.Focused() || e.SelectedAnimation().Frames[0].Ticks != 8 {
		t.Fatal("pending duration was applied or lost", e.Draft)
	}
}

func TestSpriteSavePreservesDraftAndHistory(t *testing.T) {
	for _, tc := range []struct {
		size  image.Point
		kind  actorview.Kind
		field string
	}{
		{image.Pt(848, 620), actorview.Sprite, "sprite name"},
		{image.Pt(1160, 820), actorview.Animation, "animation name"},
	} {
		t.Run(tc.field, func(t *testing.T) {
			w := openGraphicsFixture(t, "gopickuproom")
			w.Layout(tc.size.X, tc.size.Y)
			w.selectTab(shell.SpritesTab)
			e := &w.actors
			send := func(in interaction.Input) {
				t.Helper()
				if err := w.dispatch(in); err != nil {
					t.Fatal(err)
				}
			}
			click := func(action string) {
				t.Helper()
				for i, b := range actorview.ActorLibrary {
					if b.Action == action {
						importClick(t, w, actorListAction(w.actorLayout(), i).Min.Add(w.ContentBounds().Min))
						return
					}
				}
				t.Fatal(action)
			}
			read := func() string {
				t.Helper()
				b, err := os.ReadFile(w.project.Manifest)
				if err != nil {
					t.Fatal(err)
				}
				return string(b)
			}
			var button image.Rectangle
			for i, a := range shell.Actions {
				if a.Action == "project.save" {
					button = shell.ActionRects(tc.size.X)[i]
				}
			}
			if button.Empty() {
				t.Fatal("missing Save")
			}
			shortcut := interaction.Input{Primary: true, Keys: []string{"S"}, Text: []rune("s")}
			importClick(t, w, ui.ToolButtonBounds(w.actorLayout().List, int(tc.kind)).Min.Add(w.ContentBounds().Min))
			before := read()
			click("copy")
			click("rename")
			send(interaction.Input{Text: []rune("Draft")})
			send(interaction.Input{Primary: true, Keys: []string{"A"}})
			checkDraft := func() {
				t.Helper()
				start, end := e.InputField.Selection()
				if !e.InputField.Focused() || e.Field != tc.field || e.Input != "Draft" || start != 0 || end != 5 || !strings.Contains(w.saveHint(), tc.field) {
					t.Fatal("draft or selection lost", e.Draft, w.saveHint())
				}
			}
			send(shortcut)
			checkDraft()
			if read() != before || !strings.Contains(w.statusBar().Message, "Save skipped") {
				t.Fatal("Save shortcut bypassed editor focus", w.statusBar())
			}

			// Keep the manifest readable but make temporary file creation fail.
			root := w.project.Root
			w.project.Root = w.project.Manifest
			importClick(t, w, button.Min)
			checkDraft()
			if read() != before || !w.statusBar().Unsaved || w.statusBar().Kind != ui.StatusError {
				t.Fatal("failed save lost the edit", w.statusBar())
			}
			w.project.Root = root
			importClick(t, w, button.Max.Sub(image.Pt(1, 1)))
			checkDraft()
			saved := read()
			cfg, err := w.project.ReadConfig()
			if err != nil || saved == before || !reflect.DeepEqual(cfg.ActorLibrary, &e.Library) || strings.Contains(saved, "Draft") {
				t.Fatal("wrong copy on disk", err)
			}
			if w.hasProjectEdits() || !w.hasUnsavedChanges() || !strings.Contains(w.statusBar().Message, "without pending "+tc.field) {
				t.Fatal("saved draft or lost discard protection", w.statusBar())
			}
			send(interaction.Input{Text: []rune("Confirmed")})
			send(interaction.Input{Keys: []string{"Enter"}})
			if !w.hasProjectEdits() || w.saveHint() != "" {
				t.Fatal("confirmation did not count as its own edit")
			}
			search := &e.Browsers[tc.kind].Search
			l := w.actorLayout()
			at := w.actorCards(l).search.Min
			if tc.kind == actorview.Animation {
				at = l.AnimationSearch().Min
			}
			importClick(t, w, at.Add(w.ContentBounds().Min))
			send(interaction.Input{Text: []rune("Conf")})
			send(shortcut)
			confirmed := read()
			if !strings.Contains(confirmed, "Confirmed") || !search.Field.Focused() || search.Query != "Conf" || w.hasUnsavedChanges() {
				t.Fatal("save with search", search.Query, w.statusBar())
			}
			n := len(w.Logs.Lines)
			send(shortcut)
			importClick(t, w, button.Min)
			if n != len(w.Logs.Lines) || read() != confirmed {
				t.Fatal("clean repeat attempted a write")
			}
			send(interaction.Input{Keys: []string{"Escape"}})
			w.restore(false)
			if !w.hasProjectEdits() {
				t.Fatal("undo did not leave saved version")
			}
			w.restore(true)
			if w.hasProjectEdits() || read() != confirmed {
				t.Fatal("redo did not regain saved version")
			}
		})
	}
}
