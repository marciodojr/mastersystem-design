package sound

import (
	"fmt"
	"image"
	"io"
	"slices"
	"time"

	"github.com/hajimehoshi/ebiten/v2/audio"
	"github.com/hajimehoshi/ebiten/v2/text/v2"
	"github.com/marciodojr/mastersystem-design/internal/edit"
	"github.com/marciodojr/mastersystem-design/internal/frontend/interaction"
	"github.com/marciodojr/mastersystem-design/internal/frontend/ui"
	"github.com/marciodojr/mastersystem-design/internal/romkit/assetlibrary"
	"github.com/marciodojr/mastersystem-design/internal/romkit/sound"
	"github.com/marciodojr/mastersystem-design/internal/smsengine/history"
)

const (
	width  = 1080
	height = 770
)

type editor struct {
	Events          interaction.Input
	monitor         monitorState
	waves           waveformCache
	timeline        timelineState
	pianoRoll       bool
	size            image.Point
	toolbarInset    int
	firstEffect     int
	editRevision    uint64
	drawScale       float64
	cursor          image.Point
	notify          func(string, bool)
	renameEffect    func(string, string)
	canRemoveEffect func(string) bool
	project         sound.Library
	batchDir        string
	library         assetlibrary.Library
	face            *text.GoTextFaceSource
	audio           *audio.Context
	player          *audio.Player

	selected       int
	selectedEffect int
	nameEdit       *string
	nameInput      interaction.TextInput
	confirmRemove  bool
	dirty          bool
	confirmDialog  ui.ConfirmDialog
	status         string
	failed         bool
	numberEdit     *numberEdit
	gesture        edit.Gesture
	module         soundModule
	generation     generationPanel
}

// View is the sound editor for an open workspace project.
type View struct{ *editor }

// HasTextFocus reports whether the view is editing a name or numeric value.
func (v *View) HasTextFocus() bool {
	return v.nameEdit != nil || v.numberEdit != nil || v.generation.curation.input.Focused()
}

// NewEmbedded opens editable workspace sounds without a separate project file.
func NewEmbedded(project sound.Library, batchDir, libraryDir string, report func(string, bool)) (*View, error) {
	if err := project.Validate(); err != nil {
		return nil, err
	}
	face, err := ui.DefaultFont()
	if err != nil {
		return nil, err
	}
	return newView(&editor{project: history.CloneLibrary(project), face: face, library: assetlibrary.Library{Dir: libraryDir}, batchDir: batchDir, notify: report})
}

// Snapshot applies pending edits and returns the current workspace sound data.
func (view *View) Snapshot() (sound.Library, error) {
	if !view.commitEdits() {
		return sound.Library{}, fmt.Errorf("correct the pending sound edit before saving")
	}
	return view.project, nil
}

// MarkSaved clears pending edits after the workspace has saved.
func (view *View) MarkSaved() {
	view.dirty = false
}

// SetEffectHandlers lets the workspace maintain references to named effects.
func (view *View) SetEffectHandlers(rename func(string, string), canRemove func(string) bool) {
	view.renameEffect, view.canRemoveEffect = rename, canRemove
}

func (e *editor) Layout(w, h int) (int, int) {
	// Expand both axes at the same scale even below the minimum logical size.
	old := e.size
	if w <= 0 || h <= 0 {
		w, h = width, height
	}
	// The workspace paints its toolbar at native size above the scaled body.
	h = max(1, h-ui.EditorToolbarHeight)
	minH := height - ui.EditorToolbarHeight
	scale := min(2.0, max(1, float64(width)/float64(w), float64(minH)/float64(h)))
	e.size = image.Pt(max(width, int(float64(w)*scale)), max(minH, int(float64(h)*scale)))
	e.toolbarInset = int(float64(ui.EditorToolbarHeight)*(scale-1) + 0.5)
	e.size.Y += ui.EditorToolbarHeight + e.toolbarInset
	if e.size != old {
		e.revealEffect()
	}
	return e.size.X, e.size.Y
}

// HasProjectEdits excludes uncommitted text drafts from Save eligibility.
func (e *editor) HasProjectEdits() bool { return e.dirty }

// HasUnsavedChanges reports whether replacing the view could discard edits.
func (e *editor) HasUnsavedChanges() bool {
	return e.dirty || e.nameEdit != nil || e.numberEdit != nil
}

// UpdateAt routes pointer coordinates relative to the editor surface.
func (e *editor) UpdateAt(x, y int) error {
	e.pollPreview()
	if e.player != nil && !e.player.IsPlaying() {
		e.stop()
		e.report("Preview finished", false)
	}
	cursor := image.Pt(x, y)
	e.cursor = cursor
	if e.confirmDialog.Open {
		e.stop()
		action := e.confirmDialog.Update(e.Events, e.dimensions(), cursor, e.Events.Left.Clicked)
		switch action {
		case ui.DialogCancel:
			e.confirmRemove = false
		case ui.DialogConfirm:
			if e.confirmRemove {
				e.confirmRemove = false
				e.confirmDialog.Open = false
				e.deleteEffect()
			}
		}
		return nil
	}
	if e.gesture.Active() {
		e.gesture.Route(!e.Events.Pressed("cancel"), e.Events.Left.Down, cursor, true)
		return nil
	}
	l := e.layout()
	if e.Events.Left.Clicked && cursor.In(l.rail) {
		if e.commitEdits() {
			e.execute("mode", soundModes.actionAt(cursor, l.mode))
		}
		return nil
	}
	e.module.panels[e.mode()].update(cursor, l)
	return nil
}

func (e *editor) updateEditor(cursor image.Point, l soundLayout) {
	e.updateWaves(l)
	// A click inside the active editor moves its caret. Only a click
	// elsewhere should commit the draft and start a different operation.
	if e.nameEdit != nil && (!e.Events.Left.Clicked || cursor.In(l.name())) {
		e.editName()
		return
	}
	if e.numberEdit != nil {
		_, bounds, _ := l.number(e.numberEdit.control)
		if !e.Events.Left.Clicked || cursor.In(bounds) {
			e.editNumber()
			return
		}
	}
	if e.updateTimeline(cursor, l) {
		return
	}
	if cursor.In(l.browser) {
		dx, dy := e.Events.WheelX, e.Events.WheelY
		e.scrollEffects(-int(dx + dy))
	}
	if e.Events.Left.Clicked {
		if e.commitEdits() && (e.pianoRoll || !e.clickNumber(cursor)) {
			e.click(cursor)
		}
		if e.gesture.Active() || e.nameEdit != nil || e.numberEdit != nil {
			return
		}
	}
	e.timelineKeys()
}

func (e *editor) click(cursor image.Point) {
	if e.clickRollToggle(cursor) {
		return
	}

	if e.clickEffect(cursor) {
		return
	}
	l := e.layout()
	action := stepControls.actionAt(cursor, l.stepAction)
	switch {
	case cursor.In(l.page(0)):
		e.selectStep(e.selected - 1)
	case cursor.In(l.page(1)):
		e.selectStep(e.selected + 1)
	case action != "":
		e.execute("step", action)
	default:
		e.editStep(cursor)
	}
}

func (e *editor) insertStep(duplicate bool) {
	if err := e.effect().InsertStepAfter(e.selected, duplicate); err != nil {
		e.report(err.Error(), true)
		return
	}
	e.selected++
	e.changed()
}

func (e *editor) removeStep() {
	e.effect().Steps = slices.Delete(e.effect().Steps, e.selected, e.selected+1)
	e.selected = min(e.selected, len(e.effect().Steps)-1)
	e.changed()
}

func (e *editor) moveStep(destination int) {
	steps := e.effect().Steps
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
	if e.clickTimeline(cursor) || e.pianoRoll {
		return
	}
	step := &e.effect().Steps[e.selected]
	for channel := range 4 {
		index := updateIndex(step, channel)
		if cursor.In(e.layout().toggle(channel)) {
			if index >= 0 {
				step.Updates = slices.Delete(step.Updates, index, index+1)
			} else {
				update := sound.Update{Channel: channel, Value: 254, Attenuation: 4}
				if channel == 3 {
					update.Value = 4
				}
				for previous := e.selected - 1; previous >= 0; previous-- {
					entry := &e.effect().Steps[previous]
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
		if channel == 3 {
			if cursor.In(e.layout().wave()) {
				e.set(&update.Value, update.Value^4)
			}
			for rate := range 4 {
				if cursor.In(e.layout().rate(rate)) {
					e.set(&update.Value, update.Value&4|rate)
				}
			}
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

func (e *editor) changed() {
	e.stop()
	e.timeline.steps = nil
	e.editRevision++
	e.dirty = true
	e.confirmRemove = false
	e.confirmDialog.Open = false
}

func (e *editor) report(message string, failed bool) {
	e.status, e.failed = message, failed
	if e.notify != nil && message != "" {
		e.notify(message, failed)
	}
}

func (e *editor) startPlayer(src io.Reader) {
	if e.audio == nil {
		context := audio.CurrentContext()
		if context == nil {
			context = audio.NewContext(sound.SampleRate)
		}
		if context.SampleRate() != sound.SampleRate {
			e.monitor.cancelPreview()
			e.report(fmt.Sprintf("Preview failed: audio sample rate %d Hz, want %d Hz", context.SampleRate(), sound.SampleRate), true)
			return
		}
		e.audio = context
	}
	player, err := e.audio.NewPlayer(src)
	if err != nil {
		e.monitor.cancelPreview()
		e.report("Preview failed: "+err.Error(), true)
		return
	}
	if !e.generation.open {
		player.SetBufferSize(40 * time.Millisecond)
	}
	e.player = player
	e.player.Play()
	e.report("Playing preview", false)
}

// CommitGesture ends a pending adjustment before workspace Save.
func (view *View) CommitGesture() { view.gesture.Release() }

// Deactivate ends pointer capture and preview work on navigation.
func (view *View) Deactivate() {
	view.gesture.Cancel()
	view.activeTimeline().scrolling = false
	view.StopPreview()
}

// StopPreview closes the editor's player while keeping its audio context.
func (e *editor) StopPreview() {
	e.waves.cancelJob()
	if e.playing() {
		e.stop()
		e.report("Preview stopped", false)
	}
}

func (e *editor) stop() {
	e.monitor.cancelPreview()
	if e.player != nil {
		e.player.Close()
		e.player = nil
	}
}
