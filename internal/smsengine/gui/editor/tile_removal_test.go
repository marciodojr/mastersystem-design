package editor

import (
	"bytes"
	"image"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"github.com/marciodojr/mastersystem-design/internal/frontend/interaction"
	"github.com/marciodojr/mastersystem-design/internal/romkit/actor"
	"github.com/marciodojr/mastersystem-design/internal/romkit/projectassets"
	"github.com/marciodojr/mastersystem-design/internal/romkit/tile"
	"github.com/marciodojr/mastersystem-design/internal/romkit/tilemap"
	"github.com/marciodojr/mastersystem-design/internal/smsengine/gui/editor/shell"
	"github.com/marciodojr/mastersystem-design/internal/smsengine/history"
)

func TestRemapRemovedTilesChecksAllReferencesBeforeApplying(t *testing.T) {
	w := &workspace{}
	w.bindEditors()
	w.Map.Room.Layers = tilemap.NewLayers()
	w.Map.Room.Visual[0][0].Tile = 3
	w.Map.Room.Scenery[0][1] = &tilemap.Cell{Tile: 1}
	w.actors.Library.Sprites = []actor.Sprite{{Name: "Coin", Parts: []actor.Part{{Tile: 1}}}}
	plan := func(slot int) projectassets.Removal {
		t.Helper()
		r, err := projectassets.PlanRemoval(tile.Project{Tiles: make([]tile.Tile, 4)}, []int{slot})
		if err != nil {
			t.Fatal(err)
		}
		return r
	}
	remap := plan(1)
	if err := w.remapRemovedTiles(plan(0)); err == nil || !strings.Contains(err.Error(), "Map base") {
		t.Fatalf("missing base map reference error: %v", err)
	}
	if err := w.remapRemovedTiles(remap); err == nil || !strings.Contains(err.Error(), "Map scenery") {
		t.Fatalf("missing scenery reference error: %v", err)
	}
	w.Map.Room.Scenery[0][1].Tile = 2
	if err := w.remapRemovedTiles(remap); err == nil || !strings.Contains(err.Error(), "Coin") {
		t.Fatalf("missing sprite reference error: %v", err)
	}
	if w.Map.Room.Visual[0][0].Tile != 3 || w.Map.Room.Scenery[0][1].Tile != 2 || w.Map.Room.Dirty || w.actors.Dirty {
		t.Fatal("rejected removal partially edited the workspace")
	}
	w.actors.Library.Sprites[0].Parts[0].Tile = 3
	w.Map.Room.RecordEdit()
	if err := w.remapRemovedTiles(remap); err != nil {
		t.Fatal(err)
	}
	if w.Map.Room.Visual[0][0].Tile != 2 || w.Map.Room.Scenery[0][1].Tile != 1 ||
		w.actors.Library.Sprites[0].Parts[0].Tile != 2 || !w.Map.Room.Dirty || !w.actors.Dirty || w.Map.Room.History.Len(false) != 0 {
		t.Fatal("removal did not preserve surviving artwork or clear outdated history")
	}
}

func openGraphicsFixture(t *testing.T, example string) *workspace {
	t.Helper()
	root := t.TempDir()
	if err := os.CopyFS(root, os.DirFS(filepath.Join("../../../../romkit/examples", example))); err != nil {
		t.Fatal(err)
	}
	w, err := newWorkspace()
	if err != nil {
		t.Fatal(err)
	}
	if err := w.open(root); err != nil {
		t.Fatal(err)
	}
	// Graphics tests start on the tile canvas regardless of the first project tab.
	w.selectTab(shell.TilesTab)
	t.Cleanup(func() { w.tiles.Dispose() })
	return w
}

func TestSaveRetainsExampleGraphicsExports(t *testing.T) {
	for _, example := range []string{"goassetpilot", "goassets", "golibraryroom", "gopickup", "gopickuproom", "gotiles", "grimoires", "mode4"} {
		t.Run(example, func(t *testing.T) {
			w := openGraphicsFixture(t, example)
			cfg, err := w.project.ReadConfig()
			if err != nil {
				t.Fatal(err)
			}
			export := func() map[string][]byte {
				t.Helper()
				if _, err := w.project.Build(); err != nil {
					t.Fatal(err)
				}
				out := map[string][]byte{}
				for _, a := range cfg.Assets {
					switch a.Type {
					case "tiles", "palette", "palette1", "tilemap":
						data, err := os.ReadFile(filepath.Join(w.project.Root, a.Path))
						if err != nil {
							t.Fatal(err)
						}
						out[a.Name] = data
					}
				}
				return out
			}
			before := export()
			if err := w.save(); err != nil {
				t.Fatal(err)
			}
			if len(before) == 0 || !reflect.DeepEqual(before, export()) {
				t.Fatal("saving changed exported artwork")
			}
			if err := w.open(w.project.Root); err != nil {
				t.Fatal(err)
			}
			if err := w.save(); err != nil {
				t.Fatal(err)
			}
			if !reflect.DeepEqual(before, export()) {
				t.Fatal("reopening changed exported artwork")
			}
		})
	}
}

// Slot 2 has no room or actor references, but it now appears in the
// example sheet. Release it there before testing slot compaction.
func pickupRoomWithUnusedSlot(t *testing.T) *workspace {
	t.Helper()
	w := openGraphicsFixture(t, "gopickuproom")
	state := w.tiles.CaptureHistory()
	p := state.Project
	if _, err := projectassets.PlanRemoval(p, []int{2}); err == nil || !strings.Contains(err.Error(), "sheet") {
		t.Fatalf("expected sheet to protect the pattern, got %v", err)
	}
	for _, sheet := range p.Catalog.Sheets {
		for i, c := range sheet.Cells {
			if c.TileID == p.Catalog.Slots[2].ID {
				sheet.Cells[i].TileID = p.Catalog.Slots[0].ID
			}
		}
	}
	w.tiles.RestoreHistory(state)
	if err := w.save(); err != nil {
		t.Fatal(err)
	}
	return w
}

func TestPickupRoomRemovalSaveAndReopen(t *testing.T) {
	w := pickupRoomWithUnusedSlot(t)
	root := w.project.Root
	// Slot 2 is unused. The next slot is the player marker.
	state := w.tiles.CaptureHistory()
	player := state.Project.Catalog.Slots[3]
	plan, err := projectassets.PlanRemoval(state.Project, []int{2})
	if err != nil {
		t.Fatal(err)
	}
	if err := w.remapRemovedTiles(plan); err != nil {
		t.Fatal(err)
	}
	state.Project = plan.Project
	w.tiles.RestoreHistory(state)
	wantRoom, wantActors := w.Map.Room.Snapshot().Layers, history.CloneActors(w.actors.Library)

	// Block temporary file creation without relying on permission bits.
	manifest, err := os.ReadFile(w.project.Manifest)
	if err != nil {
		t.Fatal(err)
	}
	w.project.Root = w.project.Manifest
	err = w.save()
	w.project.Root = root
	after, readErr := os.ReadFile(w.project.Manifest)
	if err == nil || readErr != nil || !bytes.Equal(manifest, after) || !w.tiles.HasUnsavedChanges() || !w.Map.Room.Dirty || !w.actors.Dirty {
		t.Fatal("failed save replaced the manifest or cleared pending changes")
	}
	if err := w.save(); err != nil {
		t.Fatal(err)
	}
	if err := w.open(root); err != nil {
		t.Fatal(err)
	}
	saved := w.tiles.Snapshot()
	if !reflect.DeepEqual(plan.Project, saved) || saved.Catalog.Slots[2] != player || w.actors.Library.Sprites[0].Parts[0].Tile != 2 ||
		!reflect.DeepEqual(w.actors.Library, wantActors) || !reflect.DeepEqual(w.Map.Room.Layers, wantRoom) {
		t.Fatal("save and reopen lost remapped artwork or sprite parts")
	}
}

func TestNamedPaletteSaveAndReopen(t *testing.T) {
	for _, shared := range []bool{true, false} {
		w := openGraphicsFixture(t, "gotiles")
		cfg, err := w.project.ReadConfig()
		if err != nil {
			t.Fatal(err)
		}
		primary := cfg.Palettes.Assets[0].Colors
		p := projectassets.Palettes{Assets: []projectassets.Palette{{ID: 9, Name: "Leaves", Colors: primary}, {ID: 4, Name: "Spare", Colors: primary}}, Slots: []projectassets.PaletteID{9, 4}}
		if shared {
			p.Slots[1] = 9
		}
		cfg.Palettes = &p
		cfg.Tiles.Catalog.Sets[0].PaletteIDs = [2]tile.PaletteID(p.Slots)
		if err := w.project.SaveConfig(cfg); err != nil {
			t.Fatal(err)
		}
		if err := w.open(w.project.Root); err != nil {
			t.Fatal(err)
		}
		state := w.tiles.CaptureHistory()
		state.Project.Palette[2] ^= 1
		w.tiles.RestoreHistory(state)
		if err := w.save(); err != nil {
			t.Fatal(err)
		}
		if err := w.open(w.project.Root); err != nil {
			t.Fatal(err)
		}
		saved, err := w.project.ReadConfig()
		if err != nil {
			t.Fatal(err)
		}
		p.Assets[0].Colors[2] ^= 1
		if !reflect.DeepEqual(saved.Palettes, &p) || w.tiles.CaptureHistory().Project.Palette != p.Assets[0].Colors || (w.Map.Room.AlternatePalette == nil) != shared {
			t.Fatalf("wrong palette state after reopen: %+v", saved.Palettes)
		}
		before, err := os.ReadFile(w.project.Manifest)
		if err != nil {
			t.Fatal(err)
		}
		saved.Palettes.Slots[1] = 42
		if err := w.project.SaveConfig(saved); err == nil {
			t.Fatal("accepted missing palette")
		}
		after, err := os.ReadFile(w.project.Manifest)
		if err != nil || !bytes.Equal(before, after) {
			t.Fatal("failed save changed manifest")
		}
	}
}

func TestRemoveTileSetHistory(t *testing.T) {
	for _, kind := range []string{"stored", "mapped"} {
		for _, size := range []image.Point{{848, 620}, {1160, 820}} {
			t.Run(kind+size.String(), func(t *testing.T) {
				w := openGraphicsFixture(t, "gotiles")
				w.Layout(size.X, size.Y)
				state := w.tiles.CaptureHistory()
				p := &state.Project
				source := w.tiles.ActiveSheet()
				var id tile.SetID
				if kind == "mapped" {
					if err := p.CreateSet("Second"); err != nil {
						t.Fatal(err)
					}
					if err := p.EnsureSheets(); err != nil {
						t.Fatal(err)
					}
					id = p.Catalog.Sets[1].ID
				}
				id, err := p.SizeSheet(id, "Second", 3, 2, 0)
				if err != nil {
					t.Fatal(err)
				}
				p.Catalog.Sheets[1].Groups = []tile.SheetGroup{{ID: 3, Name: "Idle", X: 2, Y: 1, Width: 1, Height: 1}}
				w.palettes.Catalog.BindSets(p)
				commit, err := w.tiles.PrepareRestore(state)
				if err != nil {
					t.Fatal(err)
				}
				commit(true)
				w.Map.Room.Layers = tilemap.NewLayers()
				before := w.tiles.CaptureHistory()
				rev := w.tiles.EditRevision()
				remove := func() { importClick(t, w, image.Pt(size.X-28, size.Y-126)) }
				key := func(k string) {
					t.Helper()
					if err := w.dispatch(interaction.Input{Keys: []string{k}}); err != nil {
						t.Fatal(err)
					}
					if err := w.dispatch(interaction.Input{}); err != nil {
						t.Fatal(err)
					}
				}
				remove()
				key("Enter")
				reason := "Keep at least one allocated tile. Stored artwork doesn’t count."
				if kind == "mapped" {
					reason = "Map base"
				}
				if !strings.Contains(w.Logs.Latest.Text, reason) || w.tiles.ActiveSheet() != source || w.hasUnsavedChanges() || w.canRestore(false) || w.tiles.EditRevision() != rev || !reflect.DeepEqual(before, w.tiles.CaptureHistory()) {
					t.Fatal("unexpected rejection", w.Logs.Latest.Text)
				}

				w.tiles.RevealImportedSet(id)
				key("Delete")
				if w.tiles.HasTextFocus() || w.tiles.EditRevision() != rev {
					t.Fatal("Delete should not remove the set")
				}
				remove()
				remove()
				key("Escape")
				if w.tiles.ActiveSheet() != id || w.canRestore(false) || w.hasUnsavedChanges() {
					t.Fatal("cancellation changed selection or history")
				}
				remove()
				key("Enter")
				key("Enter")
				after := w.tiles.CaptureHistory()
				if len(after.Project.Catalog.Sets) != 1 || w.tiles.EditRevision() != rev+1 || w.tiles.ActiveSheet() != source {
					t.Fatal("wrong removal")
				}
				w.restore(false)
				if w.tiles.ActiveSheet() != id || !reflect.DeepEqual(before.Project, w.tiles.CaptureHistory().Project) {
					t.Fatal("undo did not restore the removed drawing")
				}
				remove()
				key("Escape")
				if !w.canRestore(true) {
					t.Fatal("cancellation lost redo")
				}
				w.restore(true)
				if w.tiles.ActiveSheet() != source || !reflect.DeepEqual(after.Project, w.tiles.CaptureHistory().Project) {
					t.Fatal("redo did not return to survivor")
				}
				w.restore(false)
				pixel := image.Pt(315, 317)
				if size.X == 1160 {
					pixel = image.Pt(428, 416)
				}
				importClick(t, w, pixel)
				painted := w.tiles.CaptureHistory()
				for _, set := range []tile.SetID{source, id} {
					a, err := before.Project.SheetPixels(set)
					if err != nil {
						t.Fatal(err)
					}
					b, err := painted.Project.SheetPixels(set)
					if err != nil {
						t.Fatal(err)
					}
					if reflect.DeepEqual(a, b) != (set == source) {
						t.Fatalf("unexpected paint target for set %d", set)
					}
				}
				if w.canRestore(true) {
					t.Fatal("painting should replace the removal branch")
				}
			})
		}
	}
}

func TestRemoveFirstSetRestoresReferences(t *testing.T) {
	for _, size := range []image.Point{{1160, 820}, {848, 620}} {
		t.Run(size.String(), func(t *testing.T) {
			w := openGraphicsFixture(t, "gotiles")
			w.Layout(size.X, size.Y)
			state := w.tiles.CaptureHistory()
			p := &state.Project
			if err := p.CreateSet("Keep"); err != nil {
				t.Fatal(err)
			}
			if err := p.EnsureSheets(); err != nil {
				t.Fatal(err)
			}
			w.palettes.Catalog.BindSets(p)
			commit, err := w.tiles.PrepareRestore(state)
			if err != nil {
				t.Fatal(err)
			}
			commit(true)

			// All three consumers use the surviving set, which moves from slot 1 to 0.
			w.Map.Room.Layers = tilemap.NewLayers()
			for _, row := range w.Map.Room.Visual {
				for i := range row {
					row[i].Tile = 1
				}
			}
			w.Map.Room.Scenery[0][1] = &tilemap.Cell{Tile: 1}
			w.actors.Library.Sprites = []actor.Sprite{{Name: "Coin", Parts: []actor.Part{{Tile: 1}}}}
			before := w.tiles.CaptureHistory()
			survivor := before.Project.Catalog.Slots[1]
			rev := w.tiles.EditRevision()
			check := func(step string, slot int) {
				t.Helper()
				slots := w.tiles.CaptureHistory().Project.Catalog.Slots
				if len(slots) != slot+1 || slots[slot] != survivor {
					t.Fatalf("%s lost the surviving tile: %v", step, slots)
				}
				for _, row := range w.Map.Room.Visual {
					for _, cell := range row {
						if cell.Tile != slot {
							t.Fatalf("%s left base at slot %d, want %d", step, cell.Tile, slot)
						}
					}
				}
				scenery := w.Map.Room.Scenery[0][1]
				if scenery == nil || scenery.Tile != slot || w.actors.Library.Sprites[0].Parts[0].Tile != slot {
					t.Fatalf("%s did not restore scenery and sprite references to slot %d", step, slot)
				}
			}
			importClick(t, w, image.Pt(size.X-28, size.Y-126))
			check("prompt", 1)
			for range 2 {
				if err := w.dispatch(interaction.Input{Keys: []string{"Enter"}}); err != nil {
					t.Fatal(err)
				}
				if err := w.dispatch(interaction.Input{}); err != nil {
					t.Fatal(err)
				}
			}
			check("confirmation", 0)
			if w.tiles.EditRevision() != rev+1 {
				t.Fatal("expected one removal revision")
			}
			w.restore(false)
			check("undo", 1)
			if !reflect.DeepEqual(before.Project, w.tiles.CaptureHistory().Project) {
				t.Fatal("undo did not restore the original sets")
			}
			w.restore(true)
			check("redo", 0)
		})
	}
}

func TestRemoveCancelDoubleClickKeepsSheet(t *testing.T) {
	for _, size := range []image.Point{{848, 620}, {1160, 820}} {
		t.Run(size.String(), func(t *testing.T) {
			w := openGraphicsFixture(t, "gotiles")
			w.Layout(size.X, size.Y)
			state := w.tiles.CaptureHistory()
			id, err := state.Project.SizeSheet(0, "Second", 3, 2, 0)
			if err != nil {
				t.Fatal(err)
			}
			w.palettes.Catalog.BindSets(&state.Project)
			commit, err := w.tiles.PrepareRestore(state)
			if err != nil {
				t.Fatal(err)
			}
			commit(true)
			w.tiles.RevealImportedSet(id)
			before := w.tiles.CaptureHistory()
			rev := w.tiles.EditRevision()
			remove := image.Pt(size.X-28, size.Y-126)
			cancel := image.Pt(size.X/2-130, size.Y/2+80)
			importClick(t, w, remove)
			if !w.tiles.HasTextFocus() {
				t.Fatal("expected a removal prompt")
			}
			importClick(t, w, cancel)
			// The second press lands over empty canvas where Pencil can grow the sheet.
			send := func(pt image.Point, button interaction.Button) {
				t.Helper()
				if err := w.dispatch(interaction.Input{Cursor: pt, Left: button}); err != nil {
					t.Fatal(err)
				}
			}
			send(cancel, interaction.Button{Clicked: true, Down: true})
			moved := cancel.Add(image.Pt(12, 0))
			send(moved, interaction.Button{Down: true})
			send(moved, interaction.Button{})
			if w.tiles.HasTextFocus() || w.tiles.ActiveSheet() != id || w.hasUnsavedChanges() || w.canRestore(false) || w.tiles.EditRevision() != rev || !reflect.DeepEqual(before, w.tiles.CaptureHistory()) {
				t.Fatal("double-clicking Cancel changed the drawing, selection or history")
			}
			pixel := image.Pt(315, 317)
			if size.X == 1160 {
				pixel = image.Pt(428, 416)
			}
			importClick(t, w, pixel)
			if w.tiles.EditRevision() != rev+1 || !w.canRestore(false) || !w.hasUnsavedChanges() {
				t.Fatal("the next deliberate stroke was lost")
			}
			w.restore(false)
			if !reflect.DeepEqual(before.Project, w.tiles.CaptureHistory().Project) || w.canRestore(false) {
				t.Fatal("expected only the deliberate stroke in history")
			}
		})
	}
}
