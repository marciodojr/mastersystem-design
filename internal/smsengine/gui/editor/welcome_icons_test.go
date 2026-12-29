package editor

import (
	"fmt"
	"image"
	"image/png"
	"os"
	"path/filepath"
	"slices"
	"testing"

	"github.com/marciodojr/mastersystem-design/internal/frontend/interaction"
	"github.com/marciodojr/mastersystem-design/internal/smsengine/gui/editor/project"
)

func TestWelcomeIconCatalog(t *testing.T) {
	file, err := welcomeFiles.Open("shell/welcome/project-icons.png")
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()
	sheet, err := png.Decode(file)
	if err != nil {
		t.Fatal(err)
	}
	if sheet.Bounds() != image.Rect(0, 0, 8*16, 32*16) {
		t.Fatal(sheet.Bounds())
	}
	w := emptyDesktop(t)
	w.Layout(848, 620)
	clickWelcome(t, w, "new", 0)
	clickWelcome(t, w, "changeIcon", 0)
	drawings := make(map[[256]uint32]string)
	for page := range 4 {
		l := w.welcomePanel()
		for cell := range 64 {
			id := page*64 + cell + 1
			c := l.controls[cell]
			if c.index != id || c.key != "icon" || iconName(id) == "" {
				t.Fatal("missing picker cell", page, cell, c)
			}
			var pixels [256]uint32
			for i := range pixels {
				r, g, b, a := sheet.At((id-1)%8*16+i%16, (id-1)/8*16+i/16).RGBA()
				pixels[i] = (r>>8)<<24 | (g>>8)<<16 | (b>>8)<<8 | (a >> 8)
			}
			if prev := drawings[pixels]; prev != "" || pixels == [256]uint32{} {
				t.Fatal("duplicate or empty artwork", prev, iconName(id))
			}
			drawings[pixels] = iconName(id)
			clickWelcome(t, w, "icon", id)
			if w.hub.icon != id {
				t.Fatal("wrong pick", id)
			}
		}
		clickWelcome(t, w, "nextIcons", 0)
	}
	if w.hub.first != 0 || len(drawings) != 256 || iconName(7) != "Yellow star" {
		t.Fatal("catalog", len(drawings))
	}
}

func TestWelcomeIconDraftAndImport(t *testing.T) {
	w := emptyDesktop(t)
	parent := t.TempDir()
	clickWelcome(t, w, "new", 0)
	form := w.hub
	form.parent = parent
	form.editName("Star Patrol")
	clickWelcome(t, w, "changeIcon", 0)
	welcomeInput(t, w, interaction.Input{WheelY: -1})
	clickWelcome(t, w, "icon", 100)
	welcomeKeys(t, w, "Escape")
	if w.hub != form || form.icon != 1 || form.name != "Star Patrol" {
		t.Fatal("cancelled icon changed form")
	}
	clickWelcome(t, w, "changeIcon", 0)
	welcomeKeys(t, w, "PageUp", "ArrowRight", "Enter", "Enter")
	if w.hub != form || form.icon != 194 {
		t.Fatal("keyboard picker", w.hub.page, form.icon)
	}
	clickWelcome(t, w, "create", 0)
	dir := filepath.Join(parent, "Star Patrol")
	if w.project.Root != dir || project.ReadIcon(dir) != 194 || w.desktop.Icons[dir] != 194 {
		t.Fatal("missing created icon", dir)
	}
	w.showHub("home")
	clickWelcome(t, w, "copy", 0)
	if w.hub.icon != 194 {
		t.Fatal("copy lost icon")
	}
	clickWelcome(t, w, "changeIcon", 0)
	if w.hub.first != 3 {
		t.Fatal("lost current page")
	}
	clickWelcome(t, w, "icon", 256)
	clickWelcome(t, w, "useIcon", 0)
	clickWelcome(t, w, "create", 0)
	if project.ReadIcon(w.desktop.Recent[0]) != 256 || project.ReadIcon(dir) != 194 {
		t.Fatal("copy affected original")
	}

	other := filepath.Join(parent, "Imported")
	if err := project.NewDirectory(other); err != nil {
		t.Fatal(err)
	}
	w.showHub("home")
	w.welcomePush("open")
	w.useFolder(other)
	clickWelcome(t, w, "changeIcon", 0)
	clickWelcome(t, w, "icon", 7)
	clickWelcome(t, w, "useIcon", 0)
	welcomeKeys(t, w, "Escape")
	if _, err := os.Stat(filepath.Join(other, project.IconFile)); !os.IsNotExist(err) || w.project.Root != dir {
		t.Fatal("cancelled import wrote to disk or switched projects")
	}
	w.welcomePush("open")
	w.useFolder(other)
	clickWelcome(t, w, "changeIcon", 0)
	clickWelcome(t, w, "icon", 7)
	clickWelcome(t, w, "useIcon", 0)
	clickWelcome(t, w, "openSelected", 0)
	if w.project.Root != other || w.desktop.Icons[other] != 7 {
		t.Fatal("import failed")
	}
	again := emptyDesktop(t)
	again.welcomePush("open")
	again.useFolder(other)
	if again.hub.icon != 7 {
		t.Fatal("import lost portable icon")
	}
	welcomeKeys(t, again, "Enter")
	again.showHub("home")
	clickWelcome(t, again, "entry", 0)
	if again.hub != nil || again.desktop.Icons[other] != 7 {
		t.Fatal("recent shortcut prompted or replaced the icon")
	}
}

func TestRecentIconKeepsActiveGame(t *testing.T) {
	w := desktopCourse(t)
	if err := w.build(true); err != nil {
		t.Fatal(err)
	}
	before, playing := w.project, w.play
	w.actors.Dirty = true
	dir := before.Root
	old := w.desktop.Icons[dir]
	if old != 1 {
		t.Fatal("missing practice icon", old)
	}
	w.showHub("home")
	home := w.hub
	clickWelcome(t, w, "recentIcon", 0)
	clickWelcome(t, w, "icon", 7)
	welcomeKeys(t, w, "Escape")
	if w.hub != home || project.ReadIcon(dir) != old || w.desktop.Icons[dir] != old {
		t.Fatal("cancelled edit changed project metadata")
	}
	// Escape restored keyboard focus to the picture.
	welcomeKeys(t, w, "Enter")
	clickWelcome(t, w, "icon", 7)
	clickWelcome(t, w, "useIcon", 0)
	if w.hub != home || w.hub.discard.Open || w.project != before || w.play != playing || !w.actors.Dirty {
		t.Fatal("icon edit interrupted the active game or its unsaved changes")
	}
	if project.ReadIcon(dir) != 7 || w.desktop.Icons[dir] != 7 {
		t.Fatal("saved picture and shortcut differ")
	}
}

func TestRecentFirstIconAcrossResize(t *testing.T) {
	w := emptyDesktop(t)
	w.Layout(1160, 820)
	root := t.TempDir()
	for i := range 12 {
		dir := filepath.Join(root, fmt.Sprint(i))
		if err := project.NewDirectory(dir); err != nil {
			t.Fatal(err)
		}
		if err := w.desktop.Remember(dir, false); err != nil {
			t.Fatal(err)
		}
	}
	dir := w.desktop.Recent[11]
	before := slices.Clone(w.desktop.Recent)
	file := filepath.Join(dir, project.IconFile)
	temporary := w.recentIconID(dir)
	clickWelcome(t, w, "recent", 0)
	list := w.hub
	welcomeKeys(t, w, "ArrowUp", "ArrowLeft", "Enter")
	if w.hub.page != "icons" || w.hub.icon != temporary || w.hub.iconDir != dir {
		t.Fatal("picker did not start on the displayed icon of the last row")
	}
	w.Layout(848, 620)
	welcomeKeys(t, w, "Escape")
	// Confirm immediately, before a separate idle frame can refresh the
	// visible slice of rows after the resize.
	welcomeKeys(t, w, "Enter")
	if w.hub.iconDir != dir {
		t.Fatal("resize redirected the edit to", w.hub.iconDir)
	}
	welcomeKeys(t, w, "Escape")
	if _, err := os.Stat(file); !os.IsNotExist(err) {
		t.Fatal("browsing created an icon")
	}
	c := w.welcomePanel().controls[list.focus]
	if w.hub != list || c.key != "recentIcon" || c.index != 11 {
		t.Fatal("lost picture focus across resize", c)
	}
	welcomeKeys(t, w, "Enter", "PageDown", "Enter", "Enter")
	id := (temporary-1+iconsPerPage)%256 + 1
	if w.hub != list || project.ReadIcon(dir) != id || w.desktop.Icons[dir] != id || w.project.Root != "" || !slices.Equal(before, w.desktop.Recent) {
		t.Fatal("first icon did not save in place")
	}
	reloaded, err := project.LoadDesktop(w.desktop.Root)
	if err != nil || reloaded.Icons[dir] != id || !slices.Equal(before, reloaded.Recent) {
		t.Fatal("saved icon or recent order lost on restart", err)
	}
	welcomeKeys(t, w, "ArrowRight", "Enter")
	if w.hub != nil || w.project.Root != dir {
		t.Fatal("project name no longer opens the game")
	}
}

func TestRecentIconMissingAndRetry(t *testing.T) {
	w := emptyDesktop(t)
	root := t.TempDir()
	dir := filepath.Join(root, "Orbit")
	if err := project.NewDirectory(dir); err != nil {
		t.Fatal(err)
	}
	if err := project.SaveIcon(dir, 1); err != nil {
		t.Fatal(err)
	}
	if err := w.desktop.Remember(dir, false); err != nil {
		t.Fatal(err)
	}
	clickWelcome(t, w, "recentIcon", 0)
	clickWelcome(t, w, "icon", 8)
	picker := w.hub
	moved := filepath.Join(root, "Moved")
	if err := os.Rename(dir, moved); err != nil {
		t.Fatal(err)
	}
	clickWelcome(t, w, "useIcon", 0)
	if w.hub.page != "iconError" || w.hub.message == "" || w.desktop.Icons[dir] != 1 || project.ReadIcon(moved) != 1 {
		t.Fatal("failed edit changed cached or saved picture")
	}
	if _, err := os.Stat(dir); !os.IsNotExist(err) {
		t.Fatal("recreated missing project")
	}
	welcomeKeys(t, w, "Escape")
	if w.hub != picker || picker.icon != 8 {
		t.Fatal("error lost the selection")
	}
	if err := os.Rename(moved, dir); err != nil {
		t.Fatal(err)
	}
	clickWelcome(t, w, "useIcon", 0)
	if w.hub.page != "home" || w.desktop.Icons[dir] != 8 || project.ReadIcon(dir) != 8 {
		t.Fatal("retry failed")
	}
	if err := os.Rename(dir, moved); err != nil {
		t.Fatal(err)
	}
	clickWelcome(t, w, "recentIcon", 0)
	if w.hub.page != "missing" || w.hub.message != dir {
		t.Fatal("missing folder offered icon editing")
	}
}
