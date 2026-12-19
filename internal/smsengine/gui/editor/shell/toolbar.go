package shell

import (
	"image"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/marciodojr/mastersystem-design/internal/frontend/ui"
	"github.com/marciodojr/mastersystem-design/internal/smsengine/gui/editor/view"
)

func (w *State) EmulatorActionBounds(index int) image.Rectangle {
	bounds := w.EmulatorBounds()
	for itemIndex, item := range EmulatorToolbar.Items {
		if item.Type == "button" {
			if index == 0 {
				return bounds[itemIndex]
			}
			index--
		}
	}
	return image.Rectangle{}
}

// Resolve the same label, icon and availability for drawing, hints and input.
func (w *State) EmulatorControl(item ToolbarItem) (ToolbarItem, bool) {
	playing := w.Playing != nil && w.Playing()
	switch item.Action {
	case "emulator.play":
		if playing {
			item.Action = "emulator.pause"
			item.Label = "Pause"
			item.Icon = "Pause"
		}
	case "project.build_and_play":
		return item, !playing
	case "emulator.restart":
		return item, playing
	}
	return item, true
}

const ToolbarDropdownInset = 16

// toolbarDropdown places a menu in the right-hand group, counting from the right.
func ToolbarDropdown(bar image.Rectangle, width, fromRight int) ui.Dropdown {
	right := bar.Max.X - ToolbarDropdownInset - fromRight*(width+ui.PanelButtonGap)
	return ui.NewDropdown(image.Rect(right-width, bar.Min.Y, right, bar.Max.Y))
}

func (w *State) DrawWorkspaceToolbar(screen *ebiten.Image) {
	if w.Tab == MapTab {
		return // Map draws its configured toolbar in the editor surface.
	}
	toolbar := w.SecondaryToolbar()
	ui.FillRect(screen, toolbar.Bounds, theme.Panel)
	if w.Tab == PlayTab {
		bounds := w.EmulatorBounds()
		for i, item := range EmulatorToolbar.Items {
			switch item.Type {
			case "button":
				item, enabled := w.EmulatorControl(item)
				state := ui.ButtonDisabled
				if enabled {
					state = ui.SelectionState(item.Variant == "primary", w.DrawCursor(screen).In(bounds[i]))
				}
				theme.DrawActionFormat(screen, w.Face.Source, bounds[i], toolbar.Format, item.Label, item.Icon, state)
			case "separator":
				ui.FillRect(screen, bounds[i], theme.Border)
			}
		}
	}
}

func (w *State) EmulatorBounds() []image.Rectangle {
	return EmulatorToolbarLayout(EmulatorToolbar, w.SecondaryToolbar()).items
}

func (w *State) DrawHistoryButton(screen *ebiten.Image, rect image.Rectangle, redo, enabled bool, label string) {
	state := ui.ButtonDisabled
	if enabled {
		state = ui.ButtonDefault
		if w.DrawCursor(screen).In(rect) {
			state = ui.ButtonHovered
		}
	}
	theme.DrawHistoryButton(screen, w.Face.Source, rect, ui.IconOnly, label, redo, state)
	if w.Tab != PlayTab && w.Tab != LogTab && ui.Hovered(screen, rect) {
		ui.Hint(screen, rect, view.HistoryHint(label, redo))
	}
}
