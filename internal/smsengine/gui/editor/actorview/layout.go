package actorview

import (
	"image"

	"github.com/marciodojr/mastersystem-design/internal/frontend/ui"
)

type Control struct{ Action, Label, ActiveLabel, Hint string }
type Kind int

const (
	Sprite Kind = iota
	Animation
	Entity
)

type Definition struct {
	Kind                     Kind
	Title, Status, Inspector string
	Canvas                   ui.CanvasDefinition
	Controls                 []Control
}

type Layout struct {
	View        *Definition
	Canvas      ui.CanvasPanel
	Toolbar     ui.EditorToolbar
	List, Right image.Rectangle
}

func actorPanelButton(area image.Rectangle, top, column, columns int) image.Rectangle {
	return ui.PanelButtonBounds(area, top, column, columns, ui.PanelButtonHeight)
}

// Keep the pattern sheet, graphic dropdown and timeline clear of button slots.
func (l Layout) ControlBounds(i int) image.Rectangle {
	switch l.View.Kind {
	case Animation:
		columns := 2
		if i == len(l.View.Controls)-1 {
			columns = 1
		}
		return actorPanelButton(l.Right, 38+i/2*(ui.PanelButtonHeight+ui.PanelButtonGap), i%2, columns)
	case Entity:
		if i == 0 {
			return actorPanelButton(l.Right, 40, 0, 1)
		}
		return actorPanelButton(l.Right, FieldsTop+(i-1)*38, 0, 1)
	default:
		if i < 2 {
			return actorPanelButton(l.Right, 36, i, 2)
		}
		if i < 4 {
			return actorPanelButton(l.Right, 202, i-2, 2)
		}
		return actorPanelButton(l.Right, 240+(i-4)*36, 0, 1)
	}
}

func (l Layout) ActionAt(cursor image.Point) string {
	for i, b := range l.View.Controls {
		if cursor.In(l.ControlBounds(i)) {
			return b.Action
		}
	}
	return ""
}
