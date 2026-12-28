package sound

import (
	"fmt"
	"image"
	"image/color"
	"math"
	"strconv"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/text/v2"
	"github.com/marciodojr/mastersystem-design/internal/frontend/ui"
)

var buttonTheme = ui.DefaultTheme()

func (e *editor) Draw(screen *ebiten.Image) { e.DrawAtScale(screen, 1) }

func (e *editor) DrawAtScale(screen *ebiten.Image, scale float64) {
	e.drawScale = scale
	screen.Fill(buttonTheme.Background)
	defer buttonTheme.DrawConfirmDialog(screen, e.face, e.confirmDialog)
	l := e.layout()
	fill(screen, l.rail, buttonTheme.Panel)
	for i, m := range soundModes {
		r := l.mode(i)
		state := ui.ButtonDefault
		if e.mode() == m.action {
			state = ui.ButtonSelected
		} else if e.cursor.In(r) {
			state = ui.ButtonHovered
		}
		buttonTheme.DrawIconButton(screen, e.face, r, m.label, state, func(x, y float32, tint color.Color) { ui.DrawModeIcon(screen, m.action, x, y, tint) })
		ui.Hint(screen, r, m.hint)
	}
	e.module.panels[e.mode()].draw(screen, l)
}

func (e *editor) drawEditor(screen *ebiten.Image, l soundLayout) {
	e.drawSteps(screen, l)
	fill(screen, l.inspector, buttonTheme.Panel)
	e.label(screen, e.stepTitle(), l.inspector.Min.X+12, l.inspector.Min.Y+7, ui.HeadingFontSize, buttonTheme.Text)
	if e.pianoRoll {
		e.drawRollInspector(screen, l)
		e.drawEffects(screen, l)
		return
	}
	e.drawNumber(screen, soundLabels["frames"], numberControl{field: framesField}, int(e.effect().Steps[e.selected].Frames))
	for i, name := range trackNames {
		e.drawChannel(screen, i, name)
	}
	e.drawEffects(screen, l)
}

func (e *editor) drawSteps(screen *ebiten.Image, l soundLayout) {
	e.drawTimeline(screen, l)
	if e.pianoRoll {
		buttonTheme.DrawCaption(screen, e.face, ui.PanelButtonBounds(l.panel.Bounds, l.panel.Bounds.Dy()-40, 0, 1, 30), "Read-only · switch to PSG Timeline to edit")
		return
	}
	for i, c := range stepControls {
		enabled := e.enabled("step", c.action)
		e.moveButton(screen, l.stepAction(i), c.label, enabled)
		ui.Hint(screen, l.stepAction(i), c.hint)
	}
}

func (e *editor) drawEffects(screen *ebiten.Image, l soundLayout) {
	fill(screen, l.browser, buttonTheme.Panel)
	e.drawEffectName(screen)
	for i, c := range effectControls {
		enabled := e.enabled("effect", c.action)
		e.moveButton(screen, l.effectAction(i), c.label, enabled)
		ui.Hint(screen, l.effectAction(i), c.hint)
	}
	e.drawCards(screen, l)
}
func (e *editor) drawCards(screen *ebiten.Image, l soundLayout) {
	effects, first, selected := e.browserSource()
	e.moveButton(screen, l.arrow(0), soundLabels["previous"], first > 0)
	e.moveButton(screen, l.arrow(1), soundLabels["next"], first+l.capacity() < len(effects))
	for i := 0; i < l.capacity() && first+i < len(effects); i++ {
		idx := first + i
		effect := effects[idx]
		r := l.card(i)
		ui.Pointer(screen, r)
		ui.Hint(screen, r, "Select sound effect · "+effect.Name)
		shade := buttonTheme.Control
		if idx == selected {
			shade = buttonTheme.Accent
		} else if e.cursor.In(r) {
			shade = buttonTheme.Hover
		}
		fill(screen, r, shade)
		if idx == selected {
			fill(screen, image.Rect(r.Min.X, r.Min.Y, r.Max.X, r.Min.Y+2), buttonTheme.Focus)
		}
		if e.generation.open {
			play := l.cardPlay(i)
			state := ui.ButtonDefault
			if e.cursor.In(play) {
				state = ui.ButtonHovered
			}
			icon := "Preview"
			if idx == selected && e.playing() {
				icon = "Stop"
				state = ui.ButtonSelected
			}
			buttonTheme.DrawActionFormat(screen, e.face, play, ui.IconOnly, icon, icon, state)
			r.Max.X = play.Min.X
		}
		r.Min.X += 9
		r.Max.X -= 5
		mid := r.Min.Y + r.Dy()/2
		buttonTheme.DrawCaption(screen, e.face, image.Rect(r.Min.X, r.Min.Y, r.Max.X, mid), effect.Name)
		wave := image.Rect(max(r.Min.X+65, r.Max.X-62), mid, r.Max.X, r.Max.Y-3)
		e.drawWave(screen, idx, wave, 0, wave.Dx())
		r.Max.X = wave.Min.X - 3
		frames := 0
		for _, step := range effect.Steps {
			frames += int(step.Frames)
		}
		buttonTheme.DrawCaption(screen, e.face, image.Rect(r.Min.X, mid, r.Max.X, r.Max.Y), fmt.Sprintf("%d fr", frames))
	}
}

func (e *editor) moveButton(screen *ebiten.Image, bounds image.Rectangle, caption string, enabled bool) {
	if enabled {
		e.button(screen, bounds, caption, false)
		return
	}
	buttonTheme.DrawCenteredButton(screen, e.face, bounds, caption, ui.ButtonDisabled, e.drawScale)
}

func (e *editor) drawChannel(screen *ebiten.Image, channel int, name string) {
	l := e.layout()
	y := l.channelY(channel)
	fill(screen, image.Rect(l.inspector.Min.X+12, y-6, l.inspector.Max.X-12, y-5), buttonTheme.Border)
	if channel == e.timeline.channel {
		fill(screen, image.Rect(l.inspector.Min.X, y, l.inspector.Min.X+4, y+28), trackColors[channel])
	}
	e.label(screen, name, l.inspector.Min.X+12, y+3, ui.BodyFontSize, trackColors[channel])
	step := &e.effect().Steps[e.selected]
	state := e.sequence()[e.selected].channels[channel]
	if state.known {
		detail := ""
		if channel < 3 {
			detail = pitch(state.Value)
		} else if state.Value&3 == 3 {
			detail = "Clock: Tone 3"
		}
		buttonTheme.DrawCaption(screen, e.face, image.Rect(l.inspector.Min.X+84, y, l.toggle(channel).Min.X-3, y+28), detail)
	}
	index := updateIndex(step, channel)
	if index < 0 {
		e.button(screen, l.toggle(channel), soundLabels["hold"], false)
		ui.Hint(screen, l.toggle(channel), "Set new values for "+name+" in this step")
		e.label(screen, state.description(), l.inspector.Min.X+12, y+49, ui.CompactFontSize, buttonTheme.SecondaryText)
		return
	}
	e.button(screen, l.toggle(channel), soundLabels["update"], true)
	ui.Hint(screen, l.toggle(channel), "Keep the previous values for "+name+" in this step")
	update := step.Updates[index]
	if channel == 3 {
		wave := soundLabels["periodic"]
		if update.Value&4 != 0 {
			wave = soundLabels["white"]
		}
		e.button(screen, l.wave(), wave, false)
		ui.Hint(screen, l.wave(), "Switch between periodic and white noise")
		for index, label := range []string{"16", "32", "64", "Tone 3"} {
			e.button(screen, l.rate(index), label, update.Value&3 == index)
			ui.Hint(screen, l.rate(index), "Set the noise clock to "+label)
		}
	} else {
		e.drawNumber(screen, soundLabels["period"], numberControl{periodField, channel}, update.Value)
	}
	e.drawNumber(screen, soundLabels["attenuation"], numberControl{attenuationField, channel}, update.Attenuation)
}

func (e *editor) drawNumber(screen *ebiten.Image, caption string, number numberControl, value int) {
	position, field, slider := e.layout().number(number)
	e.label(screen, caption, position.X, position.Y, ui.CompactFontSize, buttonTheme.SecondaryText)
	edit := e.numberEdit
	active := edit != nil && edit.control == number
	if active {
		buttonTheme.DrawTextInput(screen, e.face, field, edit.input, edit.text, "", true)
	} else {
		e.button(screen, field, strconv.Itoa(value), false)
	}
	ui.CursorTarget(screen, field, ebiten.CursorShapeText)
	ui.Hint(screen, field, "Enter a value for "+caption)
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
	} else {
		buttonTheme.DrawStepSlider(screen, ui.StepSlider{Bounds: slider, Steps: high - low + 1}, value-low)
	}
	if ui.Hovered(screen, slider) {
		ui.Hint(screen, slider, fmt.Sprintf("Adjust %s from %d to %d", caption, low, high))
	}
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
