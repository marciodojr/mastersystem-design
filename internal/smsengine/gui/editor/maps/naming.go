package maps

import (
	"image"
	"strings"
	"unicode"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/marciodojr/mastersystem-design/internal/frontend/interaction"
	"github.com/marciodojr/mastersystem-design/internal/frontend/ui"
	"github.com/marciodojr/mastersystem-design/internal/romkit/mapui"
)

type mapPrompt struct {
	command, id, value, problem string
	field                       interaction.TextInput
}

func (w *Editor) MapDialogOpen() bool { return w.Rooms.naming.command != "" }

func (w *Editor) CancelBrowser() {
	w.Rooms.naming = mapPrompt{}
	b := &w.Rooms.Browser
	b.Field.Blur()
	b.Resizing = false
	b.Scroll = ui.CanvasScroll{}
}

func (w *Editor) startName(command string) {
	n := mapPrompt{command: command, id: w.nextRoomID()}
	switch command {
	case mapui.Rename:
		n.id, n.value = w.RoomID(w.Rooms.Active), w.RoomName(w.Rooms.Active)
	case mapui.Duplicate:
		n.value = w.RoomName(w.Rooms.Active) + " copy"
	default:
		n.value = n.id
	}
	n.field.SelectAll(n.value)
	w.Rooms.naming = n
}

func (w *Editor) confirmName() {
	n := &w.Rooms.naming
	value := strings.TrimSpace(n.value)
	if value == "" {
		n.problem = "Enter a map name"
		return
	}
	if n.command == mapui.Rename {
		if value != w.RoomName(w.Rooms.Active) {
			w.Room.RecordEdit()
			w.Room.Name = value
		}
	} else if err := w.createRoom(value, n.command == mapui.Duplicate); err != nil {
		n.problem = err.Error()
		return
	}
	w.Rooms.Browser.Query = ""
	w.Rooms.Browser.Reveal = true
	w.CancelBrowser()
}

func (w *Editor) mapDialog(screen *ebiten.Image, p image.Point, clicked bool) {
	n := &w.Rooms.naming
	layout := ui.LayoutDialog(w.ContentBounds().Size(), 490, 105)
	body := layout.Body
	field := image.Rect(body.Min.X, body.Min.Y+28, body.Max.X, body.Min.Y+64)
	if screen == nil {
		if w.Events.Pressed("cancel") || clicked && p.In(layout.Cancel) {
			w.CancelBrowser()
		} else if w.Events.Pressed("confirm") || clicked && p.In(layout.Confirm) {
			if n.command == mapui.Save {
				w.CancelBrowser()
				w.SaveProject()
			} else {
				w.confirmName()
			}
		} else if n.command != mapui.Save {
			next, _ := ui.EditTextInput(w.Face.Source, &n.field, w.Events, field, p, clicked, n.value, 48, unicode.IsPrint)
			if next != n.value {
				n.value, n.problem = next, ""
			}
		}
		if clicked && !w.MapDialogOpen() && w.DismissClick != nil {
			w.DismissClick()
		}
		return
	}
	w.drawMapDialogSurface(screen, layout)
	theme.DrawActionFormat(screen, w.Face.Source, layout.Cancel, ui.IconOnly, "Cancel (Esc)", "Close", ui.SelectionState(false, p.In(layout.Cancel)))
	if n.command == mapui.Save {
		w.Label(screen, "Save the whole project?", body.Min.X, layout.Bounds.Min.Y+12, theme.Text)
		theme.DrawCaption(screen, w.Face.Source, field, n.problem)
		ui.Hint(screen, field, n.problem)
		w.Label(screen, "This includes other maps and shared edits.", body.Min.X, field.Max.Y+6, theme.SecondaryText)
		theme.DrawActionFormat(screen, w.Face.Source, layout.Confirm, ui.IconOnly, "Save project (Enter)", "Save", ui.ButtonSelected)
		return
	}
	title := "New map"
	if n.command == mapui.Rename {
		title = "Rename map"
	} else if n.command == mapui.Duplicate {
		title = "Duplicate map"
	}
	w.Label(screen, title, body.Min.X, layout.Bounds.Min.Y+12, theme.Text)
	theme.DrawCaption(screen, w.Face.Source, image.Rect(body.Min.X, body.Min.Y, body.Max.X, field.Min.Y), "Display name  ·  Room ID "+n.id)
	theme.DrawTextInput(screen, w.Face.Source, field, n.field, n.value, "Map name", true)
	if n.problem != "" {
		msg := image.Rect(body.Min.X, field.Max.Y+4, body.Max.X, body.Max.Y)
		theme.DrawCaption(screen, w.Face.Source, msg, n.problem)
		ui.Hint(screen, msg, n.problem)
	}
	theme.DrawActionFormat(screen, w.Face.Source, layout.Confirm, ui.IconOnly, title+" (Enter)", "Apply", ui.ButtonSelected)
}

func (w *Editor) drawMapDialogSurface(screen *ebiten.Image, layout ui.Dialog) {
	ui.ResetModalCursor(screen)
	shade := theme.Background
	shade.A = 192
	ui.FillRect(screen, screen.Bounds(), shade)
	ui.FillRect(screen, layout.Bounds, theme.Panel)
}
