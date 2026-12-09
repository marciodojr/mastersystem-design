// Package smsengine hosts the integrated ROM development workspace.
package smsengine

import (
	"bytes"
	"fmt"
	"image"
	"os"
	"path/filepath"
	"unicode/utf8"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/inpututil"
	"github.com/hajimehoshi/ebiten/v2/text/v2"
	"github.com/marciodojr/mastersystem-design/internal/emulator"
	"github.com/marciodojr/mastersystem-design/internal/frontend"
	"github.com/marciodojr/mastersystem-design/internal/romkit/assetlibrary"
	"github.com/marciodojr/mastersystem-design/internal/romkit/rombuild"
	"github.com/marciodojr/mastersystem-design/internal/romkit/soundeditor"
	"github.com/marciodojr/mastersystem-design/internal/romkit/tileeditor"
	"golang.org/x/image/font/gofont/goregular"
)

const (
	width         = 1000
	canvasHeight  = 716
	toolbarHeight = 126
)

type tab int

const (
	projectTab tab = iota
	tilesTab
	soundTab
	playTab
)

var (
	navLabels = []string{"Project", "Tiles", "Sound", "Play"}
	pathBox   = image.Rect(24, 154, 746, 192)
	tileBox   = image.Rect(24, 242, 746, 280)
	soundBox  = image.Rect(24, 325, 746, 363)
)

type workspace struct {
	project                             project
	face                                *text.GoTextFace
	tab                                 tab
	message                             string
	failed                              bool
	fields                              [3]string
	field                               int
	tiles                               *tileeditor.View
	sound                               *soundeditor.View
	play                                *frontend.Playback
	playingROM                          []byte
	tileIndex, paletteIndex, soundIndex int
	assets                              []rombuild.Asset
	sources                             []string
	canvas                              *ebiten.Image
	confirmSound                        bindingChange
}

// Run opens the workspace and optionally loads a ROM project.
func Run(path string) error {
	face, err := text.NewGoTextFaceSource(bytes.NewReader(goregular.TTF))
	if err != nil {
		return err
	}
	w := &workspace{face: &text.GoTextFace{Source: face, Size: 16}, field: -1}
	if path != "" {
		p, err := openProject(path)
		if err != nil {
			return err
		}
		w.setProject(p)
	}
	ebiten.SetWindowTitle("SMS Engine — Workspace")
	ebiten.SetWindowSize(width, toolbarHeight+canvasHeight)
	ebiten.SetWindowClosingHandled(true)
	ebiten.SetTPS(60)
	ebiten.SetRunnableOnUnfocused(false)
	err = ebiten.RunGame(w)
	w.stopSound()
	return w.finish(err)
}

func (w *workspace) Layout(_, _ int) (int, int) { return width, toolbarHeight + canvasHeight }

func (w *workspace) Update() error {
	if ebiten.IsWindowBeingClosed() {
		if w.canDiscard() {
			return ebiten.Termination
		}
		return nil
	}
	x, y := ebiten.CursorPosition()
	if inpututil.IsMouseButtonJustPressed(ebiten.MouseButtonLeft) && w.click(image.Pt(x, y)) {
		return nil
	}
	switch w.tab {
	case projectTab:
		w.updateField()
	case tilesTab:
		if w.tiles != nil {
			return w.tiles.UpdateAt(x, y-toolbarHeight)
		}
	case soundTab:
		if w.sound != nil {
			return w.sound.UpdateAt(x, y-toolbarHeight)
		}
	case playTab:
		if w.play != nil {
			return w.play.Update(true)
		}
	}
	return nil
}

func (w *workspace) click(point image.Point) bool {
	for i := range navLabels {
		if point.In(navRect(i)) {
			w.selectTab(tab(i))
			return true
		}
	}
	switch {
	case point.In(image.Rect(478, 12, 564, 48)):
		w.report(w.build(false), "ROM built")
	case point.In(image.Rect(574, 12, 718, 48)):
		w.report(w.build(true), "ROM built and playing")
	case point.In(image.Rect(728, 12, 830, 48)):
		w.report(w.restart(), "Restarted")
	case point.Y >= 56 && point.Y < 91 && w.tab == tilesTab:
		switch {
		case point.In(assetRect(0)):
			w.tileIndex++
		case point.In(assetRect(1)):
			w.paletteIndex++
		case point.In(publishRect()):
			w.report(w.publishTiles(), "Tiles and palette published")
		}
	case point.Y >= 56 && point.Y < 91 && w.tab == soundTab:
		switch {
		case point.In(assetRect(0)):
			w.soundIndex++
		case point.In(publishRect()):
			w.report(w.publishSound(), "Effect published")
		}
	case w.tab == projectTab:
		return w.projectClick(point)
	default:
		return point.Y < toolbarHeight
	}
	return true
}

func (w *workspace) projectClick(point image.Point) bool {
	w.field = -1
	for i, rect := range []image.Rectangle{pathBox, tileBox, soundBox} {
		if point.In(rect) {
			w.field = i
			return true
		}
	}
	switch {
	case point.In(image.Rect(760, 154, 850, 192)):
		w.open(false)
	case point.In(image.Rect(860, 154, 956, 192)):
		w.open(true)
	case point.In(image.Rect(760, 242, 880, 280)):
		w.openTiles()
	case point.In(image.Rect(760, 325, 880, 363)):
		w.openSound()
	default:
		return false
	}
	return true
}

func (w *workspace) updateField() {
	if w.field < 0 {
		return
	}
	if inpututil.IsKeyJustPressed(ebiten.KeyEscape) {
		w.field = -1
		return
	}
	field := &w.fields[w.field]
	if (ebiten.IsKeyPressed(ebiten.KeyControl) || ebiten.IsKeyPressed(ebiten.KeyMeta)) && inpututil.IsKeyJustPressed(ebiten.KeyA) {
		*field = ""
	}
	if inpututil.IsKeyJustPressed(ebiten.KeyBackspace) && len(*field) > 0 {
		_, n := utf8.DecodeLastRuneInString(*field)
		*field = (*field)[:len(*field)-n]
	}
	*field += string(ebiten.AppendInputChars(nil))
	if inpututil.IsKeyJustPressed(ebiten.KeyEnter) {
		index := w.field
		w.field = -1
		switch index {
		case 0:
			w.open(false)
		case 1:
			w.openTiles()
		case 2:
			w.openSound()
		}
	}
}

func (w *workspace) canDiscard() bool {
	tilesOK := w.tiles == nil || w.tiles.RequestClose()
	soundOK := w.sound == nil || w.sound.RequestClose()
	if !tilesOK || !soundOK {
		w.report(fmt.Errorf("unsaved editor changes; save them or repeat the action to discard"), "")
	}
	return tilesOK && soundOK
}

func (w *workspace) open(create bool) {
	if !w.canDiscard() {
		return
	}
	var p project
	var err error
	if create {
		p, err = createProject(w.fields[0])
	} else {
		p, err = openProject(w.fields[0])
	}
	if err == nil {
		w.stopSound()
		err = w.finish(nil)
		w.setProject(p)
	}
	w.report(err, "Project ready")
}

func (w *workspace) setProject(p project) {
	w.project = p
	w.fields = [3]string{p.manifest, "tiles.json", "sound.json"}
	w.tiles, w.sound = nil, nil
	w.playingROM = nil
	w.confirmSound = bindingChange{}
	w.assets, w.sources = nil, nil
	w.tileIndex, w.paletteIndex, w.soundIndex = 0, 0, 0
	w.report(w.refresh(), "Project ready")
}

func (w *workspace) refresh() error {
	if w.project.manifest == "" {
		return fmt.Errorf("open or create a project")
	}
	manifest, err := rombuild.ReadProject(w.project.manifest)
	if err != nil {
		return err
	}
	w.assets, w.sources = manifest.Assets, manifest.Sources
	return nil
}

func (w *workspace) editorPath(path string) string {
	if filepath.IsAbs(path) {
		return path
	}
	return filepath.Join(w.project.root, path)
}

func (w *workspace) catalogPath() string {
	local := filepath.Join(w.project.root, "asset-library")
	if info, err := os.Stat(local); err == nil && info.IsDir() {
		return local
	}
	return assetlibrary.DefaultDir
}

func (w *workspace) openTiles() {
	if w.project.manifest == "" || w.fields[1] == "" {
		w.report(fmt.Errorf("open a project and enter a tile project path"), "")
		return
	}
	if w.tiles != nil && !w.tiles.RequestClose() {
		w.report(fmt.Errorf("save tile changes or repeat Load tiles to discard"), "")
		return
	}
	view, err := tileeditor.Open(w.editorPath(w.fields[1]), "", "", w.catalogPath())
	if err == nil {
		w.tiles = view
		w.selectTab(tilesTab)
	}
	w.report(err, "Tile project ready")
}

func (w *workspace) openSound() {
	if w.project.manifest == "" || w.fields[2] == "" {
		w.report(fmt.Errorf("open a project and enter a sound project path"), "")
		return
	}
	if w.sound != nil && !w.sound.RequestClose() {
		w.report(fmt.Errorf("save sound changes or repeat Load sound to discard"), "")
		return
	}
	view, err := soundeditor.Open(w.editorPath(w.fields[2]), "", filepath.Join(w.project.root, "build", "sound-batches"), w.catalogPath())
	if err == nil {
		w.stopSound()
		w.sound = view
		w.selectTab(soundTab)
	}
	w.report(err, "Sound project ready")
}

func (w *workspace) selectTab(next tab) {
	if w.tab == next {
		return
	}
	w.field = -1
	w.stopSound()
	if w.tab == playTab && w.play != nil {
		if err := w.play.Update(false); err != nil {
			w.report(err, "")
		}
	}
	w.tab = next
}

func (w *workspace) stopSound() {
	if w.sound != nil {
		w.sound.StopPreview()
	}
}

func (w *workspace) finish(err error) error {
	if w.play != nil {
		closeErr := w.play.Close()
		w.play = nil
		if err == nil {
			return closeErr
		}
	}
	return err
}

func (w *workspace) build(play bool) error {
	if err := w.refresh(); err != nil {
		return err
	}
	if err := rombuild.Build(w.project.manifest, w.project.output); err != nil {
		return err
	}
	if !play {
		return nil
	}
	rom, err := os.ReadFile(w.project.output)
	if err != nil {
		return err
	}
	return w.startPlayback(rom)
}

func (w *workspace) restart() error {
	if len(w.playingROM) == 0 {
		return fmt.Errorf("build and play a ROM first")
	}
	return w.startPlayback(w.playingROM)
}

func (w *workspace) startPlayback(rom []byte) error {
	machine, err := emulator.NewROMMachine(emulator.DefaultConfig(), rom)
	if err != nil {
		return err
	}
	w.stopSound()
	if err := w.finish(nil); err != nil {
		return err
	}
	w.play = frontend.NewPlayback(machine)
	w.playingROM = rom
	w.selectTab(playTab)
	return nil
}

func (w *workspace) binding(kind string, index int) rombuild.Asset {
	var assets []rombuild.Asset
	for _, asset := range w.assets {
		if asset.Type == kind {
			assets = append(assets, asset)
		}
	}
	if len(assets) == 0 {
		return rombuild.Asset{}
	}
	return assets[index%len(assets)]
}

func (w *workspace) publishTiles() error {
	if w.tiles == nil {
		return fmt.Errorf("load a tile project first")
	}
	if err := w.refresh(); err != nil {
		return err
	}
	tiles, palette := w.binding("tiles", w.tileIndex), w.binding("palette", w.paletteIndex)
	if tiles.Name == "" || palette.Name == "" {
		return fmt.Errorf("declare tiles and palette assets in project.json")
	}
	patterns, colors, err := w.tiles.Encode()
	if err != nil {
		return err
	}
	binding := editorBinding{Project: w.bindingProjectPath(w.tiles.ProjectPath())}
	return w.publish([]publication{{tiles, patterns}, {palette, colors}}, map[string]editorBinding{
		tiles.Name: binding, palette.Name: binding,
	})
}

func (w *workspace) publishSound() error {
	if w.sound == nil {
		return fmt.Errorf("load a sound project first")
	}
	if err := w.refresh(); err != nil {
		return err
	}
	asset := w.binding("psg", w.soundIndex)
	if asset.Name == "" {
		return fmt.Errorf("declare a PSG asset in project.json")
	}
	name, data, err := w.sound.EncodeSelected()
	if err != nil {
		return err
	}
	binding := editorBinding{Project: w.bindingProjectPath(w.sound.ProjectPath()), Effect: name}
	old, err := w.project.loadBindings()
	if err != nil {
		return err
	}
	change := bindingChange{Asset: asset.Name, Editor: binding}
	if previous := old[asset.Name]; previous.Effect != "" && previous != binding && w.confirmSound != change {
		w.confirmSound = change
		return fmt.Errorf("%s was bound to %q; publish again to replace it with %q", asset.Name, previous.Effect, name)
	}
	w.confirmSound = bindingChange{}
	if err := w.publish([]publication{{asset, data}}, map[string]editorBinding{asset.Name: binding}); err != nil {
		return fmt.Errorf("publish %q: %w", name, err)
	}
	return nil
}

func (w *workspace) bindingProjectPath(path string) string {
	relative, err := filepath.Rel(w.project.root, path)
	if err == nil && filepath.IsLocal(relative) {
		return relative
	}
	return path
}

func (w *workspace) publish(entries []publication, bindings map[string]editorBinding) error {
	editablePaths := []string{w.editorPath(w.fields[1]), w.editorPath(w.fields[2])}
	if w.tiles != nil {
		editablePaths = append(editablePaths, w.tiles.ProjectPath())
	}
	if w.sound != nil {
		editablePaths = append(editablePaths, w.sound.ProjectPath())
	}
	for _, entry := range entries {
		target := filepath.Join(w.project.root, entry.asset.Path)
		if target == filepath.Join(w.project.root, bindingsFile) {
			return fmt.Errorf("asset path overlaps workspace bindings")
		}
		for _, path := range editablePaths {
			if resolved, err := filepath.EvalSymlinks(path); err == nil {
				path = resolved
			}
			if target == path {
				return fmt.Errorf("asset path overlaps editable project %q", path)
			}
		}
	}
	saved, err := w.project.loadBindings()
	if err != nil {
		return err
	}
	for name, binding := range bindings {
		saved[name] = binding
	}
	metadata, err := bindingPublication(saved)
	if err != nil {
		return err
	}
	return w.project.publish(append(entries, metadata)...)
}

func (w *workspace) report(err error, message string) {
	w.failed = err != nil
	if err != nil {
		message = err.Error()
	}
	w.message = message
	if err != nil {
		fmt.Fprintln(os.Stderr, "smsengine workspace:", err)
	}
}
