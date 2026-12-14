package editor

import (
	"bytes"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"github.com/marciodojr/mastersystem-design/internal/romkit/actor"
	"github.com/marciodojr/mastersystem-design/internal/romkit/projectassets"
	"github.com/marciodojr/mastersystem-design/internal/romkit/tile"
	"github.com/marciodojr/mastersystem-design/internal/romkit/tilemap"
)

func TestRemapRemovedTilesChecksAllReferencesBeforeApplying(t *testing.T) {
	w := &workspace{}
	w.room.Layers = tilemap.NewLayers()
	w.room.Visual[0][0].Tile = 3
	w.room.Scenery[0][1] = &tilemap.Cell{Tile: 1}
	w.actors.library.Sprites = []actor.Sprite{{Name: "Coin", Parts: []actor.Part{{Tile: 1}}}}
	plan := func(slot int) projectassets.Removal {
		t.Helper()
		r, err := projectassets.PlanRemoval(tile.Project{Tiles: make([]tile.Tile, 4)}, []int{slot}, nil)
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
	w.room.Scenery[0][1].Tile = 2
	if err := w.remapRemovedTiles(remap); err == nil || !strings.Contains(err.Error(), "Coin") {
		t.Fatalf("missing sprite reference error: %v", err)
	}
	if w.room.Visual[0][0].Tile != 3 || w.room.Scenery[0][1].Tile != 2 || w.room.dirty || w.actors.dirty {
		t.Fatal("rejected removal partially edited the workspace")
	}
	w.actors.library.Sprites[0].Parts[0].Tile = 3
	w.room.recordEdit()
	if err := w.remapRemovedTiles(remap); err != nil {
		t.Fatal(err)
	}
	if w.room.Visual[0][0].Tile != 2 || w.room.Scenery[0][1].Tile != 1 ||
		w.actors.library.Sprites[0].Parts[0].Tile != 2 || !w.room.dirty || !w.actors.dirty || w.room.history.Len(false) != 0 {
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
	t.Cleanup(func() { w.tiles.Dispose() })
	return w
}

func TestSaveRetainsExampleGraphicsExports(t *testing.T) {
	for _, example := range []string{"goassetpilot", "goassets", "golibraryroom", "gopickup", "gopickuproom", "gotiles", "mode4"} {
		t.Run(example, func(t *testing.T) {
			w := openGraphicsFixture(t, example)
			cfg, err := w.project.readConfig()
			if err != nil {
				t.Fatal(err)
			}
			export := func() map[string][]byte {
				t.Helper()
				if _, err := w.project.build(); err != nil {
					t.Fatal(err)
				}
				out := map[string][]byte{}
				for _, a := range cfg.Assets {
					switch a.Type {
					case "tiles", "palette", "palette1", "tilemap":
						data, err := os.ReadFile(filepath.Join(w.project.root, a.Path))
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
			if err := w.open(w.project.root); err != nil {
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

func TestPickupRoomRemovalSaveAndReopen(t *testing.T) {
	w := openGraphicsFixture(t, "gopickuproom")
	root := w.project.root
	// Slot 2 is unused. The next slot is the player marker.
	state := w.tiles.CaptureHistory()
	player := state.Project.Catalog.Slots[3]
	plan, err := projectassets.PlanRemoval(state.Project, []int{2}, nil)
	if err != nil {
		t.Fatal(err)
	}
	if err := w.remapRemovedTiles(plan); err != nil {
		t.Fatal(err)
	}
	state.Project = plan.Project
	w.tiles.RestoreHistory(state)
	wantRoom, wantActors := w.room.snapshot().layers, cloneActors(w.actors.library)

	// Block temporary file creation without relying on permission bits.
	manifest, err := os.ReadFile(w.project.manifest)
	if err != nil {
		t.Fatal(err)
	}
	w.project.root = w.project.manifest
	err = w.save()
	w.project.root = root
	after, readErr := os.ReadFile(w.project.manifest)
	if err == nil || readErr != nil || !bytes.Equal(manifest, after) || !w.tiles.HasUnsavedChanges() || !w.room.dirty || !w.actors.dirty {
		t.Fatal("failed save replaced the manifest or cleared pending changes")
	}
	if err := w.save(); err != nil {
		t.Fatal(err)
	}
	if err := w.open(root); err != nil {
		t.Fatal(err)
	}
	saved, _ := w.tiles.Snapshot()
	if !reflect.DeepEqual(plan.Project, saved) || saved.Catalog.Slots[2] != player || w.actors.library.Sprites[0].Parts[0].Tile != 2 ||
		!reflect.DeepEqual(w.actors.library, wantActors) || !reflect.DeepEqual(w.room.Layers, wantRoom) {
		t.Fatal("save and reopen lost remapped artwork or sprite parts")
	}
}

func TestNamedPaletteSaveAndReopen(t *testing.T) {
	for _, shared := range []bool{true, false} {
		w := openGraphicsFixture(t, "gotiles")
		cfg, err := w.project.readConfig()
		if err != nil {
			t.Fatal(err)
		}
		primary := cfg.Palettes.Assets[0].Colors
		p := projectassets.Palettes{Assets: []projectassets.Palette{{ID: 9, Name: "Leaves", Colors: primary}, {ID: 4, Name: "Spare", Colors: primary}}, Slots: []projectassets.PaletteID{9, 4}}
		if shared {
			p.Slots[1] = 9
		}
		cfg.Palettes = &p
		if err := w.project.saveConfig(cfg); err != nil {
			t.Fatal(err)
		}
		if err := w.open(w.project.root); err != nil {
			t.Fatal(err)
		}
		state := w.tiles.CaptureHistory()
		state.Project.Palette[2] ^= 1
		w.tiles.RestoreHistory(state)
		if err := w.save(); err != nil {
			t.Fatal(err)
		}
		if err := w.open(w.project.root); err != nil {
			t.Fatal(err)
		}
		saved, err := w.project.readConfig()
		if err != nil {
			t.Fatal(err)
		}
		p.Assets[0].Colors[2] ^= 1
		if !reflect.DeepEqual(saved.Palettes, &p) || w.tiles.CaptureHistory().Project.Palette != p.Assets[0].Colors || (w.room.alternatePalette == nil) != shared {
			t.Fatalf("wrong palette state after reopen: %+v", saved.Palettes)
		}
		before, err := os.ReadFile(w.project.manifest)
		if err != nil {
			t.Fatal(err)
		}
		saved.Palettes.Slots[1] = 42
		if err := w.project.saveConfig(saved); err == nil {
			t.Fatal("accepted missing palette")
		}
		after, err := os.ReadFile(w.project.manifest)
		if err != nil || !bytes.Equal(before, after) {
			t.Fatal("failed save changed manifest")
		}
	}
}
