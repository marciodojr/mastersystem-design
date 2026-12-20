package tiles

import (
	"fmt"
	"image"
	"strings"
	"unicode/utf8"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/marciodojr/mastersystem-design/internal/frontend/interaction"
	"github.com/marciodojr/mastersystem-design/internal/frontend/ui"
	"github.com/marciodojr/mastersystem-design/internal/romkit/tile"
)

type dock struct {
	height, offset              int
	resizing                    bool
	grab, startHeight, startRow int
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
		d.startHeight = d.height
		d.startRow = e.browser.sheets.offset
		return true
	}
	if !d.resizing {
		return false
	}
	if e.Events.Pressed("cancel") {
		d.height = d.startHeight
		e.browser.sheets.offset = d.startRow
		e.browser.sheets.reveal = false
		d.resizing = false
		return true
	}
	if !e.Events.Left.Down {
		// The pointer may already have moved away on the release frame.
		d.resizing = false
		if d.height != d.startHeight {
			d.height = l.browser.Dy()
		}
		return true
	}
	// Layout owns the limits. Zero is reserved for the mode default.
	height := max(1, l.browser.Max.Y-e.cursor.Y+d.grab)
	if height != l.browser.Dy() {
		d.height = height
		e.browser.sheets.reveal = true
	}
	return true
}

// The contextual commands share shortcut bindings and availability checks.
func (e *editor) clipboardMenu(screen *ebiten.Image, clicked bool, l editorLayout) {
	i := 0
	for _, op := range browserOps {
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
			ui.PlaceHintAbove(screen, r, e.browser.popup)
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
	if e.setName != nil {
		r := box(l.browser.Min.X+6, l.browser.Min.Y+6, l.browser.Dx()-12, 36)
		rect(s, r, theme.Canvas)
		prompt, help := e.setName.labels()
		theme.DrawTextInput(s, e.face, l.nameField(), e.setName.field, e.setName.name, prompt, true)
		e.caption(s, box(r.Max.X-230, r.Min.Y, 230, 36), interaction.ConfirmationHelp(help))
	}
}

func (edit *setNameEdit) labels() (string, string) {
	switch edit.groupAction {
	case "slice":
		return sheetLabel("prefix"), tileLabels["prefix_help"]
	case "":
		if utf8.RuneCountInString(edit.name) >= setNameLimit {
			return tileLabels["set_name"], fmt.Sprintf(tileLabels["set_name_full"], setNameLimit)
		}
		return tileLabels["set_name"], tileLabels["set_help"]
	default:
		return sheetLabel("groupName"), tileLabels["group_name_help"]
	}
}

func (l editorLayout) nameField() image.Rectangle {
	return box(l.browser.Min.X+6, l.browser.Min.Y+6, l.browser.Dx()-252, 36)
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
	project.Palette = e.libraryPalette()
	active := e.setLibrary.tile
	count := len(project.Tiles)
	header := box(l.browser.Min.X+10, l.browser.Min.Y+8, l.browser.Dx()-18, 30)
	title := fmt.Sprintf("Pattern %d / %d", min(active+1, count), count)
	if count > 0 && !e.setLibrary.publish {
		title += "   ·   " + strings.Replace(e.importNotice(project), "Copy changes colors", "Map changes colors", 1)
	}
	e.caption(s, header, title)
	e.caption(s, box(header.Max.X-260, header.Min.Y, 260, 30), "Wheel to scroll    "+interaction.Gesture("canvas.zoom").Label()+" + wheel to zoom")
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

	if e.Events.Pressed("cancel") && !b.sheets.search.Focused() {
		if b.menu != "" {
			b.menu = ""
		} else if !e.art.selection.Empty() {
			e.art.selectionSource = selectionSource{}
			e.art.selection = image.Rectangle{}
			e.art.mask = nil
			e.art.step = 0
		}
		return true
	}
	if l.browser.Empty() {
		return false
	}
	if b.menu == "clipboard" {
		if e.Events.Right.Clicked {
			b.menu = ""
			return true
		}
		e.clipboardMenu(nil, clicked, l)
		return true
	}
	return e.sheetList(nil, l, clicked) || e.sheetTabBar(nil, l, clicked)
}

func (e *editor) setAction(id string) {
	set := e.activeSet()
	switch id {
	case "new_sheet":
		next := e.project.Clone()
		id, err := next.NewSheet()
		if err != nil {
			e.report(err.Error(), true)
			return
		}
		e.project = next
		opened := e.openSheet(id)
		e.markDirty()
		if opened {
			s := e.sheet.layout
			e.report(fmt.Sprintf(tileLabels["created_with_size"], e.activeSet().Name, s.Columns, s.Rows), false)
		}
	case "resize_sheet":
		if sheet, ok := e.project.SheetFor(set.ID); ok {
			e.arrangement = &sheet
		}
	case "artwork":
		e.openImport()
	case "rename":
		e.setName = &setNameEdit{id: set.ID, name: set.Name}
	case "duplicate":
		const suffix = " Copy"
		prefix := []rune(set.Name)
		prefix = prefix[:min(len(prefix), setNameLimit-utf8.RuneCountInString(suffix))]
		e.setName = &setNameEdit{copyFrom: set.ID, name: string(prefix) + suffix}
	case "remove":
		e.confirmRemoval()
	}
	if e.setName != nil {
		e.setName.field.Focus(e.setName.name)
	}
}
