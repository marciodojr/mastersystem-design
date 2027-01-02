package editor

import (
	"fmt"
	"image"
	"image/color"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/text/v2"
	"github.com/marciodojr/mastersystem-design/internal/frontend/interaction"
	"github.com/marciodojr/mastersystem-design/internal/frontend/ui"
	"github.com/marciodojr/mastersystem-design/internal/smsengine/gui/editor/shell"
)

// A visit belongs to a user and a tab. Opening a different project does not
// reset it, and a project never supplies a preference path.
type workspaceHelp struct {
	dir                 string
	seen                map[shell.Tab]bool
	open, first, failed bool
	task                int
	clip                *helpGIF
	reader              *helpReader
	series              *helpSeries
}

func (h *workspaceHelp) init(root string) {
	*h = workspaceHelp{seen: make(map[shell.Tab]bool)}
	if root == "" {
		return
	}
	h.dir = filepath.Join(root, "workspace-help")
	for _, item := range shell.Navigation {
		data, err := os.ReadFile(filepath.Join(h.dir, item.ID))
		h.seen[item.Tab] = err == nil && string(data) == "seen\n"
	}
}

func (h *workspaceHelp) hide() {
	h.clip.dispose()
	h.clip = nil
	h.reader = nil
	h.series = nil
	h.open = false
}

func (w *workspace) offerHelp() {
	w.help.hide()
	if w.help.seen != nil && !w.help.seen[w.Tab] {
		w.showHelp(true)
	}
}

func (w *workspace) showHelp(first bool) {
	h := &w.help
	h.open, h.first, h.failed, h.task = true, first, false, 0
	if w.Tab == shell.PlayTab && w.play != nil {
		if err := w.play.Update(false); err != nil {
			w.Logs.Warn(err)
		}
	}
	if w.Tab == shell.SoundTab && w.sound != nil {
		w.sound.StopPreview()
	}
	w.PointerClaimed = w.Events.Left.Down
}

func (w *workspace) dismissHelp() {
	h := &w.help
	h.hide()
	// Remember only the page the user dismissed. A course launch can pass
	// through the first tab on its way to Emulator before the first frame is drawn.
	if h.first {
		h.seen[w.Tab] = true
		if h.dir != "" {
			path := filepath.Join(h.dir, w.Tab.NavigationItem().ID)
			if os.MkdirAll(h.dir, 0700) == nil {
				_ = os.WriteFile(path, []byte("seen\n"), 0600)
			}
		}
	}
}

func (w *workspace) helpAvailable() bool {
	if w.help.seen == nil || w.tiles == nil || w.Dialog != shell.NoDialog || w.entitySave.Open || w.folderPicker != nil {
		return false
	}
	if w.importVisible() {
		return !w.importer.picking() && !w.importer.replace.Open
	}
	return !(w.Tab == shell.MapTab && w.Map.MapDialogOpen() ||
		w.Tab == shell.SpritesTab && w.actors.AnimationMode && w.actors.Track.Draft.Kind != "")
}

const helpButtonWidth = 92

func (w *workspace) helpButton() image.Rectangle {
	r := w.Frame().Bottom
	if w.desktop != nil && !w.importVisible() {
		r.Max.X -= w.desktopInset()
	}
	r.Min.X = r.Max.X - helpButtonWidth
	return r.Inset(2)
}

func (w *workspace) drawHelpButton(screen *ebiten.Image) {
	key := interaction.Shortcut("workspace.help")
	w.Button(screen, w.helpButton(), strings.TrimSpace(shell.Projects["workspaceHelp"].Title+"  "+key.Primary()), false)
	ui.Hint(screen, w.helpButton(), key.Hint(fmt.Sprintf(shell.Projects["helpSkip"].Confirm, w.Tab.NavigationItem().Label)))
}

type helpLayout struct {
	panel, close, read, leave            image.Rectangle
	series, episodes, playlist           image.Rectangle
	watch                                [len(episodeVideoIDs)]image.Rectangle
	tasks                                []image.Rectangle
	steps                                [3]image.Rectangle
	back, pause, replay, picture, expand image.Rectangle
	body, caption, contents              image.Rectangle
	articles                             [3]image.Rectangle
}

var helpStepKeys = [...]interaction.Shortcut{"help.step1", "help.step2", "help.step3"}

func (w *workspace) helpLayout() helpLayout {
	var l helpLayout
	if a := w.help.reader; a != nil {
		return a.layout(w.Size)
	}
	l.panel = boxAt((w.Size.X-772)/2, (w.Size.Y-520)/2, 772, 520)
	r := l.panel
	l.close = boxAt(r.Max.X-110, r.Min.Y+21, 90, 40)
	l.leave = boxAt(r.Max.X-204, r.Max.Y-60, 184, 42)
	if w.help.series != nil {
		l.back = boxAt(l.leave.Min.X-172, l.leave.Min.Y, 160, 42)
		l.playlist = boxAt(l.close.Min.X-137, l.close.Min.Y, 130, l.close.Dy())
		for i := range l.watch {
			l.watch[i] = boxAt(r.Max.X-228, r.Min.Y+94+i*38, 202, 38)
		}
		return l
	}
	l.series = boxAt(r.Min.X+26, r.Min.Y+326, r.Dx()-52, 102)
	l.episodes = boxAt(l.series.Max.X-140, l.series.Min.Y+30, 126, 42)
	l.read = boxAt(l.leave.Min.X-148, l.leave.Min.Y, 136, 42)
	for i := range l.steps {
		l.steps[i] = boxAt(r.Min.X+268, r.Min.Y+106+i*70, 484, 64)
	}
	l.tasks = make([]image.Rectangle, len(w.Tab.NavigationItem().Tasks))
	stride := 210 / len(l.tasks)
	height := min(50, stride-6)
	for i := range l.tasks {
		y := r.Min.Y + 103 + i*stride + (stride-height)/2
		l.tasks[i] = boxAt(r.Min.X+26, y, 212, height)
	}
	return l
}

func (w *workspace) updateHelp(now time.Time) {
	l, h, in := w.helpLayout(), &w.help, w.Events
	click := func(r image.Rectangle) bool { return in.Left.Clicked && in.Cursor.In(r) }
	if in.Left.Clicked {
		w.PointerClaimed = true
		w.dismissClick.Start(now, in.Cursor)
	}
	if click(l.close) || click(l.leave) || in.Pressed("workspace.help") || in.Pressed("confirm") {
		w.dismissHelp()
		return
	}
	if h.reader != nil {
		w.updateArticle(l, now)
		return
	}
	if h.series != nil {
		w.updateSeries(l)
		return
	}
	if click(l.episodes) || in.Pressed("help.series") {
		h.series = &helpSeries{}
		for i, item := range shell.Navigation {
			if item.Tab == w.Tab {
				h.series.selected = i
				break
			}
		}
		return
	}
	if in.Pressed("cancel") {
		w.dismissHelp()
		return
	}
	if click(l.read) || in.Pressed("help.play") {
		w.openArticle(0)
		return
	}
	for i, b := range l.steps {
		if click(b) || in.Pressed(helpStepKeys[i]) {
			w.openArticle(i)
			return
		}
	}
	prev := h.task
	if in.Pressed("help.next") || in.Pressed("help.down") {
		h.task++
	} else if in.Pressed("help.previous") || in.Pressed("help.up") {
		h.task--
	}
	h.task = (h.task + len(l.tasks)) % len(l.tasks)
	for i, b := range l.tasks {
		if click(b) {
			h.task = i
		}
	}
	if prev != h.task {
		h.failed = false
	}
}

func (w *workspace) drawHelp(screen *ebiten.Image) {
	ui.ResetModalCursor(screen)
	ui.FillRect(screen, screen.Bounds(), color.RGBA{R: 3, G: 5, B: 9, A: 150})
	p := welcomePainter{workspace: w, dst: screen}
	l, h, item := w.helpLayout(), &w.help, w.Tab.NavigationItem()
	r := l.panel
	p.surface(r, ink.Card, theme.Border)
	exit := shell.Projects["helpSkip"]
	verb := exit.Message
	if h.first {
		verb = exit.Title
	}
	leave := fmt.Sprintf(verb, item.Label)
	p.helpLink(l.leave, "Forward", leave)
	ui.Hint(screen, l.leave, interaction.Shortcut("confirm").Hint(leave))
	g := shell.Projects["helpGIF"]
	task := item.Tasks[h.task]
	if h.reader != nil {
		p.drawArticle(l)
		return
	}
	if h.series != nil {
		p.drawSeries(l)
		return
	}
	x, y := r.Min.X+26, r.Min.Y+21
	info := shell.Projects["workspaceHelp"]
	p.surface(boxAt(x, y, 44, 44), ink.Blue, nil)
	ui.DrawActionIcon(screen, item.Label, float32(x+22), float32(y+22), ink.Primary)
	p.label(x+58, y-1, 23, fmt.Sprintf(exit.Confirm, item.Label), theme.Text, true)
	p.label(x+58, y+29, 14, info.Message, theme.SecondaryText, false)
	closeLabel := shell.Projects["helpClose"].Title
	p.helpLink(l.close, "Close", closeLabel)
	ui.Hint(screen, l.close, interaction.Shortcut("cancel").Hint(closeLabel))
	ui.FillRect(screen, boxAt(x, y+66, r.Dx()-52, 1), theme.Border)
	for i, b := range l.tasks {
		active := i == h.task
		p.helpHighlight(b, active)
		t := item.Tasks[i]
		ui.DrawActionIcon(screen, t.Icon, float32(b.Min.X+22), float32(b.Min.Y+b.Dy()/2), ink.Primary)
		b.Min.X += 42
		p.line(b, 16, t.Title, ink.Primary, active)
	}
	ui.FillRect(screen, boxAt(x+228, l.steps[0].Min.Y, 1, l.steps[2].Max.Y-l.steps[0].Min.Y), theme.Border)
	for i, b := range l.steps {
		p.helpHighlight(b, false)
		cy := b.Min.Y + b.Dy()/2
		badge := boxAt(b.Min.X+8, cy-14, 48, 28)
		p.surface(badge, ink.Blue, nil)
		p.line(boxAt(badge.Min.X+8, badge.Min.Y, 14, badge.Dy()), 16, fmt.Sprint(i+1), ink.Primary, true)
		ui.DrawActionIcon(screen, "Forward", float32(badge.Max.X-14), float32(cy), ink.Primary)
		lines := ui.WrapLabel(p.face(15, false), task.Steps[i].Text, b.Dx()-76)
		for j, line := range lines {
			p.label(b.Min.X+68, cy-len(lines)*10+j*20, 15, line, ink.Primary, false)
		}
	}
	p.drawEpisode(l)
	y = r.Max.Y - 76
	ui.FillRect(screen, boxAt(x, y, r.Dx()-52, 1), theme.Border)
	p.helpLink(l.read, "Logs", g.Title)
	ui.Hint(screen, l.read, interaction.Shortcut("help.play").Hint(g.Title))
	if h.failed {
		p.paragraph(x, y+18, 340, 2, shell.Projects["helpArticle"].Message, theme.Warning)
	} else {
		p.label(x, y+28, 15, interaction.Shortcut("workspace.help").Hint(info.Confirm), theme.SecondaryText, false)
	}
}

func (p welcomePainter) helpHighlight(b image.Rectangle, selected bool) {
	ui.Pointer(p.dst, b)
	if p.Events.Cursor.In(b) {
		p.surface(b, theme.Hover, nil)
	} else if selected {
		p.surface(b, ink.Blue, nil)
	}
}

func (p welcomePainter) helpLink(b image.Rectangle, icon, label string) {
	p.helpHighlight(b, false)
	width, _ := text.Measure(label, p.face(16, true), 0)
	x := b.Min.X + max(4, (b.Dx()-int(width)-ui.ButtonIconSize-8)/2)
	ui.DrawActionIcon(p.dst, icon, float32(x+ui.ButtonIconSize/2), float32(b.Min.Y+b.Dy()/2), ink.Primary)
	b.Min.X = x + ui.ButtonIconSize + 8
	p.line(b, 16, label, ink.Primary, true)
}
