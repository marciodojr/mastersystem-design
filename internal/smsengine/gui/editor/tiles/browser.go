package tiles

import (
	"fmt"
	"image"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/marciodojr/mastersystem-design/internal/frontend/interaction"
	"github.com/marciodojr/mastersystem-design/internal/frontend/ui"
	"github.com/marciodojr/mastersystem-design/internal/romkit/tile"
)

type dock struct {
	height, offset, grab int
	resizing             bool
}
type browserState struct {
	cache  thumbnailCache
	sheets sheetBrowser
	menu   string
	popup  image.Rectangle
}

func (e *editor) tileID(slot int) tile.TileID {
	if e.project.Catalog != nil {
		return e.project.Catalog.Slots[slot].ID
	}
	return tile.TileID(slot + 1)
}

func (l editorLayout) browserGrip() image.Rectangle {
	return box(l.browser.Min.X, l.browser.Min.Y-6, l.browser.Dx(), 12)
}

func (e *editor) dockInput(l editorLayout, clicked bool) bool {
	if l.browser.Empty() {
		return false
	}
	d := &e.docks[e.mode()]
	if clicked && e.cursor.In(l.browserGrip()) {
		d.resizing = true
		d.grab = e.cursor.Y - l.browser.Min.Y
	}
	if !d.resizing {
		return false
	}
	e.browser.sheets.reveal = true
	d.height = max(100, min(e.size.Y-400, l.browser.Max.Y-e.cursor.Y+d.grab))
	d.resizing = e.Events.MouseHeld()
	return true
}

func (e *editor) menuBounds(l editorLayout) ui.Dropdown {
	return ui.NewDropdown(box(l.setMenu().Max.X-186, l.browser.Min.Y, 186, 48)).Above()
}

// The contextual commands share shortcut bindings and availability checks.
func (e *editor) clipboardMenu(screen *ebiten.Image, clicked bool, l editorLayout) {
	i := 0
	for _, op := range browserOps {
		if op.id == "sets" {
			continue
		}
		r := e.browser.popup.Add(image.Pt(0, i*32))
		i++
		cmd := "tile.browser." + op.id
		if screen != nil {
			state := ui.SelectionState(false, e.cursor.In(r))
			if !e.commands.Enabled(cmd) {
				state = ui.ButtonDisabled
			}
			theme.DrawCenteredButton(screen, e.face, r, interaction.Shortcut(cmd).Hint(op.label), state, 1)
			ui.Hint(screen, r, op.hint)
		} else if clicked && e.cursor.In(r) && e.commands.Enabled(cmd) {
			e.execute(cmd, l)
		}
	}
	if clicked {
		e.browser.menu = ""
	}
}

func (e *editor) drawMenus(s *ebiten.Image, l editorLayout) {
	if l.browser.Empty() {
		return
	}
	if e.browser.menu == "clipboard" {
		e.clipboardMenu(s, false, l)
		return
	}
	if e.browser.menu == "sets" {
		menu := e.menuBounds(l)
		for i, item := range setsOps {
			theme.DrawDropdownOption(s, e.face, menu, i, item.label, e.cursor.In(menu.Row(i)))
		}
	}
	if e.setName != nil {
		r := box(l.browser.Min.X+6, l.browser.Min.Y+6, l.browser.Dx()-12, 36)
		rect(s, r, theme.Canvas)
		prompt := tileLabels["set_name"]
		if e.setName.groupAction != "" {
			prompt = sheetLabel("groupName")
			if e.setName.groupAction == "slice" {
				prompt = sheetLabel("prefix")
			}
		}
		theme.DrawTextInput(s, e.face, l.nameField(), e.setName.field, e.setName.name, prompt, true)
		e.caption(s, box(r.Max.X-230, r.Min.Y, 230, 36), interaction.ConfirmationHelp(tileLabels["set_help"]))
	}
}

func (l editorLayout) nameField() image.Rectangle {
	return box(l.browser.Min.X+6, l.browser.Min.Y+6, l.browser.Dx()-252, 36)
}

func (e *editor) tileOp(id string) {
	if id == "sets" {
		e.browser.menu = id
		return
	}
	e.applyPixels(id)
}

type thumbGrid struct {
	area                   image.Rectangle
	cols, size, first, end int
}

func (e *editor) thumbs(l editorLayout, count int) thumbGrid {
	area := l.browser.Inset(8)
	area.Min.Y += 38
	size := max(1, min(area.Dy()/8, e.setLibrary.zoomStep())) * 8
	cols := max(1, area.Dx()/size)
	rows := max(1, area.Dy()/size)
	d := &e.docks[e.mode()]
	d.offset = min(max(0, d.offset), max(0, (count+cols-1)/cols-rows))
	return thumbGrid{area, cols, size, d.offset * cols, min(count, (d.offset+rows)*cols)}
}

func (g thumbGrid) cell(i int) image.Rectangle {
	return box(g.area.Min.X+i%g.cols*g.size, g.area.Min.Y+(i-g.first)/g.cols*g.size, g.size, g.size)
}

func (g thumbGrid) at(c image.Point) int {
	p := c.Sub(g.area.Min).Div(g.size)
	i := g.first + p.Y*g.cols + p.X
	if c.In(g.area) && p.X < g.cols && i < g.end {
		return i
	}
	return -1
}

func (e *editor) drawTileList(s *ebiten.Image, l editorLayout) {
	if e.mode() == tileModeEditor {
		e.sheetList(s, l, false)
		return
	}
	if !e.setLibrary.open {
		return
	}
	project := e.setLibrary.preview
	project.Palette = e.libraryPalette(project)
	active := e.setLibrary.tile
	count := len(project.Tiles)
	e.caption(s, box(l.browser.Min.X+10, l.browser.Min.Y+8, l.browser.Dx()-18, 30), fmt.Sprintf("Set contents    %d / %d     •     Wheel to scroll    "+interaction.Gesture("canvas.zoom").Label()+" + wheel to zoom", min(active+1, count), count))
	g := e.thumbs(l, count)
	for i := g.first; i < g.end; i++ {
		r := g.cell(i)
		ui.Pointer(s, r)
		e.browser.cache.draw(s, r, project, i)
		if i == active {
			border(s, r, 2, theme.Caution)
		} else if e.cursor.In(r) {
			border(s, r, 1, theme.Text)
		}
		if e.cursor.In(r) {
			ui.Hint(s, r, fmt.Sprintf("Select tile #%d", i+1))
		}
	}
}

func (e *editor) browserInput(l editorLayout, clicked bool) bool {
	b := &e.browser
	c := e.cursor

	if e.Events.Pressed("cancel") && !b.sheets.search.Focused() && !e.overflow {
		if b.menu != "" {
			b.menu = ""
		} else if !e.art.selection.Empty() {
			e.art.selection = image.Rectangle{}
			e.art.mask = nil
			e.art.step = 0
		} else if e.showRoom {
			e.showRoom = false
		}
		return true
	}
	if l.browser.Empty() || e.overflow {
		return false
	}
	if b.menu == "clipboard" {
		e.clipboardMenu(nil, clicked || e.Events.Right.Clicked, l)
		return true
	}
	if b.menu == "sets" {
		if clicked {
			i := e.menuBounds(l).RowAt(c, len(setsOps))
			b.menu = ""
			if i >= 0 {
				items := setsOps
				set := e.activeSet()
				switch items[i].id {
				case "new_sheet":
					e.setName = &setNameEdit{}
				case "resize_sheet":
					if sheet, ok := e.project.SheetFor(set.ID); ok {
						e.arrangement = &sheet
					}
				case "artwork":
					e.openImport()
				case "rename":
					e.setName = &setNameEdit{id: set.ID, name: set.Name}
				case "duplicate":
					e.setName = &setNameEdit{copyFrom: set.ID, name: set.Name + " Copy"}
				case "remove":
					e.confirmRemoval()
				}
				if e.setName != nil {
					e.setName.field.Focus(e.setName.name)
				}
			}
		}
		return true
	}
	return e.sheetList(nil, l, clicked)
}
