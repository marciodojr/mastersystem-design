package soundeditor

import (
	"fmt"
	"image"
	"image/color"
	"path/filepath"
	"time"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/text/v2"
	"github.com/hajimehoshi/ebiten/v2/vector"
)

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
	return image.Rect(42, 215+row*42, 239, 252+row*42)
}

func durationBounds(index int) image.Rectangle {
	x := [...]int{670, 728, 848, 906}[index]
	return image.Rect(x, 117, x+50, 152)
}

func toggleBounds(channel int) image.Rectangle {
	y := 207 + channel*99
	return image.Rect(860, y, 946, y+29)
}

func periodBounds(channel int) image.Rectangle {
	y := 244 + channel*99
	return image.Rect(348, y, 493, y+27)
}

func periodButton(channel, index int) image.Rectangle {
	x, y := 501+27*index, 245+channel*99
	return image.Rect(x, y, x+23, y+25)
}

func volumeBounds(channel, level int) image.Rectangle {
	x, y := 611+level*21, 244+channel*99
	return image.Rect(x, y, x+19, y+27)
}

func noiseWaveBounds() image.Rectangle {
	return image.Rect(300, 541, 382, 568)
}

func noiseRateBounds(rate int) image.Rectangle {
	x := 388 + rate*51
	return image.Rect(x, 541, x+46, 568)
}

func (e *editor) Draw(screen *ebiten.Image) {
	screen.Fill(base)
	e.label(screen, "SMS Sound Editor", 24, 19, 30, ink)
	e.label(screen, filepath.Base(e.projectPath), 25, 58, 14, dim)
	play := "Preview"
	if e.player != nil {
		play = "Stop"
	}
	e.button(screen, playButton, play, e.player != nil)
	e.button(screen, saveButton, "Save", e.dirty)
	e.button(screen, reopenButton, "Reopen", false)
	e.button(screen, exportButton, "Export PSG", true)

	fill(screen, image.Rect(24, 98, 256, 621), panel)
	fill(screen, image.Rect(274, 98, 976, 167), panel)
	e.label(screen, "Steps", 42, 111, 22, ink)
	e.label(screen, fmt.Sprintf("%d in effect", len(e.project.Steps)), 43, 144, 14, dim)
	e.button(screen, prevButton, "<", false)
	e.button(screen, nextButton, ">", false)
	e.label(screen, fmt.Sprintf("%d / %d", e.pageStart()/stepsPerPage+1, (len(e.project.Steps)+stepsPerPage-1)/stepsPerPage), 111, 176, 16, dim)
	for row := range stepsPerPage {
		index := e.pageStart() + row
		if index >= len(e.project.Steps) {
			break
		}
		e.button(screen, stepBounds(row), fmt.Sprintf("%02d                   %d fr", index+1, e.project.Steps[index].Frames), index == e.selected)
	}
	e.button(screen, addButton, "Add step", false)
	e.button(screen, removeButton, "Remove", false)
	e.moveButton(screen, moveUpButton, "Move up", e.selected > 0)
	e.moveButton(screen, moveDownButton, "Move down", e.selected+1 < len(e.project.Steps))

	step := &e.project.Steps[e.selected]
	e.label(screen, fmt.Sprintf("Step %d", e.selected+1), 300, 109, 22, ink)
	e.label(screen, "Channels on Hold keep their last settings", 300, 139, 14, dim)
	for index, label := range []string{"-10", "-1", "+1", "+10"} {
		e.button(screen, durationBounds(index), label, false)
	}
	cell := image.Rect(782, 117, 844, 152)
	e.label(screen, fmt.Sprintf("%d", step.Frames), cell.Min.X+5, 124, 16, ink)
	e.label(screen, "Frames", 609, 124, 15, dim)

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
	e.label(screen, status, 25, 628, 15, messageColor)
	if e.dirty {
		e.label(screen, "Unsaved", 901, 628, 15, accent)
	}
}

func (e *editor) moveButton(screen *ebiten.Image, bounds image.Rectangle, caption string, enabled bool) {
	if enabled {
		e.button(screen, bounds, caption, false)
		return
	}
	face := &text.GoTextFace{Source: e.face, Size: 14}
	width, _ := text.Measure(caption, face, 0)
	e.label(screen, caption, bounds.Min.X+(bounds.Dx()-int(width))/2, bounds.Min.Y+(bounds.Dy()-17)/2, 14, dim)
}

func (e *editor) drawChannel(screen *ebiten.Image, channel int, name string) {
	y := 192 + channel*99
	fill(screen, image.Rect(274, y, 976, y+87), panel)
	e.label(screen, name, 300, y+13, 20, ink)
	step := &e.project.Steps[e.selected]
	index := updateIndex(step, channel)
	if index < 0 {
		e.button(screen, toggleBounds(channel), "Hold", false)
		e.label(screen, "Turn on Update to change this channel in this step.", 300, y+49, 14, dim)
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
		e.label(screen, fmt.Sprintf("%d", update.Value), 300, y+55, 15, ink)
		bar := periodBounds(channel)
		fill(screen, bar, control)
		x := bar.Min.X + (update.Value-1)*(bar.Dx()-3)/1022
		fill(screen, image.Rect(x, bar.Min.Y, x+3, bar.Max.Y), accent)
		e.button(screen, periodButton(channel, 0), "-", false)
		e.button(screen, periodButton(channel, 1), "+", false)
	}
	e.label(screen, fmt.Sprintf("Attenuation %d  ·  0 loud, 15 mute", update.Attenuation), 611, y+22, 14, dim)
	for level := range 16 {
		ink := control
		if update.Attenuation == level {
			ink = accent
		}
		fill(screen, volumeBounds(channel, level), ink)
	}
}

func (e *editor) button(screen *ebiten.Image, bounds image.Rectangle, label string, active bool) {
	bg, fg := control, ink
	if active {
		bg, fg = accent, base
	}
	fill(screen, bounds, bg)
	face := &text.GoTextFace{Source: e.face, Size: 14}
	labelWidth, _ := text.Measure(label, face, 0)
	e.label(screen, label, bounds.Min.X+(bounds.Dx()-int(labelWidth))/2, bounds.Min.Y+(bounds.Dy()-17)/2, 14, fg)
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
