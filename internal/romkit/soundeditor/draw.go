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
	"github.com/marciodojr/mastersystem-design/internal/frontend/ui"
)

var buttonTheme = ui.DefaultTheme()

func stepBounds(row int) image.Rectangle {
	return ui.PanelButtonBounds(stepsPanel, 117+row*(ui.PanelButtonHeight+ui.PanelButtonGap), 0, 1, ui.PanelButtonHeight)
}

func toggleBounds(channel int) image.Rectangle {
	y := 207 + bodyOffset + channel*99
	right := width - ui.WorkspaceMargin - ui.PanelPadding
	return image.Rect(right-86, y, right, y+ui.PanelButtonHeight)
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
	screen.Fill(buttonTheme.Background)
	if !e.embedded {
		toolbar, _ := ui.LayoutEditorToolbar(image.Pt(width, height))
		e.DrawToolbar(screen, toolbar, e.cursor)
	}
	if e.generation.open {
		e.drawGeneration(screen)
		return
	}
	if !e.embedded {
		e.label(screen, filepath.Base(e.projectPath), ui.PanelPadding, 58, ui.CompactFontSize, buttonTheme.SecondaryText)
	}

	e.drawEffects(screen)
	defer buttonTheme.DrawConfirmDialog(screen, e.face, e.confirmDialog)

	fill(screen, stepsPanel, buttonTheme.Panel)
	content := soundBodyPanel(98+bodyOffset, 69)
	fill(screen, content, buttonTheme.Panel)
	e.label(screen, "Steps", stepsPanel.Min.X+ui.PanelPadding, 111+bodyOffset, ui.TitleFontSize, buttonTheme.Text)
	e.label(screen, fmt.Sprintf("%d in effect", len(e.effect().Steps)), stepsPanel.Min.X+ui.PanelPadding, 144+bodyOffset, ui.CompactFontSize, buttonTheme.SecondaryText)
	e.moveButton(screen, prevButton, "<", e.pageStart() > 0)
	e.moveButton(screen, nextButton, ">", e.pageStart()+stepsPerPage < len(e.effect().Steps))
	e.label(screen, fmt.Sprintf("%d / %d", e.pageStart()/stepsPerPage+1, (len(e.effect().Steps)+stepsPerPage-1)/stepsPerPage), 111, 176+bodyOffset, ui.BodyFontSize, buttonTheme.SecondaryText)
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
	e.label(screen, fmt.Sprintf("Step %d", e.selected+1), content.Min.X+ui.PanelPadding, 109+bodyOffset, ui.TitleFontSize, buttonTheme.Text)
	e.button(screen, loopButton, "Loop preview", e.effect().Loop)
	e.label(screen, "Channels on Hold keep their last settings", content.Min.X+ui.PanelPadding, 139+bodyOffset, ui.CompactFontSize, buttonTheme.SecondaryText)
	e.drawNumber(screen, "Frames", numberControl{field: framesField}, int(step.Frames))

	for channel, name := range []string{"Tone 1", "Tone 2", "Tone 3", "Noise"} {
		e.drawChannel(screen, channel, name)
	}
	messageColor := buttonTheme.SecondaryText
	if e.failed {
		messageColor = buttonTheme.Warning
	}
	status := e.status
	if e.player != nil {
		status = fmt.Sprintf("Playing preview  •  %.2f s", float64(e.player.Position())/float64(time.Second))
	}
	if !e.embedded {
		e.label(screen, status, 25, 628+bodyOffset, ui.CompactFontSize, messageColor)
	}
	if e.dirty {
		e.label(screen, "Unsaved", 901, 628+bodyOffset, ui.CompactFontSize, buttonTheme.Focus)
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
	fill(screen, content, buttonTheme.Panel)
	e.label(screen, name, content.Min.X+ui.PanelPadding, y+13, ui.HeadingFontSize, buttonTheme.Text)
	step := &e.effect().Steps[e.selected]
	index := updateIndex(step, channel)
	if index < 0 {
		e.button(screen, toggleBounds(channel), "Hold", false)
		e.label(screen, "Turn on Update to change this channel in this step.", content.Min.X+ui.PanelPadding, y+49, ui.CompactFontSize, buttonTheme.SecondaryText)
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
		e.drawNumber(screen, "Period", numberControl{periodField, channel}, update.Value)
	}
	e.drawNumber(screen, "Attenuation", numberControl{attenuationField, channel}, update.Attenuation)
}

func (e *editor) drawNumber(screen *ebiten.Image, caption string, number numberControl, value int) {
	position, field, slider := number.bounds()
	e.label(screen, caption, position.X, position.Y, ui.CompactFontSize, buttonTheme.SecondaryText)
	label := strconv.Itoa(value)
	edit := e.numberEdit
	active := edit != nil && edit.control == number
	if active {
		label = edit.text
	}
	e.button(screen, field, label, active && edit.replace)
	if active {
		border := buttonTheme.Focus
		if edit.invalid {
			border = buttonTheme.Warning
		}
		fill(screen, image.Rect(field.Min.X, field.Max.Y-2, field.Max.X, field.Max.Y), border)
	}
	low, high := number.limits()
	if number.field == framesField {
		buttonTheme.DrawSlider(screen, slider, math.Log(float64(value))/math.Log(float64(high)))
		return
	}
	buttonTheme.DrawStepSlider(screen, ui.StepSlider{Bounds: slider, Steps: high - low + 1}, value-low)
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
	ui.DrawLabel(screen, &text.GoTextFace{Source: e.face, Size: float64(size)}, label, image.Pt(x, y), foreground)
}

func fill(screen *ebiten.Image, bounds image.Rectangle, shade color.RGBA) {
	ui.FillRect(screen, bounds, shade)
}
