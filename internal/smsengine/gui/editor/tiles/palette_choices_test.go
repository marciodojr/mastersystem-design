package tiles

import (
	"encoding/json"
	"image"
	"reflect"
	"testing"

	"github.com/marciodojr/mastersystem-design/internal/frontend/interaction"
	"github.com/marciodojr/mastersystem-design/internal/frontend/ui"
	"github.com/marciodojr/mastersystem-design/internal/romkit/assetlibrary"
	"github.com/marciodojr/mastersystem-design/internal/romkit/tile"
)

func TestSetPreviewPair(t *testing.T) {
	lib := assetlibrary.Library{Dir: t.TempDir()}
	project := tile.NewProject()
	if err := project.CreateSet("Second"); err != nil {
		t.Fatal(err)
	}
	a, b := tile.NewProject(), tile.NewProject()
	a.Palette[3], b.Palette[3] = 9, 42
	a.Palette[4], b.Palette[4] = 9, 42
	for name, art := range map[string]tile.Project{"Autumn": a, "Winter": b} {
		if err := lib.PublishPalette(name, art.Palette); err != nil {
			t.Fatal(err)
		}
	}
	v, err := NewEmbedded(project, nil, lib.Dir, nil)
	if err != nil {
		t.Fatal(err)
	}
	defer v.Dispose()
	choices := v.colors.previews.ids
	if len(choices) != 3 {
		t.Fatal(choices)
	}
	initial := v.CaptureHistory()
	v.assignPreview(v.activeSet().ID, 0, choices[1])
	v.assignPreview(v.activeSet().ID, 1, choices[2])
	assigned := v.CaptureHistory()
	if !v.dirty || v.palette() != project.Palette || v.bank(true) != project.Palette || v.setPalette(v.activeSet(), 0) != a.Palette || v.setPalette(v.activeSet(), 1) != b.Palette {
		t.Fatal("preview selection leaked across sets")
	}
	v.RestoreHistory(initial)
	if v.activeSet().PreviewPaletteIDs != [2]string{} {
		t.Fatal("undo left assignments")
	}
	v.RestoreHistory(assigned)
	v.MarkSaved()
	rev := v.EditRevision()
	v.colors.bank = true
	if v.dirty || v.EditRevision() != rev || !reflect.DeepEqual(v.project, assigned.Project) {
		t.Fatal("switching preview mutated project")
	}
	for i := range 2 {
		v.selectedColor = byte(3 + i)
		before := v.project.Tiles[0]
		v.colors.bank = i == 1
		if v.project.Tiles[0] != before {
			t.Fatal("toggle changed indices")
		}
		v.startStroke(image.Pt(i, 0), false)
		v.gesture.Release()
	}
	v.chooseSet(v.project.SetForSlot(1).ID)
	v.assignPreview(v.activeSet().ID, 1, choices[1])
	saved, layout := v.Snapshot()
	data, err := json.Marshal(saved.Catalog)
	if err != nil {
		t.Fatal(err)
	}
	saved.Catalog = nil
	if err := json.Unmarshal(data, &saved.Catalog); err != nil {
		t.Fatal(err)
	}
	if saved.Tiles[0] != (tile.Tile{3, 4}) || saved.Palette != project.Palette {
		t.Fatal("painting stored more than indices")
	}
	reopened, err := NewEmbedded(saved, layout, lib.Dir, nil)
	if err != nil {
		t.Fatal(err)
	}
	defer reopened.Dispose()
	if reopened.colors.bank || reopened.palette() != project.Palette || reopened.setPalette(reopened.activeSet(), 0) != a.Palette || reopened.setPalette(reopened.activeSet(), 1) != b.Palette {
		t.Fatal("did not restore preview pair independently of session")
	}
	reopened.chooseSet(reopened.project.SetForSlot(1).ID)

	if reopened.bank(false) != project.Palette || reopened.setPalette(reopened.activeSet(), 1) != a.Palette {
		t.Fatal("partial assignment")
	}
	reopened.chooseSet(reopened.project.SetForSlot(0).ID)
	reopened.tileSets.Dir = t.TempDir()
	reopened.refreshPreviews()
	if reopened.palette() != project.Palette || reopened.colors.previews.label(reopened.activeSet().PreviewPaletteIDs[0]) != "Missing" {
		t.Fatal("missing fallback")
	}
	reopened.assignPreview(reopened.activeSet().ID, 0, "")
	if reopened.activeSet().PreviewPaletteIDs != [2]string{"", choices[2]} {
		t.Fatal("clearing preview affected sibling")
	}
}

func TestOpenGamePaletteWithSavedReference(t *testing.T) {
	e := commandView(t)
	v := &View{e}
	defer v.Dispose()
	l := e.layout()
	panel := l.inspector.Inset(8)
	e.cursor = image.Pt(panel.Max.X-ui.IconOnlyButtonSize*3/2-ui.ButtonMargin, panel.Min.Y+ui.PanelHeaderHeight+ui.PanelPadding+ui.IconOnlyButtonSize/2)
	var opened []int
	v.OnOpenPalette(func(slot, ink int) { opened = append(opened, slot, ink) })
	e.selectedColor = 9
	e.assignPreview(e.activeSet().ID, 1, "library-preview")
	e.colors.bank = true
	e.inspect(nil, l, true, false)
	e.colors.bank = false
	e.inspect(nil, l, true, false)
	if !reflect.DeepEqual(opened, []int{1, 9, 0, 9}) {
		t.Fatal(opened)
	}
}

func TestPublishReferencesFollowGallerySelection(t *testing.T) {
	for _, size := range []image.Point{{848, 520}, {1160, 720}} {
		lib := assetlibrary.Library{Dir: t.TempDir()}
		for name, colors := range map[string][16]byte{"Autumn": {3: 3}, "Winter": {3: 48}} {
			if err := lib.PublishPalette(name, colors); err != nil {
				t.Fatal(err)
			}
		}
		project := tile.NewProject()
		if err := project.CreateSet("Second"); err != nil {
			t.Fatal(err)
		}
		project.Palette[3] = 7
		other := [16]byte{3: 12}
		v, err := NewEmbedded(project, nil, lib.Dir, nil)
		if err != nil {
			t.Fatal(err)
		}
		defer v.Dispose()
		v.SetAlternatePalette(other)
		v.Layout(size.X, size.Y)
		v.RevealImportedSet(1)
		v.selectMode(tileModeLibrary)
		p := &v.setLibrary
		l := v.layout()
		r := l.inspector.Inset(10)
		click := func(pt image.Point) {
			t.Helper()
			v.Events = interaction.Input{Left: interaction.Button{Clicked: true, Down: true}}
			if err := v.UpdateAt(pt.X, pt.Y); err != nil {
				t.Fatal(err)
			}
			v.Events = interaction.Input{}
		}
		click(image.Pt(r.Max.X-10, r.Min.Y+10))
		area := l.canvas.Inset(10)
		cols, height := p.gallerySize(area.Dx())
		click(area.Min.Add(image.Pt((1%cols)*area.Dx()/cols+8, (1/cols)*height+8)))
		if !p.publish || p.local == v.activeSet().ID || p.name != "Second" {
			t.Fatal("expected a different set in Publish", size, p.name)
		}
		before := v.CaptureHistory()
		header := r.Min.Add(image.Pt(10, 34+24+10))
		click(header)
		if !p.referencesClosed {
			t.Fatal("references did not collapse")
		}
		click(header)
		controls := r.Min.Add(image.Pt(ui.PanelButtonGap, 34+24+ui.PanelHeaderHeight+ui.PanelPadding))
		choose := func(slot, row int) {
			t.Helper()
			click(controls.Add(image.Pt(slot*60+10, 12)))
			click(controls.Add(image.Pt(132, 12)))
			menu := v.colors.previews
			if !menu.open || menu.slot != slot || !menu.menu.Row(row).In(r) {
				t.Fatal("unreachable reference", size, menu.menu, row)
			}
			click(menu.menu.Row(row).Min.Add(image.Pt(5, 5)))
		}
		ids := v.colors.previews.ids
		want := [2]string{ids[1], ids[2]}
		apply := r.Max.Sub(image.Pt(10, 10))
		choose(0, 1)
		click(apply)
		if !p.review {
			t.Fatal("review did not open")
		}
		choose(1, 2)
		if p.review || p.preview.SetForSlot(0).PreviewPaletteIDs != want || v.activeSet().PreviewPaletteIDs != [2]string{} || !v.dirty {
			t.Fatal("stale review or wrong publication target", p.preview.SetForSlot(0), v.activeSet())
		}
		after := v.CaptureHistory()
		v.RestoreHistory(before)
		if p.preview.SetForSlot(0).PreviewPaletteIDs != [2]string{} {
			t.Fatal("undo left stale publication references")
		}
		v.RestoreHistory(after)
		if p.preview.SetForSlot(0).PreviewPaletteIDs != want {
			t.Fatal("redo did not restore references")
		}
		click(apply)
		click(apply)
		entries, err := lib.TileSets()
		if err != nil || len(entries) != 1 {
			t.Fatal("publish", entries, err)
		}
		saved, err := lib.LoadTileSet(entries[0])
		if err != nil || saved.SetForSlot(0).PreviewPaletteIDs != want {
			t.Fatal("published references", saved.SetForSlot(0), err)
		}
		if v.mapBank(0) != project.Palette || v.mapBank(1) != other || !reflect.DeepEqual(before.Project.Tiles, v.project.Tiles) {
			t.Fatal("publication changed game colors or pixels")
		}
		choose(0, 0)
		if p.preview.SetForSlot(0).PreviewPaletteIDs != [2]string{"", want[1]} {
			t.Fatal("clearing slot 0 changed slot 1")
		}
	}
}
