package actorview

import (
	"image"

	"github.com/marciodojr/mastersystem-design/internal/frontend/interaction"
	"github.com/marciodojr/mastersystem-design/internal/frontend/ui"
)

type Control struct{ Action, Label, ActiveLabel, Hint, Icon, ActiveIcon string }
type Kind int

const (
	Sprite Kind = iota
	Animation
	Entity
)

type Definition struct {
	Eventfields                   []Control
	Collection                    []Control
	Generator                     []Control
	Tools                         []Control
	Kind                          Kind
	Sections                      []string
	EmptyLibrary, NoMatches       string
	Search, ModeHint, GroupSearch string
	Title, Status, Inspector      string
	Canvas                        ui.CanvasDefinition
	Controls                      []Control
}

type Layout struct {
	Strip, Ruler, Markers, Explorer image.Rectangle
	Timeline                        interaction.Timeline
	TrackBar                        ui.Scrollbar
	View                            *Definition
	Canvas                          ui.CanvasPanel
	Tabs                            image.Rectangle
	Toolbar                         ui.EditorToolbar
	List, Right, Bottom, Clip       image.Rectangle
	Panels                          [3]ui.Expansion
	Bar                             ui.Scrollbar
	Groups, FramePicker             bool
}

func actorPanelButton(area image.Rectangle, top, column, columns int) image.Rectangle {
	return ui.PanelButtonBounds(area, top, column, columns, ui.PanelButtonHeight)
}

func (l Layout) ControlBounds(i int) image.Rectangle {
	if l.View.Kind == Entity {
		if i == 0 {
			return actorPanelButton(l.Right, 40, 0, 1)
		}
		return actorPanelButton(l.Right, FieldsTop+(i-1)*38, 0, 1)
	}
	row := func(section, y, col, cols int) image.Rectangle {
		r := l.Panels[section].Content
		if r.Empty() {
			return image.Rectangle{}
		}
		return actorPanelButton(r.Inset(-ui.PanelPadding), ui.PanelPadding+y, col, cols)
	}
	// YAML determines order within each group.
	group := controlGroup(l.View.Controls[i].Action)
	slot := 0
	for _, b := range l.View.Controls[:i] {
		if controlGroup(b.Action) == group {
			slot++
		}
	}
	switch group {
	case "source":
		return row(0, 0, slot, 2)
	case "browser":
		return l.BrowserButton(-1)
	case "toolbar":
		return l.Toolbar.CenteredButton(3+slot, SpriteToolbarCount)
	case "view":
		r := l.Canvas.Header
		x := r.Max.X - (2-slot)*52 - (1-slot)*ui.ToolbarButtonGap
		y := r.Min.Y + (r.Dy()-ui.PanelButtonHeight)/2
		return image.Rect(x, y, x+52, y+ui.PanelButtonHeight)
	case "transport":
		// Align playback and zoom with the track edges and center the frame tools.
		r := image.Rect(l.Strip.Min.X-ui.PanelPadding, l.Strip.Min.Y, l.Strip.Max.X+ui.PanelPadding, l.Strip.Min.Y+ui.IconOnlyButtonSize)
		bar := ui.EditorToolbar{Format: ui.IconOnly, Toolbar: ui.Toolbar{Bounds: r}}
		switch {
		case slot < 7:
			return bar.Left(slot)
		case slot < 11:
			return bar.CenteredButton(slot-7, 4)
		default:
			return bar.Right(12 - slot)
		}
	case "alignment":
		return row(0, 60, slot, 2)
	case "offsets":
		if l.Right.Dy() < 300 {
			return row(1, 36, slot, 2)
		}
		return row(1, 68, slot, 2)
	case "frames":
		return row(1, 0, slot, 1)

	}
	return image.Rectangle{}
}

// BrowserTab switches libraries within Animations without changing workspace mode.
func (l Layout) BrowserTab(sprites bool) image.Rectangle {
	if sprites {
		return image.Rect(125, 8, 207, 38).Add(l.Bottom.Min)
	}
	return image.Rect(9, 8, 119, 38).Add(l.Bottom.Min)
}

// The sprite-only save button precedes the shared browser commands.
func (l Layout) BrowserButton(index int) image.Rectangle {
	size := ui.IconOnlyButtonSize
	at := image.Pt(l.Bottom.Max.X-10-size-(len(ActorLibrary)-index-1)*(size+ui.ToolbarButtonGap), l.Bottom.Min.Y+6)
	return image.Rectangle{Min: at, Max: at.Add(ui.IconOnly.Size())}
}

func (l Layout) ActionAt(cursor image.Point) string {
	for i, b := range l.View.Controls {
		group := controlGroup(b.Action)
		if l.View.Kind != Entity && group != "transport" && group != "toolbar" && group != "view" && group != "browser" && !cursor.In(l.Clip) {
			continue
		}
		if cursor.In(l.ControlBounds(i)) {
			return b.Action
		}
	}
	return ""
}

const SpriteToolbarCount = 6 // Undo, Redo, Grid, Snap, Move pose, Select parts.

func (l Layout) GridButton() image.Rectangle {
	if l.View.Kind == Sprite {
		return l.Toolbar.CenteredButton(2, SpriteToolbarCount)
	}
	return l.Toolbar.GridButton()
}

func controlGroup(action string) string {
	switch action {
	case "save_sprite":
		return "browser"
	case "groups", "tiles":
		return "source"
	case "snap", "move_pose", "select_parts":
		return "toolbar"
	case "fit", "edit":
		return "view"
	case "play", "restart", "loop", "previous", "next", "last", "speed", "farther", "closer", "duplicate", "remove", "earlier", "later":
		return "transport"
	case "anchor", "default":
		return "alignment"
	case "offset", "reset":
		return "offsets"
	case "duration":
		return "frames"

	}
	return action
}
