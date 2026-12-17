package tiles

import (
	"image"
	"reflect"
	"testing"

	"github.com/marciodojr/mastersystem-design/internal/frontend/interaction"
	"github.com/marciodojr/mastersystem-design/internal/frontend/ui"
	"github.com/marciodojr/mastersystem-design/internal/romkit/tile"
)

func TestDrawingInspector(t *testing.T) {
	p := tile.NewProject()
	id, err := p.SizeSheet(0, "Study", 32, 24, 0)
	if err != nil {
		t.Fatal(err)
	}
	v, err := NewEmbedded(p, nil, t.TempDir(), nil)
	if err != nil {
		t.Fatal(err)
	}
	defer v.Dispose()
	v.RevealImportedSet(id)
	before := v.CaptureHistory()
	var clip image.Rectangle
	section := func(id string) ui.Expansion { return v.inspectorLayout(clip).section(id) }
	click := func(pt image.Point) {
		t.Helper()
		if !pt.In(clip) {
			t.Fatal("unreachable control", pt, clip)
		}
		v.Events = interaction.Input{Left: interaction.Button{Clicked: true, Down: true}}
		if err := v.UpdateAt(pt.X, pt.Y); err != nil {
			t.Fatal(err)
		}
		v.Events = interaction.Input{}
	}
	for _, size := range []image.Point{{1160, 720}, {848, 520}} {
		v.Layout(size.X, size.Y)
		clip = v.layout().inspector.Inset(8)
		colors := section("colors").Content
		plus := colors.Max.Sub(image.Pt(16, 16))
		minus := plus.Sub(image.Pt(96, 0))
		for i := 2; i <= 9; i++ {
			click(plus)
			if v.brushSize != min(8, i) {
				t.Fatal("increase", i, v.brushSize)
			}
		}
		for i := 7; i >= 0; i-- {
			click(minus)
			if v.brushSize != max(1, i) {
				t.Fatal("decrease", i, v.brushSize)
			}
		}
		if v.HasUnsavedChanges() || !reflect.DeepEqual(before, v.CaptureHistory()) {
			t.Fatal("size changed history")
		}
		top := clip.Min.Y
		for _, name := range []string{"colors", "tile_colors", "selection", "groups", "preview"} {
			panel := section(name)
			reachable := panel.Header
			if !reachable.In(clip) {
				v.colors.scroll = v.inspectorLayout(clip).limit
				reachable = section(name).Header
				v.colors.scroll = 0
			}
			if panel.Header.Min.Y != top || !reachable.In(clip) {
				t.Fatalf("%s out of order or clipped at %v: %v in %v", name, size, panel, clip)
			}
			expanded := name == "colors" || name == "preview" && size.X == 1160
			if expanded == panel.Body.Empty() {
				t.Fatal("unexpected default", name, size, clip)
			}
			top = panel.Header.Union(panel.Body).Max.Y + ui.PanelButtonGap
		}
	}
	colors := section("colors").Content
	click(colors.Min.Add(image.Pt(3*colors.Dx()/8+5, activeColorsHeight+32+5)))
	if v.selectedColor != 11 {
		t.Fatal("bottom ink row", v.selectedColor)
	}
	click(section("selection").Header.Min.Add(image.Pt(8, 8)))
	v.tool = "select_tiles"
	selected := section("selection").Content
	click(image.Pt(selected.Max.X-10, selected.Min.Y+8))
	if c, _ := v.selectedSlots(nil); c != 32*24 {
		t.Fatal("select all", c)
	}
	v.tool = "pencil"
	v.Deactivate()
	v.Activate()
	if section("selection").Body.Empty() || !section("groups").Body.Empty() {
		t.Fatal("tool or workspace change reset panels")
	}
	click(section("selection").Header.Min.Add(image.Pt(8, 8)))
	v.colors.scroll = v.inspectorLayout(clip).limit
	click(section("preview").Header.Min.Add(image.Pt(8, 8)))
	if section("preview").Body.Empty() {
		t.Fatal("compact preview did not open")
	}
	v.Layout(1160, 720)
	clip = v.layout().inspector.Inset(8)
	if section("preview").Content.Dy() < 192 {
		t.Fatal("preview too small")
	}
	click(section("preview").Header.Min.Add(image.Pt(8, 8)))
	v.Deactivate()
	v.Activate()
	if !section("preview").Body.Empty() || v.HasUnsavedChanges() || !reflect.DeepEqual(before.Project, v.project) {
		t.Fatal("preview preference lost or artwork modified")
	}
}
