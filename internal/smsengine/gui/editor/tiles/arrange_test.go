package tiles

import (
	"image"
	"reflect"
	"testing"

	"github.com/marciodojr/mastersystem-design/internal/frontend/interaction"
	"github.com/marciodojr/mastersystem-design/internal/romkit/tile"
)

func TestResizeSliderCapture(t *testing.T) {
	for _, size := range []image.Point{{848, 620}, {1160, 820}} {
		t.Run(size.String(), func(t *testing.T) {
			v := navigationView(t, size.X, size.Y, 2)
			v.Activate()
			v.chooseSet(2)
			before := v.CaptureHistory()
			rev := v.EditRevision()
			v.setAction("resize_sheet")
			_, cols := v.arrangeControls()
			rows := v.rowSlider(cols)
			left, right := cols.Bounds.Min.X, cols.Bounds.Max.X-1
			cy, ry := cols.Bounds.Min.Y+12, rows.Bounds.Min.Y+12
			press := interaction.Button{Clicked: true, Down: true}
			hold := interaction.Button{Down: true}
			release := interaction.Button{}
			pointer := func(x, y int, button interaction.Button, w, h int) {
				t.Helper()
				v.cursor = image.Pt(x, y)
				v.Events = interaction.Input{Left: button}
				v.arrangeInput()
				if s := v.arrangement; s == nil || s.Columns != w || s.Rows != h {
					t.Fatalf("pointer at %v, want %d × %d, got %+v", v.cursor, w, h, s)
				}
			}
			pointer(left, ry+40, press, 1, 1)
			pointer(right, cy, hold, 1, 1)
			pointer(right, ry, hold, 1, 1)
			pointer(right, ry, release, 1, 1)

			pointer(left, cy, press, 1, 1)
			pointer(left+65, ry, hold, 13, 1)
			pointer(right+20, ry, hold, 64, 1)
			pointer(left-20, ry, hold, 1, 1)
			pointer(left+65, ry, hold, 13, 1)
			pointer(left+65, ry, release, 13, 1)
			pointer(right, cy, hold, 13, 1)
			pointer(left, ry, press, 13, 1)
			pointer(left+38, cy, hold, 13, 8)
			pointer(right+20, cy, hold, 13, 64)
			pointer(left-20, cy, hold, 13, 1)
			v.CancelGesture()
			pointer(right, ry, hold, 13, 1)
			pointer(left, cy, press, 1, 1)
			v.Events = interaction.Input{Left: hold, Keys: []string{"Escape"}}
			v.arrangeInput()
			if v.arrangement != nil || v.resizeDrag.steps != 0 {
				t.Fatal("Escape retained drag")
			}
			v.setAction("resize_sheet")
			pointer(right, cy, hold, 1, 1)
			pointer(right, ry, press, 1, 64)
			v.Deactivate()
			if v.arrangement != nil || v.resizeDrag.steps != 0 || v.EditRevision() != rev || !reflect.DeepEqual(before, v.CaptureHistory()) {
				t.Fatal("deactivation retained drag or committed draft")
			}
		})
	}
}

func TestResizeSliderRange(t *testing.T) {
	v := navigationView(t, 848, 620, 2)
	v.chooseSet(2)
	rev := v.EditRevision()
	v.setAction("resize_sheet")
	_, slider := v.arrangeControls()
	key := func(k string) { v.Events = interaction.Input{Keys: []string{k}}; v.arrangeInput() }
	key("ArrowLeft")
	if v.arrangement.Columns != 1 {
		t.Fatal("minimum width")
	}
	for i := 0; i < 64; i++ {
		v.cursor = slider.Bounds.Min.Add(image.Pt((i*(slider.Bounds.Dx()-1)+31)/63, 12))
		v.Events = interaction.Input{Left: interaction.Button{Clicked: i == 0, Down: true}}
		v.arrangeInput()
		if v.arrangement.Columns != i+1 || v.arrangement.Rows != 1 {
			t.Fatal("step", i)
		}
	}
	key("ArrowRight")
	if v.arrangement.Columns != 65 {
		t.Fatal("Right should extend the range")
	}
	v.Events = interaction.Input{Left: interaction.Button{Clicked: true, Down: true}}
	v.cursor = slider.Bounds.Min
	v.arrangeInput()
	v.Events.Left.Clicked = false
	v.cursor.X = slider.Bounds.Max.X + 10
	v.arrangeInput()
	if v.arrangement.Columns != 65 || v.EditRevision() != rev {
		t.Fatal("drag lost the extended range or committed early")
	}
	key("ArrowLeft")
	key("Enter")
	if v.EditRevision() != rev+1 || v.sheet.layout.Columns != 64 || v.sheet.layout.Rows != 1 {
		t.Fatal("expected one width edit")
	}
}

func TestResizeRemovalCount(t *testing.T) {
	s := tile.Sheet{Columns: 3, Rows: 2, Padding: 1, Cells: make([]tile.SheetCell, 5)}
	for keep, want := range map[image.Rectangle]int{
		image.Rect(0, 0, 4, 3): 0, image.Rect(0, 0, 2, 3): 1, image.Rect(0, 0, 4, 1): 2, image.Rect(0, 0, 1, 1): 4, image.Rect(1, 0, 3, 2): 2,
	} {
		if got := removedCells(s, keep); got != want {
			t.Errorf("keeping %v removed %d, want %d", keep, got, want)
		}
	}
	for label, want := range map[string][2]string{"resize_rows": {"1 row", "2 rows"}, "resize_columns": {"1 column", "2 columns"}} {
		for i, s := range want {
			if got := resizeDimension(i+1, label); got != s {
				t.Errorf("got %q, want %q", got, s)
			}
		}
	}
}

func TestResizeRowCapacity(t *testing.T) {
	v := navigationView(t, 848, 620, 2)
	v.chooseSet(2)
	before := v.CaptureHistory()
	rev := v.EditRevision()
	v.setAction("resize_sheet")
	_, cols := v.arrangeControls()
	slider := v.rowSlider(cols)
	key := func(k string) { v.Events = interaction.Input{Keys: []string{k}}; v.arrangeInput() }
	s := v.arrangement
	key("ArrowUp")
	if s.Rows != 1 || v.resizeAtLimit {
		t.Fatal("minimum")
	}
	for i := 0; i < 64; i++ {
		v.cursor = slider.Bounds.Min.Add(image.Pt((i*342+31)/63, 12))
		v.Events = interaction.Input{Left: interaction.Button{Clicked: i == 0, Down: true}}
		v.arrangeInput()
		if s.Rows != i+1 || s.Columns != 1 {
			t.Fatalf("step %d got %d × %d", i, s.Columns, s.Rows)
		}
	}
	v.Events = interaction.Input{}
	v.arrangeInput()
	key("ArrowDown")
	if s.Rows != 65 {
		t.Fatal("keyboard extension")
	}
	s.Columns, s.Rows = 256, 255
	key("ArrowDown")
	if s.Rows != 256 || v.resizeAtLimit {
		t.Fatal("exact limit rejected")
	}
	key("ArrowDown")
	if s.Rows != 256 || !v.resizeAtLimit {
		t.Fatal("missing area warning")
	}
	key("ArrowLeft")
	if v.resizeAtLimit {
		t.Fatal("stale warning")
	}
	key("ArrowDown")
	if s.Rows != 257 || s.Columns != 255 || v.resizeAtLimit {
		t.Fatal("failed to recover")
	}
	key("ArrowRight")
	if s.Columns != 255 || !v.resizeAtLimit {
		t.Fatal("column increase beyond limit")
	}
	key("Escape")
	if v.resizeAtLimit || rev != v.EditRevision() || !reflect.DeepEqual(before, v.CaptureHistory()) {
		t.Fatal("draft survived cancellation")
	}
}

func TestResizeConfirmationOverlappingInputs(t *testing.T) {
	v := navigationView(t, 848, 620, 2)
	v.Activate()
	v.chooseSet(2)
	rev := v.EditRevision()
	v.setAction("resize_sheet")
	dialog, _ := v.arrangeControls()
	point := dialog.Confirm.Min.Add(dialog.Confirm.Size().Div(2))
	send := func(click bool, keys ...string) {
		t.Helper()
		v.Events = interaction.Input{Left: interaction.Button{Clicked: click, Down: click}, Keys: keys}
		if err := v.UpdateAt(point.X, point.Y); err != nil {
			t.Fatal(err)
		}
	}
	check := func(rows int) {
		t.Helper()
		sheet, ok := v.project.SheetFor(2)
		if !ok || v.arrangement != nil || sheet.Rows != rows || v.EditRevision() != rev {
			t.Fatalf("want closed dialog, %d rows and revision %d, got open=%t, rows=%d, revision=%d", rows, rev, v.arrangement != nil, sheet.Rows, v.EditRevision())
		}
	}
	send(false, "ArrowDown")
	send(true, "Escape", "Enter")
	check(1)

	v.setAction("resize_sheet")
	send(false, "ArrowDown")
	send(true, "Enter")
	rev++
	check(2)
	send(false, "Enter")
	check(2)

	v.setAction("resize_sheet")
	send(true)
	check(2)
	v.setAction("resize_sheet")
	send(false, "ArrowDown")
	send(true)
	rev++
	check(3)
}
