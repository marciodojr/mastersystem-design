package smsengine

import (
	"image"

	"github.com/marciodojr/mastersystem-design/internal/frontend/ui"
)

type actorControl struct{ Action, Label, ActiveLabel string }
type actorViewDefinition struct {
	Title, Status, Inspector string
	Canvas                   ui.CanvasDefinition
	Controls                 []actorControl
}

func (w *workspace) actorView() *actorViewDefinition {
	if w.tab == entitiesTab {
		return &generatedEntityView
	}
	if w.actors.animationMode {
		return &generatedAnimationView
	}
	return &generatedSpriteView
}

// Keep the pattern sheet, graphic dropdown and timeline clear of button slots.
func (l actorLayout) controlBounds(i int) image.Rectangle {
	switch l.view {
	case &generatedAnimationView:
		columns := 2
		if i == len(l.view.Controls)-1 {
			columns = 1
		}
		return actorPanelButton(l.right, 38+i/2*(ui.PanelButtonHeight+ui.PanelButtonGap), i%2, columns)
	case &generatedEntityView:
		if i == 0 {
			return actorPanelButton(l.right, 40, 0, 1)
		}
		return actorPanelButton(l.right, entityFieldsTop+(i-1)*38, 0, 1)
	default:
		if i < 2 {
			return actorPanelButton(l.right, 36, i, 2)
		}
		if i < 4 {
			return actorPanelButton(l.right, 202, i-2, 2)
		}
		return actorPanelButton(l.right, 240+(i-4)*36, 0, 1)
	}
}

func (l actorLayout) actionAt(cursor image.Point) string {
	for i, b := range l.view.Controls {
		if cursor.In(l.controlBounds(i)) {
			return b.Action
		}
	}
	return ""
}
