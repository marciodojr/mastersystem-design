package sound

import (
	"fmt"
	"image"
	"slices"
	"strings"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/text/v2"
	"github.com/marciodojr/mastersystem-design/internal/frontend/interaction"
	"github.com/marciodojr/mastersystem-design/internal/frontend/ui"
	"github.com/marciodojr/mastersystem-design/internal/romkit/sound"
)

func (e *editor) effect() *sound.Effect {
	return &e.project.Effects[e.selectedEffect]
}

func (e *editor) selectEffect(index int) {
	e.gesture.Cancel()
	e.stop()
	e.timeline = timelineState{}
	e.selectedEffect = index
	e.revealEffect()
	e.selected = 0
}

func (e *editor) drawEffectName(screen *ebiten.Image) {
	effectNameField := e.layout().name()
	if e.pianoRoll {
		fill(screen, effectNameField, buttonTheme.Control)
		buttonTheme.DrawCaption(screen, e.face, effectNameField, e.effect().Name)
		return
	}
	ui.CursorTarget(screen, effectNameField, ebiten.CursorShapeText)
	ui.Hint(screen, effectNameField, "Rename this sound effect")
	name := e.effect().Name
	textRight := effectNameField.Max.X - 68
	if e.nameEdit != nil {
		buttonTheme.DrawTextInput(screen, e.face, effectNameField, e.nameInput, *e.nameEdit, "", true)
		return
	}
	fill(screen, effectNameField, buttonTheme.Control)
	e.label(screen, soundLabels["rename"], textRight+6, effectNameField.Min.Y+7, ui.CompactFontSize, buttonTheme.Focus)
	const padding = 10
	available := float64(textRight - effectNameField.Min.X - 2*padding)
	size := ui.CompactFontSize
	face := &text.GoTextFace{Source: e.face, Size: float64(size)}
	if width, _ := text.Measure(name, face, 0); width > available {
		size = int(float64(size) * available / width)
	}
	e.label(screen, name, effectNameField.Min.X+padding, effectNameField.Min.Y+(effectNameField.Dy()-size)/2, size, buttonTheme.Text)
}

func (e *editor) clickEffect(cursor image.Point) bool {
	l := e.layout()
	for i := 0; i < l.capacity() && e.firstEffect+i < len(e.project.Effects); i++ {
		if cursor.In(l.card(i)) {
			e.selectEffect(e.firstEffect + i)
			return true
		}
	}
	action := effectControls.actionAt(cursor, l.effectAction)
	switch {
	case cursor.In(l.arrow(0)):
		e.scrollEffects(-1)
	case cursor.In(l.arrow(1)):
		e.scrollEffects(1)
	case cursor.In(l.name()):
		if e.pianoRoll {
			return true
		}
		name := e.effect().Name
		e.nameEdit = &name
		e.nameInput.SelectAll(name)
		e.report(interaction.ConfirmationHelp("Type a name and press {confirm}, or press {cancel} to cancel."), false)
	case action != "":
		e.execute("effect", action)
	default:
		return false
	}
	return true
}

func (e *editor) moveEffect(destination int) {
	effects := e.project.Effects
	if destination < 0 || destination >= len(effects) {
		return
	}
	from := e.selectedEffect
	effects[from], effects[destination] = effects[destination], effects[from]
	e.selectedEffect = destination
	e.revealEffect()
	e.changed()
	e.report(fmt.Sprintf("Moved %s to position %d", e.effect().Name, destination+1), false)
}

func (e *editor) addEffect() {
	for suffix := len(e.project.Effects) + 1; ; suffix++ {
		name := fmt.Sprintf("Effect %d", suffix)
		if e.project.CheckName(name, -1) != nil {
			continue
		}
		e.project.Effects = append(e.project.Effects, sound.Effect{Name: name, Steps: sound.NewProject().Steps})
		e.selectEffect(len(e.project.Effects) - 1)
		e.changed()
		e.nameEdit = &name
		e.nameInput.SelectAll(name)
		e.report("Enter a name for the new effect.", false)
		return
	}
}

func (e *editor) removeEffect() {
	if e.canRemoveEffect != nil && !e.canRemoveEffect(e.effect().Name) {
		e.report("This effect is used by the project manifest.", true)
		return
	}
	if len(e.project.Effects) == 1 {
		return
	}
	if !e.confirmRemove {
		e.confirmRemove = true
		prompt := removePrompt
		prompt.Message = strings.Replace(prompt.Message, "{effect}", e.effect().Name, 1)
		e.confirmDialog.Show(prompt)
		return
	}
	e.deleteEffect()
}

func (e *editor) deleteEffect() {
	e.confirmDialog.Open = false
	e.confirmRemove = false
	e.project.Effects = slices.Delete(e.project.Effects, e.selectedEffect, e.selectedEffect+1)
	e.selectEffect(min(e.selectedEffect, len(e.project.Effects)-1))
	e.changed()
	e.report("Removed effect.", false)
}

func (e *editor) editName() {
	switch {
	case e.Events.Pressed("cancel"):
		e.nameEdit = nil
		e.report("", false)
		return
	case e.Events.Pressed("confirm"):
		e.commitName()
		return
	}
	*e.nameEdit, _ = ui.EditTextInput(e.face, &e.nameInput, e.Events, e.layout().name(), e.cursor, e.Events.Left.Clicked, *e.nameEdit, 25, nil)
}

func (e *editor) commitEdits() bool {
	return e.commitName() && e.commitNumber()
}

func (e *editor) commitName() bool {
	if e.nameEdit == nil {
		return true
	}
	name := strings.TrimSpace(*e.nameEdit)
	if err := e.project.CheckName(name, e.selectedEffect); err != nil {
		e.report("Effect name: "+err.Error()+". Press Escape to cancel.", true)
		return false
	}
	if name != e.effect().Name {
		if e.renameEffect != nil {
			e.renameEffect(e.effect().Name, name)
		}
		e.effect().Name = name
		e.changed()
	}
	e.nameEdit = nil
	e.report("", false)
	return true
}
