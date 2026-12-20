package tiles

import (
	"image"
	"testing"
	"time"

	"github.com/marciodojr/mastersystem-design/internal/frontend/interaction"
	"github.com/marciodojr/mastersystem-design/internal/romkit/assetlibrary"
	"github.com/marciodojr/mastersystem-design/internal/smsengine/history"
)

func TestSharedSearchHistoryAcrossModes(t *testing.T) {
	v := &View{commandView(t)}
	defer v.Dispose()
	var session history.Session
	v.OnSearchEdit(session.RecordSearch)
	restore := func(redo bool) {
		t.Helper()
		if err := session.Restore(history.Tiles, redo); err != nil {
			t.Fatal(err)
		}
	}
	input := func(at image.Point, in interaction.Input) {
		t.Helper()
		v.Events = in
		if err := v.UpdateAt(at.X, at.Y); err != nil {
			t.Fatal(err)
		}
	}
	focus := func(at image.Point) {
		input(at, interaction.Input{Left: interaction.Button{Clicked: true, Down: true}})
		input(at, interaction.Input{})
		if !v.SearchFocused() {
			t.Fatal("missing search focus", v.mode())
		}
	}
	typeText := func(text string) { input(image.Point{}, interaction.Input{Text: []rune(text)}) }
	search := v.layout().setSearch().Min.Add(image.Pt(10, 10))
	focus(search)
	for _, r := range "Def" {
		typeText(string(r))
	}
	b := &v.browser.sheets
	if b.query != "Def" || b.applied != "" {
		t.Fatal("editor filtered before idle")
	}
	b.delay.Schedule(time.Now(), 0)
	input(image.Point{}, interaction.Input{})
	if b.applied != "def" {
		t.Fatal("idle update skipped editor filter")
	}
	v.selectMode(tileModeLibrary)
	p := &v.setLibrary
	p.entries = []assetlibrary.Entry{{Name: "Forest"}, {Name: "Town"}}
	v.applyBrowserSearch(&p.browse)
	focus(v.layout().setSearch().Min.Add(image.Pt(10, 10)))
	if !session.NextIsSearch(false) || p.browse.query != "" {
		t.Fatal("switching modes should retain the timeline and separate field values")
	}
	typeText("F")
	typeText("or")
	if p.browse.query != "For" || len(p.matches) != 2 {
		t.Fatal("typing should update only the field")
	}
	p.browse.delay.Schedule(time.Now(), 0)
	input(image.Point{}, interaction.Input{})
	if len(p.matches) != 1 || p.matches[0].Name != "Forest" {
		t.Fatal("library filter")
	}
	input(image.Point{}, interaction.Input{Primary: true, Keys: []string{"V"}, Text: []rune("xx")})
	restore(false)
	if p.browse.delay.Due(time.Now().Add(time.Hour)) {
		t.Fatal("undo left stale library work")
	}
	if p.browse.query != "For" || p.browse.search.Caret() != 3 || len(p.matches) != 1 || session.Dirty(history.Tiles) {
		t.Fatal("library undo did not refresh matches")
	}
	restore(true)
	if p.browse.query != "Forxx" || p.browse.search.Caret() != 5 || len(p.matches) != 0 || session.Dirty(history.Tiles) {
		t.Fatal("library redo", p.browse.query)
	}
	if got := p.browse.clearSearchHint(); got != tileLabels["library_clear_search"] {
		t.Fatal("no way to recover from a missing match", got)
	}
	v.selectMode(tileModeEditor)
	if got := p.browse.clearSearchHint(); got != "" {
		t.Fatal("unfocused search advertised Escape", got)
	}
	focus(search)
	if v.browser.sheets.query != "Def" {
		t.Fatal("editor query lost")
	}
	restore(false)
	restore(false)
	if p.browse.query != "" || b.query != "Def" || !v.SearchFocused() {
		t.Fatal("library step changed editor filter or focus")
	}
	restore(false)
	if v.browser.sheets.query != "" || v.HasUnsavedChanges() || v.EditRevision() != 0 {
		t.Fatal("editor undo changed project")
	}
	typeText("missin")
	input(image.Point{}, interaction.Input{Keys: []string{"Enter"}, Text: []rune("g")})
	if b.query != "missing" || b.applied != "" || !v.SearchFocused() {
		t.Fatal("Enter interrupted typing or flushed the filter")
	}
	b.delay.Schedule(time.Now(), 0)
	input(image.Point{}, interaction.Input{})
	if b.applied != "missing" || len(b.results(v.project.Catalog.Sets, v.editRevision)) != 0 {
		t.Fatal("idle filter lost the query")
	}
	typeText("pending")
	beforeClear := b.query
	input(image.Point{}, interaction.Input{Keys: []string{"Escape"}})
	if b.applied != "" || b.query != "" || b.delay.Due(time.Now().Add(time.Hour)) {
		t.Fatal("escape left stale filter")
	}
	focus(search)
	restore(false)
	if b.query != beforeClear || session.Dirty(history.Tiles) {
		t.Fatal("undo clear", b.query)
	}
	restore(true)
	if b.query != "" || session.CanRestore(history.Tiles, true) {
		t.Fatal("redo clear")
	}
}

func TestSearchDebounce(t *testing.T) {
	v := &View{commandView(t)}
	defer v.Dispose()
	var d searchDelay
	start := time.Unix(1, 0)
	tick := func(ms int, old, next string, want bool) {
		t.Helper()
		if d.ready(start.Add(time.Duration(ms)*time.Millisecond), old, next, interaction.Input{}, true) != want {
			t.Fatalf("filter at %d ms, expected ready=%t", ms, want)
		}
	}
	tick(0, "", "F", false)
	tick(175, "F", "Fo", false)
	tick(250, "Fo", "For", false)
	tick(499, "For", "For", false)
	tick(500, "For", "For", true)
	tick(501, "For", "For", false)
	tick(510, "For", "Fore", false)
	tick(520, "Fore", "", true)
	tick(800, "", "", false)
}

func TestSheetFilterRevision(t *testing.T) {
	v := &View{commandView(t)}
	defer v.Dispose()
	b := &v.browser.sheets
	b.query = " DEF "
	b.applySearch()
	sets := v.project.Catalog.Sets
	if len(b.results(sets, 1)) != 1 {
		t.Fatal("initial filter")
	}
	sets[0].Name = "Other"
	if len(b.results(sets, 2)) != 0 {
		t.Fatal("stale matches after rename")
	}
	v.RevealImportedSet(sets[0].ID)
	if len(b.results(sets, 2)) != 1 {
		t.Fatal("revealed sheet hidden by old filter")
	}
}
