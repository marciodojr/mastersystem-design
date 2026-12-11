// Package gallery runs an interactive catalog of the shared desktop controls.
package gallery

import (
	"bytes"
	"fmt"
	"image"
	"unicode"
	"unicode/utf8"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/inpututil"
	"github.com/hajimehoshi/ebiten/v2/text/v2"
	"github.com/marciodojr/mastersystem-design/internal/frontend/ui"
	"golang.org/x/image/font/gofont/goregular"
)

const (
	minWidth  = 780
	minHeight = 540
	rowHeight = 30
	listCount = 40
)

var options = [...]string{"Default", "Compact", "Expanded"}

type gallery struct {
	theme                      ui.Theme
	catalog                    buttonCatalog
	catalogLoaded              bool
	face                       *text.GoTextFaceSource
	size, cursor               image.Point
	step, option, offset, grab int
	grid, checked, selected    bool
	menu, focus, dialog        bool
	zoomDragging, listDragging bool
	input, status              string
}

// Run opens the component gallery without loading a ROM or project.
func Run() error {
	face, err := text.NewGoTextFaceSource(bytes.NewReader(goregular.TTF))
	if err != nil {
		return err
	}
	ebiten.SetWindowTitle("SMS Engine — Component Gallery")
	ebiten.SetWindowSize(1000, 680)
	ebiten.SetWindowSizeLimits(minWidth, minHeight, -1, -1)
	ebiten.SetWindowResizingMode(ebiten.WindowResizingModeEnabled)
	return ebiten.RunGame(&gallery{theme: ui.DefaultTheme(), face: face, grid: true})
}

func (g *gallery) Layout(width, height int) (int, int) {
	g.size = image.Pt(max(minWidth, width), max(minHeight, height))
	return g.size.X, g.size.Y
}

type layout struct {
	toolbar                                          ui.EditorToolbar
	center, rail, inspector, status                  image.Rectangle
	buttons                                          [4]image.Rectangle
	check, input, showDialog, modal, cancel, confirm image.Rectangle
	dropdown                                         ui.Dropdown
	list, track                                      image.Rectangle
}

func layoutFor(size, offset image.Point) layout {
	frame := ui.LayoutFrame(size, 0, 30)
	toolbar, body := ui.LayoutEditorToolbar(frame.Content.Size())
	columns := ui.LayoutColumns(ui.WorkspaceBody(body), ui.ToolRailWidth, ui.InspectorWidth(size.X), ui.WorkspacePanelGap)
	center := columns.Center.Inset(ui.PanelPadding)
	controls := catalogViewport(center).Sub(image.Pt(0, offset.Y))
	modal := image.Rectangle{Min: size.Div(2).Sub(image.Pt(170, 68)), Max: size.Div(2).Add(image.Pt(170, 68))}
	list := columns.Right.Inset(ui.PanelPadding)
	list.Min.Y += 36
	track := list
	track.Min.X = track.Max.X - 8
	list.Max.X -= 14
	l := layout{
		toolbar: toolbar, center: center, rail: columns.Left, inspector: columns.Right, status: frame.Bottom,
		check:      image.Rect(controls.Min.X, controls.Min.Y+102, controls.Max.X, controls.Min.Y+130),
		input:      image.Rect(controls.Min.X, controls.Min.Y+216, controls.Max.X, controls.Min.Y+252),
		showDialog: ui.PanelButtonBounds(controls, 284, 0, 2, ui.PanelButtonHeight),
		dropdown:   ui.Dropdown{Trigger: image.Rect(controls.Min.X, controls.Min.Y+144, controls.Max.X, controls.Min.Y+180), RowHeight: 28},
		modal:      modal, cancel: ui.PanelButtonBounds(modal, 88, 0, 2, ui.PanelButtonHeight),
		confirm: ui.PanelButtonBounds(modal, 88, 1, 2, ui.PanelButtonHeight),
		list:    list, track: track,
	}
	for index := range l.buttons {
		l.buttons[index] = ui.PanelButtonBounds(controls, 44, index, len(l.buttons), ui.PanelButtonHeight)
	}
	return l
}

func (l layout) visibleRows() int { return l.list.Dy() / rowHeight }

func (l layout) scrollbar(offset int) ui.Scrollbar {
	visible := l.visibleRows()
	return ui.LayoutScrollbar(l.track, true, visible, max(0, listCount-visible), offset)
}

func (g *gallery) Update() error {
	x, y := ebiten.CursorPosition()
	g.cursor = image.Pt(x, y)
	l := layoutFor(g.size, g.catalog.offset)
	clicked := inpututil.IsMouseButtonJustPressed(ebiten.MouseButtonLeft)
	pressed := ebiten.IsMouseButtonPressed(ebiten.MouseButtonLeft)
	enter := inpututil.IsKeyJustPressed(ebiten.KeyEnter)
	escape := inpututil.IsKeyJustPressed(ebiten.KeyEscape)
	if g.dialog {
		switch {
		case escape || clicked && g.cursor.In(l.cancel):
			g.dialog, g.status = false, "Canceled. Sample state retained."
		case enter || clicked && g.cursor.In(l.confirm):
			g.dialog, g.status = false, "Sample text reset."
			g.input = ""
		}
		return nil
	}
	if g.menu {
		if clicked {
			if option := l.dropdown.RowAt(g.cursor, len(options)); option >= 0 && g.cursor.In(catalogViewport(l.center)) {
				g.option = option
			}
		}
		if clicked || escape {
			g.menu = false
		}
		return nil
	}
	if inpututil.IsKeyJustPressed(ebiten.KeyTab) {
		g.focus = !g.focus
	}
	if clicked {
		inCenter := g.cursor.In(catalogViewport(l.center))
		g.focus = g.cursor.In(catalogViewport(l.center)) && g.cursor.In(l.input)
		switch {
		case inCenter && g.cursor.In(l.showDialog):
			g.dialog = true
		case g.cursor.In(l.toolbar.GridButton()), g.cursor.In(ui.ToolButtonBounds(l.rail, 0)):
			g.grid = !g.grid
		case g.cursor.In(l.toolbar.ZoomSlider().Bounds):
			g.zoomDragging = true
		case inCenter && (g.cursor.In(l.buttons[0]) || g.cursor.In(l.buttons[1])):
			g.status = "Button activated."
		case inCenter && g.cursor.In(l.buttons[2]):
			g.selected = !g.selected
		case inCenter && g.cursor.In(l.check):
			g.checked = !g.checked
		case inCenter && g.cursor.In(l.dropdown.Trigger):
			g.menu = true
		case g.cursor.In(l.track):
			g.listDragging = true
			g.grab = l.scrollbar(g.offset).Grab(g.cursor)
		}
	}
	g.updateCatalog(l.center, clicked, pressed)
	g.zoomDragging = g.zoomDragging && pressed
	g.listDragging = g.listDragging && pressed
	if g.zoomDragging {
		g.step = l.toolbar.ZoomSlider().StepAt(x)
	}
	if g.listDragging {
		g.offset = l.scrollbar(g.offset).OffsetAt(g.cursor, g.grab)
	}
	if g.cursor.In(l.list) {
		_, wheel := ebiten.Wheel()
		g.offset -= int(wheel)
	}
	g.offset = min(max(0, g.offset), max(0, listCount-l.visibleRows()))
	switch {
	case escape || enter:
		g.focus = false
	case g.focus:
		if inpututil.IsKeyJustPressed(ebiten.KeyBackspace) && g.input != "" {
			_, size := utf8.DecodeLastRuneInString(g.input)
			g.input = g.input[:len(g.input)-size]
		}
		for _, character := range ebiten.AppendInputChars(nil) {
			if !unicode.IsControl(character) && utf8.RuneCountInString(g.input) < 64 {
				g.input += string(character)
			}
		}
	}
	return nil
}

func (g *gallery) Draw(screen *ebiten.Image) {
	l := layoutFor(g.size, g.catalog.offset)
	screen.Fill(g.theme.Background)
	for _, panel := range []image.Rectangle{l.toolbar.Bounds, l.rail, l.inspector, l.status, l.center.Inset(-ui.PanelPadding)} {
		ui.FillRect(screen, panel, g.theme.Panel)
	}
	g.label(screen, "Component Gallery", image.Pt(12, 17), 16)
	g.theme.DrawToolbarZoom(screen, g.face, l.toolbar, g.step, g.step+1)
	g.theme.DrawGridButton(screen, g.face, l.toolbar.GridButton(), g.grid)
	g.theme.DrawGridButton(screen, g.face, ui.ToolButtonBounds(l.rail, 0), g.grid)

	view := catalogViewport(l.center)
	clipped := screen.SubImage(view).(*ebiten.Image)
	g.drawControls(clipped, l)
	g.drawCatalog(clipped, view)
	for _, bar := range g.catalog.scrollbars(l.center, view) {
		g.theme.DrawScrollbar(screen, bar)
	}
	g.label(screen, "Scroll list", l.inspector.Min.Add(image.Pt(12, 8)), 20)
	for index := range min(l.visibleRows(), listCount-g.offset) {
		start := l.list.Min.Add(image.Pt(0, index*rowHeight))
		bounds := image.Rectangle{Min: start, Max: image.Pt(l.list.Max.X, start.Y+rowHeight-2)}
		g.theme.DrawButton(screen, g.face, bounds, fmt.Sprintf("Item %d", g.offset+index+1), false)
	}
	g.theme.DrawScrollbar(screen, l.scrollbar(g.offset))
	g.label(screen, g.status, l.status.Min.Add(image.Pt(12, 5)), 14)
	if g.menu {
		for index, option := range options {
			g.theme.DrawButton(clipped, g.face, l.dropdown.Row(index), option, index == g.option)
		}
	}
	if g.dialog {
		shade := g.theme.Background
		shade.A = 192
		ui.FillRect(screen, screen.Bounds(), shade)
		ui.FillRect(screen, l.modal, g.theme.Panel)
		g.label(screen, "Reset sample text?", l.modal.Min.Add(image.Pt(12, 16)), 20)
		g.theme.DrawCenteredButton(screen, g.face, l.cancel, "Cancel", ui.ButtonDefault, 1)
		g.theme.DrawCenteredButton(screen, g.face, l.confirm, "Reset", ui.ButtonSelected, 1)
	}
}

func (g *gallery) drawControls(screen *ebiten.Image, l layout) {
	g.label(screen, "Controls Catalog", l.center.Min.Sub(image.Pt(0, g.catalog.offset.Y)), 20)
	states := [...]ui.ButtonState{ui.ButtonDefault, ui.ButtonHovered, ui.ButtonDefault, ui.ButtonDisabled}
	if g.selected {
		states[2] = ui.ButtonSelected
	}
	for index, label := range []string{"Default", "Hover", "Toggle", "Disabled"} {
		state := states[index]
		if index != 3 && g.cursor.In(l.buttons[index]) && !g.dialog && !g.menu {
			state = ui.ButtonHovered
		}
		g.theme.DrawCenteredButton(screen, g.face, l.buttons[index], label, state, 1)
	}
	g.theme.DrawCheckboxMark(screen, l.check.Min.Add(image.Pt(0, 8)), g.checked)
	g.label(screen, "Checkbox", l.check.Min.Add(image.Pt(20, 3)), 15)
	g.theme.DrawDropdown(screen, g.face, l.dropdown, options[g.option], g.menu)
	fill, input := g.theme.Control, g.input
	if g.focus {
		fill, input = g.theme.Accent, input+"▏"
	} else if input == "" {
		input = "Click or press Tab to type"
	}
	ui.FillRect(screen, l.input, fill)
	if bounds := l.input.Intersect(screen.Bounds()); !bounds.Empty() {
		g.label(screen.SubImage(bounds).(*ebiten.Image), input, l.input.Min.Add(image.Pt(8, 7)), 15)
	}
	g.theme.DrawCenteredButton(screen, g.face, l.showDialog, "Open dialog", ui.ButtonDefault, 1)

}

func (g *gallery) label(screen *ebiten.Image, value string, position image.Point, size float64) {
	ui.DrawLabel(screen, &text.GoTextFace{Source: g.face, Size: size}, value, position, g.theme.Text)
}
