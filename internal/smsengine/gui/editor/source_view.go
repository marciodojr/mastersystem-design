package editor

import (
	"fmt"
	"image"
	"math"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"unicode/utf8"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/text/v2"
	"github.com/marciodojr/mastersystem-design/internal/frontend/interaction"
	"github.com/marciodojr/mastersystem-design/internal/frontend/ui"
	"github.com/marciodojr/mastersystem-design/internal/smsengine/gui/editor/project"
	"github.com/marciodojr/mastersystem-design/internal/smsengine/gui/editor/shell"
)

type sourceView struct {
	files                    []string
	file                     project.Source
	buf                      interaction.SourceBuffer
	search                   interaction.TextInput
	query, message, pending  string
	first, offset, firstFile int
	dragging, confirmClose   bool
	discard                  ui.ConfirmDialog
}

func (s *sourceView) dirty() bool { return s.file.Text != s.buf.Text }
func (w *workspace) beginSource() error {
	names, err := w.project.SourceNames()
	if err != nil {
		return err
	}
	s := &sourceView{files: names}
	if err = s.load(w.project, names[0]); err != nil {
		return err
	}
	w.hub = nil
	w.source = s
	return nil
}
func (s *sourceView) load(p project.Project, name string) error {
	file, err := p.Source(name)
	if err != nil {
		return err
	}
	*s = sourceView{files: s.files, file: file, firstFile: s.firstFile}
	s.buf.Text = file.Text
	return nil
}
func (s *sourceView) leave(w *workspace, target string) error {
	if target == "" {
		w.source = nil
		return nil
	}
	if err := s.load(w.project, target); err != nil {
		s.message = err.Error()
	}
	return nil
}

const lineHeight = 22

type sourceLayout struct {
	area, files, search image.Rectangle
	buttons             map[string]image.Rectangle
	rows, cols          int
	cw                  float64
}

func (w *workspace) sourceLayout() sourceLayout {
	wide := w.Size.X
	l := sourceLayout{area: image.Rect(198, 112, wide-16, w.Size.Y-56), files: image.Rect(16, 112, 186, w.Size.Y-56), buttons: map[string]image.Rectangle{}}
	l.search = image.Rect(198, 60, wide-224, 96)
	l.buttons["find"] = image.Rect(wide-216, 60, wide-16, 96)
	right := wide - 16
	for _, key := range []string{"save", "back", "undo", "external"} {
		width := 82
		if key == "external" {
			width = 180
		}
		l.buttons[key] = image.Rect(right-width, 12, right, 48)
		right -= width + 6
	}
	l.cw, _ = text.Measure("M", w.Logs.TextFace, 0)
	l.rows = (l.area.Dy() - 12) / lineHeight
	l.cols = int(float64(l.area.Dx()-76) / l.cw)
	return l
}

func (l sourceLayout) file(i int) image.Rectangle {
	r := l.files
	r.Min.Y += i * 40
	r.Max.Y = r.Min.Y + 35
	return r
}
func sourceColumns(line string) int {
	return utf8.RuneCountInString(line) + 3*strings.Count(line, "\t")
}
func (s *sourceView) position() (int, int) {
	pre := string([]rune(s.buf.Text)[:s.buf.Caret])
	return strings.Count(pre, "\n"), sourceColumns(pre[strings.LastIndexByte(pre, '\n')+1:])
}
func (s *sourceView) reveal(l sourceLayout) {
	y, x := s.position()
	s.first = max(0, min(y, max(s.first, y-l.rows+1)))
	s.offset = max(0, min(x, max(s.offset, x-l.cols+1)))
}
func (s *sourceView) hit(l sourceLayout, p image.Point) int {
	row := s.first + max(0, (p.Y-l.area.Min.Y-6)/lineHeight)
	col := s.offset + int(math.Round(float64(p.X-l.area.Min.X-64)/l.cw))
	pos := 0
	for n, line := range strings.Split(s.buf.Text, "\n") {
		if n == row {
			for _, c := range line {
				if col <= 0 {
					break
				}
				pos++
				col--
				if c == '\t' {
					col -= 3
				}
			}
			return pos
		}
		pos += utf8.RuneCountInString(line) + 1
	}
	return max(0, pos-1)
}
func (s *sourceView) find(l sourceLayout) {
	if s.query == "" {
		s.search.Focus("")
		return
	}
	if !s.buf.Find(s.query) {
		s.message = "No match in this file."
		return
	}
	s.message = ""
	s.search.Blur()
	s.reveal(l)
	row, _ := s.position()
	s.first = max(0, min(row-l.rows/2, strings.Count(s.buf.Text, "\n")+1-l.rows))
}

func (w *workspace) updateSource() error {
	s, in, l := w.source, w.Events, w.sourceLayout()
	w.PointerClaimed = in.Left.Down
	if s.discard.Open {
		switch s.discard.Update(in, w.Size, in.Cursor, in.Left.Clicked) {
		case ui.DialogConfirm:
			if s.confirmClose {
				w.source = nil
				return w.requestClose()
			}
			return s.leave(w, s.pending)
		case ui.DialogCancel:
			s.confirmClose = false
		}
		return nil
	}
	clicked := func(r image.Rectangle) bool { return in.Left.Clicked && in.Cursor.In(r) }
	if in.Pressed("source.find") {
		s.search.SelectAll(s.query)
		return nil
	}
	if clicked(l.buttons["find"]) || s.search.Focused() && in.Pressed("confirm") {
		s.find(l)
		return nil
	}
	if s.search.Focused() && in.Pressed("cancel") {
		s.search.Blur()
		return nil
	}
	if clicked(l.search) || s.search.Focused() && !in.Left.Clicked {
		value, err := w.EditLine(&s.search, l.search, in.Cursor, in.Left.Clicked, s.query, 256)
		if err != nil {
			s.message = err.Error()
		} else {
			s.query = value
		}
		return nil
	}
	if in.Left.Clicked {
		s.search.Blur()
	}
	target := ""
	for i := s.firstFile; i < min(len(s.files), s.firstFile+l.files.Dy()/40); i++ {
		if clicked(l.file(i - s.firstFile)) {
			target = s.files[i]
		}
	}
	if target != "" || in.Pressed("cancel") || clicked(l.buttons["back"]) {
		if s.dirty() {
			s.pending = target
			s.discard.Show(shell.Projects["discard"])
			return nil
		}
		return s.leave(w, target)
	}
	if clicked(l.buttons["save"]) || in.Pressed("project.save") {
		if !s.file.ReadOnly {
			if err := s.file.Save(s.buf.Text); err != nil {
				s.message = err.Error()
			} else {
				w.source = nil
			}
		}
		return nil
	}
	if clicked(l.buttons["external"]) && !s.file.ReadOnly {
		if s.dirty() {
			s.message = "Save or cancel these edits first."
			return nil
		}
		file := filepath.Join(w.project.Root, s.file.Name)
		app := "xdg-open"
		switch runtime.GOOS {
		case "darwin":
			app = "open"
		case "windows":
			app = "notepad.exe"
		}
		cmd := exec.Command(app, file)
		if err := cmd.Start(); err != nil {
			s.message = err.Error()
		} else {
			go cmd.Wait()
			w.source = nil
		}
		return nil
	}
	if clicked(l.buttons["undo"]) && !s.file.ReadOnly {
		s.buf.Undo(false)
		s.reveal(l)
		return nil
	}
	if in.WheelY != 0 {
		if in.Cursor.In(l.files) {
			s.firstFile = max(0, min(len(s.files)-l.files.Dy()/40, s.firstFile-int(in.WheelY)))
		} else if in.Shift {
			s.offset = max(0, s.offset-int(in.WheelY)*4)
		} else {
			s.first = max(0, min(strings.Count(s.buf.Text, "\n")+1-l.rows, s.first-int(in.WheelY)*3))
		}
	}
	if in.Left.Clicked {
		s.dragging = in.Cursor.In(l.area)
	}
	if s.dragging && (in.Left.Down || in.Left.Clicked) {
		s.buf.Move(s.hit(l, in.Cursor), in.Shift || !in.Left.Clicked)
	}
	if !in.Left.Down {
		s.dragging = false
	}
	if len(in.Text) == 0 && len(in.Keys) == 0 {
		return nil
	}
	s.message = ""
	if in.Pressed("text.copy") || in.Pressed("source.cut") {
		if val := s.buf.Selected(); val != "" {
			if err := w.Clipboard.Copy(val); err != nil {
				s.message = err.Error()
				return nil
			}
		}
	}
	if in.Pressed("text.paste") && len(in.Text) == 0 {
		val, err := w.Clipboard.Paste()
		if err != nil {
			s.message = err.Error()
			return nil
		}
		in.Text = []rune(val)
	}
	s.buf.Edit(in, s.file.ReadOnly, l.rows)
	s.reveal(l)
	return nil
}

func (w *workspace) drawSource(screen *ebiten.Image) {
	s, l := w.source, w.sourceLayout()
	title := w.name + "   /   " + s.file.Name
	if s.dirty() {
		title = "* " + title
	}
	w.Label(screen, w.Short(title, l.buttons["external"].Min.X-28), 16, 18, theme.Text)
	for k, r := range l.buttons {
		state := ui.SelectionState(k == "save", w.Events.Cursor.In(r))
		if s.file.ReadOnly && k != "back" && k != "find" {
			state = ui.ButtonDisabled
		}
		theme.DrawButtonState(screen, w.Face.Source, r, shell.Projects[k].Title, state)
	}
	w.Label(screen, "Project files", 16, 68, theme.Text)
	theme.DrawTextInput(screen, w.Face.Source, l.search, s.search, s.query, interaction.Shortcut("source.find").Hint("Search in this file"), true)
	for i := s.firstFile; i < min(len(s.files), s.firstFile+l.files.Dy()/40); i++ {
		name := s.files[i]
		label := filepath.Base(name)
		if label == "manifest_assets.go" {
			label = "Declarations · locked"
		}
		w.Button(screen, l.file(i-s.firstFile), label, name == s.file.Name)
		ui.Hint(screen, l.file(i-s.firstFile), name)
	}
	ui.FillRect(screen, l.area, theme.Panel)
	row, col := s.position()
	a, z := s.buf.Selection()
	origin := l.area.Min.Add(image.Pt(64, 6))
	x := func(n int) int { return origin.X + int(math.Round(l.cw*float64(n-s.offset))) }
	pos := 0
	for i, line := range strings.Split(s.buf.Text, "\n") {
		if i >= s.first+l.rows {
			break
		}
		start := pos
		pos += utf8.RuneCountInString(line) + 1
		if i < s.first {
			continue
		}
		y := origin.Y + (i-s.first)*lineHeight
		if i == row {
			ui.FillRect(screen, image.Rect(l.area.Min.X, y, l.area.Max.X, y+lineHeight), theme.Control)
		}
		if a < z && z > start && a < pos {
			runes := []rune(line)
			left := sourceColumns(string(runes[:max(0, a-start)]))
			right := sourceColumns(string(runes[:min(z-start, len(runes))]))
			sel := image.Rect(x(left), y, x(right), y+lineHeight).Intersect(image.Rect(origin.X, y, l.area.Max.X, y+lineHeight))
			if !sel.Empty() {
				ui.FillRect(screen, sel, theme.Hover)
			}
		}
		ui.DrawLabel(screen, w.Logs.TextFace, fmt.Sprintf("%4d", i+1), image.Pt(l.area.Min.X+5, y), theme.SecondaryText)
		expanded := []rune(strings.ReplaceAll(line, "\t", "    "))
		if s.offset < len(expanded) {
			visible := expanded[s.offset:min(len(expanded), s.offset+l.cols)]
			ui.DrawLabel(screen, w.Logs.TextFace, string(visible), image.Pt(origin.X, y), theme.Text)
		}
		if i == row && !s.search.Focused() && col >= s.offset && col <= s.offset+l.cols {
			ui.FillRect(screen, image.Rect(x(col), y, x(col)+2, y+lineHeight), theme.Focus)
		}
	}
	status := fmt.Sprintf("Line %d   ·   Column %d   ·   Enter keeps indentation   ·   Shift + scroll moves sideways", row+1, col+1)
	color := theme.SecondaryText
	if s.file.ReadOnly {
		status = "Generated asset declarations   ·   Read only"
	}
	if s.message != "" {
		status = s.message
		color = theme.Warning
	}
	w.Label(screen, w.Short(status, w.Size.X-32), 16, w.Size.Y-40, color)
	if s.discard.Open {
		theme.DrawConfirmDialog(screen, w.Face.Source, s.discard)
	}
}
