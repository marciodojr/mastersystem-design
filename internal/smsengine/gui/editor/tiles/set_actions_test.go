package tiles

import (
	"image"
	"reflect"
	"strings"
	"testing"

	"github.com/marciodojr/mastersystem-design/internal/frontend/interaction"
	"github.com/marciodojr/mastersystem-design/internal/romkit/tile"
)

func TestDockSetActions(t *testing.T) {
	for _, size := range []image.Point{{848, 620}, {1160, 820}} {
		t.Run(size.String(), func(t *testing.T) {
			v := navigationView(t, size.X, size.Y, 3)
			v.chooseSet(2)
			imports := 0
			v.OnImportArtwork(func() { imports++ }, nil)
			before := v.CaptureHistory()
			input := func(pt image.Point, in interaction.Input) {
				t.Helper()
				v.Events = in
				if err := v.UpdateAt(pt.X, pt.Y); err != nil {
					t.Fatal(err)
				}
			}
			click := func(pt image.Point) {
				t.Helper()
				input(pt, interaction.Input{Left: interaction.Button{Clicked: true, Down: true}})
				for range 3 {
					input(pt, interaction.Input{Left: interaction.Button{Down: true}})
				}
				input(pt, interaction.Input{})
			}
			unchanged := func() {
				t.Helper()
				if v.ActiveSheet() != 2 || v.EditRevision() != 0 || v.HasUnsavedChanges() || !reflect.DeepEqual(before.Project, v.CaptureHistory().Project) {
					t.Fatal("unexpected project change")
				}
			}
			cases := []struct {
				id     string
				opened func() bool
			}{
				{"artwork", func() bool { return imports == 1 }},
				{"new_sheet", func() bool {
					return v.activeSet().Name == "Tile set 01" && v.EditRevision() == 1 && len(v.project.Catalog.Sets) == 4
				}},
				{"resize_sheet", func() bool { return v.arrangement != nil && v.arrangement.Set == 2 }},
				{"rename", func() bool { return v.setName != nil && v.setName.id == 2 }},
				{"duplicate", func() bool { return v.setName != nil && v.setName.copyFrom == 2 }},
				{"remove", func() bool {
					return v.confirmDialog.Open && v.removal != nil && strings.Contains(v.confirmDialog.Message, "Stone 2")
				}},
			}
			if len(setsOps) != len(cases) {
				t.Fatal("update the dock action cases")
			}
			// Run the committing action last so every draft starts on the same sheet.
			for _, i := range []int{0, 2, 3, 4, 5, 1} {
				tc := cases[i]
				r := v.layout().setButton(i)
				if i > 0 {
					click(image.Pt(r.Min.X-2, r.Min.Y+10))
					unchanged()
					if imports != 1 || v.HasTextFocus() {
						t.Fatalf("gap before %s activated an action", tc.id)
					}
				}
				pt := r.Min.Add(r.Size().Div(2))
				click(pt)
				if setsOps[i].id != tc.id || !tc.opened() {
					t.Fatalf("button %d did not open %s exactly once", i, tc.id)
				}
				if tc.id == "new_sheet" {
					click(pt)
					if v.activeSet().Name != "Tile set 02" || v.EditRevision() != 2 {
						t.Fatal("second click did not create exactly one set")
					}
					continue
				}
				if tc.id != "artwork" {
					input(pt, interaction.Input{Keys: []string{"Escape"}})
					if v.HasTextFocus() {
						t.Fatalf("%s kept input after Escape", tc.id)
					}
				}
				unchanged()
			}
		})
	}
}

func TestRemovalDescribesSheet(t *testing.T) {
	for _, tc := range []struct {
		name   string
		cols   int
		mapped bool
	}{
		{"mapped", 1, true}, {"stored", 0, false}, {"mixed", 3, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			p := tile.NewProject()
			if err := p.EnsureSheets(); err != nil {
				t.Fatal(err)
			}
			id, err := p.NewSheet()
			if err != nil {
				t.Fatal(err)
			}
			dimensions := "32 × 24 tiles"
			if tc.mapped {
				id = 1
				dimensions = "1 × 1 tiles"
				if tc.cols > 1 {
					if _, err := p.SizeSheet(id, "", tc.cols, 2, 0); err != nil {
						t.Fatal(err)
					}
					dimensions = "3 × 2 tiles"
				}
			}
			v, err := NewEmbedded(p, nil, t.TempDir(), nil)
			if err != nil {
				t.Fatal(err)
			}
			defer v.Dispose()
			v.chooseSet(id)
			name := v.activeSet().Name
			v.confirmRemoval()
			for _, s := range []string{v.confirmDialog.Message, v.status} {
				if !strings.Contains(s, name) || !strings.Contains(s, dimensions) {
					t.Errorf("unexpected removal text %q", s)
				}
			}
			if strings.Contains(v.confirmDialog.Message, "Numeric ROM") != tc.mapped {
				t.Fatal("incorrect ROM warning", v.confirmDialog.Message)
			}
			if !tc.mapped {
				v.confirmRemovalAccepted()
				if v.failed || !strings.Contains(v.status, name) || !strings.Contains(v.status, dimensions) {
					t.Fatal(v.status)
				}
			}
		})
	}
}

func TestImportArtworkHintFollowsDraft(t *testing.T) {
	v := navigationView(t, 848, 620, 2)
	hidden := false
	v.OnImportArtwork(func() { hidden = false }, func() bool { return hidden })
	for _, label := range []string{ImportHint("tool"), setsOps[setsOps.index("artwork")].label} {
		if got := v.importArtworkHint(label); got != label {
			t.Fatal("unexpected fresh import hint", got)
		}
		hidden = true
		if got := v.importArtworkHint(label); got != "Resume artwork import" {
			t.Fatal("hidden draft hint", got)
		}
		v.openImport()
		if got := v.importArtworkHint(label); got != label {
			t.Fatal("stale resume hint", got)
		}
	}
}
