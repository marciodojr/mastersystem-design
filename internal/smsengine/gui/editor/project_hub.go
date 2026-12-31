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
	"github.com/marciodojr/mastersystem-design/romkit/examples/tidewatch"
)

const lighthouseIcon = 62

type projectHub struct {
	previous                            *projectHub
	keyboard, cancelFocused             bool
	included                            []string
	page, parent, name                  string
	iconDir                             string // Only a picker launched from a recent row saves directly.
	message                             string
	focus, first, lesson, icon          int
	field                               interaction.TextInput
	newPractice, tide                   bool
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
	if err := w.welcome.load(); err != nil {
		return err
	}
	w.desktop = d
	w.showHub("home")
	return nil
}

func (w *workspace) showHub(page string) {
	w.showCourseHub(page, false)
}

func (w *workspace) selectedCourseRoot() string {
	if w.welcome.tide {
		return w.desktop.Tidewatch
	}
	return w.desktop.Course
}

func (h *projectHub) courseRoot(d *project.Desktop) string {
	if h.tide {
		return d.Tidewatch
	}
	return d.Course
}

func (w *workspace) showCourseHub(page string, tide bool) {
	w.showDialog(shell.NoDialog)
	h := &projectHub{page: page, tide: tide}
	w.hub = h
	h.parent, _ = os.UserHomeDir()
	if w.project.Root != "" {
		h.parent = filepath.Dir(w.project.Root)
	}
	switch page {
	case "new":
		h.name = "My project"
		h.icon = w.defaultProjectIcon()
	case "setup":
		// When changing courses, put them side by side by default.
		if w.desktop.Practice[h.parent] != "" {
			h.parent = filepath.Dir(h.parent)
		}
		h.name = "Red Suns"
		h.icon = 1
		if tide {
			h.name = "Tidewatch"
			h.icon = lighthouseIcon
		}
		if root := h.courseRoot(w.desktop); root != "" {
			h.parent = filepath.Dir(root)
			h.name = filepath.Base(root)
		}
	case "recover":
		h.icon = 1
		if tide {
			h.icon = lighthouseIcon
		}
	case "copy":
		h.icon = max(1, project.ReadIcon(w.project.Root))
		h.name = w.name + " copy"
	case "patterns":
		var err error
		h.review, err = w.planPatterns()
		if err != nil {
			h.message = err.Error()
		}
	case "maps", "entities", "sounds", "game":
		h.icon = 1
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
	w.folderPicker = startDesktopPicker(w.Folder, shell.Projects[h.courseLabel(h.page)].Title, "--directory")
	if w.folderPicker == nil {
		w.startFolderBrowser()
	}
}

func (w *workspace) useFolder(path string) {
	h := w.hub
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
		w.hub.previous = h.previous
		w.hub.parent = h.parent
		w.hub.preview()
		w.hub.message = "No project here. Choose a name to create one inside this folder."
		return
	}
	// Importing a folder offers its existing icon before switching. A recent
	// shortcut takes the direct route and never rewrites the project.
	h.page, h.focus = "importProject", 0
	h.icon = project.ReadIcon(h.parent)
	if h.icon == 0 {
		h.icon = w.defaultProjectIcon()
	}
}

// Ask before creating a destination. A cancelled switch leaves no project on disk.
func (w *workspace) switchProject(run func() error) {
	if w.hasUnsavedChanges() || w.importer.changed() {
		w.hub.pending = run
		w.hub.cancelFocused = true
		w.hub.discard.ShowWrapped(shell.Projects["discard"], w.Face.Source, w.Size)
		return
	}
	w.runProject(run)
}

func (w *workspace) runProject(run func() error) {
	if err := run(); err != nil {
		if w.hub.page == "home" || w.hub.page == "recent" || w.hub.page == "tools" {
			w.welcomePush("openError")
		}
		w.hub.message = err.Error()
	}
}

func (w *workspace) openDesktop(dir string, practice, play bool, icon int) error {
	h := w.hub
	h.newPractice = practice
	if err := w.open(dir); err != nil {
		h.newPractice = false
		return err
	}
	w.hub = nil
	ebiten.SetWindowTitle("SMS Engine — " + w.name + " · " + dir)
	w.rememberProject(dir, practice, icon)
	if play {
		w.selectTab(shell.PlayTab)
	}
	return nil
}

func (w *workspace) rememberProject(dir string, practice bool, icon int) {
	if icon != 0 {
		if err := project.SaveIcon(dir, icon); err != nil {
			w.Logs.Warn(fmt.Errorf("could not save project icon: %w", err))
		}
	}
	if err := w.desktop.Remember(dir, practice); err != nil {
		w.Logs.Warn(err)
	}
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
		setup := redsuns.Setup
		if h.tide {
			setup = tidewatch.Setup
		}
		if err = setup(dest); err == nil {
			// Setup also creates a separate game for trying library imports.
			if e := project.SaveIcon(filepath.Join(dest, "Imports"), 2); e != nil {
				w.Logs.Warn(e)
			}
			dest = filepath.Join(dest, "Practice")
		}
	case "recover":
		if h.tide != tidewatch.IsCourse(h.parent) {
			return errors.New(shell.Projects["otherCourse"].Title)
		}
		if h.tide {
			err = tidewatch.Practice(dest, h.lesson)
		} else {
			err = redsuns.Practice(dest, h.lesson)
		}
	case "copy":
		if err = w.project.Copy(dest); err == nil {
			w.hub = nil
			w.rememberProject(dest, false, h.icon)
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
	return w.openDesktop(dest, h.page == "setup" || h.page == "recover", play, h.icon)
}

func (w *workspace) hubAction(key string, index int) error {
	h, d := w.hub, w.desktop
	h.message = ""
	switch key {
	case "back":
		if isActivity(h.page) {
			w.showHub("red")
		} else {
			w.hub = nil
		}
	case "browse":
		w.pickFolder()
	case "tidePlay":
		w.switchProject(func() error {
			root := d.Tidewatch
			if !tidewatch.IsCourse(root) {
				return errors.New(shell.Projects["otherCourse"].Title)
			}
			dest := filepath.Join(root, nextProject(root, "Lantern Pier"))
			if err := tidewatch.Practice(dest, tidewatch.LessonCount); err != nil {
				return err
			}
			if err := w.openDesktop(dest, false, true, lighthouseIcon); err != nil {
				return err
			}
			w.QueuedBuild = shell.BuildAndPlayROM
			return nil
		})
	case "resume", "practice", "imports", "entry":
		root := h.courseRoot(d)
		tide := h.tide
		if h.page == "home" && key == "practice" {
			root, tide = w.selectedCourseRoot(), w.welcome.tide
		}
		if key == "resume" {
			root = filepath.Join(h.parent, h.name)
		}
		if key != "entry" && tide != tidewatch.IsCourse(root) {
			w.runProject(func() error { return errors.New(shell.Projects["otherCourse"].Title) })
			return nil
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
		if dir == w.project.Root && (w.hasUnsavedChanges() || w.importer.changed()) {
			w.hub = nil
			return nil
		}
		if w.recentUnavailable(dir) {
			return nil
		}
		w.switchProject(func() error { return w.openDesktop(dir, key == "resume", false, 0) })
	case "lesson":
		h.lesson = index + 1
		h.focus = -1
		h.parent = h.courseRoot(d)
		h.name = nextProject(h.parent, fmt.Sprintf("Practice %02d", h.lesson))
		h.preview()
		h.field.SelectAll(h.name)
	case "create":
		if _, play := activities[h.page]; play || h.page == "copy" {
			if w.hasUnsavedChanges() || w.importer.changed() {
				h.message = shell.Projects["saveFirst"].Title
				return nil
			}
			w.runProject(w.createProject)
		} else {
			w.switchProject(w.createProject)
		}
	case "apply":
		w.runProject(w.applyPatterns)
	case "vscode":
		if err := w.openVSCode(); err != nil {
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
		h.resume = err == nil && h.tide == tidewatch.IsCourse(dest)
	}
}

func (w *workspace) hubRows() []hubRow {
	h := w.hub
	var rows []hubRow
	add := func(keys ...string) {
		for _, key := range keys {
			item := shell.Projects[key]
			rows = append(rows, hubRow{key, item.Title, item.Message, 0})
		}
	}
	switch h.page {
	case "red":
		add("maps", "entities", "sounds", "game", "vscode")
	case "patterns":
		if h.review != nil && h.review.added() > 0 {
			rows = append(rows, hubRow{"apply", shell.Projects["patterns"].Confirm, "Save the project after applying.", 0})
		}
	default:
		add("browse")
		rows[0].detail = h.parent
		rows = append(rows, hubRow{"create", shell.Projects["red"].Confirm, h.destination, 0})
	}
	return rows
}

func (w *workspace) updateHub() error {
	h, in := w.hub, w.Events
	w.PointerClaimed = in.Left.Down
	if h.discard.Open {
		if importStep(in) != 0 || importDirection(in) != (image.Point{}) {
			h.cancelFocused = !h.cancelFocused
			return nil
		}
		action := h.discard.Update(in, w.Size, in.Cursor, in.Left.Clicked)
		if action != ui.DialogPending {
			run := h.pending
			h.pending = nil
			if action == ui.DialogConfirm && (!h.cancelFocused || in.Left.Clicked) {
				w.runProject(run)
			}
		}
		if in.Left.Clicked {
			w.dismissClick.Start(time.Now(), in.Cursor)
		}
		return nil
	}
	if in.Left.Clicked {
		defer func() { w.dismissClick.Start(time.Now(), in.Cursor) }()
	}
	if h.welcomePage() {
		return w.updateWelcome()
	}
	rows := w.hubRows()
	layout := w.hubLayout()
	n := len(rows)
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
		return w.editProjectName(layout.field)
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
