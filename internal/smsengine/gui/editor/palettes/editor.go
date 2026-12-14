package palettes

import (
	"reflect"
	"strings"

	"github.com/hajimehoshi/ebiten/v2/text/v2"
	"github.com/marciodojr/mastersystem-design/internal/frontend/interaction"
	"github.com/marciodojr/mastersystem-design/internal/romkit/actor"
	"github.com/marciodojr/mastersystem-design/internal/romkit/assetlibrary"
	"github.com/marciodojr/mastersystem-design/internal/romkit/projectassets"
	"github.com/marciodojr/mastersystem-design/internal/romkit/tile"
	"github.com/marciodojr/mastersystem-design/internal/smsengine/gui/editor/view"
)

// Editor owns palette interaction and delegates cross-asset changes to the project.
type Editor struct {
	Events        interaction.Input
	Face          *text.GoTextFace
	Modes         []struct{ ID, Label string }
	BrowserHeight int
	Sprites       func() []actor.Sprite
	Graphics      func() (tile.Project, [][]int)
	Install       func(projectassets.Palettes, int)
	Notify        func(string, bool)

	Catalog                 projectassets.Palettes
	Revision                uint64
	Selected, Index, Offset int
	Library                 assetlibrary.Library
	Entries                 []assetlibrary.Entry
	Previews                map[string][tile.Colors]byte

	Browse                      bool
	Publish                     bool
	LibraryIndex, GalleryOffset int
	Query                       string
	Search                      interaction.TextInput
	Height, Grab                int
	Resizing                    bool
	Sprite                      bool
	Sample                      int
	Folded                      [3]bool
	Scroll                      int
	Menu, MenuFirst             int
	Action, Name, Problem       string
	Field                       interaction.TextInput
	Replacement                 projectassets.PaletteID
	Imported                    [tile.Colors]byte
}

func (p *Editor) Cancel() {
	p.Action, p.Problem = "", ""
	p.Field.Blur()
	p.Replacement = 0

}

func (p *Editor) Refresh() {
	entries, err := p.Library.Palettes()
	if err != nil {
		p.Problem = err.Error()
	}
	p.Entries = nil
	p.Previews = make(map[string][tile.Colors]byte)
	for _, entry := range entries {
		colors, err := p.Library.LoadPalette(entry)
		if err != nil {
			p.Problem = err.Error()
			continue
		}
		p.Previews[entry.ID] = colors
		p.Entries = append(p.Entries, entry)
	}
	p.LibraryIndex, p.GalleryOffset = 0, 0
	p.Offset = 0
}

func (p *Editor) Begin(action string) {
	p.Cancel()
	p.Search.Blur()
	p.Action = action
	if action != "Import" && action != "Publish" {
		p.Browse = false
		p.Query = ""
	}
	p.Name = p.Catalog.Assets[p.Selected].Name
	switch action {
	case "Delete":
		p.Offset = p.Selected
		return
	case "New":
		p.Name = ""
	case "Duplicate":
		p.Name += " copy"
	}
	p.Field.Focus(p.Name)
}

func (p *Editor) Apply(action string, value int) {

	next := p.Catalog.Clone()
	selected := p.Selected
	a := &next.Assets[selected]
	var err error
	switch action {
	case "New", "Duplicate", "Import":
		colors := a.Colors
		if action == "New" {
			colors = [tile.Colors]byte{}
		}
		if action == "Import" {
			colors = p.Imported
		}
		_, err = next.Add(p.Name, colors)
		selected = len(next.Assets) - 1
	case "Rename":
		err = next.Rename(a.ID, p.Name)
	case "Delete":
		err = next.Remove(a.ID, p.Replacement)
		selected = max(0, min(selected, len(next.Assets)-1))
	case "color":
		a.Colors[p.Index] = byte(value)
	case "Publish":
		err = p.Library.PublishPalette(strings.TrimSpace(p.Name), a.Colors)
		if err == nil {
			p.Cancel()
			p.Refresh()
			p.Notify("Palette available in the shared library", false)
			return
		}
	default:
		return
	}
	if err != nil {
		p.Problem = err.Error()
		return
	}
	p.Cancel()
	if !reflect.DeepEqual(next, p.Catalog) {
		p.Install(next, selected)
		p.Browse = false
		p.Query = ""
		if selected < p.Offset || selected >= p.Offset+5 {
			p.Offset = selected
		}
	}
}

func paletteUsage(p projectassets.Palettes, id projectassets.PaletteID) string {
	switch {
	case p.Slots[0] == id && p.Slots[1] == id:
		return "Map slots 0 and 1 · Sprites"
	case p.Slots[0] == id:
		return "Map slot 0"
	case p.Slots[1] == id:
		return "Map slot 1 · Sprites"
	default:
		return "Unused in this map"
	}
}

func (p *Editor) Activate() { p.Refresh() }
func (p *Editor) Deactivate() {
	p.Cancel()
	p.Search.Blur()
	p.Menu = 0
	p.Resizing = false
}

func (p *Editor) Update(in view.Input) error {
	p.Events = in.Events
	p.panel(nil, in.Events.Cursor, in.Events.Left.Clicked, in.Content, in.Toolbar)
	return nil
}

func (p *Editor) Draw(f view.Frame) {
	p.panel(f.Screen, f.Cursor, false, f.Content, f.Toolbar)
}
