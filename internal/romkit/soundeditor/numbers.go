package soundeditor

import (
	"fmt"
	"image"
	"math"
	"strconv"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/inpututil"
	"github.com/marciodojr/mastersystem-design/internal/frontend/ui"
)

type numberField uint8

const (
	framesField numberField = iota
	periodField
	attenuationField
)

type numberControl struct {
	field   numberField
	channel int
}

type numberEdit struct {
	control numberControl
	text    string
	replace bool
	invalid bool
}

func (control numberControl) limits() (minimum, maximum int) {
	switch control.field {
	case framesField:
		return 1, 65535
	case periodField:
		return 1, 1023
	default:
		return 0, 15
	}
}

func (e *editor) clickNumber(cursor image.Point) bool {
	if e.beginNumberControl(numberControl{field: framesField}, cursor) {
		return true
	}
	step := &e.effect().Steps[e.selected]
	for channel := range 4 {
		if updateIndex(step, channel) < 0 {
			continue
		}
		if channel < 3 && e.beginNumberControl(numberControl{periodField, channel}, cursor) {
			return true
		}
		if e.beginNumberControl(numberControl{attenuationField, channel}, cursor) {
			return true
		}
	}
	return false
}

func (e *editor) beginNumberControl(control numberControl, cursor image.Point) bool {
	_, field, slider := e.layout().number(control)
	switch {
	case cursor.In(field):
		e.numberEdit = &numberEdit{control: control, text: strconv.Itoa(e.number(control)), replace: true}
	case cursor.In(slider):
		e.beginAdjustment(control, cursor, func(x int) { e.dragNumber(control, x) })
	default:
		return false
	}
	return true
}

func (e *editor) number(control numberControl) int {
	step := &e.effect().Steps[e.selected]
	switch control.field {
	case framesField:
		return int(step.Frames)
	case periodField:
		return step.Updates[updateIndex(step, control.channel)].Value
	default:
		return step.Updates[updateIndex(step, control.channel)].Attenuation
	}
}

func (e *editor) setNumber(control numberControl, value int) {
	step := &e.effect().Steps[e.selected]
	switch control.field {
	case framesField:
		if step.Frames != uint16(value) {
			step.Frames = uint16(value)
			e.changed()
		}
	case periodField:
		e.set(&step.Updates[updateIndex(step, control.channel)].Value, value)
	default:
		e.set(&step.Updates[updateIndex(step, control.channel)].Attenuation, value)
	}
}

// Capture the initial value before sampling the pointer. Both controls keep
// clamping at their limits when the pointer leaves the active region.
func (e *editor) beginAdjustment(control numberControl, at image.Point, drag func(int)) {
	before, dirty, revision := e.number(control), e.dirty, e.editRevision
	e.waves.cancelJob()
	e.gesture.Begin(at, func(p image.Point) { drag(p.X) }, func(commit bool) {
		if !commit {
			e.setNumber(control, before)
			e.dirty, e.editRevision = dirty, revision
		}
		if e.timeline.drag != nil {
			e.timeline.drag = nil
			e.selectStep(e.selected)
		}
	})
}

func (e *editor) dragNumber(control numberControl, x int) {
	_, _, slider := e.layout().number(control)
	offset := min(slider.Dx()-1, max(0, x-slider.Min.X))
	low, high := control.limits()
	position := float64(offset) / float64(slider.Dx()-1)
	var value int
	switch control.field {
	case framesField:
		// Give short effects more space on the slider while preserving the full range.
		value = int(math.Round(math.Pow(float64(high), position)))
	default:
		value = low + (ui.StepSlider{Bounds: slider, Steps: high - low + 1}).StepAt(x)
	}
	e.setNumber(control, value)
}

func (e *editor) editNumber() {
	edit := e.numberEdit
	switch {
	case inpututil.IsKeyJustPressed(ebiten.KeyEscape):
		e.numberEdit = nil
		if edit.invalid {
			e.report("", false)
		}
		return
	case inpututil.IsKeyJustPressed(ebiten.KeyEnter) || inpututil.IsKeyJustPressed(ebiten.KeyNumpadEnter):
		e.commitNumber()
		return
	case inpututil.IsKeyJustPressed(ebiten.KeyA) && (ebiten.IsKeyPressed(ebiten.KeyControl) || ebiten.IsKeyPressed(ebiten.KeyMeta)):
		edit.replace = true
	case inpututil.IsKeyJustPressed(ebiten.KeyBackspace):
		if edit.replace {
			edit.text = ""
		} else if len(edit.text) != 0 {
			edit.text = edit.text[:len(edit.text)-1]
		}
		edit.replace = false
	}
	_, high := edit.control.limits()
	maxDigits := len(strconv.Itoa(high)) + 1
	for _, char := range ebiten.AppendInputChars(nil) {
		if char < '0' || char > '9' {
			continue
		}
		if edit.replace {
			edit.text = ""
			edit.replace = false
		}
		if len(edit.text) < maxDigits {
			edit.text += string(char)
		}
	}
}

func (e *editor) commitNumber() bool {
	edit := e.numberEdit
	if edit == nil {
		return true
	}
	low, high := edit.control.limits()
	value, err := strconv.Atoi(edit.text)
	if err != nil || value < low || value > high {
		edit.invalid = true
		e.report(fmt.Sprintf("Enter a number from %d to %d, or press Escape to cancel.", low, high), true)
		return false
	}
	e.setNumber(edit.control, value)
	e.numberEdit = nil
	if edit.invalid {
		e.report("", false)
	}
	return true
}
