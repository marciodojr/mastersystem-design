package editor

import (
	"errors"
	"fmt"
	"image"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/marciodojr/mastersystem-design/internal/frontend/interaction"
	"github.com/marciodojr/mastersystem-design/internal/smsengine/gui/editor/project"
	"github.com/marciodojr/mastersystem-design/internal/smsengine/gui/editor/shell"
)

func emptyDesktop(t *testing.T) *workspace {
	t.Helper()
	w, err := newWorkspace()
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { w.finish(nil) })
	if err = w.startDesktop(t.TempDir()); err != nil {
		t.Fatal(err)
	}
	return w
}

func welcomeInput(t *testing.T, w *workspace, in interaction.Input) {
	t.Helper()
	if err := w.dispatch(in); err != nil {
		t.Fatal(err)
	}
}

func welcomeKeys(t *testing.T, w *workspace, keys ...string) {
	t.Helper()
	for _, k := range keys {
		welcomeInput(t, w, interaction.Input{Keys: []string{k}})
	}
}

func clickWelcome(t *testing.T, w *workspace, key string, index int) {
	t.Helper()
	l := w.welcomeLayout()
	if w.hub.page != "home" {
		l = w.welcomePanel()
	}
	for _, c := range l.controls {
		if c.key == key && c.index == index {
			welcomeInput(t, w, interaction.Input{Cursor: c.bounds.Min.Add(c.bounds.Max).Div(2), Left: interaction.Button{Clicked: true}})
			return
		}
	}
	t.Fatalf("%s missing %s %d", w.hub.page, key, index)
}

func TestWelcomeLayout(t *testing.T) {
	w := emptyDesktop(t)
	for _, size := range []image.Point{{848, 620}, {1080, 800}, {1160, 820}, {1280, 720}, {1920, 1080}} {
		w.Layout(size.X, size.Y)
		for _, n := range []int{0, 4, 5, 12} {
			w.desktop.Recent = make([]string, n)
			if n > 0 {
				w.desktop.Course = "Course"
			} else {
				w.desktop.Course = ""
			}
			for _, page := range []string{"home", "open", "importProject", "icons", "iconError", "path", "new", "setup", "copy", "recover", "release", "lessons", "tools", "guideTiles", "guideSprite", "guideSound", "recent", "leave", "missing", "browserError", "openError"} {
				w.showHub(page)
				l := w.welcomeLayout()
				area := image.Rectangle{Max: size}
				if page != "home" {
					l = w.welcomePanel()
					if !l.panel.In(area) {
						t.Fatal(size, page, l.panel)
					}
					area = l.panel
				}
				var entries int
				for i, c := range l.controls {
					if c.key == "entry" {
						entries++
					}
					if c.bounds.Empty() || !c.bounds.In(area) || l.hit(c.bounds.Min.Add(c.bounds.Max).Div(2)) != i {
						t.Fatal(size, page, c)
					}
					if l.next(l.next(i, 1, image.Point{}), -1, image.Point{}) != i {
						t.Fatal("nonreversible tab order", c)
					}
				}
				if page == "home" && entries != min(4, n) {
					t.Fatal("recent slots", entries)
				}
			}
		}
	}
}

func TestWelcomeKeyboardReleaseAndLaunch(t *testing.T) {
	w := emptyDesktop(t)
	welcomeKeys(t, w, "ArrowUp", "Enter")
	if w.hub.page != "release" {
		t.Fatal("expected release panel", w.hub.page)
	}
	if got := releaseNotesURL("v1.24.0", "Released 29 December 2026"); got != "https://github.com/marciodojr/mastersystem-design/releases/tag/v1.24.0" {
		t.Fatal(got)
	}
	if got := releaseNotesURL("v1.25.0", ""); got != "https://github.com/marciodojr/mastersystem-design/blob/v1.25.0/docs/releases/v1.25.0.md" {
		t.Fatal(got)
	}
	if got := w.hub.welcomeURL("notes", 0); got != releaseNotesURL(shell.ReleaseVersion, shell.ReleaseDate) {
		t.Fatal(got)
	}
	if got := w.hub.welcomeURL("docs", 0); got != "https://omg.xyz.br/" {
		t.Fatal(got)
	}
	if got := w.hub.welcomeURL("downloads", 0); got != "https://omg.xyz.br/install.html" {
		t.Fatal(got)
	}
	if w.hub.welcomeURL("lessonURL", -1) != "" || w.hub.welcomeURL("lessonURL", 7) != "" || w.hub.welcomeURL("file", 0) != "" {
		t.Fatal("invalid link allowed")
	}
	for i, want := range []string{"01-palettes", "02-tiles", "03-maps", "04-sprites-and-animations", "05-entities", "06-sounds", "from-editor-to-go"} {
		if !strings.HasSuffix(w.hub.welcomeURL("lessonURL", i), "/"+want+".html") {
			t.Fatal(i, want)
		}
	}
	// Simulate an unavailable system browser without opening anything externally.
	done := make(chan error, 1)
	w.welcome.launch, w.welcome.caller, w.welcome.url = done, w.hub, w.hub.welcomeURL("notes", 0)
	done <- errors.New("offline")
	welcomeInput(t, w, interaction.Input{})
	if w.hub.page != "browserError" || w.hub.message != w.hub.welcomeURL("notes", 0) {
		t.Fatal("missing offline fallback")
	}
	welcomeKeys(t, w, "Escape", "Escape")
	if w.hub.page != "home" || w.welcomeLayout().controls[w.hub.focus].key != "release" || !w.hub.keyboard {
		t.Fatal("lost focus")
	}
	welcomeKeys(t, w, "Escape", "Enter")
	if w.hub.page != "home" {
		t.Fatal("quit must default to cancel")
	}
	welcomeKeys(t, w, "Escape", "Tab")
	if err := w.dispatch(interaction.Input{Keys: []string{"Enter"}}); err != ebiten.Termination {
		t.Fatal("quit", err)
	}
}

func TestWelcomeRecentScrollResizeAndMissing(t *testing.T) {
	w := emptyDesktop(t)
	w.Layout(1160, 820)
	root := t.TempDir()
	for i := range 12 {
		w.desktop.Recent = append(w.desktop.Recent, filepath.Join(root, fmt.Sprint(i), "Game"))
	}
	clickWelcome(t, w, "recent", 0)
	welcomeKeys(t, w, "ArrowUp")
	w.Layout(848, 620)
	welcomeInput(t, w, interaction.Input{})
	selected := w.welcomePanel().controls[w.hub.focus]
	if w.hub.first == 0 || selected.key != "entry" || selected.index != 11 {
		t.Fatal("lost last project on resize", w.hub.first, w.hub.focus)
	}
	welcomeKeys(t, w, "Enter")
	if w.hub.page != "missing" || w.hub.message != w.desktop.Recent[11] {
		t.Fatal("wrong missing path")
	}
	welcomeKeys(t, w, "Escape")
	welcomeInput(t, w, interaction.Input{WheelY: 10})
	clickWelcome(t, w, "entry", 0)
	if w.hub.message != w.desktop.Recent[0] {
		t.Fatal("wrong scrolled path")
	}
	if files, err := os.ReadDir(root); err != nil || len(files) != 0 {
		t.Fatal("browsing created files", err)
	}
}

func TestWelcomeCreateWithKeyboard(t *testing.T) {
	w := emptyDesktop(t)
	parent := t.TempDir()
	welcomeKeys(t, w, "Enter")
	w.hub.parent = parent
	welcomeInput(t, w, interaction.Input{Text: []rune("../bad")})
	welcomeKeys(t, w, "Enter")
	if w.hub.message == "" || w.project.Root != "" {
		t.Fatal("invalid name accepted")
	}
	w.hub.field.SelectAll(w.hub.name)
	welcomeInput(t, w, interaction.Input{Text: []rune("Orbit")})
	// The last typed letter and Enter can arrive in the same desktop frame.
	welcomeInput(t, w, interaction.Input{Text: []rune("s"), Keys: []string{"S", "Enter"}})
	if w.hub != nil || w.project.Root != filepath.Join(parent, "Orbits") || w.desktop.Recent[0] != w.project.Root {
		t.Fatal("new project failed", w.project.Root)
	}
}

func TestWelcomePreservesSession(t *testing.T) {
	w := desktopCourse(t)
	if err := w.build(true); err != nil {
		t.Fatal(err)
	}
	before, playing := w.project, w.play
	w.actors.Dirty = true
	w.showHub("home")
	clickWelcome(t, w, "release", 0)
	welcomeKeys(t, w, "Escape")
	clickWelcome(t, w, "copy", 0)
	if w.hub.message == "" {
		t.Fatal("missing save warning")
	}
	welcomeKeys(t, w, "Escape")
	clickWelcome(t, w, "tools", 0)
	clickWelcome(t, w, "recover", 2)
	clickWelcome(t, w, "lesson", 3)
	dest := w.hub.destination
	welcomeKeys(t, w, "Enter")
	if !w.hub.discard.Open {
		t.Fatal("missing discard confirmation")
	}
	welcomeKeys(t, w, "Enter", "Escape", "Escape", "Escape")
	if _, err := os.Stat(dest); !errors.Is(err, os.ErrNotExist) {
		t.Fatal("cancelled recovery wrote to disk")
	}
	bad := t.TempDir()
	if err := os.WriteFile(filepath.Join(bad, project.ManifestName), []byte("{"), 0644); err != nil {
		t.Fatal(err)
	}
	// Selecting a new icon for a broken project must not save the draft,
	// even if we have already confirmed the discard prompt.
	if err := project.SaveIcon(bad, 7); err != nil {
		t.Fatal(err)
	}
	w.welcomePush("open")
	w.useFolder(bad)
	clickWelcome(t, w, "changeIcon", 0)
	clickWelcome(t, w, "icon", 15)
	clickWelcome(t, w, "useIcon", 0)
	clickWelcome(t, w, "openSelected", 0)
	welcomeKeys(t, w, "Tab", "Enter")
	if w.hub.message == "" || project.ReadIcon(bad) != 7 || w.project != before || w.play != playing {
		t.Fatal("failed import saved an icon or lost the active game")
	}
	welcomeKeys(t, w, "Escape")
	w.desktop.Recent = append(w.desktop.Recent, bad)
	clickWelcome(t, w, "entry", 1)
	welcomeKeys(t, w, "Tab", "Enter")
	if w.hub.page != "openError" || w.hub.message == "" {
		t.Fatal("failed open message missing")
	}
	welcomeKeys(t, w, "Escape", "Escape")
	if w.hub != nil || w.project != before || w.play != playing || !w.actors.Dirty {
		t.Fatal("lost active project, ROM or unsaved edits")
	}
}

func TestWelcomeFolderPickerAndDoubleClick(t *testing.T) {
	w := emptyDesktop(t)
	clickWelcome(t, w, "new", 0)
	w.hub.name = "Keep this name"
	form := w.hub
	w.welcomePush("path")
	w.hub.field.Focus("")
	welcomeInput(t, w, interaction.Input{Text: []rune("relative")})
	welcomeKeys(t, w, "Enter")
	if w.hub.page != "path" || w.hub.message == "" {
		t.Fatal("accepted relative path")
	}
	welcomeKeys(t, w, "Escape")
	if w.hub != form || form.name != "Keep this name" {
		t.Fatal("lost name")
	}
	parent := t.TempDir()
	w.welcomePush("path")
	w.hub.name = parent
	welcomeKeys(t, w, "Enter")
	if w.hub != form || form.parent != parent || form.destination != filepath.Join(parent, form.name) {
		t.Fatal("lost destination")
	}
	welcomeKeys(t, w, "Escape")
	home := w.hub
	w.welcomePush("open")
	done := make(chan desktopChoice, 1)
	w.folderPicker = &desktopPicker{done: done, cancel: func() {}}
	done <- desktopChoice{}
	welcomeInput(t, w, interaction.Input{})
	if w.hub != home {
		t.Fatal("picker cancel did not return home")
	}
	// Two clicks on the illustration must not follow a lesson underneath it.
	r := w.welcomeLayout().feature
	in := interaction.Input{Cursor: r.Min.Add(image.Pt(30, 28)), Left: interaction.Button{Clicked: true}}
	welcomeInput(t, w, in)
	welcomeInput(t, w, in)
	if w.hub.page != "lessons" || w.welcome.launch != nil {
		t.Fatal("double click escaped into lesson list")
	}
}

func TestWelcomeCourseCarousel(t *testing.T) {
	w := emptyDesktop(t)
	w.desktop.Course = "Red Suns"
	click := func(key string) { t.Helper(); clickWelcome(t, w, key, 0) }
	for _, size := range []image.Point{{1160, 820}, {848, 620}} {
		w.Layout(size.X, size.Y)
		check := func(tide bool, key string) {
			t.Helper()
			l := w.welcomeLayout()
			if w.hub.page != "home" || w.welcome.tide != tide || l.controls[w.hub.focus].key != key {
				t.Fatal(size, w.hub.page, w.welcome.tide, l.controls[w.hub.focus].key)
			}
		}
		click("coursePrev")
		check(true, "tideChoice")
		welcomeKeys(t, w, "ArrowRight")
		check(false, "redChoice")
		welcomeKeys(t, w, "ArrowLeft", "Tab", "Tab", "Enter")
		if w.hub.page != "setup" || !w.hub.tide {
			t.Fatal("keyboard missed Tidewatch setup")
		}
		welcomeKeys(t, w, "Escape")
		check(true, "setup")
		click("lessons")
		h := w.hub
		if h.page != "lessons" || h.courseLabel("lessons") != "tideLessons" || h.welcomeURL("playFirst", 0) != "https://omg.xyz.br/tidewatch.html" {
			t.Fatal("wrong Tidewatch landing page")
		}
		for i, slug := range []string{"01-pier", "02-towers", "03-enemies", "04-upgrades", "05-items", "06-fleet", "07-opening"} {
			if got := h.welcomeURL("lessonURL", i); got != "https://omg.xyz.br/tidewatch-"+slug+".html" || h.lessonTitle(i) == "" {
				t.Fatal(i, got)
			}
		}
		if h.welcomeURL("lessonURL", 7) != "" || h.welcomeURL("lessonURL", -1) != "" {
			t.Fatal("out of range lesson")
		}
		click("setup")
		if !w.hub.tide {
			t.Fatal("lesson setup opened Red Suns")
		}
		welcomeKeys(t, w, "Escape", "Escape")
		check(true, "lessons")
		click("guideTiles")
		if w.hub.tide {
			t.Fatal("tile walkthrough lost its Red Suns links")
		}
		welcomeKeys(t, w, "Escape")
		click("courseNext")
		check(false, "redChoice")
		click("lessons")
		if w.hub.tide || w.hub.welcomeURL("playFirst", 0) != "https://omg.xyz.br/tutorials.html" {
			t.Fatal("wrong Red Suns landing page")
		}
		click("tools")
		if w.hub.tide || w.hub.page != "tools" {
			t.Fatal("wrong Red Suns project tools")
		}
		welcomeKeys(t, w, "Escape", "Escape")
		if w.desktop.Course != "Red Suns" || w.desktop.Tidewatch != "" || w.project.Root != "" || len(w.desktop.Recent) != 0 {
			t.Fatal("selecting a course changed the desktop")
		}
	}
}
