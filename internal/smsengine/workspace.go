// Package smsengine hosts the integrated ROM development workspace.
package smsengine

import (
	"bytes"
	"errors"
	"fmt"
	"image"
	"os"
	"path/filepath"
	"strings"
	"unicode/utf8"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/inpututil"
	"github.com/hajimehoshi/ebiten/v2/text/v2"
	"github.com/marciodojr/mastersystem-design/internal/emulator"
	"github.com/marciodojr/mastersystem-design/internal/frontend"
	"github.com/marciodojr/mastersystem-design/internal/romkit/assetlibrary"
	"github.com/marciodojr/mastersystem-design/internal/romkit/sound"
	"github.com/marciodojr/mastersystem-design/internal/romkit/soundeditor"
	"github.com/marciodojr/mastersystem-design/internal/romkit/tile"
	"github.com/marciodojr/mastersystem-design/internal/romkit/tileeditor"
	"golang.org/x/image/font/gofont/goregular"
)

const (
	width         = 1000
	canvasHeight  = 716
	toolbarHeight = 88
	logLineHeight = 22
	logLimit      = 2000
)

type tab int

const (
	tilesTab tab = iota
	soundTab
	playTab
	logTab
)

var (
	navLabels = []string{"Tiles", "Sound", "Play", "Log"}

	saveButton    = image.Rect(446, 12, 526, 48)
	buildButton   = image.Rect(534, 12, 614, 48)
	playButton    = image.Rect(622, 12, 745, 48)
	restartButton = image.Rect(753, 12, 838, 48)
	openButton    = image.Rect(846, 12, 988, 48)

	folderField  = image.Rect(16, 102, 840, 141)
	folderSubmit = image.Rect(850, 102, 988, 141)
)

type logLine struct {
	text   string
	failed bool
}

type effectRename struct{ old, new string }

type workspace struct {
	project       project
	name          string
	face          *text.GoTextFace
	tab           tab
	tiles         *tileeditor.View
	sound         *soundeditor.View
	play          *frontend.Playback
	playingROM    []byte
	canvas        *ebiten.Image
	effectRenames []effectRename

	latest    logLine
	log       []logLine
	logOffset int
	folder    string
	entering  bool
}

// Run opens or initializes a ROM workspace in the given directory.
func Run(dir string) error {
	w, err := newWorkspace()
	if err != nil {
		return err
	}
	if err := w.open(dir); err != nil {
		return err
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

func newWorkspace() (*workspace, error) {
	face, err := text.NewGoTextFaceSource(bytes.NewReader(goregular.TTF))
	if err != nil {
		return nil, err
	}
	return &workspace{face: &text.GoTextFace{Source: face, Size: 16}}, nil
}

func (w *workspace) Layout(_, _ int) (int, int) { return width, toolbarHeight + canvasHeight }

func (w *workspace) Update() error {
	if ebiten.IsWindowBeingClosed() {
		if w.canDiscard() {
			return ebiten.Termination
		}
		return nil
	}
	if (ebiten.IsKeyPressed(ebiten.KeyControl) || ebiten.IsKeyPressed(ebiten.KeyMeta)) && inpututil.IsKeyJustPressed(ebiten.KeyS) {
		w.report(w.save(), "Workspace saved")
		return nil
	}
	x, y := ebiten.CursorPosition()
	if inpututil.IsMouseButtonJustPressed(ebiten.MouseButtonLeft) && w.click(image.Pt(x, y)) {
		return nil
	}
	switch w.tab {
	case tilesTab:
		return w.tiles.UpdateAt(x, y-toolbarHeight)
	case soundTab:
		return w.sound.UpdateAt(x, y-toolbarHeight)
	case playTab:
		if w.play != nil {
			return w.play.Update(true)
		}
	case logTab:
		w.updateLog()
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
	case point.In(saveButton):
		w.report(w.save(), "Workspace saved")
	case point.In(buildButton):
		w.report(w.build(false), "ROM built")
	case point.In(playButton):
		w.report(w.build(true), "ROM built and playing")
	case point.In(restartButton):
		w.report(w.restart(), "Restarted")
	case point.In(openButton):
		w.selectTab(logTab)
		w.folder = w.project.root
		w.entering = true
	case w.tab == logTab && w.entering && point.In(folderSubmit):
		w.submitFolder()
	default:
		return point.Y < toolbarHeight
	}
	return true
}

func (w *workspace) updateLog() {
	if w.entering {
		switch {
		case inpututil.IsKeyJustPressed(ebiten.KeyEscape):
			w.entering = false
		case inpututil.IsKeyJustPressed(ebiten.KeyEnter):
			w.submitFolder()
		default:
			if (ebiten.IsKeyPressed(ebiten.KeyControl) || ebiten.IsKeyPressed(ebiten.KeyMeta)) && inpututil.IsKeyJustPressed(ebiten.KeyA) {
				w.folder = ""
			}
			if inpututil.IsKeyJustPressed(ebiten.KeyBackspace) && w.folder != "" {
				_, size := utf8.DecodeLastRuneInString(w.folder)
				w.folder = w.folder[:len(w.folder)-size]
			}
			w.folder += string(ebiten.AppendInputChars(nil))
		}
	}
	_, wheel := ebiten.Wheel()
	w.logOffset += int(wheel * 3)
	switch {
	case inpututil.IsKeyJustPressed(ebiten.KeyPageUp):
		w.logOffset += w.logVisibleRows()
	case inpututil.IsKeyJustPressed(ebiten.KeyPageDown):
		w.logOffset -= w.logVisibleRows()
	case inpututil.IsKeyJustPressed(ebiten.KeyHome):
		w.logOffset = len(w.log)
	case inpututil.IsKeyJustPressed(ebiten.KeyEnd):
		w.logOffset = 0
	}
	w.logOffset = min(max(w.logOffset, 0), max(0, len(w.log)-w.logVisibleRows()))
}

func (w *workspace) submitFolder() {
	if !w.canDiscard() {
		return
	}
	if err := w.open(w.folder); err != nil {
		w.report(err, "")
	}
}

func (w *workspace) canDiscard() bool {
	tilesOK := w.tiles == nil || w.tiles.RequestClose()
	soundOK := w.sound == nil || w.sound.RequestClose()
	if !tilesOK || !soundOK {
		w.report(fmt.Errorf("unsaved editor changes; save or repeat the action to discard"), "")
		return false
	}
	return true
}

func (w *workspace) open(dir string) error {
	p, err := openWorkspace(dir)
	if err != nil {
		return err
	}
	cfg, err := p.readConfig()
	if err != nil {
		return err
	}
	tiles := tile.NewProject()
	if cfg.Tiles != nil {
		tiles = *cfg.Tiles
	}
	tileView, err := tileeditor.NewEmbedded(tiles, cfg.TileLayout, catalogPath(p), w.editorMessage)
	if err != nil {
		return err
	}
	effects := sound.NewLibrary()
	if cfg.Sound != nil {
		effects = *cfg.Sound
	}
	soundView, err := soundeditor.NewEmbedded(effects, filepath.Join(p.root, "build", "sound-batches"), catalogPath(p), w.editorMessage)
	if err != nil {
		return err
	}
	w.stopSound()
	if err := w.finish(nil); err != nil {
		return err
	}
	w.project, w.name = p, cfg.Name
	w.tiles, w.sound = tileView, soundView
	w.effectRenames = nil
	w.sound.SetEffectHandlers(func(old, new string) {
		w.effectRenames = append(w.effectRenames, effectRename{old, new})
	}, w.canRemoveEffect)
	w.playingROM = nil
	w.tab, w.entering = tilesTab, false
	w.report(nil, "Workspace opened")
	return nil
}

func catalogPath(p project) string {
	local := filepath.Join(p.root, "asset-library")
	if info, err := os.Stat(local); err == nil && info.IsDir() {
		return local
	}
	return assetlibrary.DefaultDir
}

func (w *workspace) save() error {
	cfg, err := w.project.readConfig()
	if err != nil {
		return err
	}
	tiles, layout := w.tiles.Snapshot()
	effects, err := w.sound.Snapshot()
	if err != nil {
		return err
	}
	cfg.Tiles, cfg.TileLayout, cfg.Sound = &tiles, layout, &effects
	w.applyEffectRenames(cfg.Effects)
	if err := w.project.saveConfig(cfg); err != nil {
		return err
	}
	w.effectRenames = nil
	w.tiles.MarkSaved()
	w.sound.MarkSaved()
	w.name = cfg.Name
	return nil
}

func (w *workspace) applyEffectRenames(effects map[string]string) {
	for _, change := range w.effectRenames {
		for asset, name := range effects {
			if name == change.old {
				effects[asset] = change.new
			}
		}
	}
}

func (w *workspace) canRemoveEffect(effect string) bool {
	cfg, err := w.project.readConfig()
	if err != nil {
		w.report(err, "")
		return false
	}
	w.applyEffectRenames(cfg.Effects)
	for _, name := range cfg.Effects {
		if name == effect {
			return false
		}
	}
	return true
}

func (w *workspace) selectTab(next tab) {
	if w.tab == next {
		return
	}
	w.entering = false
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
	if w.play == nil {
		return err
	}
	closeErr := w.play.Close()
	w.play = nil
	return errors.Join(err, closeErr)
}

func (w *workspace) build(play bool) error {
	if err := w.project.build(); err != nil {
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

func (w *workspace) report(err error, message string) {
	if err != nil {
		message = err.Error()
		fmt.Fprintln(os.Stderr, "smsengine workspace:", err)
	}
	w.editorMessage(message, err != nil)
}

func (w *workspace) editorMessage(message string, failed bool) {
	if message == "" {
		return
	}
	lines := strings.Split(message, "\n")
	w.latest = logLine{text: lines[0], failed: failed}
	size := len(w.log)
	for _, line := range lines {
		runes := []rune(line)
		for len(runes) > 0 {
			count := w.fit(runes, width-44)
			w.log = append(w.log, logLine{text: string(runes[:count]), failed: failed})
			runes = runes[count:]
		}
	}
	if w.logOffset > 0 {
		w.logOffset += len(w.log) - size
	}
	if len(w.log) > logLimit {
		w.log = append([]logLine(nil), w.log[len(w.log)-logLimit:]...)
	}
}
