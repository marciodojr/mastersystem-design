package soundeditor

import (
	"bytes"
	"errors"
	"fmt"
	"image"
	"os"
	"path/filepath"
	"slices"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/audio"
	"github.com/hajimehoshi/ebiten/v2/inpututil"
	"github.com/hajimehoshi/ebiten/v2/text/v2"
	"github.com/marciodojr/mastersystem-design/internal/romkit/sound"
	"golang.org/x/image/font/gofont/goregular"
)

const (
	width        = 1000
	height       = 660
	stepsPerPage = 8
)

var (
	playButton     = image.Rect(508, 28, 610, 66)
	saveButton     = image.Rect(620, 28, 728, 66)
	reopenButton   = image.Rect(738, 28, 846, 66)
	exportButton   = image.Rect(856, 28, 976, 66)
	addButton      = image.Rect(42, 551, 134, 580)
	removeButton   = image.Rect(142, 551, 239, 580)
	moveUpButton   = image.Rect(42, 585, 134, 614)
	moveDownButton = image.Rect(142, 585, 239, 614)
	prevButton     = image.Rect(42, 171, 85, 202)
	nextButton     = image.Rect(196, 171, 239, 202)
)

type editor struct {
	project     sound.Project
	projectPath string
	exportDir   string
	face        *text.GoTextFaceSource
	audio       *audio.Context
	player      *audio.Player

	selected      int
	dirty         bool
	confirmReopen bool
	confirmClose  bool
	status        string
	failed        bool
}

// Run opens a sound project and starts the Ebitengine editor.
func Run(projectPath, exportDir string) error {
	project, err := sound.Load(projectPath)
	if errors.Is(err, os.ErrNotExist) {
		project = sound.NewProject()
	} else if err != nil {
		return fmt.Errorf("open sound project: %w", err)
	}
	if exportDir == "" {
		exportDir = filepath.Dir(projectPath)
	}
	face, err := text.NewGoTextFaceSource(bytes.NewReader(goregular.TTF))
	if err != nil {
		return err
	}
	editor := &editor{project: project, projectPath: projectPath, exportDir: exportDir, face: face}
	defer editor.stop()
	ebiten.SetWindowSize(width, height)
	ebiten.SetWindowTitle("SMS Sound Editor")
	ebiten.SetWindowClosingHandled(true)
	return ebiten.RunGame(editor)
}

func (e *editor) Layout(_, _ int) (int, int) { return width, height }

func (e *editor) Update() error {
	if ebiten.IsWindowBeingClosed() {
		if !e.dirty || e.confirmClose {
			return ebiten.Termination
		}
		e.confirmClose = true
		e.report("Unsaved changes. Save, or close again to discard.", false)
		return nil
	}
	if e.player != nil && !e.player.IsPlaying() {
		e.stop()
		e.report("Preview finished", false)
	}
	x, y := ebiten.CursorPosition()
	cursor := image.Pt(x, y)
	if inpututil.IsMouseButtonJustPressed(ebiten.MouseButtonLeft) {
		e.click(cursor)
	}
	if ebiten.IsMouseButtonPressed(ebiten.MouseButtonLeft) {
		e.dragPeriod(cursor)
	}
	switch {
	case inpututil.IsKeyJustPressed(ebiten.KeySpace):
		e.togglePreview()
	case ebiten.IsKeyPressed(ebiten.KeyControl) || ebiten.IsKeyPressed(ebiten.KeyMeta):
		switch {
		case inpututil.IsKeyJustPressed(ebiten.KeyS):
			e.save()
		case inpututil.IsKeyJustPressed(ebiten.KeyO):
			e.reopen()
		case inpututil.IsKeyJustPressed(ebiten.KeyE):
			e.export()
		}
	}
	return nil
}

func (e *editor) click(cursor image.Point) {
	if !cursor.In(reopenButton) {
		e.confirmReopen = false
	}
	switch {
	case cursor.In(playButton):
		e.togglePreview()
	case cursor.In(saveButton):
		e.save()
	case cursor.In(reopenButton):
		e.reopen()
	case cursor.In(exportButton):
		e.export()
	case cursor.In(prevButton):
		e.selected = max(0, e.selected-stepsPerPage)
	case cursor.In(nextButton) && e.pageStart()+stepsPerPage < len(e.project.Steps):
		e.selected = e.pageStart() + stepsPerPage
	case cursor.In(addButton):
		e.selected++
		e.project.Steps = slices.Insert(e.project.Steps, e.selected, sound.Step{Frames: 30})
		e.changed()
	case cursor.In(removeButton) && len(e.project.Steps) > 1:
		e.project.Steps = slices.Delete(e.project.Steps, e.selected, e.selected+1)
		e.selected = min(e.selected, len(e.project.Steps)-1)
		e.changed()
	case cursor.In(moveUpButton):
		e.moveStep(e.selected - 1)
	case cursor.In(moveDownButton):
		e.moveStep(e.selected + 1)
	default:
		e.editStep(cursor)
	}
}

func (e *editor) moveStep(destination int) {
	steps := e.project.Steps
	if destination < 0 || destination >= len(steps) {
		return
	}
	from := e.selected
	steps[from], steps[destination] = steps[destination], steps[from]
	e.selected = destination
	e.stop()
	e.changed()
	e.report(fmt.Sprintf("Moved step %d to position %d", from+1, destination+1), false)
}

func (e *editor) editStep(cursor image.Point) {
	for row := range stepsPerPage {
		index := e.pageStart() + row
		if index < len(e.project.Steps) && cursor.In(stepBounds(row)) {
			e.selected = index
			return
		}
	}
	step := &e.project.Steps[e.selected]
	for index, delta := range []int{-10, -1, 1, 10} {
		if cursor.In(durationBounds(index)) {
			frames := uint16(min(65535, max(1, int(step.Frames)+delta)))
			if step.Frames != frames {
				step.Frames = frames
				e.changed()
			}
			return
		}
	}
	for channel := range 4 {
		index := updateIndex(step, channel)
		if cursor.In(toggleBounds(channel)) {
			if index >= 0 {
				step.Updates = slices.Delete(step.Updates, index, index+1)
			} else {
				update := sound.Update{Channel: channel, Value: 254, Attenuation: 4}
				if channel == 3 {
					update.Value = 4
				}
				for previous := e.selected - 1; previous >= 0; previous-- {
					entry := &e.project.Steps[previous]
					if previousIndex := updateIndex(entry, channel); previousIndex >= 0 {
						update = entry.Updates[previousIndex]
						break
					}
				}
				step.Updates = append(step.Updates, update)
			}
			e.changed()
			return
		}
		if index < 0 {
			continue
		}
		update := &step.Updates[index]
		for index, delta := range []int{-1, 1} {
			if channel < 3 && cursor.In(periodButton(channel, index)) {
				e.set(&update.Value, min(1023, max(1, update.Value+delta)))
				return
			}
		}
		for level := range 16 {
			if cursor.In(volumeBounds(channel, level)) {
				e.set(&update.Attenuation, level)
				return
			}
		}
		if channel == 3 {
			if cursor.In(noiseWaveBounds()) {
				e.set(&update.Value, update.Value^4)
			}
			for rate := range 4 {
				if cursor.In(noiseRateBounds(rate)) {
					e.set(&update.Value, update.Value&4|rate)
				}
			}
		}
	}
}

func (e *editor) dragPeriod(cursor image.Point) {
	step := &e.project.Steps[e.selected]
	for channel := range 3 {
		bar := periodBounds(channel)
		if index := updateIndex(step, channel); index >= 0 && cursor.In(bar) {
			e.set(&step.Updates[index].Value, 1+(cursor.X-bar.Min.X)*1022/(bar.Dx()-1))
			return
		}
	}
}

func (e *editor) set(value *int, next int) {
	if *value != next {
		*value = next
		e.changed()
	}
}

func updateIndex(step *sound.Step, channel int) int {
	return slices.IndexFunc(step.Updates, func(update sound.Update) bool { return update.Channel == channel })
}

func (e *editor) pageStart() int { return e.selected / stepsPerPage * stepsPerPage }

func (e *editor) changed() {
	e.dirty = true
	e.confirmReopen = false
	e.confirmClose = false
}

func (e *editor) report(message string, failed bool) {
	e.status, e.failed = message, failed
}

func (e *editor) save() {
	if err := e.project.Save(e.projectPath); err != nil {
		e.report("Save failed: "+err.Error(), true)
		return
	}
	e.dirty, e.confirmReopen, e.confirmClose = false, false, false
	e.report("Saved "+filepath.Base(e.projectPath), false)
}

func (e *editor) reopen() {
	if e.dirty && !e.confirmReopen {
		e.confirmReopen = true
		e.report("Unsaved changes. Reopen again to discard.", false)
		return
	}
	project, err := sound.Load(e.projectPath)
	if err != nil {
		e.report("Reopen failed: "+err.Error(), true)
		return
	}
	e.stop()
	e.project = project
	e.selected = min(e.selected, len(project.Steps)-1)
	e.dirty, e.confirmReopen, e.confirmClose = false, false, false
	e.report("Reopened "+filepath.Base(e.projectPath), false)
}

func (e *editor) export() {
	path, err := e.project.Export(e.exportDir)
	if err != nil {
		e.report("Export failed: "+err.Error(), true)
		return
	}
	fmt.Println(path)
	e.report("Exported "+filepath.Base(path), false)
}

func (e *editor) togglePreview() {
	if e.player != nil {
		e.stop()
		e.report("Preview stopped", false)
		return
	}
	src, err := e.project.Preview()
	if err != nil {
		e.report("Preview failed: "+err.Error(), true)
		return
	}
	if e.audio == nil {
		e.audio = audio.NewContext(sound.SampleRate)
	}
	player, err := e.audio.NewPlayer(src)
	if err != nil {
		e.report("Preview failed: "+err.Error(), true)
		return
	}
	e.player = player
	e.player.Play()
	e.report("Playing preview", false)
}

func (e *editor) stop() {
	if e.player != nil {
		e.player.Close()
		e.player = nil
	}
}
