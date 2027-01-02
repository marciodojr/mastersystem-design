package editor

import (
	"image"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/marciodojr/mastersystem-design/internal/frontend/interaction"
	"github.com/marciodojr/mastersystem-design/internal/smsengine/gui/editor/project"
	"github.com/marciodojr/mastersystem-design/internal/smsengine/gui/editor/shell"
)

func (h *projectHub) welcomePage() bool {
	return !isActivity(h.page) && h.page != "patterns" && h.page != "red"
}

// Keep the caller's focus, scroll position and unfinished edits when backing out
// of a nested sheet. A successful project switch drops the whole stack.
func (w *workspace) welcomePush(page string) {
	parent := w.hub
	tide := parent.tide
	if parent.page == "home" && (page == "setup" || page == "tools" || page == "lessons") {
		tide = w.welcome.tide
	}
	for prev := parent.previous; prev != nil; prev = prev.previous {
		if prev.page == page && prev.tide == tide {
			w.hub = prev
			return
		}
	}
	w.showCourseHub(page, tide)
	w.hub.keyboard = parent.keyboard
	w.hub.previous = parent
}

func (w *workspace) welcomeBack() error {
	h := w.hub
	switch {
	case h.page == "home" && w.project.Root == "":
		w.welcomePush("leave")
	case h.page == "home":
		w.hub = nil
	case h.page == "recover" && h.lesson != 0:
		h.focus, h.lesson, h.name, h.message = h.lesson-1, 0, "", ""
		h.field.Blur()
	case h.previous != nil:
		w.hub = h.previous
	default:
		w.showHub("home")
	}
	return nil
}

func (w *workspace) updateWelcome() error {
	h, in := w.hub, w.Events
	if in.Pressed("cancel") {
		if h.previous != nil {
			h.previous.keyboard = true
		}
		return w.welcomeBack()
	}
	l := w.welcomeLayout()
	if h.page != "home" {
		l = w.welcomePanel()
	}
	if h.page != "recent" {
		h.focus = max(0, min(h.focus, len(l.controls)-1))
	}
	step, dir := importStep(in), importDirection(in)
	if in.Left.Clicked || in.WheelY != 0 {
		h.keyboard = false
	}
	if step != 0 || dir != (image.Point{}) || in.Pressed("confirm") {
		h.keyboard = true
	}
	if h.page == "home" && dir.X != 0 {
		switch l.controls[h.focus].key {
		case "coursePrev", "courseNext", "redChoice", "tideChoice":
			w.selectCourse(!w.welcome.tide)
			return nil
		}
	}
	if h.page == "icons" {
		prev, next := in.Pressed("project.icons_previous"), in.Pressed("project.icons_next")
		if prev || next || in.WheelY != 0 {
			h.keyboard = prev || next
			if prev || in.WheelY > 0 {
				h.turnIcons(-1)
			} else {
				h.turnIcons(1)
			}
			return nil
		}
	}
	if h.page == "recent" {
		// Preserve the selected project across resizes. Scrolling and keyboard
		// navigation operate on the full MRU list, including off-screen rows.
		n := len(w.desktop.Recent)
		if n == 0 {
			return w.welcomeBack()
		}
		if in.WheelY != 0 {
			h.first = max(0, min(n-l.count, l.first-int(in.WheelY)))
			h.focus = 0
			return nil
		}
		// Tab visits both targets. Up and Down keep the same target in
		// the adjacent row. Left selects its picture, Right its name.
		selected := min(2*h.first+h.focus, 2*n-1)
		selected = (selected + step + 2*dir.Y + 2*n) % (2 * n)
		if dir.X < 0 {
			selected = selected/2*2 + 1
		} else if dir.X > 0 {
			selected = selected / 2 * 2
		}
		row := selected / 2
		h.first = max(row-l.count+1, min(l.first, row))
		h.focus = selected - 2*h.first
		if step != 0 || dir != (image.Point{}) {
			return nil
		}
		if h.first != l.first {
			// A resize and Enter can arrive together. Dispatch against the
			// new visible rows so the action keeps its original project.
			l = w.welcomePanel()
		}
	}
	// Consume text batched with Enter or Tab before reading the destination.
	// TextInput normally treats Enter as the end of editing.
	if l.controls[h.focus].key == "field" && len(in.Text) > 0 && (in.Pressed("confirm") || step != 0 || dir.Y != 0) {
		name, _ := h.field.Edit(interaction.Input{Text: in.Text}, h.name, 4096, nil)
		h.editName(name)
	}
	if step != 0 || dir.Y != 0 || (dir.X != 0 && l.controls[h.focus].key != "field") {
		h.focus = l.next(h.focus, step, dir)
		if l.controls[h.focus].key == "field" {
			h.field.Focus(h.name)
		} else {
			h.field.Blur()
		}
		return nil
	}
	if in.Left.Clicked {
		i := l.hit(in.Cursor)
		if i < 0 {
			return nil
		}
		h.focus = i
		if l.controls[i].key != "field" {
			return w.welcomeAction(l.controls[i])
		}
	}
	if in.Pressed("confirm") {
		c := l.controls[h.focus]
		if c.key == "field" {
			c.key = "create"
			if h.resume {
				c.key = "resume"
			}
		}
		return w.welcomeAction(c)
	}
	if !l.field.Empty() && l.controls[h.focus].key == "field" {
		return w.editProjectName(l.field)
	}
	return nil
}

func (w *workspace) editProjectName(field image.Rectangle) error {
	h := w.hub
	value, err := w.EditLine(&h.field, field, w.Events.Cursor, w.Events.Left.Clicked, h.name, 4096)
	if err != nil {
		h.message = err.Error()
	} else {
		h.editName(value)
	}
	return nil
}

func (h *projectHub) editName(value string) {
	if value != h.name {
		h.name = value
		if h.page != "path" {
			h.preview()
		}
		h.message = ""
	}
}

// Both directions wrap to the other tutorial. Focus stays on the selected
// name even when setup and practice have different numbers of controls.
func (w *workspace) selectCourse(tide bool) {
	w.welcome.tide = tide
	for i, c := range w.welcomeLayout().controls {
		if (tide && c.key == "tideChoice") || (!tide && c.key == "redChoice") {
			w.hub.focus = i
			return
		}
	}
}

func (w *workspace) welcomeAction(c welcomeControl) error {
	h := w.hub
	switch c.key {
	case "cancel", "back":
		return w.welcomeBack()
	case "quit":
		return ebiten.Termination
	case "changeIcon":
		w.chooseProjectIcon(h.icon, "")
	case "recentIcon":
		dir := w.desktop.Recent[c.index]
		if !w.recentUnavailable(dir) {
			w.chooseProjectIcon(w.recentIconID(dir), dir)
		}
	case "prevIcons":
		h.turnIcons(-1)
	case "nextIcons":
		h.turnIcons(1)
	case "icon":
		h.icon = c.index
		if h.keyboard {
			h.focus = len(w.iconPanel().controls) - 1 // Use icon
		}
	case "useIcon":
		if h.iconDir == "" {
			h.previous.icon = h.icon
		} else if err := w.desktop.SetRecentIcon(h.iconDir, h.icon); err != nil {
			w.welcomePush("iconError")
			w.hub.message = err.Error()
			return nil
		}
		h.previous.keyboard = h.keyboard
		return w.welcomeBack()
	case "openSelected":
		w.switchProject(func() error { return w.openDesktop(h.parent, false, false, h.icon) })
	case "locate", "open":
		w.welcomePush("open")
		w.pickFolder()
	case "coursePrev", "courseNext":
		w.selectCourse(!w.welcome.tide)
	case "redChoice", "tideChoice":
		w.selectCourse(c.key == "tideChoice")
	case "new", "setup", "tools", "lessons", "recent", "copy", "recover", "release", "guideTiles", "guideSprite", "guideSound":
		w.welcomePush(c.key)
		if c.key == "copy" && (w.hasUnsavedChanges() || w.importer.changed()) {
			w.hub.message = shell.Projects["saveFirst"].Title
		}
	case "create":
		if h.page == "path" {
			if !filepath.IsAbs(h.name) {
				h.message = shell.Projects["path"].Message
				return nil
			}
			if info, err := os.Stat(h.name); err != nil || !info.IsDir() {
				h.message = shell.Projects["path"].Message
				return nil
			}
			w.hub = h.previous
			w.useFolder(h.name)
			return nil
		}
		return w.hubAction(c.key, c.index)
	case "entry", "tidePlay", "practice", "imports", "resume", "browse", "lesson":
		return w.hubAction(c.key, c.index)
	case "read":
		for _, g := range walkthroughs {
			if h.page == g.key {
				w.openWelcomeLink("lessonURL", g.lesson-1)
			}
		}
	case "docs", "downloads", "notes", "lessonURL", "playFirst":
		w.openWelcomeLink(c.key, c.index)
	}
	return nil
}

// Browser targets only come from the compiled release and course manifest.
// Project paths and project data are never passed to the external launcher.
func (h *projectHub) welcomeURL(key string, index int) string {
	const site = "https://omg.xyz.br/"
	switch key {
	case "docs":
		return site
	case "downloads":
		return site + "install.html"
	case "notes":
		return releaseNotesURL(shell.ReleaseVersion, shell.ReleaseDate)
	case "playFirst":
		if h.tide {
			return site + "tidewatch.html"
		}
		return site + "tutorials.html"
	case "lessonURL":
		if pages := h.lessonPages(); index >= 0 && index < len(pages) {
			return site + pages[index]
		}
	}
	return ""
}

// The version branch contains the notes before a release tag exists.
func releaseNotesURL(version, released string) string {
	const repo = "https://github.com/marciodojr/mastersystem-design/"
	if released == "" {
		return repo + "blob/" + version + "/docs/releases/" + version + ".md"
	}
	return repo + "releases/tag/" + version
}

func (w *workspace) openWelcomeLink(key string, index int) {
	url := w.hub.welcomeURL(key, index)
	if url == "" {
		return
	}
	w.welcome.launch = openExternal(url)
	w.welcome.url = url
	w.welcome.caller = w.hub
}

// Use the desktop handler for a known URL.
func openExternal(url string) <-chan error {
	var cmd *exec.Cmd
	switch runtime.GOOS {
	case "windows":
		cmd = exec.Command("rundll32.exe", "url.dll,FileProtocolHandler", url)
	case "darwin":
		cmd = exec.Command("/usr/bin/open", url)
	default:
		cmd = exec.Command("xdg-open", url)
	}
	// xdg-open can outlive its window. Never block the desktop event loop.
	done := make(chan error, 1)
	go func() { done <- cmd.Run() }()
	return done
}

func (w *workspace) pollWelcomeLink() {
	select {
	case err := <-w.welcome.launch:
		w.welcome.launch = nil
		if err != nil && w.hub == w.welcome.caller {
			w.welcomePush("browserError")
			w.hub.message = w.welcome.url
		}
		w.welcome.caller = nil
	default:
	}
}

func (w *workspace) recentUnavailable(dir string) bool {
	if _, err := os.Stat(filepath.Join(dir, project.ManifestName)); os.IsNotExist(err) {
		w.welcomePush("missing")
		w.hub.message = dir
		return true
	}
	return false
}
