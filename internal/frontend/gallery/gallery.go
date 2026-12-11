// Package gallery runs an interactive catalog of the shared desktop controls.
package gallery

import (
	"fmt"
	"image"
	"unicode"
	"unicode/utf8"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/inpututil"
	"github.com/hajimehoshi/ebiten/v2/text/v2"
	"github.com/marciodojr/mastersystem-design/internal/frontend/ui"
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
	statusKind                 ui.StatusKind
}

// Run opens the component gallery without loading a ROM or project.
func Run() error {
	face, err := ui.DefaultFont()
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
	toolbar                         ui.EditorToolbar
	center, rail, inspector, status image.Rectangle
	buttons                         [4]image.Rectangle
	check, input, showDialog        image.Rectangle
	modal                           ui.Dialog
	dropdown                        ui.Dropdown
	list, track                     image.Rectangle
}

func layoutFor(size, offset image.Point) layout {
	frame := ui.LayoutFrame(size, 0, ui.StatusBarHeight)
	toolbar, body := ui.LayoutEditorToolbar(frame.Content.Size())
	columns := ui.LayoutColumns(ui.WorkspaceBody(body), ui.ToolRailWidth, ui.InspectorWidth(size.X), ui.WorkspacePanelGap)
	center := columns.Center.Inset(ui.PanelPadding)
	controls := catalogViewport(center).Sub(image.Pt(0, offset.Y))
	list := columns.Right.Inset(ui.PanelPadding)
	list.Min.Y += 36
	track := list
	track.Min.X = track.Max.X - 8
	list.Max.X -= 14
	l := layout{
		toolbar: toolbar.WithZoomGrid(), center: center, rail: columns.Left, inspector: columns.Right, status: frame.Bottom,
		check:      image.Rect(controls.Min.X, controls.Min.Y+102, controls.Max.X, controls.Min.Y+130),
		input:      image.Rect(controls.Min.X, controls.Min.Y+216, controls.Max.X, controls.Min.Y+252),
		showDialog: ui.PanelButtonBounds(controls, 284, 0, 2, ui.PanelButtonHeight),
		dropdown:   ui.NewDropdown(image.Rect(controls.Min.X, controls.Min.Y+144, controls.Max.X, controls.Min.Y+144+ui.DropdownTriggerHeight)),
		modal:      ui.LayoutDialog(size, 340, 20),
		list:       list, track: track,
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
		switch l.modal.Action(g.cursor, clicked) {
		case ui.DialogCancel:
			g.dialog, g.status, g.statusKind = false, "Canceled. Sample state retained.", ui.StatusInfo
		case ui.DialogConfirm:
			g.dialog, g.status, g.statusKind = false, "Sample text reset.", ui.StatusSuccess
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
			g.status, g.statusKind = "Button activated.", ui.StatusInfo
		case inCenter && g.cursor.In(l.buttons[2]):
			g.selected = !g.selected
		case inCenter && g.cursor.In(l.check):
			g.checked = !g.checked
		case inCenter && g.cursor.In(l.dropdown.Trigger()):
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
	g.label(screen, "Component Gallery", image.Pt(12, 17), ui.BodyFontSize)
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
	g.label(screen, "Scroll list", l.inspector.Min.Add(image.Pt(12, 8)), ui.HeadingFontSize)
	for index := range min(l.visibleRows(), listCount-g.offset) {
		start := l.list.Min.Add(image.Pt(0, index*rowHeight))
		bounds := image.Rectangle{Min: start, Max: image.Pt(l.list.Max.X, start.Y+rowHeight-2)}
		g.theme.DrawButton(screen, g.face, bounds, fmt.Sprintf("Item %d", g.offset+index+1), false)
	}
	g.theme.DrawScrollbar(screen, l.scrollbar(g.offset))
	g.theme.DrawStatusBar(screen, g.face, l.status, ui.StatusBar{Context: "Component Gallery", Message: g.status, Kind: g.statusKind, Unsaved: g.input != ""})
	if g.menu {
		for index, option := range options {
			g.theme.DrawDropdownOption(clipped, g.face, l.dropdown, index, option, index == g.option)
		}
	}
	if g.dialog {
		g.theme.DrawDialog(screen, g.face, l.modal, "Reset sample text?", "Reset")
	}
}

func (g *gallery) drawControls(screen *ebiten.Image, l layout) {
	g.label(screen, "Controls Catalog", l.center.Min.Sub(image.Pt(0, g.catalog.offset.Y)), ui.HeadingFontSize)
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
	g.theme.DrawCheckbox(screen, g.face, l.check, "Checkbox", g.checked)
	g.theme.DrawDropdown(screen, g.face, l.dropdown, options[g.option], g.menu)
	fill, input := g.theme.Control, g.input
	if g.focus {
		fill, input = g.theme.Accent, input+"▏"
	} else if input == "" {
		input = "Click or press Tab to type"
	}
	ui.FillRect(screen, l.input, fill)
	if bounds := l.input.Intersect(screen.Bounds()); !bounds.Empty() {
		g.label(screen.SubImage(bounds).(*ebiten.Image), input, l.input.Min.Add(image.Pt(8, 7)), ui.CompactFontSize)
	}
	g.theme.DrawCenteredButton(screen, g.face, l.showDialog, "Open dialog", ui.ButtonDefault, 1)

}

func (g *gallery) label(screen *ebiten.Image, value string, position image.Point, size float64) {
	ui.DrawLabel(screen, &text.GoTextFace{Source: g.face, Size: size}, value, position, g.theme.Text)
}
