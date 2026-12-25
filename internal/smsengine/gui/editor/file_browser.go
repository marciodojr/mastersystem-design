package editor

import (
	"fmt"
	"image"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/marciodojr/mastersystem-design/internal/frontend/interaction"
	"github.com/marciodojr/mastersystem-design/internal/frontend/ui"
	"github.com/marciodojr/mastersystem-design/internal/smsengine/gui/editor/shell"
	"github.com/marciodojr/mastersystem-design/internal/smsengine/gui/editor/tiles"
)

// fileBrowser owns only navigation. The caller decides what selecting a path
// means and whether replacing the current work requires confirmation.
type fileBrowser struct {
	directoriesOnly       bool
	folder, browseMessage string
	files                 []os.DirEntry
	first, fileFocus      int
}

type browserAction int

const (
	browserStay browserAction = iota
	browserCancel
	browserTypePath
	browserSelect
)

func (b *fileBrowser) browse(folder string) {
	entries, err := os.ReadDir(folder)
	if err != nil {
		if b.folder == "" {
			b.folder = folder
		}
		b.browseMessage = err.Error()
		return
	}
	b.folder, b.first, b.fileFocus = folder, 0, 0
	b.files = nil
	b.browseMessage = ""
	for _, entry := range entries {
		if !entry.IsDir() {
			if b.directoriesOnly {
				continue
			}
			ext := strings.ToLower(filepath.Ext(entry.Name()))
			if ext != ".png" && ext != ".webp" {
				continue
			}
			b.browseMessage = "Scroll to browse PNG and WebP files"
		}
		b.files = append(b.files, entry)
	}
}

func (b *fileBrowser) atRoot() bool {
	return filepath.Dir(b.folder) == b.folder
}

func (b *fileBrowser) footer(visible int) string {
	if b.browseMessage != "" {
		return b.browseMessage
	}
	if !b.directoriesOnly || len(b.files) == 0 {
		return tiles.BrowserEmptyHint(b.directoriesOnly, b.atRoot())
	}
	if visible < len(b.files) {
		return fmt.Sprintf("Folders %d–%d of %d · Scroll or use the arrow keys", b.first+1, b.first+visible, len(b.files))
	}
	return "Choose a subfolder or open the current folder."
}

const browserRowHeight = 36

type browserLayout struct {
	up, cancel, files, enter, open image.Rectangle
}

func layoutBrowser(size image.Point) browserLayout {
	w, h := size.X, size.Y
	return browserLayout{
		up: image.Rect(20, 16, 100, 50), cancel: image.Rect(w-122, 16, w-18, 50),
		files: image.Rect(20, 74, w-20, h-80),
		enter: image.Rect(w-310, h-58, w-182, h-22), open: image.Rect(w-170, h-58, w-20, h-22),
	}
}

func (l browserLayout) row(i int) image.Rectangle {
	y := l.files.Min.Y + i*browserRowHeight
	return image.Rect(l.files.Min.X, y, l.files.Max.X, y+browserRowHeight-3)
}

// Both pickers can expose a child row or a workspace action (including
// Save) beneath the first click. Consume the repeat before it reaches either.
func (w *workspace) updateBrowser(b *fileBrowser, in interaction.Input) (browserAction, string) {
	l := layoutBrowser(w.Size)
	previous := b.folder
	action, path := b.update(in, l)
	if in.Left.Clicked {
		entered := in.Cursor.In(l.files) && b.folder != previous
		cancelled := in.Cursor.In(l.cancel) && action == browserCancel
		if entered || cancelled || action == browserTypePath {
			w.dismissClick.Start(time.Now(), in.Cursor)
		}
	}
	return action, path
}

func (b *fileBrowser) update(in interaction.Input, l browserLayout) (browserAction, string) {
	// Focus order follows the header controls, visible entries and footer.
	end := 2 + len(b.files)
	count := end
	if b.directoriesOnly {
		count += 2
	}
	n := max(1, l.files.Dy()/browserRowHeight)
	b.first = max(0, min(len(b.files)-n, b.first-int(in.WheelY)*3))
	// Keep Enter on a visible entry after scrolling, without moving header or footer focus.
	if in.WheelY != 0 && b.fileFocus >= 2 && b.fileFocus < end {
		b.fileFocus = 2 + max(b.first, min(b.fileFocus-2, b.first+n-1))
	}
	if in.Pressed("cancel") {
		return browserCancel, ""
	}
	step := importStep(in)
	if step == 0 {
		step = importDirection(in).Y
	}
	if step != 0 {
		b.fileFocus = (b.fileFocus + step + count) % count
	}
	// Resizing can hide the focused row even without a navigation key.
	if row := b.fileFocus - 2; row >= 0 && row < len(b.files) {
		b.first = min(row, max(b.first, row-n+1))
	}
	if step != 0 {
		return browserStay, ""
	}
	index := -1
	if in.Left.Clicked {
		c := in.Cursor
		switch {
		case c.In(l.up):
			index = 0
		case c.In(l.cancel):
			index = 1
		case c.In(l.files):
			row := (c.Y - l.files.Min.Y) / browserRowHeight
			if row < n && c.In(l.row(row)) && row+b.first < len(b.files) {
				index = 2 + b.first + row
			}
		case b.directoriesOnly && c.In(l.enter):
			index = end
		case b.directoriesOnly && c.In(l.open):
			index = end + 1
		}
	} else if importActivate(in) {
		index = b.fileFocus
	}
	switch index {
	case -1:
	case 0:
		// Keep Up focused on arrival at the root. Another Enter must
		// neither reset the listing nor activate a different control.
		if !b.atRoot() {
			b.browse(filepath.Dir(b.folder))
		}
	case 1:
		return browserCancel, ""
	case end:
		return browserTypePath, b.folder
	case end + 1:
		if _, err := os.ReadDir(b.folder); err != nil {
			b.browseMessage = err.Error()
			break
		}
		return browserSelect, b.folder
	default:
		entry := b.files[index-2]
		path := filepath.Join(b.folder, entry.Name())
		if !entry.IsDir() {
			return browserSelect, path
		}
		b.browse(path)
	}
	return browserStay, ""
}

func (w *workspace) drawBrowser(screen *ebiten.Image, b *fileBrowser) {
	l := layoutBrowser(w.Size)
	width, height := w.Size.X, w.Size.Y
	ui.FillRect(screen, image.Rect(0, 0, width, 66), theme.Panel)
	ui.FillRect(screen, image.Rect(0, height-80, width, height), theme.Panel)
	button := func(index int, r image.Rectangle, label, hint string) {
		state := ui.ButtonDefault
		if index == 0 && b.atRoot() {
			state = ui.ButtonDisabled
			hint = tiles.BrowserRootHint()
		} else if w.Events.Cursor.In(r) {
			state = ui.ButtonHovered
		}
		theme.DrawCenteredButton(screen, w.Face.Source, r, label, state, 1)
		ui.Hint(screen, r, hint)
		if b.fileFocus == index {
			importBorder(screen, r)
		}
	}
	button(0, l.up, tiles.ImportLabel("up"), tiles.ImportHint("up"))
	cancelHint := "Close the picker without opening anything"
	if b.directoriesOnly {
		cancelHint = shell.FolderCancelHint
	}
	button(1, l.cancel, tiles.ImportLabel("cancel"), cancelHint)
	header := image.Rect(l.up.Max.X+14, 16, l.cancel.Min.X-12, 50)
	path := b.folder
	if w.Short(path, header.Dx()) != path {
		path = "…" + string(filepath.Separator) + filepath.Base(path)
	}
	theme.DrawCaption(screen, w.Face.Source, header, w.Short(path, header.Dx()))
	ui.Hint(screen, header, b.folder)
	visible := min(l.files.Dy()/browserRowHeight, len(b.files)-b.first)
	for i := range visible {
		file := b.files[b.first+i]
		row := l.row(i)
		name, hint := file.Name(), "Open artwork "
		if file.IsDir() {
			name += "/"
			hint = "Browse folder "
		}
		theme.DrawButton(screen, w.Face.Source, row, w.Short(name, row.Dx()-24), w.Events.Cursor.In(row))
		ui.Hint(screen, row, hint+file.Name())
		if b.fileFocus == 2+b.first+i {
			importBorder(screen, row)
		}
	}
	right := width - 20
	if b.directoriesOnly {
		right = l.enter.Min.X - 12
		button(2+len(b.files), l.enter, "Enter path", "Type a project directory path")
		button(3+len(b.files), l.open, "Open folder", "Open the current directory as a project")
	}
	footer := image.Rect(20, height-58, right, height-22)
	message := b.footer(visible)
	theme.DrawCaption(screen, w.Face.Source, footer, w.Short(message, footer.Dx()))
	ui.Hint(screen, footer, message)
}
