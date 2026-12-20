package editor

import (
	"fmt"
	"image"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/marciodojr/mastersystem-design/internal/frontend/interaction"
	"github.com/marciodojr/mastersystem-design/internal/smsengine/gui/editor/shell"
)

func TestBuiltInFolderPicker(t *testing.T) {
	t.Setenv("PATH", t.TempDir())
	w := openGraphicsFixture(t, "gotiles")
	current := w.project.Root
	target := filepath.Join(current, "B project")
	if err := os.Mkdir(target, 0755); err != nil {
		t.Fatal(err)
	}
	w.Map.Room.MarkDirty()
	send := func(in interaction.Input) {
		t.Helper()
		if err := w.dispatch(in); err != nil {
			t.Fatal(err)
		}
	}
	key := func(k string) { send(interaction.Input{Keys: []string{k}}) }
	click := func(r image.Rectangle) {
		send(interaction.Input{Cursor: r.Min, Left: interaction.Button{Clicked: true}})
	}
	for _, size := range []image.Point{{1160, 820}, {848, 620}} {
		w.Layout(size.X, size.Y)
		l := layoutBrowser(size)
		w.chooseProjectFolder()
		b := w.folderBrowser
		if b == nil || b.folder != current || len(b.files) != 2 || b.files[0].Name() != "B project" {
			t.Fatal("expected only B project and cmd")
		}
		key("Tab")
		key("Tab")
		key("Enter")
		if b.folder != target || w.project.Root != current || !w.Map.Room.Dirty {
			t.Fatal("browsing committed changes")
		}
		click(l.up)
		if b.folder != current {
			t.Fatal("up did not return to parent")
		}
		click(l.row(0))
		click(l.enter)
		if w.Dialog != shell.FolderDialog || w.Folder != target || w.folderBrowser != nil {
			t.Fatal("manual entry lost browsed folder")
		}
		key("Escape")
		w.chooseProjectFolder()
		click(l.cancel)
		if w.folderBrowser != nil || !w.Map.Room.Dirty {
			t.Fatal("cancel changed the workspace")
		}
		w.chooseProjectFolder()
		click(l.row(0))
		click(l.open)
		if w.Dialog != shell.ReplaceDialog || w.project.Root != current {
			t.Fatal("missing discard confirmation")
		}
		key("Escape")
		if w.Dialog != shell.NoDialog || w.folderBrowser != nil || !w.Map.Room.Dirty {
			t.Fatal("discard cancellation did not resume editing")
		}
		if _, err := os.Stat(filepath.Join(target, "smsengine.json")); !os.IsNotExist(err) {
			t.Fatal("browsing created project files")
		}
	}
	w.chooseProjectFolder()
	l := layoutBrowser(w.Size)
	click(l.row(0))
	click(l.open)
	key("Enter")
	if w.project.Root != target || w.hasUnsavedChanges() {
		t.Fatal("confirmed switch failed")
	}
}

func TestBrowserFilteringAndScrolling(t *testing.T) {
	root := t.TempDir()
	for i := range 30 {
		if err := os.Mkdir(filepath.Join(root, fmt.Sprintf("dir%02d", i)), 0755); err != nil {
			t.Fatal(err)
		}
	}
	for _, name := range []string{"A.PNG", "B.WeBp", "notes.txt"} {
		if err := os.WriteFile(filepath.Join(root, name), nil, 0644); err != nil {
			t.Fatal(err)
		}
	}
	var art fileBrowser
	art.browse(root)
	if len(art.files) != 32 {
		t.Fatal("artwork filter", len(art.files))
	}
	b := fileBrowser{directoriesOnly: true}
	b.browse(root)
	l := layoutBrowser(image.Pt(848, 620))
	b.update(interaction.Input{WheelY: -100}, l)
	n := l.files.Dy() / browserRowHeight
	if b.first != 30-n {
		t.Fatal("scroll range", b.first)
	}
	hit := interaction.Input{Cursor: l.row(n - 1).Min, Left: interaction.Button{Clicked: true}}
	last := filepath.Join(root, "dir29")
	if err := os.Remove(last); err != nil {
		t.Fatal(err)
	}
	if action, _ := b.update(hit, l); action != browserStay || b.folder != root || b.browseMessage == "" {
		t.Fatal("lost current directory on failed navigation")
	}
}

func TestOpenFolderIgnoresRepeatWhilePickerOwnsInput(t *testing.T) {
	t.Setenv("PATH", t.TempDir())
	w := openGraphicsFixture(t, "gotiles")
	w.Layout(848, 620)
	root := w.project.Root
	done := make(chan desktopChoice, 1)
	picker := &desktopPicker{done: done, cancel: func() {}}
	w.folderPicker = picker
	click := interaction.Input{Cursor: shell.ActionRects(w.Size.X)[1].Min, Left: interaction.Button{Clicked: true, Down: true}}
	for range 2 {
		if err := w.dispatch(click); err != nil {
			t.Fatal(err)
		}
		if w.folderPicker != picker || w.folderBrowser != nil {
			t.Fatal("second picker started while waiting")
		}
	}
	done <- desktopChoice{}
	if err := w.dispatch(click); err != nil {
		t.Fatal(err)
	}
	if w.folderPicker != nil || w.folderBrowser != nil || w.project.Root != root {
		t.Fatal("cancel click reached the workspace")
	}
	if err := w.dispatch(interaction.Input{}); err != nil {
		t.Fatal(err)
	}
	if err := w.dispatch(click); err != nil {
		t.Fatal(err)
	}
	if w.folderBrowser == nil || w.folderBrowser.folder != root {
		t.Fatal("fresh click after cancellation did not open browser")
	}
}

func TestProjectFolderFieldKeepsTileHistory(t *testing.T) {
	t.Setenv("PATH", t.TempDir())
	w := openGraphicsFixture(t, "gotiles")
	w.Layout(848, 620)
	root := w.project.Root
	send := func(in interaction.Input) {
		t.Helper()
		if err := w.dispatch(in); err != nil {
			t.Fatal(err)
		}
	}
	click := func(pt image.Point) {
		send(interaction.Input{Cursor: pt, Left: interaction.Button{Clicked: true, Down: true}})
		send(interaction.Input{Cursor: pt})
	}
	press := func(key string) { send(interaction.Input{Keys: []string{key}}) }
	click(image.Pt(315, 305))
	if !w.hasUnsavedChanges() || !w.canRestore(false) {
		t.Fatal("missing pencil edit")
	}
	w.chooseProjectFolder()
	click(layoutBrowser(w.Size).enter.Min)
	if w.Dialog != shell.FolderDialog || !w.FolderField.Focused() || w.Folder != root {
		t.Fatal("folder not prefilled")
	}
	send(interaction.Input{Text: []rune("/GémX")})
	send(interaction.Input{Keys: []string{"ArrowLeft"}, Shift: true})
	send(interaction.Input{Text: []rune("s")})
	want := root + "/Géms"
	for _, key := range []string{"Z", "Y"} {
		send(interaction.Input{Keys: []string{key}, Primary: true, Text: []rune(key)})
		if w.Folder != want || !w.hasUnsavedChanges() || w.canRestore(true) {
			t.Fatal("history shortcut escaped dialog", w.Folder)
		}
	}
	press("Enter")
	if w.Dialog != shell.ReplaceDialog {
		t.Fatal("missing discard prompt")
	}
	press("Escape")
	if w.Dialog != shell.FolderDialog || !w.FolderField.Focused() || w.Folder != want {
		t.Fatal("lost typed destination")
	}
	press("Escape")
	if w.Dialog != shell.NoDialog || w.project.Root != root {
		t.Fatal("unexpected project switch")
	}
	if _, err := os.Stat(want); !os.IsNotExist(err) {
		t.Fatal("cancelled path created")
	}
	w.restore(false)
	if w.hasUnsavedChanges() || w.canRestore(false) {
		t.Fatal("typing added a project step")
	}
	w.restore(true)
	if !w.hasUnsavedChanges() {
		t.Fatal("lost pencil redo")
	}
}

func TestProjectFolderFieldSelectAndDrag(t *testing.T) {
	w := openGraphicsFixture(t, "gotiles")
	for _, size := range []image.Point{{1160, 820}, {848, 620}} {
		w.Layout(size.X, size.Y)
		const path = "Café/日本/Gems"
		w.Folder = path
		w.showDialog(shell.FolderDialog)
		send := func(in interaction.Input) {
			t.Helper()
			if err := w.dispatch(in); err != nil {
				t.Fatal(err)
			}
		}
		send(interaction.Input{Primary: true, Keys: []string{"A"}, Text: []rune("a")})
		if a, b := w.FolderField.Selection(); a != 0 || b != len([]rune(path)) || w.Folder != path {
			t.Fatal("Select All changed path", w.Folder, a, b)
		}
		start := w.FolderBounds().Min.Add(image.Pt(6, 15))
		send(interaction.Input{Cursor: start, Left: interaction.Button{Clicked: true, Down: true}})
		if w.FolderField.Caret() != 0 {
			t.Fatal("click missed first character")
		}
		send(interaction.Input{Cursor: start.Add(image.Pt(30, 0)), Left: interaction.Button{Down: true}})
		a, b := w.FolderField.Selection()
		if a != 0 || b == 0 || b >= len([]rune(path)) {
			t.Fatal("expected partial selection", a, b)
		}
		send(interaction.Input{Text: []rune("X")})
		if w.Folder != "X"+string([]rune(path)[b:]) {
			t.Fatal("replacement", w.Folder)
		}
		send(interaction.Input{Keys: []string{"Escape"}})
	}
}

func TestOpenConfirmationRejectsBlankBeforeDiscard(t *testing.T) {
	w := openGraphicsFixture(t, "gotiles")
	root := w.project.Root
	opens := 0
	w.State.Open = func(string) error { opens++; return nil }
	send := func(in interaction.Input) {
		t.Helper()
		if err := w.dispatch(in); err != nil {
			t.Fatal(err)
		}
	}
	for _, size := range []image.Point{{1160, 820}, {848, 620}} {
		w.Layout(size.X, size.Y)
		for _, dirty := range []bool{false, true} {
			if dirty {
				w.Map.Room.MarkDirty()
			} else {
				w.Map.MarkSaved()
			}
			for _, path := range []string{"", "  ", "\t\u2003"} {
				w.Folder = path
				w.showDialog(shell.FolderDialog)
				click := interaction.Input{Cursor: w.DialogLayout().Confirm.Min, Left: interaction.Button{Clicked: true, Down: true}}
				for _, in := range []interaction.Input{click, {}, {Keys: []string{"Enter"}}} {
					send(in)
					if w.Dialog != shell.FolderDialog || !w.FolderField.Focused() || w.FolderError != "Enter a project folder." || w.project.Root != root || opens != 0 || w.hasUnsavedChanges() != dirty {
						t.Fatalf("blank %q changed workspace or lost the correction prompt", path)
					}
				}
				send(interaction.Input{Primary: true, Keys: []string{"A"}})
				send(interaction.Input{Text: []rune("B")})
				if w.FolderError != "" || w.Folder != "B" {
					t.Fatal("correction did not clear validation")
				}
				send(interaction.Input{Keys: []string{"Enter"}})
				if dirty {
					if w.Dialog != shell.ReplaceDialog || opens != 0 {
						t.Fatal("missing discard guard")
					}
					send(interaction.Input{Keys: []string{"Escape"}})
				} else if opens != 1 {
					t.Fatal("expected one open on clean project")
				}
				opens = 0
				send(interaction.Input{Keys: []string{"Escape"}})
			}
		}
	}
}

func TestOpenConfirmationDoubleClickKeepsDiscardQuestion(t *testing.T) {
	w := openGraphicsFixture(t, "gotiles")
	w.Map.Room.MarkDirty()
	opens := 0
	w.State.Open = func(string) error { opens++; return nil }
	for _, size := range []image.Point{{1160, 820}, {848, 620}} {
		w.Layout(size.X, size.Y)
		w.Folder = "B"
		w.showDialog(shell.FolderDialog)
		open := w.DialogLayout().Confirm
		click := interaction.Input{Cursor: open.Min.Add(open.Size().Div(2)), Left: interaction.Button{Clicked: true, Down: true}}
		for _, in := range []interaction.Input{click, {}, click, {}} {
			if err := w.dispatch(in); err != nil {
				t.Fatal(err)
			}
			if w.Dialog != shell.ReplaceDialog || opens != 0 || !w.hasUnsavedChanges() {
				t.Fatalf("%v: repeated click dismissed discard question", size)
			}
		}
		prompt := w.DialogLayout()
		if open.Overlaps(prompt.Cancel) || open.Overlaps(prompt.Confirm) || !prompt.Bounds.In(image.Rectangle{Max: size}) {
			t.Fatalf("%v: unsafe action bounds %+v", size, prompt)
		}
		if err := w.dispatch(interaction.Input{Keys: []string{"Enter"}}); err != nil || opens != 1 {
			t.Fatalf("fresh Enter: opens=%d err=%v", opens, err)
		}
		opens = 0
	}
}

func TestFolderCancelPreservesDrawingHistory(t *testing.T) {
	t.Setenv("PATH", t.TempDir())
	for _, size := range []image.Point{{1160, 820}, {848, 620}} {
		w := openGraphicsFixture(t, "gotiles")
		w.Layout(size.X, size.Y)
		tiles, root := w.tiles, w.project.Root
		w.State.Open = func(string) error { t.Fatal("Cancel called Open"); return nil }
		send := func(in interaction.Input) {
			t.Helper()
			if err := w.dispatch(in); err != nil {
				t.Fatal(err)
			}
		}
		canvas := image.Pt(428, 405)
		if size.X == 848 {
			canvas = image.Pt(315, 305)
		}
		down := interaction.Button{Clicked: true, Down: true}
		send(interaction.Input{Cursor: canvas, Left: down})
		send(interaction.Input{Cursor: canvas})
		if !w.hasUnsavedChanges() || !w.canRestore(false) {
			t.Fatal("missing stroke")
		}
		for _, escape := range []bool{false, true} {
			w.Folder, w.FolderError = "", "Enter a project folder."
			w.showDialog(shell.FolderDialog)
			if escape {
				send(interaction.Input{Keys: []string{"Escape"}})
			} else {
				send(interaction.Input{Cursor: w.DialogLayout().Cancel.Min, Left: down})
				send(interaction.Input{Cursor: canvas, Left: interaction.Button{Down: true}})
			}
			send(interaction.Input{Cursor: canvas})
			if w.Dialog != shell.NoDialog || w.tiles != tiles || w.project.Root != root || !w.hasUnsavedChanges() {
				t.Fatal("cancel lost active drawing")
			}
			send(interaction.Input{Primary: true, Keys: []string{"Z"}})
			if w.hasUnsavedChanges() || w.canRestore(false) {
				t.Fatal("cancel added an edit or blocked undo")
			}
			send(interaction.Input{Primary: true, Keys: []string{"Y"}})
			if !w.hasUnsavedChanges() || w.canRestore(true) {
				t.Fatal("cancel blocked redo")
			}
			w.chooseProjectFolder()
			if w.Folder != root || w.FolderError != "" {
				t.Fatal("stale draft on next visit")
			}
			send(interaction.Input{Keys: []string{"Escape"}})
		}
	}
}

func TestFolderCancelDoubleClickDoesNotReachCanvas(t *testing.T) {
	for _, size := range []image.Point{{848, 620}, {1160, 820}} {
		for _, dialog := range []shell.Dialog{shell.FolderDialog, shell.ReplaceDialog, shell.CloseDialog} {
			t.Run(fmt.Sprintf("%dx%d/dialog%d", size.X, size.Y, dialog), func(t *testing.T) {
				w := openGraphicsFixture(t, "gotiles")
				w.Layout(size.X, size.Y)
				send := func(in interaction.Input) {
					t.Helper()
					if err := w.dispatch(in); err != nil {
						t.Fatal(err)
					}
				}
				w.showDialog(dialog)
				target := w.DialogLayout().Cancel.Min.Add(image.Pt(20, 10))
				click := interaction.Input{Cursor: target, Left: interaction.Button{Clicked: true, Down: true}}
				send(click)
				send(interaction.Input{Cursor: target})
				send(click)
				if w.Dialog != shell.NoDialog || w.Events.Left.Clicked {
					t.Fatal("second click reached workspace")
				}
				canvas := image.Pt(315, 305)
				if size.X == 1160 {
					canvas = image.Pt(428, 405)
				}
				send(interaction.Input{Cursor: canvas, Left: interaction.Button{Down: true}})
				send(interaction.Input{Cursor: canvas})
				if w.canRestore(false) || w.hasUnsavedChanges() {
					t.Fatal("cancel painted a stroke")
				}
				w.showDialog(dialog)
				send(click)
				send(interaction.Input{Cursor: target})
				send(interaction.Input{Cursor: canvas, Left: click.Left})
				send(interaction.Input{Cursor: canvas})
				if !w.canRestore(false) || !w.hasUnsavedChanges() {
					t.Fatal("moving away should allow immediate painting")
				}
			})
		}
	}
}

func TestReplacementCancelRestoresOrigin(t *testing.T) {
	for _, size := range []image.Point{{1160, 820}, {848, 620}} {
		w := openGraphicsFixture(t, "gotiles")
		w.Layout(size.X, size.Y)
		root, tiles := w.project.Root, w.tiles
		destination := filepath.Join(root, "B")
		w.State.Open = func(string) error { t.Fatal("Cancel called Open"); return nil }
		send := func(in interaction.Input) {
			t.Helper()
			if err := w.dispatch(in); err != nil {
				t.Fatal(err)
			}
		}
		canvas := image.Pt(428, 405)
		if size.X == 848 {
			canvas = image.Pt(315, 305)
		}
		down := interaction.Button{Clicked: true, Down: true}
		send(interaction.Input{Cursor: canvas, Left: down})
		send(interaction.Input{Cursor: canvas})
		escape := interaction.Input{Keys: []string{"Escape"}}
		for _, typed := range []bool{true, false} {
			for _, keyboard := range []bool{true, false} {
				if typed {
					w.Folder = destination
					w.showDialog(shell.FolderDialog)
					send(interaction.Input{Keys: []string{"Enter"}})
				} else {
					w.ConfirmFolder(destination)
				}
				if w.Dialog != shell.ReplaceDialog {
					t.Fatal("missing replacement question")
				}
				if keyboard {
					send(escape)
				} else {
					p := w.DialogLayout().Cancel.Min
					send(interaction.Input{Cursor: p, Left: down})
					send(interaction.Input{Cursor: p})
				}
				if typed {
					if w.Dialog != shell.FolderDialog || w.Folder != destination || !w.FolderField.Focused() {
						t.Fatal("lost typed destination or focus")
					}
					send(interaction.Input{Text: []rune("2")})
					if w.Folder != destination+"2" {
						t.Fatal("caret was not at the end")
					}
					send(escape)
				}
				if w.Dialog != shell.NoDialog || w.project.Root != root || w.tiles != tiles || !w.hasUnsavedChanges() {
					t.Fatal("lost original drawing")
				}
				send(interaction.Input{Primary: true, Keys: []string{"Z"}})
				if w.hasUnsavedChanges() || w.canRestore(false) {
					t.Fatal("expected one drawing history entry")
				}
				send(interaction.Input{Primary: true, Keys: []string{"Y"}})
				if !w.hasUnsavedChanges() || w.canRestore(true) {
					t.Fatal("failed to restore stroke")
				}
			}
		}
	}
}

func TestArtworkUpResetsNavigation(t *testing.T) {
	t.Setenv("PATH", t.TempDir())
	for _, size := range []image.Point{{848, 620}, {1160, 820}} {
		t.Run(size.String(), func(t *testing.T) {
			w := openGraphicsFixture(t, "gotiles")
			w.Layout(size.X, size.Y)
			defer w.closeImport()
			path := importFixture(t, w)
			child := filepath.Join(w.project.Root, "Child")
			for i := range 32 {
				if err := os.MkdirAll(filepath.Join(child, fmt.Sprintf("folder%02d", i)), 0755); err != nil {
					t.Fatal(err)
				}
			}
			w.startImport()
			a := w.importer
			l := layoutBrowser(size)
			for _, up := range []interaction.Input{
				{Cursor: l.up.Min, Left: interaction.Button{Clicked: true}},
				{Keys: []string{"Enter"}},
				{Keys: []string{"Space"}},
			} {
				a.browse(child)
				w.updateImport(interaction.Input{WheelY: -100})
				if a.first == 0 {
					t.Fatal("expected scrolled child")
				}
				w.updateImport(up)
				if a.folder != w.project.Root || a.first != 0 || a.fileFocus != 0 || a.review != nil || w.hasUnsavedChanges() || w.canRestore(false) {
					t.Fatal("Up should reset navigation without starting a draft or edit", a.folder, a.first, a.fileFocus)
				}
			}
			// Child sorts before Study.png, which must now be visible on the second row.
			importClick(t, w, l.row(1).Min.Add(image.Pt(5, 5)))
			if w.importer.path != path || w.importer.review == nil || w.hasUnsavedChanges() || w.canRestore(false) {
				t.Fatal("wrong parent file or premature commit")
			}
		})
	}
}

func TestArtworkFolderDoubleClickStopsAtChild(t *testing.T) {
	t.Setenv("PATH", t.TempDir())
	for _, size := range []image.Point{{848, 620}, {1160, 820}} {
		t.Run(size.String(), func(t *testing.T) {
			w := openGraphicsFixture(t, "gotiles")
			w.Layout(size.X, size.Y)
			defer w.closeImport()
			child := filepath.Join(w.project.Root, "Art")
			if err := os.Mkdir(child, 0755); err != nil {
				t.Fatal(err)
			}
			path := filepath.Join(child, "Study.png")
			if err := os.Rename(importFixture(t, w), path); err != nil {
				t.Fatal(err)
			}
			w.startImport()
			row := layoutBrowser(size).row(0).Min.Add(image.Pt(8, 8))
			for range 2 {
				importClick(t, w, row)
			}
			if w.importer.folder != child || w.importer.review != nil || w.importer.path != "" {
				t.Fatal("double-click selected a file inside the child")
			}
			importClick(t, w, row)
			if w.importer.path != path || w.importer.review == nil || w.hasUnsavedChanges() || w.canRestore(false) {
				t.Fatal("explicit selection should only open a draft")
			}
		})
	}
}

func TestArtworkUnreadableFileRetry(t *testing.T) {
	t.Setenv("PATH", t.TempDir())
	w := openGraphicsFixture(t, "gotiles")
	w.Layout(848, 620)
	defer w.closeImport()
	path := importFixture(t, w)
	if err := os.WriteFile(filepath.Join(w.project.Root, "Broken.png"), []byte("invalid"), 0600); err != nil {
		t.Fatal(err)
	}
	w.startImport()
	picker := w.importer
	key := func(k string) { w.updateImport(interaction.Input{Keys: []string{k}}) }
	key("Tab")
	key("Tab")
	key("Enter")
	if w.importer != picker || picker.fileFocus != 2 || picker.path != "" || !strings.Contains(picker.browseMessage, "Broken.png") || w.hasUnsavedChanges() || w.canRestore(false) {
		t.Fatal("failed choice should preserve picker focus and explain the failure")
	}
	key("Tab")
	key("Enter")
	if w.importer.path != path || w.importer.review == nil || w.importer.browseMessage != "" || w.hasUnsavedChanges() || w.canRestore(false) {
		t.Fatal("retry should open only the valid draft")
	}
}

func TestPickerWheelKeepsActivationVisible(t *testing.T) {
	root := t.TempDir()
	for i := range 32 {
		if err := os.WriteFile(filepath.Join(root, fmt.Sprintf("%02d.png", i)), nil, 0600); err != nil {
			t.Fatal(err)
		}
	}
	for _, size := range []image.Point{{848, 620}, {1160, 820}} {
		l := layoutBrowser(size)
		n := l.files.Dy() / browserRowHeight
		var b fileBrowser
		b.browse(root)
		key := func(k string) (browserAction, string) { return b.update(interaction.Input{Keys: []string{k}}, l) }
		key("Tab")
		key("Tab")
		check := func(first, row int) {
			t.Helper()
			action, path := key("Enter")
			if b.first != first || b.fileFocus != 2+row || action != browserSelect || filepath.Base(path) != fmt.Sprintf("%02d.png", row) {
				t.Fatalf("%v: offset %d focus %d path %q, want offset %d row %d", size, b.first, b.fileFocus, path, first, row)
			}
		}
		b.update(interaction.Input{WheelY: -1}, l)
		check(3, 3)
		key("ArrowUp")
		check(2, 2)
		key("ArrowDown")
		check(2, 3)
		b.update(interaction.Input{WheelY: -100}, l)
		check(32-n, 32-n)
		for range n - 1 {
			key("Tab")
		}
		check(32-n, 31)
		b.update(interaction.Input{WheelY: 100}, l)
		check(0, n-1)
		key("ArrowDown")
		check(1, n)
		b.update(interaction.Input{WheelY: 1}, l)
		check(0, n-1)
	}
}

func TestArtworkPickerCancelStopsDoubleClick(t *testing.T) {
	t.Setenv("PATH", t.TempDir())
	for _, size := range []image.Point{{848, 620}, {1160, 820}} {
		w := openGraphicsFixture(t, "gotiles")
		w.Layout(size.X, size.Y)
		w.startImport()
		p := image.Pt(size.X-53, 32)
		for range 2 {
			importClick(t, w, p)
		}
		if w.importer != nil || w.folderBrowser != nil || w.Dialog != shell.NoDialog || w.hasUnsavedChanges() || w.canRestore(false) {
			t.Fatal("cancel reached underlying project controls", size)
		}
		importClick(t, w, p)
		if w.folderBrowser == nil {
			t.Fatal("explicit Open folder did not respond", size)
		}
	}
}
