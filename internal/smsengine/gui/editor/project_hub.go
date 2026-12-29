package editor

import (
	"errors"
	"fmt"
	"image"
	"log/slog"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/marciodojr/mastersystem-design/internal/frontend/interaction"
	"github.com/marciodojr/mastersystem-design/internal/frontend/ui"
	"github.com/marciodojr/mastersystem-design/internal/smsengine/gui/editor/project"
	"github.com/marciodojr/mastersystem-design/internal/smsengine/gui/editor/shell"
	"github.com/marciodojr/mastersystem-design/romkit/examples/redsuns"
)

type projectHub struct {
	included                            []string
	page, parent, name, previousName    string
	message                             string
	focus, first, lesson                int
	field                               interaction.TextInput
	typed, newPractice                  bool
	discard                             ui.ConfirmDialog
	pending                             func() error
	review                              *patternReview
	destination, cacheParent, cacheName string
	resume                              bool
}

var activities = map[string]redsuns.Mode{
	"maps": redsuns.Terrain, "entities": redsuns.Entities, "sounds": redsuns.Sounds, "game": redsuns.ShortRoute,
}

func (w *workspace) startDesktop(root string) error {
	d, err := project.LoadDesktop(root)
	if err != nil {
		return err
	}
	w.desktop = d
	w.showHub("home")
	return nil
}

func (w *workspace) showHub(page string) {
	w.showDialog(shell.NoDialog)
	h := &projectHub{page: page}
	w.hub = h
	h.parent, _ = os.UserHomeDir()
	if w.project.Root != "" {
		h.parent = filepath.Dir(w.project.Root)
		if page == "setup" && w.desktop.Course != "" {
			h.parent = filepath.Dir(w.desktop.Course)
		}
	}
	switch page {
	case "new":
		h.name = "My project"
	case "setup":
		h.name = "Red Suns"
	case "copy":
		h.name = w.name + " copy"
	case "patterns":
		var err error
		h.review, err = w.planPatterns()
		if err != nil {
			h.message = err.Error()
		}
	case "maps", "entities", "sounds", "game":
		h.name = nextProject(h.parent, shell.Projects[page].Confirm)
		h.included, h.message = w.activityPreview(activities[page])
	}
	if h.name != "" {
		h.preview()
		h.field.SelectAll(h.name)
		h.focus = -1
	}
	if w.Events.Left.Clicked {
		w.dismissClick.Start(time.Now(), w.Events.Cursor)
	}
}

func nextProject(parent, base string) string {
	name := base
	for i := 2; ; i++ {
		if _, err := os.Lstat(filepath.Join(parent, name)); err != nil {
			return name
		}
		name = fmt.Sprintf("%s (%d)", base, i)
	}
}

func (w *workspace) activityPreview(mode redsuns.Mode) ([]string, string) {
	m, err := w.project.ReadConfig()
	if err != nil {
		return nil, err.Error()
	}
	rooms := []string{m.RoomName}
	placements := len(m.Placements)
	for _, room := range m.Rooms {
		rooms = append(rooms, room.Name)
		placements += len(room.Placements)
	}
	lines := []string{fmt.Sprintf("%d rooms   ·   %s", len(rooms), strings.Join(rooms, "   /   "))}
	if len(rooms) != 3 {
		return lines, "Map   /   Save Cinder, Shoal and Shard in Practice first."
	}
	if mode != redsuns.Terrain {
		lines = append(lines, fmt.Sprintf("Entities   ·   %d placements", placements))
		if err = redsuns.CheckCrew(m); err != nil {
			return lines, "Sprites and Entities   /   " + err.Error()
		}
	}
	if mode == redsuns.Sounds || mode == redsuns.ShortRoute {
		if err = redsuns.BindSounds(&m); err != nil {
			return lines, "Sound   /   " + err.Error()
		}
		lines = append(lines, "Sound   ·   Ration, Oxygen, Warning, Contact, Launch")
	}
	return lines, ""
}

func (w *workspace) pickFolder() {
	h := w.hub
	w.Folder = h.parent
	w.folderPicker = startDesktopPicker(w.Folder, shell.Projects[h.page].Title, "--directory")
	if w.folderPicker == nil {
		w.startFolderBrowser()
	}
}

func (w *workspace) useFolder(path string) {
	h := w.hub
	if h.typed {
		h.name = h.previousName
		h.typed = false
		h.field.SelectAll(h.name)
	}
	h.message = ""
	if !filepath.IsAbs(path) {
		h.message = "Choose a full folder path."
		return
	}
	h.parent = filepath.Clean(path)
	h.preview()
	if h.page != "open" {
		return
	}
	_, err := os.Lstat(filepath.Join(h.parent, project.ManifestName))
	if errors.Is(err, os.ErrNotExist) {
		w.showHub("new")
		w.hub.parent = h.parent
		w.hub.preview()
		w.hub.message = "No project here. Choose a name to create one inside this folder."
		return
	}
	w.switchProject(func() error { return w.openDesktop(h.parent, false, false) })
}

// Ask before creating a destination. A cancelled switch leaves no project on disk.
func (w *workspace) switchProject(run func() error) {
	if w.hasUnsavedChanges() || w.importer.changed() {
		w.hub.pending = run
		w.hub.discard.Show(shell.Projects["discard"])
		return
	}
	w.runProject(run)
}

func (w *workspace) runProject(run func() error) {
	if err := run(); err != nil {
		w.hub.message = err.Error()
	}
}

func (w *workspace) openDesktop(dir string, practice, play bool) error {
	h := w.hub
	h.newPractice = practice
	if err := w.open(dir); err != nil {
		h.newPractice = false
		return err
	}
	w.hub = nil
	ebiten.SetWindowTitle("SMS Engine — " + w.name + " · " + dir)
	if err := w.desktop.Remember(dir, practice); err != nil {
		w.Logs.Warn(err)
	}
	if play {
		w.selectTab(shell.PlayTab)
	}
	return nil
}

func (w *workspace) createProject() error {
	h := w.hub
	dest, err := project.Destination(h.parent, h.name)
	if err != nil {
		return err
	}
	switch h.page {
	case "new":
		err = project.NewDirectory(dest)
	case "setup":
		if err = redsuns.Setup(dest); err == nil {
			dest = filepath.Join(dest, "Practice")
		}
	case "recover":
		err = redsuns.Practice(dest, h.lesson)
	case "copy":
		if err = w.project.Copy(dest); err == nil {
			w.hub = nil
			if e := w.desktop.Remember(dest, false); e != nil {
				w.Logs.Warn(e)
			}
			w.Logs.Event(slog.LevelInfo, "PROJECT", "Saved copy · "+dest)
			return nil
		}
	default:
		mode, ok := activities[h.page]
		if !ok {
			return errors.New("select a project action")
		}
		err = redsuns.Prepare(w.project.Manifest, dest, mode)
	}
	if errors.Is(err, os.ErrExist) {
		return errors.New("That folder exists. Pick another name or resume your course.")
	}
	if err != nil {
		return err
	}
	_, play := activities[h.page]
	return w.openDesktop(dest, h.page == "setup" || h.page == "recover", play)
}

func (w *workspace) hubAction(key string, index int) error {
	h, d := w.hub, w.desktop
	h.message = ""
	if h.typed {
		if key == "back" {
			h.typed = false
			h.name = h.previousName
			h.field.SelectAll(h.name)
		} else {
			w.useFolder(h.name)
		}
		return nil
	}
	switch key {
	case "back":
		if h.page == "home" {
			if w.project.Root == "" {
				return ebiten.Termination
			}
			w.hub = nil
		} else if _, ok := activities[h.page]; ok {
			w.showHub("red")
		} else if h.page == "patterns" || h.page == "red" {
			w.hub = nil
		} else {
			w.showHub("home")
		}
	case "browse":
		w.pickFolder()
	case "open":
		w.showHub("open")
		w.pickFolder()
	case "resume", "practice", "imports", "entry":
		root := d.Course
		if key == "resume" {
			root = filepath.Join(h.parent, h.name)
		}
		dir := d.Practice[root]
		if dir == "" {
			dir = filepath.Join(root, "Practice")
		}
		if key == "imports" {
			dir = filepath.Join(root, "Imports")
		}
		if key == "entry" {
			dir = d.Recent[index]
		}
		w.switchProject(func() error { return w.openDesktop(dir, key == "resume", false) })
	case "lesson":
		h.lesson = index + 1
		h.focus = -1
		h.parent = d.Course
		h.name = nextProject(h.parent, fmt.Sprintf("Practice %02d", h.lesson))
		h.preview()
		h.field.SelectAll(h.name)
	case "create":
		if _, play := activities[h.page]; play || h.page == "copy" {
			if w.hasUnsavedChanges() || w.importer.changed() {
				h.message = "Save your edits and finish any drafts before making a copy."
				return nil
			}
			w.runProject(w.createProject)
		} else {
			w.switchProject(w.createProject)
		}
	case "apply":
		w.runProject(w.applyPatterns)
	case "source":
		if err := w.beginSource(); err != nil {
			h.message = err.Error()
		}
	default:
		w.showHub(key)
	}
	return nil
}

type hubRow struct {
	key, title, detail string
	index              int
}

// Destination previews are refreshed on input, never by drawing a frame.
func (h *projectHub) preview() {
	if h.cacheName == h.name && h.cacheParent == h.parent {
		return
	}
	h.cacheParent, h.cacheName = h.parent, h.name
	h.resume = false
	dest, err := project.Destination(h.parent, h.name)
	if err != nil {
		h.destination = err.Error()
		return
	}
	h.destination = dest
	if h.page == "setup" {
		_, err := os.Stat(filepath.Join(dest, "Practice", project.ManifestName))
		h.resume = err == nil
	}
}

func (w *workspace) hubRows() []hubRow {
	h, d := w.hub, w.desktop
	var rows []hubRow
	add := func(keys ...string) {
		for _, key := range keys {
			item := shell.Projects[key]
			rows = append(rows, hubRow{key, item.Title, item.Message, 0})
		}
	}
	if h.typed {
		return []hubRow{{title: shell.Projects["path"].Confirm, key: "use"}}
	}
	switch h.page {
	case "home":
		add("new", "open", "setup")
		if d.Course != "" {
			add("practice", "imports", "recover")
		}
		if w.project.Root != "" {
			add("copy")
		}
		if len(d.Recent) > 0 {
			add("recent")
		}
	case "recent":
		for i, dir := range d.Recent {
			rows = append(rows, hubRow{"entry", filepath.Base(dir), dir, i})
		}
	case "red":
		add("maps", "entities", "sounds", "game", "source")
	case "open":
		add("browse")
	case "patterns":
		if h.review != nil && h.review.added() > 0 {
			rows = append(rows, hubRow{"apply", shell.Projects["patterns"].Confirm, "Save the project after applying.", 0})
		}
	default:
		if h.page == "recover" && h.lesson == 0 {
			for i := range 6 {
				p := shell.Projects[fmt.Sprintf("lesson%d", i+1)]
				rows = append(rows, hubRow{"lesson", p.Title, p.Message, i})
			}
			return rows
		}
		if h.page != "recover" {
			add("browse")
			rows[0].detail = h.parent
		}
		title := shell.Projects[h.page].Confirm
		if _, ok := activities[h.page]; ok {
			title = shell.Projects["red"].Confirm
		}
		if h.resume {
			add("resume")
			rows[len(rows)-1].detail = h.destination
		} else {
			rows = append(rows, hubRow{"create", title, h.destination, 0})
		}
	}
	return rows
}

func (w *workspace) updateHub() error {
	h, in := w.hub, w.Events
	w.PointerClaimed = in.Left.Down
	if h.discard.Open {
		if h.discard.Update(in, w.Size, in.Cursor, in.Left.Clicked) == ui.DialogConfirm {
			w.runProject(h.pending)
		}
		return nil
	}
	rows := w.hubRows()
	layout := w.hubLayout()
	n := len(rows)
	if in.Left.Clicked {
		defer func() { w.dismissClick.Start(time.Now(), in.Cursor) }()
	}
	if in.Pressed("cancel") || in.Left.Clicked && in.Cursor.In(layout.back) {
		return w.hubAction("back", 0)
	}
	if in.WheelY != 0 {
		h.first = max(0, min(n-layout.count, h.first-int(in.WheelY)))
		h.focus = h.first
	}
	if step := importStep(in) + importDirection(in).Y; step != 0 && n > 0 {
		if !layout.field.Empty() {
			h.focus = (h.focus+1+step+n+1)%(n+1) - 1
			if h.focus == -1 {
				h.field.Focus(h.name)
				return nil
			}
		} else {
			h.focus = (h.focus + step + n) % n
		}
		h.first = max(0, min(h.focus, max(h.first, h.focus-layout.count+1)))
		h.field.Blur()
		return nil
	}
	if in.Left.Clicked {
		for i := h.first; i < min(n, h.first+layout.count); i++ {
			if in.Cursor.In(layout.row(i - h.first)) {
				return w.hubAction(rows[i].key, rows[i].index)
			}
		}
	}
	if in.Pressed("confirm") && n > 0 {
		i := max(0, min(n-1, h.focus))
		if h.focus < 0 {
			i = n - 1
		}
		return w.hubAction(rows[i].key, rows[i].index)
	}
	if !layout.field.Empty() {
		if in.Left.Clicked && in.Cursor.In(layout.field) {
			h.focus = -1
		}
		before := h.name
		value, err := w.EditLine(&h.field, layout.field, in.Cursor, in.Left.Clicked, before, 4096)
		if err != nil {
			h.message = err.Error()
		} else if value != before {
			h.name = value
			h.preview()
			h.message = ""
		}
	}
	return nil
}

func (w *workspace) desktopKeys() []string {
	if w.desktop == nil || w.tiles == nil {
		return nil
	}
	if w.Tab == shell.PlayTab {
		return []string{"red"}
	}
	if w.Tab == shell.TilesTab && !w.tiles.BrowsingCatalog() {
		return []string{"patterns"}
	}
	if (w.Tab == shell.TilesTab || w.Tab == shell.PalettesTab || w.Tab == shell.SoundTab) && w.desktop.Catalog(w.project.Root) != w.desktop.Library() {
		return []string{"library", "bundle"}
	}
	return nil
}

func (w *workspace) desktopInset() int { return 152 * len(w.desktopKeys()) }
func (w *workspace) desktopRect(i int) image.Rectangle {
	r := w.Frame().Bottom
	r.Min.X = r.Max.X - w.desktopInset() + i*152
	r.Max.X = r.Min.X + 152
	return r.Inset(2)
}

func (w *workspace) desktopAction(point image.Point) bool {
	for i, k := range w.desktopKeys() {
		if !point.In(w.desktopRect(i)) {
			continue
		}
		if k == "library" || k == "bundle" {
			dir := w.desktop.Library()
			if k == "library" {
				dir = w.desktop.Catalog(w.project.Root)
			}
			w.tiles.SetCatalog(dir)
			w.sound.SetCatalog(dir)
			w.palettes.Library.Dir = dir
			w.palettes.Refresh()
		} else {
			w.showHub(k)
		}
		return true
	}
	return false
}
