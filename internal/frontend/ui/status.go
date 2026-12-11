package ui

import (
	"image"
	"image/color"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/text/v2"
)

const StatusBarHeight = 30

type StatusKind int

const (
	StatusInfo StatusKind = iota
	StatusProgress
	StatusSuccess
	StatusWarning
	StatusError
)

// StatusBar presents the current operation alongside persistent workspace state.
type StatusBar struct {
	Context, Message   string
	Kind               StatusKind
	Unsaved, ROMLoaded bool
}

func (theme Theme) DrawStatusBar(screen *ebiten.Image, source *text.GoTextFaceSource, bounds image.Rectangle, status StatusBar) {
	FillRect(screen, bounds, theme.Panel)
	face := &text.GoTextFace{Source: source, Size: CompactFontSize}
	y := bounds.Min.Y + (bounds.Dy()-CompactFontSize-4)/2
	left, right := bounds.Min.X+PanelPadding, bounds.Max.X-PanelPadding
	if status.Unsaved {
		right = drawStatusIndicator(screen, face, right, y, "Unsaved", theme.Caution)
	}
	if status.ROMLoaded {
		right = drawStatusIndicator(screen, face, right, y, "ROM loaded", theme.SecondaryText)
	}
	if status.Context != "" {
		contextWidth := min(220, max(0, (right-left)/3))
		if contextWidth > 0 {
			clip := screen.SubImage(image.Rect(left, bounds.Min.Y, left+contextWidth, bounds.Max.Y)).(*ebiten.Image)
			DrawLabel(clip, face, status.Context, image.Pt(left, y), theme.Text)
			left += contextWidth + PanelPadding
		}
	}
	if status.Message == "" || left >= right {
		return
	}
	label, tint := theme.statusAppearance(status.Kind)
	clip := screen.SubImage(image.Rect(left, bounds.Min.Y, right, bounds.Max.Y)).(*ebiten.Image)
	DrawLabel(clip, face, label+" · "+status.Message, image.Pt(left, y), tint)
}

func drawStatusIndicator(screen *ebiten.Image, face *text.GoTextFace, right, y int, label string, tint color.Color) int {
	width, _ := text.Measure(label, face, 0)
	x := right - int(width+.5)
	DrawLabel(screen, face, label, image.Pt(x, y), tint)
	return x - 2*PanelPadding
}

func (theme Theme) statusAppearance(kind StatusKind) (string, color.Color) {
	switch kind {
	case StatusProgress:
		return "In progress", theme.Focus
	case StatusSuccess:
		return "Success", theme.Success
	case StatusWarning:
		return "Warning", theme.Caution
	case StatusError:
		return "Error", theme.Warning
	default:
		return "Info", theme.Focus
	}
}
