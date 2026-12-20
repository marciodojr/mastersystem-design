package ui

import (
	"image"
	"unicode"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/text/v2"
	"github.com/marciodojr/mastersystem-design/internal/frontend/interaction"
)

// Dialog lays out a modal with a body and two actions.
type Dialog struct {
	Bounds, Body, Cancel, Confirm image.Rectangle
}

func LayoutDialog(window image.Point, width, bodyHeight int) Dialog {
	width = min(width, window.X-2*WorkspaceMargin)
	height := 52 + bodyHeight + PanelButtonHeight + 2*PanelPadding
	origin := window.Sub(image.Pt(width, height)).Div(2)
	bounds := image.Rectangle{Min: origin, Max: origin.Add(image.Pt(width, height))}
	body := image.Rect(bounds.Min.X+PanelPadding, bounds.Min.Y+52, bounds.Max.X-PanelPadding, bounds.Min.Y+52+bodyHeight)
	top := body.Max.Y - bounds.Min.Y + PanelPadding
	return Dialog{bounds, body, PanelButtonBounds(bounds, top, 0, 2, PanelButtonHeight), PanelButtonBounds(bounds, top, 1, 2, PanelButtonHeight)}
}

type DialogAction int

// DialogPrompt holds build-time captions independently of modal state.
type DialogPrompt struct{ Title, Message, Confirm string }

func (dialog *ConfirmDialog) Show(prompt DialogPrompt) {
	dialog.Request(prompt.Title, prompt.Message, prompt.Confirm)
}

// ShowWrapped measures the prompt once and keeps the action rectangles in
// sync with its height when the available width changes.
func (dialog *ConfirmDialog) ShowWrapped(prompt DialogPrompt, source *text.GoTextFaceSource, window image.Point) {
	if dialog.Open {
		return
	}
	dialog.Show(prompt)
	dialog.wrapSource = source
	dialog.layout(window)
}

const confirmLineHeight = BodyFontSize + 4

func (dialog *ConfirmDialog) layout(window image.Point) {
	layout := LayoutDialog(window, 560, 68)
	if dialog.wrapSource != nil && (dialog.lines == nil || layout.Body.Dx() != dialog.Dialog.Body.Dx()) {
		face := &text.GoTextFace{Source: dialog.wrapSource, Size: BodyFontSize}
		dialog.lines = nil
		for rest := []rune(dialog.Message); len(rest) > 0; {
			n := fitLabel(face, rest, layout.Body.Dx())
			if n < len(rest) {
				for i := n - 1; i > 0; i-- {
					if unicode.IsSpace(rest[i]) {
						n = i + 1
						break
					}
				}
			}
			dialog.lines = append(dialog.lines, string(rest[:n]))
			rest = rest[n:]
		}
	}
	if height := len(dialog.lines) * confirmLineHeight; height > layout.Body.Dy() {
		layout = LayoutDialog(window, 560, height)
	}
	dialog.Dialog = layout
}

type ConfirmDialog struct {
	wrapSource              *text.GoTextFaceSource
	lines                   []string
	Dialog                  Dialog
	Open                    bool
	Title, Message, Confirm string
}

const (
	DialogPending DialogAction = iota
	DialogCancel
	DialogConfirm
)

// Action reads keyboard and pointer input while the caller owns modal focus.
func (dialog Dialog) Action(in interaction.Input, cursor image.Point, clicked bool) DialogAction {
	switch {
	case in.Pressed("cancel"), clicked && cursor.In(dialog.Cancel):
		return DialogCancel
	case in.Pressed("confirm"), clicked && cursor.In(dialog.Confirm):
		return DialogConfirm
	default:
		return DialogPending
	}
}

func (theme Theme) DrawDialog(screen *ebiten.Image, source *text.GoTextFaceSource, dialog Dialog, title, confirm string) {
	ResetModalCursor(screen)
	shade := theme.Background
	shade.A = 192
	FillRect(screen, screen.Bounds(), shade)
	FillRect(screen, dialog.Bounds, theme.Panel)
	face := &text.GoTextFace{Source: source, Size: HeadingFontSize}
	DrawLabel(screen, face, title, dialog.Bounds.Min.Add(image.Pt(PanelPadding, PanelPadding)), theme.Text)
	if !dialog.Cancel.Empty() {
		theme.DrawCenteredButton(screen, source, dialog.Cancel, "Cancel", ButtonDefault, 1)
	}
	theme.DrawCenteredButton(screen, source, dialog.Confirm, confirm, ButtonSelected, 1)
	Hint(screen, dialog.Cancel, "Close without applying changes")
	Hint(screen, dialog.Confirm, "Confirm · "+confirm)
}

func (dialog *ConfirmDialog) Request(title, message, confirm string) {
	if dialog.Open {
		return
	}
	dialog.wrapSource, dialog.lines = nil, nil
	dialog.Open = true
	dialog.Title, dialog.Message, dialog.Confirm = title, message, confirm
}

func (dialog *ConfirmDialog) Update(in interaction.Input, window image.Point, cursor image.Point, clicked bool) DialogAction {
	if !dialog.Open {
		return DialogPending
	}
	dialog.layout(window)
	action := dialog.Dialog.Action(in, cursor, clicked)
	if action != DialogPending {
		dialog.Open = false
	}
	return action
}

func (theme Theme) DrawConfirmDialog(screen *ebiten.Image, source *text.GoTextFaceSource, dialog ConfirmDialog) {
	if !dialog.Open {
		return
	}
	theme.DrawDialog(screen, source, dialog.Dialog, dialog.Title, dialog.Confirm)
	face := &text.GoTextFace{Source: source, Size: BodyFontSize}
	pos := dialog.Dialog.Body.Min
	if len(dialog.lines) == 0 {
		DrawLabel(screen, face, dialog.Message, pos, theme.Text)
		return
	}
	for _, line := range dialog.lines {
		DrawLabel(screen, face, line, pos, theme.Text)
		pos.Y += confirmLineHeight
	}
}
