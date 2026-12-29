package editor

import (
	"image"
	"image/png"
	"os"
	"path/filepath"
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
