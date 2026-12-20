package tiles

import (
	"image"
	"reflect"
	"strings"
	"testing"

	"github.com/hajimehoshi/ebiten/v2/text/v2"
	"github.com/marciodojr/mastersystem-design/internal/frontend/interaction"
	"github.com/marciodojr/mastersystem-design/internal/frontend/ui"
	"github.com/marciodojr/mastersystem-design/internal/romkit/tile"
)

func TestGroupFillAndBounds(t *testing.T) {
	p := tile.NewProject()
	p.EnsureCatalog()
	p.Tiles[0][1] = 3
	s := tile.Sheet{Set: 1, Columns: 2, Rows: 1, Cells: []tile.SheetCell{{TileID: 1}, {TileID: 1, Transform: tile.FlipHorizontal}}}
	s.Groups = []tile.SheetGroup{{ID: 1, Name: "Left", Width: 1, Height: 1}, {ID: 2, Name: "Right", X: 1, Width: 1, Height: 1}}
	p.Catalog.Sheets = []tile.Sheet{s}
	v, err := NewEmbedded(p, t.TempDir(), nil)
	if err != nil {
		t.Fatal(err)
	}
	defer v.Dispose()
	v.RevealImportedSet(1)
	initial := v.CaptureHistory()
	v.selectedColor = 7
	for _, size := range []int{2, 8} {
		v.art.selection = image.Rect(0, 0, size, size)
		v.applyPixels("fill")
		after := v.CaptureHistory()
		if v.confirmDialog.Open || v.sheet.pixels[1] != tile.FlipHorizontal.Apply(p.Tiles[0]) {
			t.Fatal("fill leaked across shared pattern")
		}
		for i, ink := range v.sheet.pixels[0] {
			want := p.Tiles[0][i]
			if i%8 < size && i/8 < size {
				want = 7
			}
			if ink != want {
				t.Fatal(i, ink, want)
			}
		}
		v.RestoreHistory(initial)
		if !reflect.DeepEqual(v.project, initial.Project) {
			t.Fatal("undo")
		}
		v.RestoreHistory(after)
		if !reflect.DeepEqual(v.project, after.Project) {
			t.Fatal("redo")
		}
		v.RestoreHistory(initial)
	}
	v.art.selection = image.Rect(0, 0, 8, 8)
	v.groupAction("frame", 0)
	if v.confirmDialog.Open || !reflect.DeepEqual(v.project, initial.Project) {
		t.Fatal("crop dropped group")
	}
	v.groupAction("removeGroup", 1)
	v.Events = interaction.Input{Keys: []string{"Enter"}}
	v.UpdateAt(-1, -1)
	v.groupAction("frame", 0)
	v.Events = interaction.Input{Keys: []string{"Escape"}}
	v.UpdateAt(-1, -1)
	if v.sheet.layout.Columns != 2 {
		t.Fatal("cancel changed bounds")
	}
	v.groupAction("frame", 0)
	v.Events = interaction.Input{Keys: []string{"Enter"}}
	v.UpdateAt(-1, -1)
	if v.sheet.layout.Columns != 1 || len(v.sheet.layout.Groups) != 1 {
		t.Fatal(v.sheet.layout)
	}
}

func TestSheetGrowthHistory(t *testing.T) {
	p := tile.NewProject()
	id, err := p.SizeSheet(0, "Sketch", 1, 1, 0)
	if err != nil {
		t.Fatal(err)
	}
	v, err := NewEmbedded(p, t.TempDir(), nil)
	if err != nil {
		t.Fatal(err)
	}
	defer v.Dispose()
	v.RevealImportedSet(id)
	v.tool = "pencil"
	v.selectedColor = 1
	v.startStroke(image.Pt(0, 0), false)
	v.gesture.Release()
	originalID := v.sheet.layout.Cells[0].TileID
	before := v.CaptureHistory()
	v.startStroke(image.Pt(-16, -8), false)
	v.gesture.Release()
	after := v.CaptureHistory()
	if v.sheet.layout.Columns != 3 || v.sheet.layout.Rows != 2 {
		t.Fatal("growth", v.sheet.layout)
	}
	v.RestoreHistory(before)
	if len(v.sheet.pixels) != 1 || v.sheet.pixels[0][0] != 1 {
		t.Fatal("undo growth")
	}
	v.RestoreHistory(after)
	if len(v.sheet.pixels) != 6 || v.sheet.pixels[5][0] != 1 || v.sheet.pixels[0][0] != 1 {
		t.Fatal("redo growth")
	}
	checkBorder := func(stage string, ink byte) {
		t.Helper()
		sheet := v.sheet.layout
		if sheet.Columns != 3 || sheet.Rows != 2 || len(sheet.Cells) != 6 || sheet.Cells[5].TileID != originalID || sheet.Padding != 0 {
			t.Fatalf("%s: changed sheet bounds or original tile ID: %+v", stage, sheet)
		}
		if v.sheet.pixels[0] != (tile.Tile{ink}) || v.sheet.pixels[5] != (tile.Tile{1}) {
			t.Fatalf("%s: unexpected corner pixels", stage)
		}
		if got := v.sheetTitleHint("Sketch"); got != "Save includes all 6 tiles, even blank ones · Sketch" {
			t.Fatalf("%s: %s", stage, got)
		}
	}
	v.tool = "erase"
	v.startStroke(image.Pt(0, 0), false)
	v.gesture.Release()
	checkBorder("erase", 0)
	erased := v.CaptureHistory()
	v.RestoreHistory(after)
	checkBorder("undo erase", 1)
	v.RestoreHistory(erased)
	checkBorder("redo erase", 0)
}

func TestGroupNameCreateAndRename(t *testing.T) {
	for _, size := range []image.Point{{1160, 720}, {848, 520}} {
		t.Run(size.String(), func(t *testing.T) {
			v := newMirroredSheetView(t)
			v.Layout(size.X, size.Y)
			input := func(in interaction.Input) {
				t.Helper()
				v.Events = in
				if err := v.UpdateAt(-1, -1); err != nil {
					t.Fatal(err)
				}
			}
			key := func(k string) { input(interaction.Input{Keys: []string{k}}) }
			submit := func(name string) {
				input(interaction.Input{Primary: true, Keys: []string{"A"}})
				input(interaction.Input{Text: []rune(name)})
				key("Enter")
			}
			v.art.selection = image.Rect(0, 0, 8, 8)
			v.groupAction("newGroup", -1)
			submit("Left")

			v.art.selection = image.Rect(8, 0, 16, 8)
			for _, tc := range []struct {
				action string
				index  int
				name   string
			}{
				{"newGroup", -1, "gem"},
				{"renameGroup", 1, "Café"},
			} {
				before := v.CaptureHistory()
				revision := v.EditRevision()
				v.groupAction(tc.action, tc.index)
				for _, bad := range []struct{ name, message string }{
					{"  ", "enter a group name"},
					{" left ", "a group with that name already exists in this tile set"},
					{"WHOLE SET", "Whole set is reserved. Choose another group name"},
				} {
					submit(bad.name)
					if !v.failed || v.status != bad.message {
						t.Fatalf("%s %q: %q", tc.action, bad.name, v.status)
					}
					if v.setName == nil || v.setName.name != bad.name || !v.setName.field.Focused() {
						t.Fatalf("%s %q lost draft or focus", tc.action, bad.name)
					}
					if !reflect.DeepEqual(v.CaptureHistory(), before) || v.EditRevision() != revision {
						t.Fatalf("%s %q changed history", tc.action, bad.name)
					}
				}
				key("Escape")
				if v.HasTextFocus() || !reflect.DeepEqual(before, v.CaptureHistory()) || v.EditRevision() != revision {
					t.Fatal(tc.action, "cancel changed state")
				}
				cancel := "Group creation cancelled."
				if tc.action == "renameGroup" {
					cancel = "Rename cancelled."
				}
				if v.failed || v.status != cancel {
					t.Fatal("stale validation feedback", v.status)
				}
				v.groupAction(tc.action, tc.index)
				submit("  " + tc.name + "  ")
				success := "Created gem · 1 × 1 tiles."
				if tc.action == "renameGroup" {
					success = "Renamed gem to Café."
				}
				if v.failed || v.status != success {
					t.Fatal("missing group feedback", v.status)
				}
				groups := v.sheet.layout.Groups
				want := []tile.SheetGroup{
					{ID: 1, Name: "Left", Width: 1, Height: 1},
					{ID: 2, Name: tc.name, X: 1, Width: 1, Height: 1},
				}
				if !reflect.DeepEqual(groups, want) {
					t.Fatalf("%s groups = %+v, want %+v", tc.action, groups, want)
				}
				if v.HasTextFocus() || v.EditRevision() != revision+1 {
					t.Fatalf("%s focus=%t revision=%d, want %d", tc.action, v.HasTextFocus(), v.EditRevision(), revision+1)
				}
			}
			revision := v.EditRevision()
			v.groupAction("renameGroup", 1)
			submit("Left")
			if !v.failed || !v.HasTextFocus() {
				t.Fatal("duplicate name should keep the draft open")
			}
			submit("  Café  ")
			if v.HasTextFocus() || v.EditRevision() != revision || v.failed || v.status != "Group name unchanged." {
				t.Fatal("unchanged rename", v.status)
			}
		})
	}
}

func TestFramePrefixPreview(t *testing.T) {
	for _, size := range []image.Point{{1160, 720}, {848, 520}} {
		t.Run(size.String(), func(t *testing.T) {
			v := newMirroredSheetView(t)
			v.Layout(size.X, size.Y)
			input := func(in interaction.Input) {
				t.Helper()
				v.Events = in
				if err := v.UpdateAt(-1, -1); err != nil {
					t.Fatal(err)
				}
			}
			key := func(k string) { input(interaction.Input{Keys: []string{k}}) }
			replace := func(name string) {
				input(interaction.Input{Primary: true, Keys: []string{"A"}})
				input(interaction.Input{Text: []rune(name)})
			}
			v.art.selection = image.Rect(0, 0, 8, 8)
			v.groupAction("newGroup", -1)
			replace("Run 2")
			key("Enter")

			selection := image.Rect(8, 0, 16, 8)
			v.art.selection = selection
			before, revision := v.CaptureHistory(), v.EditRevision()
			unchanged := func() {
				t.Helper()
				if v.art.selection != selection || v.EditRevision() != revision || !reflect.DeepEqual(v.CaptureHistory(), before) {
					t.Fatal("preview changed selection, revision or history")
				}
			}
			checkDraft := func(name string) {
				t.Helper()
				unchanged()
				if v.confirmDialog.Open || v.sheet.pending != nil || v.sheet.pendingPrefix != nil || v.setName == nil || v.setName.name != name || !v.setName.field.Focused() {
					t.Fatalf("expected focused draft %q with no pending batch", name)
				}
			}
			v.groupAction("slice", -1)
			for _, tc := range []struct{ name, message string }{
				{"  ", "Enter a frame prefix."},
				{" run ", `Group "Run 2" already exists. Choose another prefix.`},
			} {
				replace(tc.name)
				key("Enter")
				checkDraft(tc.name)
				if !v.failed || v.status != tc.message {
					t.Fatalf("prefix %q: %q", tc.name, v.status)
				}
			}
			replace(" jump ")
			key("ArrowLeft")
			caret := v.setName.field.Caret()
			key("Enter")
			unchanged()
			if !v.confirmDialog.Open || v.sheet.pending == nil || v.setName != nil || v.confirmDialog.Message != "3 groups (3 × 1) · Left to right by row" {
				t.Fatalf("unexpected preview %q", v.confirmDialog.Message)
			}
			key("Escape")
			checkDraft(" jump ")
			if v.setName.field.Caret() != caret {
				t.Fatal("lost caret on cancel")
			}
			key("Escape")
			unchanged()
			if v.HasTextFocus() {
				t.Fatal("second cancellation kept focus")
			}

			v.groupAction("slice", -1)
			replace("move")
			key("Enter")
			key("Escape")
			checkDraft("move")
			replace(" walk ")
			key("Enter")
			unchanged()
			key("Enter")
			want := []tile.SheetGroup{
				{ID: 1, Name: "Run 2", Width: 1, Height: 1},
				{ID: 2, Name: "walk 1", Width: 1, Height: 1},
				{ID: 3, Name: "walk 2", X: 1, Width: 1, Height: 1},
				{ID: 4, Name: "walk 3", X: 2, Width: 1, Height: 1},
			}
			if !reflect.DeepEqual(v.sheet.layout.Groups, want) {
				t.Fatalf("groups = %+v", v.sheet.layout.Groups)
			}
			if v.HasTextFocus() || v.sheet.pending != nil || v.sheet.pendingPrefix != nil || v.EditRevision() != revision+1 {
				t.Fatal("confirmation must close the draft and commit once")
			}

			v.art.selection = image.Rect(0, 0, 24, 8)
			v.groupAction("slice", -1)
			replace("strip")
			key("Enter")
			if !v.confirmDialog.Open || v.confirmDialog.Message != "1 group (1 × 1)" {
				t.Fatalf("single frame summary = %q", v.confirmDialog.Message)
			}
			key("Escape")
			key("Escape")
		})
	}
}

func TestSliceNameRange(t *testing.T) {
	source, err := ui.DefaultFont()
	if err != nil {
		t.Fatal(err)
	}
	face := &text.GoTextFace{Source: source, Size: ui.BodyFontSize}
	width := ui.LayoutDialog(image.Pt(848, 520), 560, 68).Body.Dx()
	for _, prefix := range []string{"traveller walking south", strings.Repeat("W", 96)} {
		sheet := tile.Sheet{Columns: 3, Rows: 2}
		bounds := image.Rect(0, 0, 3, 2)
		for _, frame := range []image.Point{bounds.Size(), image.Pt(1, 1)} {
			groups, err := sheet.GroupFrames(bounds, frame, prefix)
			if err != nil {
				t.Fatal(err)
			}
			label, full := sliceNames(face, groups, prefix, width)
			want := prefix
			if len(groups) > 1 {
				want = prefix + " 1 → " + prefix + " 6"
				if !strings.Contains(label, " 1 → ") || !strings.HasSuffix(label, " 6") {
					t.Fatal("lost endpoint numbers", label)
				}
			}
			if full != want || (len(prefix) < 96 && label != want) {
				t.Fatal(label, full)
			}
			if w, _ := text.Measure(label, face, 0); w > float64(width) {
				t.Fatalf("width %.1f exceeds %d: %q", w, width, label)
			}
		}
	}
}

func TestBoundsSummaryExcludesPadding(t *testing.T) {
	sheet := tile.Sheet{Columns: 3, Rows: 2, Padding: 1, Cells: make([]tile.SheetCell, 5)}
	if got := boundsSummary(sheet, image.Rect(1, 0, 3, 2)); got != "3 × 2 → 2 × 2 tiles · 2 tiles will be removed" {
		t.Fatal(got)
	}
}

func TestSliceSheetAvailability(t *testing.T) {
	for _, tc := range []struct {
		name      string
		selection image.Rectangle
		masked    bool
		padding   int
		reason    string
	}{
		{"empty", image.Rectangle{}, false, 0, "Select one rectangle"},
		{"partial tile", image.Rect(0, 0, 7, 8), false, 0, "Select one rectangle"},
		{"offset pixels", image.Rect(1, 0, 9, 8), false, 0, "Select one rectangle"},
		{"disconnected", image.Rect(0, 0, 24, 8), true, 0, "Select one rectangle"},
		{"columns", image.Rect(8, 0, 24, 8), false, 0, "2 × 1 frames do not fit evenly on a 3 × 1 sheet"},
		{"rows", image.Rect(0, 0, 8, 16), false, 0, "1 × 2 frames do not fit evenly on a 3 × 1 sheet"},
		{"padding", image.Rect(0, 0, 8, 8), false, 1, "Complete the last row"},
		{"offset frame", image.Rect(8, 0, 16, 8), false, 0, ""},
		{"whole sheet", image.Rect(0, 0, 24, 8), false, 0, ""},
	} {
		t.Run(tc.name, func(t *testing.T) {
			v := newMirroredSheetView(t)
			v.art.selection = tc.selection
			if tc.masked {
				v.art.mask = map[image.Point]bool{{0, 0}: true, {16, 0}: true}
			}
			v.sheet.layout.Padding = tc.padding
			enabled := false
			v.groupPanel(nil, image.Rect(0, 0, 300, 500), func(_ image.Rectangle, label string, _ bool) bool {
				if label == sheetLabel("slice") {
					enabled = true
				}
				return false
			})
			if enabled != (tc.reason == "") {
				t.Fatalf("enabled = %v", enabled)
			}
			rev := v.EditRevision()
			v.groupAction("slice", -1)
			if (v.setName != nil) != enabled || v.EditRevision() != rev || !strings.Contains(v.status, tc.reason) {
				t.Fatalf("draft=%v status=%q", v.setName != nil, v.status)
			}
		})
	}
}

func TestSliceHintUsesWholeSheet(t *testing.T) {
	s := tile.Sheet{Columns: 6, Rows: 4}
	for _, tc := range []struct {
		selection image.Rectangle
		want      string
	}{
		{image.Rect(4, 2, 6, 4), "Slice the whole sheet into 6 groups of 2 × 2 tiles"},
		{image.Rect(0, 0, 6, 4), "Use the whole sheet as 1 group of 6 × 4 tiles"},
	} {
		grid, reason := sliceGrid(s, tc.selection)
		if got := sliceHint(grid, tc.selection.Size()); reason != "" || got != tc.want {
			t.Errorf("hint %q, reason %q", got, reason)
		}
	}
}
