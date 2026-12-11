package soundeditor

import (
	"fmt"
	"image"
	"path/filepath"
	"slices"
	"strings"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/inpututil"
	"github.com/hajimehoshi/ebiten/v2/text/v2"
	"github.com/marciodojr/mastersystem-design/internal/frontend/ui"
	"github.com/marciodojr/mastersystem-design/internal/romkit/sound"
)

var (
	previousEffectButton = image.Rect(102, 96, 136, 126)
	effectNameField      = image.Rect(143, 96, 427, 126)
	nextEffectButton     = image.Rect(434, 96, 468, 126)
	addEffectButton      = image.Rect(550, 96, 649, 126)
	removeEffectButton   = image.Rect(657, 96, 768, 126)
	moveEffectLeft       = image.Rect(776, 96, 863, 126)
	moveEffectRight      = image.Rect(871, 96, 958, 126)
)

func (e *editor) effect() *sound.Effect {
	return &e.project.Effects[e.selectedEffect]
}

func (e *editor) selectEffect(index int) {
	e.stop()
	e.selectedEffect = index
	e.selected = 0
	e.sliderDrag = nil
}

func (e *editor) drawEffects(screen *ebiten.Image) {
	fill(screen, image.Rect(24, 84, 976, 138), buttonTheme.Panel)
	e.label(screen, "Effects", 42, 102, ui.BodyFontSize, buttonTheme.Text)
	e.moveButton(screen, previousEffectButton, "<", e.selectedEffect > 0)
	e.moveButton(screen, nextEffectButton, ">", e.selectedEffect+1 < len(e.project.Effects))
	e.drawEffectName(screen)
	e.label(screen, fmt.Sprintf("%d / %d", e.selectedEffect+1, len(e.project.Effects)), 478, 102, ui.BodyFontSize, buttonTheme.SecondaryText)
	e.button(screen, addEffectButton, "Add effect", false)
	e.moveButton(screen, removeEffectButton, "Remove effect", len(e.project.Effects) > 1)
	e.moveButton(screen, moveEffectLeft, "Move left", e.selectedEffect > 0)
	e.moveButton(screen, moveEffectRight, "Move right", e.selectedEffect+1 < len(e.project.Effects))
}

func (e *editor) drawEffectName(screen *ebiten.Image) {
	name := e.effect().Name
	textRight := effectNameField.Max.X - 68
	foreground, background := buttonTheme.Text, buttonTheme.Control
	if e.nameEdit != nil {
		name = *e.nameEdit
		textRight = effectNameField.Max.X
		if e.replaceName {
			foreground, background = buttonTheme.Background, buttonTheme.Focus
		}
	}
	fill(screen, effectNameField, background)
	if e.nameEdit == nil {
		e.label(screen, "Rename", textRight+6, effectNameField.Min.Y+7, ui.CompactFontSize, buttonTheme.Focus)
	} else {
		fill(screen, image.Rect(effectNameField.Min.X, effectNameField.Max.Y-2, effectNameField.Max.X, effectNameField.Max.Y), buttonTheme.Focus)
	}
	const padding = 10
	available := float64(textRight - effectNameField.Min.X - 2*padding)
	size := ui.CompactFontSize
	face := &text.GoTextFace{Source: e.face, Size: float64(size)}
	if width, _ := text.Measure(name, face, 0); width > available {
		size = int(float64(size) * available / width)
	}
	e.label(screen, name, effectNameField.Min.X+padding, effectNameField.Min.Y+(effectNameField.Dy()-size)/2, size, foreground)
}

func (e *editor) clickEffect(cursor image.Point) bool {
	switch {
	case cursor.In(previousEffectButton):
		if e.selectedEffect > 0 {
			e.selectEffect(e.selectedEffect - 1)
			e.report("", false)
		}
	case cursor.In(nextEffectButton):
		if e.selectedEffect+1 < len(e.project.Effects) {
			e.selectEffect(e.selectedEffect + 1)
			e.report("", false)
		}
	case cursor.In(effectNameField):
		name := e.effect().Name
		e.nameEdit = &name
		e.replaceName = true
		e.report("Type a name and press Enter, or press Escape to cancel.", false)
	case cursor.In(addEffectButton):
		e.addEffect()
	case cursor.In(removeEffectButton):
		e.removeEffect()
	case cursor.In(moveEffectLeft):
		e.moveEffect(e.selectedEffect - 1)
	case cursor.In(moveEffectRight):
		e.moveEffect(e.selectedEffect + 1)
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
		e.replaceName = true
		e.report("Enter a name for the new effect.", false)
		return
	}
}

func (e *editor) removeEffect() {
	if e.canRemoveEffect != nil && !e.canRemoveEffect(e.effect().Name) {
		e.report("This effect is used by the workspace manifest.", true)
		return
	}
	if len(e.project.Effects) == 1 {
		return
	}
	if !e.confirmRemove {
		e.confirmRemove = true
		e.closeDialog = false
		e.confirmDialog.Request("Remove effect?", "Remove "+e.effect().Name+"?", "Remove")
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
	case inpututil.IsKeyJustPressed(ebiten.KeyEscape):
		e.nameEdit = nil
		e.report("", false)
		return
	case inpututil.IsKeyJustPressed(ebiten.KeyEnter) || inpututil.IsKeyJustPressed(ebiten.KeyNumpadEnter):
		e.commitName()
		return
	case inpututil.IsKeyJustPressed(ebiten.KeyA) && (ebiten.IsKeyPressed(ebiten.KeyControl) || ebiten.IsKeyPressed(ebiten.KeyMeta)):
		e.replaceName = true
	case inpututil.IsKeyJustPressed(ebiten.KeyBackspace):
		length := len([]rune(*e.nameEdit))
		if e.replaceName {
			*e.nameEdit = ""
		} else if length > 0 {
			*e.nameEdit = string([]rune(*e.nameEdit)[:length-1])
		}
		e.replaceName = false
	}
	for _, char := range ebiten.AppendInputChars(nil) {
		if e.replaceName {
			*e.nameEdit = ""
			e.replaceName = false
		}
		if len(*e.nameEdit) < 25 {
			*e.nameEdit += string(char)
		}
	}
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

func (e *editor) exportAll() {
	if e.embedded {
		return
	}
	path, err := e.project.Export(e.exportDir)
	if err != nil {
		e.report("Export failed: "+err.Error(), true)
		return
	}
	fmt.Println(path)
	e.report(fmt.Sprintf("Exported %d effects to %s", len(e.project.Effects), filepath.Base(path)), false)
}
