package tiles

import (
	"image"
	"time"

	"github.com/marciodojr/mastersystem-design/internal/frontend/interaction"
	"github.com/marciodojr/mastersystem-design/internal/frontend/ui"
)

// Only typing waits. Explicit commands must see the current text, and
// the idle update after a burst must apply the final query exactly once.
type searchDelay struct{ interaction.Debounce }

func (d *searchDelay) ready(now time.Time, before, query string, in interaction.Input, captured bool) bool {
	_, history := in.HistoryShortcut()
	changed := before != query
	finish := captured && (in.Pressed("confirm") || in.Pressed("cancel"))
	if finish || changed && (query == "" || history) {
		d.Cancel()
		return true
	}
	if changed {
		d.Schedule(now, 250*time.Millisecond)
	}
	// A card click must hit the results that were actually drawn.
	return !in.Left.Clicked && d.Due(now)
}

func (e *editor) editSearch(in interaction.Input, field *interaction.TextInput, bounds image.Rectangle, clicked bool, value string) (string, bool) {
	in.Cursor = e.cursor
	in.Left.Clicked = clicked
	ui.TextInputPointer(e.face, field, in, bounds, value)
	library := field == &e.setLibrary.searchInput
	next, captured, change := e.typing.Edit(field, in, value, 96, !library)
	if change != nil && e.recordSearch != nil {
		e.recordSearch(func(redo bool) {
			e.typing.End()
			if field == &e.groups.search {
				e.groups.query = change.Restore(field, redo)
				e.groups.applySearch()
			} else if library {
				p := &e.setLibrary
				p.query = change.Restore(&p.searchInput, redo)
				if p.publish {
					return
				}
				p.review = false
				p.search()
			} else {
				b := &e.browser.sheets
				b.query = change.Restore(&b.search, redo)
				b.applySearch()
			}
		})
	}
	return next, captured
}

func (v *View) SheetQuery() string { return v.browser.sheets.query }

// RestoreSheetQuery applies the filter belonging to an import transaction.
func (v *View) RestoreSheetQuery(query string) {
	v.typing.End()
	b := &v.browser.sheets
	b.query = query
	b.applySearch()
}

// OnSearchEdit lets the host order search changes alongside asset edits.
func (v *View) OnSearchEdit(record func(func(bool))) { v.recordSearch = record }

// SearchFocused keeps workspace history shortcuts available during search.
func (v *View) SearchFocused() bool {
	switch v.mode() {
	case tileModeEditor:
		return v.groups.search.Focused() || v.browser.sheets.search.Focused()
	case tileModeLibrary:
		return v.setLibrary.focus == librarySearch && v.setLibrary.searchInput.Focused()
	}
	return false
}
