package editor

import (
	"bytes"
	"fmt"
	"image"
	"image/color"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/marciodojr/mastersystem-design/internal/frontend/interaction"
	"github.com/marciodojr/mastersystem-design/internal/frontend/tilepreview"
	"github.com/marciodojr/mastersystem-design/internal/frontend/ui"
	"github.com/marciodojr/mastersystem-design/internal/smsengine/gui/editor/shell"
)

func TestWorkspaceHelpVisits(t *testing.T) {
	for _, size := range []image.Point{{1160, 820}, {848, 620}} {
		t.Run(size.String(), func(t *testing.T) {
			root := t.TempDir()
			w := openGraphicsFixture(t, "gopickuproom")
			w.Layout(size.X, size.Y)
			w.help.init(root)
			if err := w.open(w.project.Root); err != nil {
				t.Fatal(err)
			}
			click := func(r image.Rectangle) { importClick(t, w, r.Min.Add(r.Max).Div(2)) }
			if w.Tab != shell.PalettesTab || !w.help.open {
				t.Fatal("opening a project did not offer Palettes help")
			}
			click(w.helpLayout().leave)
			for i, item := range shell.Navigation {
				click(shell.NavRect(size.X, i))
				if w.Tab != item.Tab || w.help.open != (item.Tab != shell.PalettesTab) {
					t.Fatalf("first visit to %s: tab %v, help %t", item.Label, w.Tab, w.help.open)
				}
				if w.help.open {
					if !w.help.first {
						t.Fatal("expected a Skip action")
					}
					welcomeKeys(t, w, "Enter")
				}
				click(w.helpButton())
				l := w.helpLayout()
				if !w.help.open || w.help.first || !l.panel.In(image.Rectangle{Max: size}) {
					t.Fatalf("manual help for %s: %+v", item.Label, w.help)
				}
				last := len(item.Tasks) - 1
				if len(l.tasks) != len(item.Tasks) || l.tasks[last].Max.Y > l.read.Min.Y {
					t.Fatalf("help tasks do not fit in %s", item.Label)
				}
				click(l.tasks[last])
				welcomeKeys(t, w, "Tab")
				if w.help.task != 0 {
					t.Fatal("Tab did not wrap")
				}
				welcomeInput(t, w, interaction.Input{Keys: []string{"Tab"}, Shift: true})
				if w.help.task != last {
					t.Fatal("Shift+Tab did not go back")
				}
				click(l.close)
				welcomeKeys(t, w, "F1")
				if !w.help.open || w.help.first {
					t.Fatal("F1 did not reopen help")
				}
				welcomeKeys(t, w, "Escape")
				if w.help.open || w.Tab != item.Tab || w.hasUnsavedChanges() {
					t.Fatal("dismissal changed the open project")
				}
			}
			other := openGraphicsFixture(t, "goassets")
			other.help.init(root)
			if err := other.open(other.project.Root); err != nil {
				t.Fatal(err)
			}
			for _, item := range shell.Navigation {
				other.selectTab(item.Tab)
				if other.help.open || !other.help.seen[item.Tab] {
					t.Fatalf("forgot %s in a different project", item.Label)
				}
			}
		})
	}
}

func TestWorkspaceHelpWelcome(t *testing.T) {
	w := emptyDesktop(t)
	w.help.init(w.desktop.Root)
	w.Layout(848, 620)
	project := openGraphicsFixture(t, "gopickuproom").project
	if err := w.openDesktop(project.Root, false, true, 0); err != nil {
		t.Fatal(err)
	}
	if !w.help.open || w.Tab != shell.PlayTab || w.helpButton().Overlaps(w.desktopRect(0)) {
		t.Fatal("Emulator help missing or overlapping the course button")
	}
	welcomeKeys(t, w, "Escape")
	w.selectTab(shell.PalettesTab)
	if !w.help.open || !w.help.first {
		t.Fatal("direct Emulator launch marked Palettes as visited")
	}
}

func TestWorkspaceHelpClips(t *testing.T) {
	w := emptyDesktop(t)
	w.help.init(w.desktop.Root)
	w.Layout(848, 620)
	project := openGraphicsFixture(t, "gopickuproom").project
	if err := w.openDesktop(project.Root, false, false, 0); err != nil {
		t.Fatal(err)
	}
	p := welcomePainter{workspace: w}
	files := map[string]bool{}
	articles := map[string]bool{}
	for _, item := range shell.Navigation {
		w.selectTab(item.Tab)
		if len(item.Tasks) != 4 || item.Tasks[0].Icon != item.Label || !strings.HasSuffix(item.Tasks[0].Title, " basics") {
			t.Fatalf("%s should open with its own introduction and offer three tasks", item.Label)
		}
		for i, task := range item.Tasks {
			if files[task.GIF] || ui.ShortLabel(p.face(16, true), task.Title, 160) != task.Title {
				t.Errorf("duplicate recording or clipped title: %s", task.Title)
			}
			files[task.GIF] = true
			layout := w.helpLayout()
			for j, step := range task.Steps {
				rect := layout.steps[j]
				if len(ui.WrapLabel(p.face(15, false), step.Text, rect.Dx()-76))*20 > rect.Dy() {
					t.Errorf("step does not fit in %s: %s", task.Title, step.Text)
				}
			}
			if i != 0 {
				welcomeKeys(t, w, "ArrowDown")
			}
			welcomeKeys(t, w, "Space")
			c := w.help.clip
			if !w.help.open || w.help.task != i || c == nil || len(c.data.Image) < 2 {
				t.Fatalf("failed to load %s / %s", item.Label, task.Title)
			}
			first := bytes.Clone(c.canvas.Pix)
			a := w.help.reader
			if a == nil || a.current != 0 {
				t.Fatalf("missing initial article for %s", task.Title)
			}
			page := w.helpLayout()
			for j, article := range a.articles {
				if article.GIF != task.GIF || articles[article.Title] || len(article.Sections) < 2 {
					t.Errorf("incomplete, mismatched or repeated article %q", article.Title)
				}
				articles[article.Title] = true
				label := fmt.Sprintf("%d   %s", j+1, article.Title)
				if ui.ShortLabel(p.face(15, true), label, page.articles[j].Dx()-34) != label ||
					len(ui.WrapLabel(p.face(15, false), article.Caption, page.caption.Dx())) > 2 {
					t.Errorf("clipped article link or caption for %s", article.Title)
				}
			}
			welcomeKeys(t, w, "Space")
			c.advance(c.next)
			if !c.paused || c.index != 0 {
				t.Fatal("paused clip advanced")
			}
			welcomeKeys(t, w, "Space")
			for n := range c.data.Image {
				c.advance(c.next)
				if c.index != (n+1)%len(c.data.Image) {
					t.Fatalf("incorrect playback at frame %d of %s", n, task.GIF)
				}
			}
			if !bytes.Equal(first, c.canvas.Pix) {
				t.Fatalf("loop did not restore first frame: %s", task.GIF)
			}
			c.advance(c.next)
			importClick(t, w, w.helpLayout().replay.Min.Add(image.Pt(4, 4)))
			if c.index != 0 || c.paused {
				t.Fatal("Replay did not restart")
			}
			welcomeKeys(t, w, "Escape")
			if w.help.clip != nil || !w.help.open || w.help.task != i {
				t.Fatal("Back did not preserve the selected task")
			}
			// Compare each linked frame with playing the full recording up to
			// that point, including GIFs that update only part of the picture.
			c.restart(c.next)
			for j, step := range task.Steps {
				if step.Frame >= len(c.data.Image) {
					t.Fatalf("%s step %d starts outside the recording", task.Title, j+1)
				}
				for c.index < step.Frame {
					c.advance(c.next)
				}
				r := layout.steps[j]
				at := r.Min.Add(r.Max).Div(2)
				if i == 0 {
					at.X = r.Min.X + 40 // article link icon
				}
				welcomeInput(t, w, interaction.Input{Cursor: at, Left: interaction.Button{Clicked: true, Down: true}})
				got := w.help.clip
				if w.help.reader == nil || w.help.reader.current != j || got == nil || got.index != step.Frame || got.paused || !bytes.Equal(got.canvas.Pix, c.canvas.Pix) {
					t.Fatalf("%s step %d did not start at frame %d", task.Title, j+1, step.Frame)
				}
				importClick(t, w, w.helpLayout().back.Min.Add(image.Pt(15, 20)))
				if w.help.clip != nil || !w.help.open || w.help.task != i {
					t.Fatal("Back to steps changed the current task")
				}
			}
		}
		welcomeKeys(t, w, "Escape")
	}
	if len(files) != 32 || len(articles) != 96 {
		t.Fatalf("got %d unique recordings and %d articles", len(files), len(articles))
	}
}

func newHelpProject(t *testing.T) *workspace {
	t.Helper()
	w, err := newWorkspace()
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { w.finish(nil) })
	if err := w.welcome.load(); err != nil {
		t.Fatal(err)
	}
	w.Layout(848, 620)
	w.help.init("")
	if err := w.open(t.TempDir()); err != nil {
		t.Fatal(err)
	}
	return w
}

func TestWorkspaceHelpPaletteIntro(t *testing.T) {
	w := newHelpProject(t)
	if !w.help.open || w.Tab != shell.PalettesTab || w.Tab.NavigationItem().Tasks[w.help.task].Title != "Palette basics" {
		t.Fatal("new project did not start with the palette introduction")
	}
	pair, err := w.palettes.Catalog.Resolve()
	if err != nil {
		t.Fatal(err)
	}
	welcomeKeys(t, w, "Digit2")
	if w.help.clip == nil {
		t.Fatal("missing dinosaur comparison")
	}
	// The GIF shows the same 64 × 48 drawing at 5x in both slots. Compare
	// the displayed colors with the editor's actual ink pairs, pixel by pixel.
	matches := map[[2]color.RGBA]bool{}
	for i, v := range pair[0] {
		matches[[2]color.RGBA{tilepreview.Color(v), tilepreview.Color(pair[1][i])}] = true
	}
	frame := w.help.clip.canvas
	for y := range 48 {
		for x := range 64 {
			colors := [2]color.RGBA{frame.RGBAAt(52+5*x, 147+5*y), frame.RGBAAt(432+5*x, 147+5*y)}
			if !matches[colors] {
				t.Fatalf("inconsistent ink at (%d,%d): %v", x, y, colors)
			}
		}
	}
	welcomeKeys(t, w, "Escape", "Escape")
	tiles := w.tiles.Snapshot().Tiles
	if w.hasUnsavedChanges() || len(tiles) != 1 || tiles[0] != [64]byte{} {
		t.Fatal("the tutorial changed the blank sheet")
	}
}

func TestWorkspaceHelpStepShortcuts(t *testing.T) {
	w := newHelpProject(t)
	task := w.Tab.NavigationItem().Tasks[0]
	for i, key := range []string{"Digit1", "Digit2", "Digit3"} {
		welcomeKeys(t, w, key)
		c := w.help.clip
		if c == nil || c.index != task.Steps[i].Frame {
			t.Fatalf("%s did not open step %d", key, i+1)
		}
		welcomeKeys(t, w, "Escape")
	}
	importClick(t, w, w.helpLayout().read.Min.Add(image.Pt(12, 20)))
	if w.help.clip == nil || w.help.clip.index != 0 {
		t.Fatal("Read article did not start at the beginning")
	}
}

func TestWorkspaceHelpMissingArticle(t *testing.T) {
	w := newHelpProject(t)
	task := &w.Tab.NavigationItem().Tasks[0]
	topic := task.Topic
	t.Cleanup(func() { task.Topic = topic })
	task.Topic = "missing"
	welcomeKeys(t, w, "Digit2")
	if !w.help.open || !w.help.failed || w.help.reader != nil || w.help.clip != nil {
		t.Fatal("a missing article should leave the steps available")
	}
	welcomeKeys(t, w, "ArrowDown", "Digit2")
	if w.help.failed || w.help.reader == nil || w.help.reader.current != 1 || w.help.task != 1 {
		t.Fatal("could not open the next tutorial after a missing article")
	}
}

func TestWorkspaceHelpMissingRecording(t *testing.T) {
	w := newHelpProject(t)
	task := &w.Tab.NavigationItem().Tasks[0]
	path := task.GIF
	t.Cleanup(func() { task.GIF = path })
	task.GIF = "missing.gif"
	welcomeKeys(t, w, "Space")
	if w.help.reader == nil || !w.help.open || w.help.clip != nil || w.help.task != 0 {
		t.Fatal("a missing recording hid the article")
	}
	task.GIF = path
	frame := task.Steps[1].Frame
	t.Cleanup(func() { task.Steps[1].Frame = frame })
	task.Steps[1].Frame = 999
	welcomeKeys(t, w, "Digit2")
	if w.help.reader == nil || w.help.reader.current != 1 || !w.help.open || w.help.clip != nil {
		t.Fatal("a stale frame number hid the article")
	}
	welcomeKeys(t, w, "ArrowRight")
	if w.help.failed || w.help.clip == nil || w.help.reader.current != 2 {
		t.Fatal("could not open another recording")
	}
	leave := w.helpLayout().leave
	importClick(t, w, leave.Min.Add(leave.Max).Div(2))
	if w.help.open || w.help.clip != nil || !w.help.seen[w.Tab] {
		t.Fatal("Skip did not dismiss the viewer and mark the visit")
	}
}

func TestWorkspaceHelpReader(t *testing.T) {
	w := newHelpProject(t)
	for _, size := range []image.Point{{848, 620}, {1160, 820}} {
		w.Layout(size.X, size.Y)
		welcomeKeys(t, w, "Digit2")
		a := w.help.reader
		l := w.helpLayout()
		if a == nil || a.current != 1 || a.panel.Scroll != 0 || a.articles[1].Title != "Fern and Ember" ||
			!l.articles[2].In(l.panel) || l.picture.Overlaps(l.body) || l.caption.Overlaps(l.pause) {
			t.Fatalf("bad article layout at %v", size)
		}
		click := func(b image.Rectangle) { importClick(t, w, b.Min.Add(b.Max).Div(2)) }
		click(l.articles[2])
		if a.current != 2 || a.panel.Scroll != 0 || a.articles[2].Title != "Palette swapping" {
			t.Fatal("related link did not open its own article")
		}
		welcomeKeys(t, w, "Space", "End")
		scroll := a.panel.Scroll
		if scroll != max(0, a.extent-l.body.Dy()) || (size.X == 848 && scroll == 0) || !w.help.clip.paused {
			t.Fatal("article did not scroll to the end or pause", scroll, a.extent, l.body)
		}
		click(l.picture)
		if !a.expanded || !w.helpLayout().body.Empty() {
			t.Fatal("illustration did not expand")
		}
		welcomeKeys(t, w, "Escape")
		if a.expanded || a.panel.Scroll != scroll || !w.help.clip.paused {
			t.Fatal("lost reading position or pause state")
		}
		welcomeInput(t, w, interaction.Input{Cursor: l.body.Min.Add(image.Pt(20, 20)), WheelY: 1})
		if scroll > 0 && a.panel.Scroll >= scroll {
			t.Fatal("wheel did not scroll the article")
		}
		welcomeKeys(t, w, "Home", "PageDown")
		if a.panel.Scroll != min(scroll, l.body.Dy()-46) {
			t.Fatal("PageDown did not scroll by one page")
		}
		welcomeKeys(t, w, "Tab")
		if a.current != 0 || a.panel.Scroll != 0 || w.help.clip.index != 0 {
			t.Fatal("Tab did not return to the first article")
		}
		welcomeKeys(t, w, "Digit2", "F", "F")
		if a.current != 1 || a.expanded || !w.help.clip.paused {
			t.Fatal("article keys changed playback state")
		}
		click(l.replay)
		if w.help.clip.index != w.Tab.NavigationItem().Tasks[0].Steps[1].Frame || w.help.clip.paused {
			t.Fatal("replay lost the current step")
		}
		click(l.back)
		if w.help.reader != nil || w.help.clip != nil || !w.help.open || w.hasUnsavedChanges() {
			t.Fatal("back leaked article or modified the project")
		}
	}
}

func TestWorkspaceHelpProtectsEdits(t *testing.T) {
	w := openGraphicsFixture(t, "gopickuproom")
	// A file in the way of the preference directory must not block editing.
	w.help.init(w.project.Manifest)
	w.offerHelp()
	welcomeKeys(t, w, "Escape")
	w.History.Begin(w.historyKind())
	state := w.tiles.CaptureHistory()
	state.Project.Tiles[0][0] ^= 1
	w.tiles.RestoreHistory(state)
	w.History.Finish(w.historyKind())
	before, err := os.ReadFile(w.project.Manifest)
	if err != nil {
		t.Fatal(err)
	}
	welcomeKeys(t, w, "F1")
	for _, key := range []string{"S", "Z"} {
		welcomeInput(t, w, interaction.Input{Primary: true, Keys: []string{key}})
	}
	welcomeKeys(t, w, "Escape")
	after, err := os.ReadFile(w.project.Manifest)
	if err != nil || !bytes.Equal(before, after) || !w.hasUnsavedChanges() || !w.canRestore(false) {
		t.Fatal("help saved or undid the edit")
	}
	w.restore(false)
	if !w.canRestore(true) || w.hasUnsavedChanges() {
		t.Fatal("lost undo or redo history")
	}
	w.selectTab(shell.SpritesTab)
	welcomeKeys(t, w, "Escape")
	w.actors.Field, w.actors.Input = "name", "Draft"
	w.actors.InputField.Focus(w.actors.Input)
	welcomeKeys(t, w, "F1")
	welcomeInput(t, w, interaction.Input{Text: []rune("changed")})
	welcomeKeys(t, w, "Enter")
	if w.actors.Field != "name" || w.actors.Input != "Draft" {
		t.Fatal("help consumed or changed the draft")
	}
	w.selectTab(shell.TilesTab)
	if w.help.open {
		t.Fatal("unwritable preferences caused a repeated prompt in one session")
	}
	if _, err := os.Stat(filepath.Join(w.project.Root, "workspace-help")); !os.IsNotExist(err) {
		t.Fatal("preferences leaked into the project")
	}
}

func TestWorkspaceHelpSeries(t *testing.T) {
	w := newHelpProject(t)
	p := welcomePainter{workspace: w}
	seen := make(map[string]bool)
	for i, item := range shell.Navigation {
		w.selectTab(item.Tab)
		if i == 4 {
			w.Layout(1160, 820)
		}
		l := w.helpLayout()
		if !l.episodes.In(l.series) || !l.series.In(l.panel) || l.series.Overlaps(l.steps[2]) || l.series.Overlaps(l.read) {
			t.Fatalf("%s: video section overlaps help controls", item.Label)
		}
		episode := shell.Projects["episode"+item.Label]
		line := shell.Projects["videoSeries"].Title + "  ·  " + episode.Title
		width := l.episodes.Min.X - l.series.Min.X - 115
		if seen[episode.Title] || episode.Title == "" || episode.Message == "" ||
			ui.ShortLabel(p.face(18, true), line, width) != line ||
			ui.ShortLabel(p.face(15, false), episode.Message, width) != episode.Message {
			t.Errorf("%s: missing, repeated or clipped episode: %+v", item.Label, episode)
		}
		seen[episode.Title] = true
		welcomeKeys(t, w, "ArrowDown")
		importClick(t, w, l.episodes.Min.Add(image.Pt(24, 20)))
		s := w.help.series
		if s == nil || s.selected != i || s.launch != nil || w.help.reader != nil {
			t.Fatalf("%s: expected the current episode without a browser launch", item.Label)
		}
		importClick(t, w, w.helpLayout().back.Min.Add(image.Pt(20, 20)))
		if w.help.series != nil || w.help.task != 1 || w.help.seen[item.Tab] {
			t.Fatal("Back changed the tutorial or recorded dismissal")
		}
		welcomeKeys(t, w, "V")
		if w.help.series == nil {
			t.Fatal("missing keyboard route to episodes")
		}
		welcomeKeys(t, w, "Escape")
		if !w.help.open || w.help.series != nil || w.help.task != 1 || w.hasUnsavedChanges() {
			t.Fatal("Escape lost task or changed project")
		}
		welcomeKeys(t, w, "Enter")
	}
	if shell.Projects["episodeGo"].Title == "" || shell.Projects["episodeGo"].Message == "" {
		t.Fatal("missing final programming lesson")
	}
}

func TestWorkspaceHelpYouTube(t *testing.T) {
	const wantPlaylist = "PLKouJZgrvwW4"
	// Pair each published video with its workspace, independently of navigation order.
	want := map[string]string{
		"palettes": "It--_iXR8ho", "tiles": "ky1RFz28GGk", "sprites": "XZjUvzp9SjQ",
		"entities": "SEW8PZ8Y2WY", "map": "powGpkDXQr8", "sound": "niZtqjaB-Q8",
		"emulator": "8jnp7jk_g9w", "log": "pDuDeFr5dq4", "go": "oE9ptBkcMMs",
	}
	if len(episodeVideoIDs) != len(shell.Navigation)+1 || len(want) != len(episodeVideoIDs) {
		t.Fatal("expected one episode per workspace and the Go finale")
	}
	w := newHelpProject(t)
	w.selectTab(shell.TilesTab)
	welcomeKeys(t, w, "V")
	s := w.help.series
	if s == nil || s.selected != 1 || s.launch != nil {
		t.Fatal("expected Tiles without opening a browser")
	}
	click := func(r image.Rectangle) interaction.Input {
		return interaction.Input{Cursor: r.Min.Add(image.Pt(12, 12)), Left: interaction.Button{Clicked: true}}
	}
	for _, size := range []image.Point{{848, 620}, {1160, 820}} {
		w.Layout(size.X, size.Y)
		l := w.helpLayout()
		if !l.playlist.In(l.panel) || l.playlist.Overlaps(l.close) {
			t.Fatal("playlist overlaps close or leaves panel")
		}
		for i, b := range l.watch {
			if !b.In(l.panel) || b.Overlaps(l.playlist) || b.Overlaps(l.back) || i > 0 && b.Overlaps(l.watch[i-1]) {
				t.Fatalf("bad episode bounds at %v: row %d", size, i)
			}
			id := "go"
			if i < len(shell.Navigation) {
				id = shell.Navigation[i].ID
			}
			url := "https://www.youtube.com/watch?v=" + want[id] + "&list=" + wantPlaylist
			for _, in := range []interaction.Input{click(b), {Keys: []string{"Y"}}, {Keys: []string{"Space"}}} {
				if got := s.target(in, l); got != url || s.selected != i {
					t.Fatalf("%s: got %q at %d, want %q", id, got, s.selected, url)
				}
			}
		}
		for _, in := range []interaction.Input{click(l.playlist), {Keys: []string{"P"}}} {
			if got := s.target(in, l); got != "https://www.youtube.com/playlist?list="+wantPlaylist || s.selected != len(shell.Navigation) {
				t.Fatalf("playlist changed selected episode: %q", got)
			}
		}
		if s.target(interaction.Input{}, l) != "" {
			t.Fatal("implicit launch")
		}
	}
	welcomeKeys(t, w, "ArrowDown")
	if s.selected != 0 {
		t.Fatal("expected wrap to Palettes")
	}
	welcomeKeys(t, w, "ArrowUp")
	if s.selected != len(shell.Navigation) || s.launch != nil {
		t.Fatal("expected wrap to Go without launching")
	}
	welcomeKeys(t, w, "ArrowDown", "Tab", "Escape")
	if s.selected != 1 || w.Tab != shell.TilesTab || !w.help.open || w.help.series != nil || w.hasUnsavedChanges() {
		t.Fatal("episode navigation changed the workspace")
	}
}

func TestWorkspaceHelpBrowserFailure(t *testing.T) {
	w := newHelpProject(t)
	welcomeKeys(t, w, "V")
	s := w.help.series
	done := make(chan error, 1)
	s.launch = done
	welcomeKeys(t, w, "Y", "P")
	if s.launch != done {
		t.Fatal("replaced pending browser launch")
	}
	done <- os.ErrPermission
	welcomeInput(t, w, interaction.Input{})
	if !s.failed || !w.help.open || s.launch != nil {
		t.Fatal("failed launch lost guide or did not report failure")
	}
	s.launch = done
	done <- nil
	welcomeInput(t, w, interaction.Input{})
	if s.failed || s.launch != nil {
		t.Fatal("success did not clear failure")
	}
	welcomeKeys(t, w, "F1")
	if w.help.open || w.help.series != nil || w.hasUnsavedChanges() {
		t.Fatal("closing guide kept stale launch state or changed project")
	}
}
