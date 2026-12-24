package ui

import (
	"image"
	"image/color"
	"sort"
	"strings"
	"unicode/utf8"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/text/v2"
)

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
	CompactMiddle      bool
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
	message := label + " · " + status.Message
	if status.CompactMiddle {
		message = fitStatusMessage(face, message, right-left)
	}
	DrawLabel(clip, face, message, image.Pt(left, y), tint)
}

// Preserve the action at the start and the destination at the end.
func fitStatusMessage(face *text.GoTextFace, message string, width int) string {
	fits := func(s string) bool { w, _ := text.Measure(s, face, 0); return w <= float64(width) }
	if fits(message) {
		return message
	}
	if !fits("...") {
		return ""
	}
	r := []rune(message)
	// Keep the result (including any excluded draft) before shortening the
	// destination. A balanced split alone can cut through the field name.
	prefix := 0
	if parts := strings.SplitN(message, " · ", 3); len(parts) == 3 {
		prefix = len(r) - utf8.RuneCountInString(parts[2])
	}
	shortened := func(n int) string {
		left := min(n, max(prefix, (n+1)/2))
		return string(r[:left]) + "..." + string(r[len(r)-(n-left):])
	}
	n := sort.Search(len(r), func(i int) bool { return !fits(shortened(i)) })
	return shortened(n - 1)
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
