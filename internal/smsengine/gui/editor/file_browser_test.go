package editor

import (
	"fmt"
	"image"
	"os"
	"path/filepath"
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
