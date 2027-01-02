package editor

import (
	"bytes"
	"image"
	"maps"
	"os"
	"path/filepath"
	"reflect"
	"testing"

	"github.com/marciodojr/mastersystem-design/internal/frontend/interaction"
	"github.com/marciodojr/mastersystem-design/internal/smsengine/gui/editor/shell"
)

func TestGeneratorWorkspaceHandoff(t *testing.T) {
	for _, size := range []image.Point{{848, 620}, {1160, 820}} {
		t.Run(size.String(), func(t *testing.T) {
			w := openGraphicsFixture(t, "gotiles")
			w.Layout(size.X, size.Y)
			click := func(x, y int) { t.Helper(); importClick(t, w, image.Pt(x, y)) }
			importClick(t, w, shell.NavRect(size.X, 1).Min)
			click(50, 230)
			before := w.tiles.Snapshot().Clone()
			initial := w.tiles.ActiveSheet()
			palettes := w.palettes.Catalog.Clone()
			room := w.Map.Room.Snapshot().Layers
			click(size.X-70, 105)
			if w.hasUnsavedChanges() || w.canRestore(false) {
				t.Fatal("empty draft created history")
			}
			click(300, 300)
			first := maps.Clone(w.tiles.GeneratorDraft())
			if len(first) != 1 || !w.hasUnsavedChanges() || w.hasProjectEdits() {
				t.Fatal("draft should only guard discard", len(first))
			}
			click(size.X-150, 216)
			click(380, 300)
			both := maps.Clone(w.tiles.GeneratorDraft())
			if len(both) != 2 {
				t.Fatal("category switch lost draft")
			}
			click(50, 180)
			if err := w.requestClose(); err != nil || w.Dialog != shell.CloseDialog {
				t.Fatal("missing close warning", w.Dialog, err)
			}
			cancel := func() {
				t.Helper()
				if err := w.dispatch(interaction.Input{Keys: []string{"Escape"}}); err != nil {
					t.Fatal(err)
				}
				if w.Dialog != shell.NoDialog || !maps.Equal(w.tiles.GeneratorDraft(), both) {
					t.Fatal("dismiss lost draft")
				}
			}
			cancel()
			w.ConfirmFolder(t.TempDir())
			if w.Dialog != shell.ReplaceDialog {
				t.Fatal("missing replacement warning", w.Dialog)
			}
			cancel()
			w.restore(false)
			if !maps.Equal(first, w.tiles.GeneratorDraft()) {
				t.Fatal("undo skipped a draft edit")
			}
			w.restore(true)
			if !maps.Equal(both, w.tiles.GeneratorDraft()) {
				t.Fatal("redo lost second placement")
			}
			click(size.X-70, 105)
			id := w.tiles.ActiveSheet()
			if id == initial || len(w.tiles.GeneratorDraft()) != 0 || !w.hasProjectEdits() {
				t.Fatal("creation did not open a pending sheet")
			}
			created := w.tiles.Snapshot().Clone()
			s, ok := created.SheetFor(id)
			set := created.Catalog.Sets[len(created.Catalog.Sets)-1]
			pair, err := w.palettes.Catalog.ArtworkPair(set)
			if err != nil || !ok || len(s.Cells) != both.Bounds().Dx() || set.Name != "Tile set 01" {
				t.Fatal("wrong result", s, set, err)
			}
			pixels, err := created.SheetPixels(id)
			if err != nil {
				t.Fatal(err)
			}
			check := func() {
				t.Helper()
				g := w.tiles.Snapshot()
				saved, _ := g.SheetFor(id)
				content, err := g.SheetPixels(id)
				if err != nil || !reflect.DeepEqual(saved.Cells, s.Cells) || !reflect.DeepEqual(content, pixels) {
					t.Fatal("changed cells", err)
				}
				got, err := w.palettes.Catalog.ArtworkPair(g.Catalog.Sets[len(g.Catalog.Sets)-1])
				if err != nil || got != pair || g.Palette != before.Palette || !reflect.DeepEqual(w.palettes.Catalog.Slots, palettes.Slots) || !reflect.DeepEqual(room, w.Map.Room.Snapshot().Layers) {
					t.Fatal("changed artwork or game colors or map", err)
				}
			}
			check()
			w.restore(false)
			if w.tiles.ActiveSheet() != initial || !maps.Equal(both, w.tiles.GeneratorDraft()) || w.hasProjectEdits() || !reflect.DeepEqual(w.tiles.Snapshot(), before) || !reflect.DeepEqual(w.palettes.Catalog.Clone(), palettes) {
				t.Fatal("creation undo did not restore draft and project", w.tiles.ActiveSheet(), initial, w.hasProjectEdits())
			}
			w.restore(false)
			if !maps.Equal(w.tiles.GeneratorDraft(), first) {
				t.Fatal("creation broke chronology")
			}
			w.restore(true)
			w.restore(true)
			if w.tiles.ActiveSheet() != id || len(w.tiles.GeneratorDraft()) != 0 || len(w.tiles.Snapshot().Catalog.Sets) != len(before.Catalog.Sets)+1 {
				t.Fatal("creation redo duplicated the set")
			}
			check()
			click(50, 230)
			click(300, 300)
			if err := w.save(); err != nil {
				t.Fatal(err)
			}
			if w.hasProjectEdits() || !w.hasUnsavedChanges() || len(w.tiles.GeneratorDraft()) != 1 {
				t.Fatal("save counted or consumed a new draft")
			}
			manifest := filepath.Join(w.project.Root, "smsengine.json")
			saved, err := os.ReadFile(manifest)
			if err != nil {
				t.Fatal(err)
			}
			assertSaved := func() {
				t.Helper()
				current, err := os.ReadFile(manifest)
				if err != nil || !bytes.Equal(saved, current) {
					t.Fatal("history rewrote the saved project", err)
				}
			}
			w.restore(false) // Remove only the later session draft.
			if w.hasUnsavedChanges() {
				t.Fatal("undoing the pending draft missed the save point")
			}
			w.restore(false) // Undo the creation that was just saved.
			if !w.hasProjectEdits() || !maps.Equal(both, w.tiles.GeneratorDraft()) || len(w.tiles.Snapshot().Catalog.Sets) != len(before.Catalog.Sets) {
				t.Fatal("undo past Save must restore the consumed draft and mark the project dirty")
			}
			assertSaved()
			w.restore(true)
			check()
			if w.hasUnsavedChanges() {
				t.Fatal("redoing creation did not return to the saved sheet")
			}
			assertSaved()
			w.restore(true)
			if len(w.tiles.GeneratorDraft()) != 1 || w.hasProjectEdits() {
				t.Fatal("session redo changed the project")
			}
			if err := w.open(w.project.Root); err != nil {
				t.Fatal(err)
			}
			check()
			if w.hasUnsavedChanges() || len(w.tiles.GeneratorDraft()) != 0 {
				t.Fatal("session-only draft persisted")
			}
		})
	}
}
