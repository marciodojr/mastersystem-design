package soundeditor

import (
	"fmt"
	"image"
	"image/color"
	"math"
	"path/filepath"
	"strconv"
	"time"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/text/v2"
	"github.com/hajimehoshi/ebiten/v2/vector"
	"github.com/marciodojr/mastersystem-design/internal/frontend/ui"
)

var buttonTheme = ui.DefaultTheme()

var (
	ink        = color.RGBA{239, 244, 253, 255}
	dim        = color.RGBA{163, 178, 202, 255}
	base       = color.RGBA{18, 23, 35, 255}
	panel      = color.RGBA{26, 34, 51, 255}
	control    = color.RGBA{43, 55, 76, 255}
	accent     = color.RGBA{153, 235, 198, 255}
	errorColor = color.RGBA{255, 162, 157, 255}
)

func stepBounds(row int) image.Rectangle {
	return ui.PanelButtonBounds(stepsPanel, 117+row*(ui.PanelButtonHeight+ui.PanelButtonGap), 0, 1, ui.PanelButtonHeight)
}

func durationBounds(index int) image.Rectangle {
	x := 668 + index*51
	return image.Rect(x, 105+bodyOffset, x+47, 132+bodyOffset)
}

func toggleBounds(channel int) image.Rectangle {
	y := 207 + bodyOffset + channel*99
	right := width - ui.WorkspaceMargin - ui.PanelPadding
	return image.Rect(right-86, y, right, y+ui.PanelButtonHeight)
}

func periodButton(channel, index int) image.Rectangle {
	x, y := 501+27*index, 245+bodyOffset+channel*99
	return image.Rect(x, y, x+23, y+25)
}

func volumeBounds(channel, level int) image.Rectangle {
	x, y := 611+level*21, 244+bodyOffset+channel*99
	return image.Rect(x, y, x+19, y+27)
}

func noiseWaveBounds() image.Rectangle {
	return image.Rect(300, 541+bodyOffset, 382, 568+bodyOffset)
}

func noiseRateBounds(rate int) image.Rectangle {
	x := 388 + rate*51
	return image.Rect(x, 541+bodyOffset, x+46, 568+bodyOffset)
}

func (e *editor) Draw(screen *ebiten.Image) {
	e.DrawAtScale(screen, 1)
}

// DrawAtScale draws a surface that the workspace composites at scale.
func (e *editor) DrawAtScale(screen *ebiten.Image, scale float64) {
	e.drawScale = scale
	screen.Fill(base)
	if !e.embedded {
		toolbar, _ := ui.LayoutEditorToolbar(image.Pt(width, height))
		e.DrawToolbar(screen, toolbar, e.cursor)
	}
	if e.generation.open {
		e.drawGeneration(screen)
		return
	}
	if !e.embedded {
		e.label(screen, filepath.Base(e.projectPath), ui.PanelPadding, 58, 14, dim)
	}

	e.drawEffects(screen)

	fill(screen, stepsPanel, panel)
	content := soundBodyPanel(98+bodyOffset, 69)
	fill(screen, content, panel)
	e.label(screen, "Steps", stepsPanel.Min.X+ui.PanelPadding, 111+bodyOffset, 22, ink)
	e.label(screen, fmt.Sprintf("%d in effect", len(e.effect().Steps)), stepsPanel.Min.X+ui.PanelPadding, 144+bodyOffset, 14, dim)
	e.moveButton(screen, prevButton, "<", e.pageStart() > 0)
	e.moveButton(screen, nextButton, ">", e.pageStart()+stepsPerPage < len(e.effect().Steps))
	e.label(screen, fmt.Sprintf("%d / %d", e.pageStart()/stepsPerPage+1, (len(e.effect().Steps)+stepsPerPage-1)/stepsPerPage), 111, 176+bodyOffset, 16, dim)
	for row := range stepsPerPage {
		index := e.pageStart() + row
		if index >= len(e.effect().Steps) {
			break
		}
		e.button(screen, stepBounds(row), fmt.Sprintf("%02d                   %d fr", index+1, e.effect().Steps[index].Frames), index == e.selected)
	}
	e.button(screen, addButton, "Add step", false)
	e.button(screen, removeButton, "Remove", false)
	e.moveButton(screen, moveUpButton, "Move up", e.selected > 0)
	e.moveButton(screen, moveDownButton, "Move down", e.selected+1 < len(e.effect().Steps))

	step := &e.effect().Steps[e.selected]
	e.label(screen, fmt.Sprintf("Step %d", e.selected+1), content.Min.X+ui.PanelPadding, 109+bodyOffset, 22, ink)
	e.button(screen, loopButton, "Loop preview", e.effect().Loop)
	e.label(screen, "Channels on Hold keep their last settings", content.Min.X+ui.PanelPadding, 139+bodyOffset, 14, dim)
	for index, label := range []string{"-10", "-1", "+1", "+10"} {
		e.button(screen, durationBounds(index), label, false)
	}
	e.label(screen, "Frames", 609, 110+bodyOffset, 15, dim)
	e.drawNumber(screen, numberControl{field: framesField}, int(step.Frames))

	for channel, name := range []string{"Tone 1", "Tone 2", "Tone 3", "Noise"} {
		e.drawChannel(screen, channel, name)
	}
	messageColor := dim
	if e.failed {
		messageColor = errorColor
	}
	status := e.status
	if e.player != nil {
		status = fmt.Sprintf("Playing preview  •  %.2f s", float64(e.player.Position())/float64(time.Second))
	}
	if !e.embedded {
		e.label(screen, status, 25, 628+bodyOffset, 15, messageColor)
	}
	if e.dirty {
		e.label(screen, "Unsaved", 901, 628+bodyOffset, 15, accent)
	}
}

func (e *editor) moveButton(screen *ebiten.Image, bounds image.Rectangle, caption string, enabled bool) {
	if enabled {
		e.button(screen, bounds, caption, false)
		return
	}
	buttonTheme.DrawCenteredButton(screen, e.face, bounds, caption, ui.ButtonDisabled, e.drawScale)
}

func soundBodyPanel(top, height int) image.Rectangle {
	return image.Rect(stepsPanel.Max.X+ui.WorkspacePanelGap, top, width-ui.WorkspaceMargin, top+height)
}

func (e *editor) drawChannel(screen *ebiten.Image, channel int, name string) {
	y := 192 + bodyOffset + channel*99
	content := soundBodyPanel(y, 87)
	fill(screen, content, panel)
	e.label(screen, name, content.Min.X+ui.PanelPadding, y+13, 20, ink)
	step := &e.effect().Steps[e.selected]
	index := updateIndex(step, channel)
	if index < 0 {
		e.button(screen, toggleBounds(channel), "Hold", false)
		e.label(screen, "Turn on Update to change this channel in this step.", content.Min.X+ui.PanelPadding, y+49, 14, dim)
		return
	}
	e.button(screen, toggleBounds(channel), "Update", true)
	update := step.Updates[index]
	if channel == 3 {
		wave := "Periodic"
		if update.Value&4 != 0 {
			wave = "White"
		}
		e.button(screen, noiseWaveBounds(), wave, false)
		for index, label := range []string{"16", "32", "64", "Tone 3"} {
			e.button(screen, noiseRateBounds(index), label, update.Value&3 == index)
		}
	} else {
		e.drawNumber(screen, numberControl{periodField, channel}, update.Value)
		e.button(screen, periodButton(channel, 0), "-", false)
		e.button(screen, periodButton(channel, 1), "+", false)
	}
	e.label(screen, "Attenuation  ·  0 loud, 15 mute", 611, y+22, 14, dim)
	e.drawNumber(screen, numberControl{attenuationField, channel}, update.Attenuation)
}

func (e *editor) drawNumber(screen *ebiten.Image, number numberControl, value int) {
	field, slider := number.bounds()
	label := strconv.Itoa(value)
	edit := e.numberEdit
	active := edit != nil && edit.control == number
	if active {
		label = edit.text
	}
	e.button(screen, field, label, active && edit.replace)
	if active {
		border := accent
		if edit.invalid {
			border = errorColor
		}
		fill(screen, image.Rect(field.Min.X, field.Max.Y-2, field.Max.X, field.Max.Y), border)
	}
	if number.field == attenuationField {
		for level := range 16 {
			background := control
			if value == level {
				background = accent
			}
			fill(screen, volumeBounds(number.channel, level), background)
		}
		return
	}
	low, high := number.limits()
	position := float64(value-low) / float64(high-low)
	if number.field == framesField {
		position = math.Log(float64(value)) / math.Log(float64(high))
	}
	fill(screen, slider, control)
	x := slider.Min.X + int(math.Round(position*float64(slider.Dx()-3)))
	fill(screen, image.Rect(x, slider.Min.Y, x+3, slider.Max.Y), accent)
}

func (e *editor) button(screen *ebiten.Image, bounds image.Rectangle, label string, active bool) {
	state := ui.ButtonDefault
	switch {
	case active:
		state = ui.ButtonSelected
	case e.cursor.In(bounds):
		state = ui.ButtonHovered
	}
	buttonTheme.DrawCenteredButton(screen, e.face, bounds, label, state, e.drawScale)
}

func (e *editor) label(screen *ebiten.Image, label string, x, y, size int, foreground color.RGBA) {
	options := &text.DrawOptions{}
	options.GeoM.Translate(float64(x), float64(y))
	options.ColorScale.ScaleWithColor(foreground)
	text.Draw(screen, label, &text.GoTextFace{Source: e.face, Size: float64(size)}, options)
}

func fill(screen *ebiten.Image, bounds image.Rectangle, ink color.RGBA) {
	vector.FillRect(screen, float32(bounds.Min.X), float32(bounds.Min.Y), float32(bounds.Dx()), float32(bounds.Dy()), ink, false)
}
