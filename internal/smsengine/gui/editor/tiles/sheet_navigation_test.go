package tiles

import (
	"fmt"
	"image"
	"reflect"
	"testing"

	"github.com/marciodojr/mastersystem-design/internal/frontend/interaction"
	"github.com/marciodojr/mastersystem-design/internal/frontend/ui"
	"github.com/marciodojr/mastersystem-design/internal/romkit/tile"
)

func TestSheetArrowTarget(t *testing.T) {
	keys := [...]interaction.Shortcut{"tile.navigate.left", "tile.navigate.right", "tile.navigate.up", "tile.navigate.down"}
	for _, tc := range []struct {
		name                string
		active, count, cols int
		want                [4]int // left, right, up, down (zero-based)
	}{
		{"empty", -1, 0, 4, [4]int{-1, -1, -1, -1}},
		{"hidden", -1, 7, 6, [4]int{0, 0, 0, 0}},
		{"single", 0, 1, 6, [4]int{0, 0, 0, 0}},
		{"top", 1, 8, 4, [4]int{0, 2, 1, 5}},
		{"bottom", 6, 8, 4, [4]int{5, 7, 2, 6}},
		{"short row", 5, 8, 6, [4]int{4, 6, 5, 7}},
		{"start of row", 6, 8, 6, [4]int{5, 7, 0, 6}},
		{"last", 7, 8, 6, [4]int{6, 7, 1, 7}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			for i, key := range keys {
				if got := sheetArrowTarget(tc.active, tc.count, tc.cols, key); got != tc.want[i] {
					t.Errorf("%s = %d, want %d", key, got, tc.want[i])
				}
			}
		})
	}
}

func navigationView(t *testing.T, width, height, count int) *View {
	t.Helper()
	p := tile.NewProject()
	p.EnsureCatalog()
	p.Catalog.Sheets = append(p.Catalog.Sheets, tile.Sheet{Set: 1, Columns: 1, Rows: 1, Cells: []tile.SheetCell{{TileID: 1}}})
	for i := 2; i <= count; i++ {
		if _, err := p.SizeSheet(0, fmt.Sprintf("Stone %d", i), 1, 1, 0); err != nil {
			t.Fatal(err)
		}
	}
	v, err := NewEmbedded(p, nil, t.TempDir(), nil)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(v.Dispose)
	v.Layout(width, height-ui.ApplicationToolbarHeight-ui.StatusBarHeight)
	return v
}

func TestSheetArrowNavigation(t *testing.T) {
	for _, size := range []struct{ width, height, cols int }{{848, 620, 4}, {1160, 820, 6}} {
		t.Run(fmt.Sprint(size.width), func(t *testing.T) {
			v := navigationView(t, size.width, size.height, 8)
			before := v.CaptureHistory()
			b := &v.browser.sheets
			press := func(key string, want tile.SetID, row int) {
				t.Helper()
				for _, in := range []interaction.Input{{Keys: []string{"Arrow" + key}}, {}} {
					v.Events = in
					if err := v.UpdateAt(-1, -1); err != nil {
						t.Fatal(err)
					}
				}
				if v.ActiveSheet() != want || b.offset != row {
					t.Fatalf("%s opened %d at row %d, want %d at row %d", key, v.ActiveSheet(), b.offset, want, row)
				}
			}
			press("Right", 2, 0)
			press("Up", 2, 0)
			press("Right", 3, 0)
			press("Right", 4, 0)
			press("Down", 8, 1)
			press("Left", 7, 1)
			press("Down", 7, 1)
			press("Up", tile.SetID(7-size.cols), 0)
			v.chooseSet(1)
			b.query = "missing"
			b.applySearch()
			press("Down", 1, 0)
			b.query = "Stone"
			b.applySearch()
			for _, key := range []string{"Left", "Right", "Up", "Down"} {
				v.chooseSet(1)
				press(key, 2, 0)
			}
			if v.EditRevision() != 0 || v.HasUnsavedChanges() || !reflect.DeepEqual(before.Project, v.CaptureHistory().Project) {
				t.Fatal("navigation changed the project")
			}
		})
	}
}

func TestSheetBrowserGrip(t *testing.T) {
	for _, size := range []image.Point{image.Pt(848, 620), image.Pt(1160, 820)} {
		t.Run(size.String(), func(t *testing.T) {
			v := navigationView(t, size.X, size.Y, 8)
			v.chooseSet(8)
			before := v.CaptureHistory()
			b := &v.browser.sheets
			dock := &v.docks[tileModeEditor]
			input := func(y int, left interaction.Button, keys ...string) {
				t.Helper()
				v.Events = interaction.Input{Left: left, Keys: keys}
				if err := v.UpdateAt(size.X/2, y); err != nil {
					t.Fatal(err)
				}
			}
			press := interaction.Button{Clicked: true, Down: true}
			held := interaction.Button{Down: true}
			up := interaction.Button{}
			input(-1, up)
			initial := v.layout().browser
			if initial.Dy() != 108 || b.offset != 1 {
				t.Fatal("default row", initial, b.offset)
			}
			y := initial.Min.Y + 3
			input(y, press)
			input(0, up)
			if dock.resizing || dock.height != 0 || v.layout().browser != initial {
				t.Fatal("click moved browser")
			}
			input(y, press)
			input(y-66, held)
			// During capture the draw pass, not UpdateAt, lays out the cards.
			v.sheetList(nil, v.layout(), false)
			if l := v.layout(); l.browser.Dy() != 174 || b.offset != 0 || !l.mode(3).In(l.rail) || l.panel.Viewport.Empty() || l.inspector.Dy() < 240 {
				t.Fatal("two rows", l.browser, b.offset, l.rail, l.mode(3), l.panel.Viewport, l.inspector)
			}
			input(y-66, held, "Escape")
			input(0, held)
			input(0, up)
			if dock.resizing || v.layout().browser != initial || b.offset != 1 {
				t.Fatal("cancel", v.layout().browser, b.offset)
			}
			input(y, press)
			input(y-66, held)
			input(0, up)
			input(-1, up)
			expanded := v.layout().browser
			if expanded.Dy() != 174 || dock.resizing || b.offset != 0 {
				t.Fatal("release moved browser", expanded, b.offset)
			}
			// The compact inspector may need to scroll to its final section.
			r := v.layout().inspector.Inset(8)
			v.Events = interaction.Input{WheelY: -10}
			if err := v.UpdateAt(r.Min.X+5, r.Min.Y+5); err != nil {
				t.Fatal(err)
			}
			if preview := v.inspectorLayout(r).section("preview").Header; preview.Empty() || !preview.In(r) {
				t.Fatal("preview unreachable after expanding browser", preview, r)
			}
			input(expanded.Min.Y+3, press)
			input(y+100, held)
			input(0, up)
			input(-1, up)
			if v.layout().browser != initial || b.offset != 1 {
				t.Fatal("collapse failed to reveal last set")
			}
			b.zoom = 1
			larger := v.layout().browser
			if larger.Dy() != 47+b.cardHeight() {
				t.Fatal("enlarged cards", larger)
			}
			input(larger.Min.Y+3, press)
			input(0, held)
			maxDock := v.layout().browser
			input(y, up)
			if maxDock != v.layout().browser || v.layout().inspector.Dy() != 240 {
				t.Fatal("upper limit", maxDock)
			}
			if v.ActiveSheet() != 8 || v.EditRevision() != 0 || v.HasUnsavedChanges() || !reflect.DeepEqual(before.Project, v.CaptureHistory().Project) {
				t.Fatal("resizing changed the project")
			}
		})
	}
}

func TestSheetBrowserWheel(t *testing.T) {
	for _, size := range []struct{ width, height, last int }{{848, 620, 3}, {1160, 820, 2}} {
		t.Run(fmt.Sprint(size.width), func(t *testing.T) {
			v := navigationView(t, size.width, size.height, 15)
			v.zoomStep = 5
			v.art.selection = image.Rect(1, 1, 4, 4)
			before := v.CaptureHistory()
			b := &v.browser.sheets
			send := func(in interaction.Input) {
				card := v.layout().browser.Min.Add(image.Pt(80, 70))
				t.Helper()
				v.Events = in
				if err := v.UpdateAt(card.X, card.Y); err != nil {
					t.Fatal(err)
				}
			}
			wheel := func(delta float64, want int) {
				t.Helper()
				send(interaction.Input{WheelY: delta})
				if b.offset != want {
					t.Fatalf("wheel %v: row %d, want %d", delta, b.offset, want)
				}
			}
			wheel(1, 0)
			for range 4 {
				wheel(-.2, 0)
			}
			wheel(0, 0)
			wheel(-.2, 1)
			wheel(-.8, 1)
			wheel(1, 0)
			wheel(-3, size.last)
			wheel(-.7, size.last)
			wheel(2, size.last-2)
			wheel(10, 0)
			wheel(-1.5, 1)
			wheel(-.5, 2)
			wheel(2, 0)
			for range 9 {
				wheel(-.1, 0)
			}
			wheel(-.1, 1)
			wheel(1, 0)
			wheel(-.75, 0)
			send(interaction.Input{Primary: true, WheelY: 1})
			if b.zoom != 1 || b.offset != 0 || v.zoomStep != 5 {
				t.Fatal("card zoom leaked")
			}
			send(interaction.Input{Primary: true, WheelY: -1})
			wheel(-.25, 0)
			if b.zoom != 0 || v.zoomStep != 5 {
				t.Fatal("canvas zoom changed")
			}
			b.query = "Sto"
			b.search.Focus(b.query)
			b.applySearch()
			send(interaction.Input{Keys: []string{"ArrowLeft"}})
			wheel(-.75, 0)
			wheel(-.25, 1)
			if start, end := b.search.Selection(); start != 2 || end != 2 || !b.search.Focused() || b.query != "Sto" {
				t.Fatal("lost search caret", start, end, b.query)
			}
			send(interaction.Input{Text: []rune("x")})
			if b.query != "Stxo" {
				t.Fatal("typing after scrolling", b.query)
			}
			b.applySearch()
			wheel(-3, 0)
			b.query = "Stone 15"
			b.applySearch()
			wheel(-1, 0)
			if v.ActiveSheet() != 1 || len(v.tabs.ids) != 1 || v.art.selection != image.Rect(1, 1, 4, 4) || v.HasUnsavedChanges() || v.EditRevision() != 0 || !reflect.DeepEqual(before.Project, v.CaptureHistory().Project) {
				t.Fatal("wheel changed the active sheet, selection or project")
			}
		})
	}
}
