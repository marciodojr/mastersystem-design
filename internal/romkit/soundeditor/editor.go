package soundeditor

import (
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
	"github.com/marciodojr/mastersystem-design/internal/frontend/ui"
	"github.com/marciodojr/mastersystem-design/internal/romkit/assetlibrary"
	"github.com/marciodojr/mastersystem-design/internal/romkit/sound"
)

const (
	width        = 1000
	height       = 716
	bodyOffset   = 56
	stepsPerPage = 8
)

var (
	loopButton     = image.Rect(474, 106+bodyOffset, 592, 133+bodyOffset)
	stepsPanel     = image.Rect(ui.WorkspaceMargin, 98+bodyOffset, ui.WorkspaceMargin+ui.AssetListWidth, 621+bodyOffset)
	addButton      = ui.PanelButtonBounds(stepsPanel, stepsPanel.Dy()-ui.PanelPadding-2*ui.PanelButtonHeight-ui.PanelButtonGap, 0, 2, ui.PanelButtonHeight)
	removeButton   = ui.PanelButtonBounds(stepsPanel, stepsPanel.Dy()-ui.PanelPadding-2*ui.PanelButtonHeight-ui.PanelButtonGap, 1, 2, ui.PanelButtonHeight)
	moveUpButton   = ui.PanelButtonBounds(stepsPanel, stepsPanel.Dy()-ui.PanelPadding-ui.PanelButtonHeight, 0, 2, ui.PanelButtonHeight)
	moveDownButton = ui.PanelButtonBounds(stepsPanel, stepsPanel.Dy()-ui.PanelPadding-ui.PanelButtonHeight, 1, 2, ui.PanelButtonHeight)
	prevButton     = ui.PanelButtonBounds(stepsPanel, 73, 0, 5, ui.PanelButtonHeight)
	nextButton     = ui.PanelButtonBounds(stepsPanel, 73, 4, 5, ui.PanelButtonHeight)
)

type editor struct {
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
	ebiten.SetWindowTitle("SMS Sound Editor")
	ebiten.SetWindowClosingHandled(true)
	return ebiten.RunGame(windowGame{view})
}

// View is a sound editor that can use a host application's Ebitengine loop.
type View struct{ *editor }

// HasTextFocus reports whether the view is editing a name or numeric value.
func (v *View) HasTextFocus() bool {
	return v.nameEdit != nil || v.numberEdit != nil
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
	if ebiten.IsWindowBeingClosed() {
		if game.RequestClose() {
			return ebiten.Termination
		}
		return nil
	}
	return game.View.Update()
}

func (e *editor) Layout(_, _ int) (int, int) { return width, height }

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
	e.confirmClose = true
	e.closeDialog = true
	e.confirmDialog.Request("Unsaved sound changes", "Close and discard unsaved sound edits?", "Discard")
	return false
}

func (e *editor) Update() error {
	x, y := ebiten.CursorPosition()
	return e.UpdateAt(x, y)
}

// UpdateAt routes pointer coordinates relative to the editor surface.
func (e *editor) UpdateAt(x, y int) error {
	if e.player != nil && !e.player.IsPlaying() {
		e.stop()
		e.report("Preview finished", false)
	}
	cursor := image.Pt(x, y)
	e.cursor = cursor
	if e.confirmDialog.Open {
		action := e.confirmDialog.Update(image.Pt(width, height), cursor, inpututil.IsMouseButtonJustPressed(ebiten.MouseButtonLeft))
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
		toolbar, _ := ui.LayoutEditorToolbar(image.Pt(width, height))
		if cursor.In(toolbar.Bounds) {
			e.ClickToolbar(cursor, toolbar)
			return nil
		}
	}
	if e.generation.open {
		e.updateGeneration(cursor)
		return nil
	}
	if inpututil.IsMouseButtonJustPressed(ebiten.MouseButtonLeft) {
		if e.commitEdits() && !e.clickNumber(cursor) {
			e.click(cursor)
		}
	}
	if e.sliderDrag != nil {
		if ebiten.IsMouseButtonPressed(ebiten.MouseButtonLeft) {
			e.dragNumber(cursor.X)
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
	case inpututil.IsKeyJustPressed(ebiten.KeySpace):
		e.togglePreview()
	case save:
		e.save()
	case reopen:
		e.requestReopen()
	case export:
		e.exportAll()
	}
	return nil
}

func (e *editor) click(cursor image.Point) {
	if e.clickEffect(cursor) {
		return
	}
	switch {
	case cursor.In(loopButton):
		e.stop()
		e.effect().Loop = !e.effect().Loop
		e.changed()
	case cursor.In(prevButton):
		e.selected = max(0, e.selected-stepsPerPage)
	case cursor.In(nextButton) && e.pageStart()+stepsPerPage < len(e.effect().Steps):
		e.selected = e.pageStart() + stepsPerPage
	case cursor.In(addButton):
		step := e.effect().Steps[e.selected]
		step.Updates = slices.Clone(step.Updates)
		e.selected++
		e.effect().Steps = slices.Insert(e.effect().Steps, e.selected, step)
		e.changed()
	case cursor.In(removeButton) && len(e.effect().Steps) > 1:
		e.effect().Steps = slices.Delete(e.effect().Steps, e.selected, e.selected+1)
		e.selected = min(e.selected, len(e.effect().Steps)-1)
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
	for row := range stepsPerPage {
		index := e.pageStart() + row
		if index < len(e.effect().Steps) && cursor.In(stepBounds(row)) {
			e.selected = index
			return
		}
	}
	step := &e.effect().Steps[e.selected]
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
		e.confirmDialog.Request("Unsaved sound changes", "Reopen and discard unsaved sound edits?", "Discard")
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
	e.project = project
	e.selectEffect(min(e.selectedEffect, len(project.Effects)-1))
	e.dirty, e.confirmClose = false, false
	e.report("Reopened "+filepath.Base(e.projectPath), false)
}

func (e *editor) togglePreview() {
	e.preview(*e.effect())
}

func (e *editor) preview(effect sound.Effect) {
	if e.player != nil {
		e.stop()
		e.report("Preview stopped", false)
		return
	}
	src, err := effect.Preview()
	if err != nil {
		e.report("Preview failed: "+err.Error(), true)
		return
	}
	if e.audio == nil {
		context := audio.CurrentContext()
		if context == nil {
			context = audio.NewContext(sound.SampleRate)
		}
		if context.SampleRate() != sound.SampleRate {
			e.report(fmt.Sprintf("Preview failed: audio sample rate %d Hz, want %d Hz", context.SampleRate(), sound.SampleRate), true)
			return
		}
		e.audio = context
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

// StopPreview closes the editor's player while keeping its audio context.
func (e *editor) StopPreview() {
	if e.player != nil {
		e.stop()
		e.report("Preview stopped", false)
	}
}

func (e *editor) stop() {
	if e.player != nil {
		e.player.Close()
		e.player = nil
	}
}
