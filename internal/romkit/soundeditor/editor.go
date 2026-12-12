package soundeditor

import (
	"errors"
	"fmt"
	"image"
	"io"
	"os"
	"path/filepath"
	"slices"
	"time"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/audio"
	"github.com/hajimehoshi/ebiten/v2/inpututil"
	"github.com/hajimehoshi/ebiten/v2/text/v2"
	"github.com/marciodojr/mastersystem-design/internal/frontend/ui"
	"github.com/marciodojr/mastersystem-design/internal/romkit/assetlibrary"
	"github.com/marciodojr/mastersystem-design/internal/romkit/sound"
)

const (
	width  = 1080
	height = 770
)

type editor struct {
	monitor         monitorState
	waves           waveformCache
	timeline        timelineState
	local           localHistory
	size            image.Point
	toolbarInset    int
	firstEffect     int
	editRevision    uint64
	drawScale       float64
	cursor          image.Point
	embedded        bool
	notify          func(string, bool)
	renameEffect    func(string, string)
	canRemoveEffect func(string) bool
	project         sound.Library
	projectPath     string
	exportDir       string
	batchDir        string
	library         assetlibrary.Library
	face            *text.GoTextFaceSource
	audio           *audio.Context
	player          *audio.Player

	selected       int
	selectedEffect int
	nameEdit       *string
	replaceName    bool
	confirmRemove  bool
	dirty          bool
	confirmClose   bool
	confirmDialog  ui.ConfirmDialog
	closeDialog    bool
	status         string
	failed         bool
	numberEdit     *numberEdit
	sliderDrag     *numberControl
	generation     generationPanel
}

// Run opens a sound project and starts the Ebitengine editor.
func Run(projectPath, exportDir, batchDir, libraryDir string) error {
	view, err := Open(projectPath, exportDir, batchDir, libraryDir)
	if err != nil {
		return err
	}
	defer view.StopPreview()
	ebiten.SetWindowSize(width, height)
	ebiten.SetWindowResizingMode(ebiten.WindowResizingModeEnabled)
	ebiten.SetWindowTitle("SMS Sound Editor")
	ebiten.SetWindowClosingHandled(true)
	return ebiten.RunGame(windowGame{view})
}

// View is a sound editor that can use a host application's Ebitengine loop.
type View struct{ *editor }

// HasTextFocus reports whether the view is editing a name or numeric value.
func (v *View) HasTextFocus() bool {
	return v.nameEdit != nil || v.numberEdit != nil || v.generation.curation.input.Focused()
}

// Open loads a sound editor view without opening a window or audio device.
func Open(projectPath, exportDir, batchDir, libraryDir string) (*View, error) {
	project, err := sound.LoadLibrary(projectPath)
	if errors.Is(err, os.ErrNotExist) {
		project = sound.NewLibrary()
	} else if err != nil {
		return nil, fmt.Errorf("open sound project: %w", err)
	}
	if exportDir == "" {
		exportDir = filepath.Dir(projectPath)
	}
	face, err := ui.DefaultFont()
	if err != nil {
		return nil, err
	}
	return &View{&editor{project: project, projectPath: projectPath, exportDir: exportDir, library: assetlibrary.Library{Dir: libraryDir}, batchDir: batchDir, face: face}}, nil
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
	return &View{&editor{project: project, face: face, library: assetlibrary.Library{Dir: libraryDir}, batchDir: batchDir, embedded: true, notify: report}}, nil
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
	view.dirty, view.confirmClose = false, false
}

// SetEffectHandlers lets the workspace maintain references to named effects.
func (view *View) SetEffectHandlers(rename func(string, string), canRemove func(string) bool) {
	view.renameEffect, view.canRemoveEffect = rename, canRemove
}

type windowGame struct{ *View }

func (game windowGame) Update() error {
	if ebiten.IsWindowBeingClosed() && !game.closeDialog {
		if game.RequestClose() {
			return ebiten.Termination
		}
		return nil
	}
	game.beginLocalEdit()
	defer game.finishLocalEdit()
	if err := game.View.Update(); err != nil {
		return err
	}
	if game.confirmClose {
		return ebiten.Termination
	}
	return nil
}

func (e *editor) Layout(w, h int) (int, int) {
	// Expand both axes at the same scale even below the minimum logical size.
	old := e.size
	if w <= 0 || h <= 0 {
		w, h = width, height
	}
	minH := height
	e.toolbarInset = 0
	if e.embedded {
		// The host paints its toolbar at native size above the scaled body.
		h = max(1, h-ui.EditorToolbarHeight)
		minH -= ui.EditorToolbarHeight
	}
	scale := min(2.0, max(1, float64(width)/float64(w), float64(minH)/float64(h)))
	e.size = image.Pt(max(width, int(float64(w)*scale)), max(minH, int(float64(h)*scale)))
	if e.embedded {
		e.toolbarInset = int(float64(ui.EditorToolbarHeight)*(scale-1) + 0.5)
		e.size.Y += ui.EditorToolbarHeight + e.toolbarInset
	}
	if e.size != old {
		e.revealEffect()
	}
	return e.size.X, e.size.Y
}

// HasUnsavedChanges reports whether replacing the view could discard edits.
func (e *editor) HasUnsavedChanges() bool {
	return e.dirty || e.nameEdit != nil || e.numberEdit != nil
}

// RequestClose commits pending text edits and asks for confirmation if the
// project has unsaved changes.
func (e *editor) RequestClose() bool {
	if !e.commitEdits() {
		return false
	}
	if !e.dirty || e.confirmClose {
		return true
	}
	if e.closeDialog {
		return false
	}
	e.confirmRemove = false
	e.confirmDialog.Open = false
	e.closeDialog = true
	e.confirmDialog.Show(closePrompt)
	return false
}

func (e *editor) Update() error {
	x, y := ebiten.CursorPosition()
	return e.UpdateAt(x, y)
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
		action := e.confirmDialog.Update(e.dimensions(), cursor, inpututil.IsMouseButtonJustPressed(ebiten.MouseButtonLeft))
		if action == ui.DialogCancel {
			e.confirmClose, e.closeDialog, e.confirmRemove = false, false, false
		}
		if action == ui.DialogConfirm {
			if e.closeDialog {
				e.confirmClose, e.closeDialog = true, false
			} else if e.confirmRemove {
				e.confirmRemove = false
				e.confirmDialog.Open = false
				e.deleteEffect()
			} else {
				e.confirmDialog.Open = false
				e.reopen()
			}
		}
		return nil
	}
	if !e.embedded && inpututil.IsMouseButtonJustPressed(ebiten.MouseButtonLeft) {
		toolbar, _ := ui.LayoutWorkspaceToolbar(e.dimensions())
		if cursor.In(toolbar.Bounds) {
			e.ClickToolbar(cursor, toolbar)
			return nil
		}
	}
	l := e.layout()
	if inpututil.IsMouseButtonJustPressed(ebiten.MouseButtonLeft) && cursor.In(l.rail) {
		if e.commitEdits() {
			e.switchMode(soundModes.actionAt(cursor, l.mode))
		}
		return nil
	}
	if e.generation.open {
		if e.generation.curation.open {
			e.updateSoundLibrary(cursor, l)
		} else {
			e.updateGeneration(cursor, l)
		}
		return nil
	}
	e.updateWaves(l)
	if e.updateTimeline(cursor, l) {
		return nil
	}
	if cursor.In(l.browser) {
		dx, dy := ebiten.Wheel()
		e.scrollEffects(-int(dx + dy))
	}
	if inpututil.IsMouseButtonJustPressed(ebiten.MouseButtonLeft) {
		if e.commitEdits() && !e.clickNumber(cursor) {
			e.click(cursor)
		}
	}
	if e.sliderDrag != nil {
		if ebiten.IsMouseButtonPressed(ebiten.MouseButtonLeft) {
			e.dragNumber(cursor.X)
			return nil
		} else {
			e.sliderDrag = nil
		}
	}
	modifier := !e.embedded && (ebiten.IsKeyPressed(ebiten.KeyControl) || ebiten.IsKeyPressed(ebiten.KeyMeta))
	save := modifier && inpututil.IsKeyJustPressed(ebiten.KeyS)
	reopen := modifier && inpututil.IsKeyJustPressed(ebiten.KeyO)
	export := modifier && inpututil.IsKeyJustPressed(ebiten.KeyE)
	if (e.numberEdit != nil || e.nameEdit != nil) && (!(save || reopen || export) || !e.commitEdits()) {
		if e.nameEdit != nil {
			e.editName()
		} else {
			e.editNumber()
		}
		return nil
	}
	switch {
	case save:
		e.save()
	case reopen:
		e.requestReopen()
	case export:
		e.exportAll()
	default:
		e.timelineKeys()
	}
	return nil
}

func (e *editor) click(cursor image.Point) {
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
	case action == "add" || action == "duplicate":
		step := e.effect().Steps[e.selected]
		if action == "duplicate" {
			step.Updates = slices.Clone(step.Updates)
		} else {
			step.Updates = nil
		}
		e.selected++
		e.effect().Steps = slices.Insert(e.effect().Steps, e.selected, step)
		e.changed()
	case action == "remove" && len(e.effect().Steps) > 1:
		e.effect().Steps = slices.Delete(e.effect().Steps, e.selected, e.selected+1)
		e.selected = min(e.selected, len(e.effect().Steps)-1)
		e.changed()
	case action == "up":
		e.moveStep(e.selected - 1)
	case action == "down":
		e.moveStep(e.selected + 1)
	default:
		e.editStep(cursor)
	}
	if action != "" {
		e.selectStep(e.selected)
	}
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
	if e.clickTimeline(cursor) {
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
	e.confirmClose = false
	e.confirmRemove = false
	if !e.closeDialog {
		e.confirmDialog.Open = false
	}
}

func (e *editor) report(message string, failed bool) {
	e.status, e.failed = message, failed
	if e.notify != nil && message != "" {
		e.notify(message, failed)
	}
}

func (e *editor) save() {
	if e.embedded {
		return
	}
	if err := e.project.Save(e.projectPath); err != nil {
		e.report("Save failed: "+err.Error(), true)
		return
	}
	e.dirty, e.confirmClose = false, false
	e.report("Saved "+filepath.Base(e.projectPath), false)
}

func (e *editor) requestReopen() {
	if e.dirty {
		e.closeDialog = false
		e.confirmDialog.Show(reopenPrompt)
		return
	}
	e.reopen()
}

func (e *editor) reopen() {
	if e.embedded {
		return
	}

	project, err := sound.LoadLibrary(e.projectPath)
	if err != nil {
		e.report("Reopen failed: "+err.Error(), true)
		return
	}
	e.waves.cancelJob()
	e.waves = waveformCache{}
	e.local = localHistory{}
	e.project = project
	e.selectEffect(min(e.selectedEffect, len(project.Effects)-1))
	e.dirty, e.confirmClose = false, false
	e.report("Reopened "+filepath.Base(e.projectPath), false)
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
