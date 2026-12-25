package editor

import (
	"bytes"
	"encoding/binary"
	"encoding/json"
	"fmt"
	"image"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/marciodojr/mastersystem-design/internal/emulator"
	"github.com/marciodojr/mastersystem-design/internal/frontend/interaction"
	"github.com/marciodojr/mastersystem-design/internal/frontend/ui"
	"github.com/marciodojr/mastersystem-design/internal/input"
	"github.com/marciodojr/mastersystem-design/internal/romkit/actor"
	"github.com/marciodojr/mastersystem-design/internal/romkit/tile"
	"github.com/marciodojr/mastersystem-design/internal/smsengine/gui/editor/actorview"
	mapeditor "github.com/marciodojr/mastersystem-design/internal/smsengine/gui/editor/maps"
	"github.com/marciodojr/mastersystem-design/internal/smsengine/gui/editor/shell"
)

// Exercise the references from a shared pattern through the saved actor library
// and the two instances of the same pickup, one under priority scenery.
func TestAnimatedPickupWorkflow(t *testing.T) {
	for _, size := range []image.Point{{848, 620}, {1160, 820}} {
		t.Run(size.String(), func(t *testing.T) {
			w := openGraphicsFixture(t, "gopickuproom")
			w.Layout(size.X, size.Y)
			w.selectTab(shell.SpritesTab)
			e := &w.actors
			send, click := navigationInput(t, w)
			key := func(k string) { send(image.Point{}, interaction.Input{Keys: []string{k}}) }
			w.spriteSource.Groups, e.Pattern = false, 1
			clickSpriteCommand(t, w, "create")
			face := e.SelectedSprite().ID
			clickSpriteCommand(t, w, "copy")
			edge := e.SelectedSprite().ID
			if edge == face {
				t.Fatal("copy did not create a pose")
			}
			e.Fit, e.Zoom, e.Pattern = false, 5, 190
			w.spriteEditor().SelectTool(false)
			center, _ := w.actorViewport(w.actorLayout().Canvas, e.Zoom)
			click(center.Add(image.Pt(4, 4)))
			if !slices.Equal(e.SelectedSprite().Parts, []actor.Part{{Tile: 190}}) {
				t.Fatal("replace copied face", e.SelectedSprite())
			}
			w.restore(false)
			if e.SelectedSprite().Parts[0].Tile != 1 {
				t.Fatal("undo replacement")
			}
			w.restore(true)

			click(ui.ToolButtonBounds(w.actorLayout().List, 1).Min)
			search := w.actorCards(w.actorLayout()).search.Min
			click(search)
			send(search, interaction.Input{Text: []rune("New sprite")})
			cards := w.actorCards(w.actorLayout())
			if len(cards.matches) != 2 {
				t.Fatal(cards.matches)
			}
			click(cards.card(0).Min)
			send(cards.card(1).Min, interaction.Input{Shift: true, Left: interaction.Button{Clicked: true, Down: true}})
			send(cards.card(1).Min, interaction.Input{})
			clickSpriteCommand(t, w, "create")
			turn := e.SelectedAnimation().ID
			click(w.actorLayout().Explorer.Header.Min)
			for i, hold := range []string{"3", "9"} {
				if i != 0 {
					key("ArrowRight")
				}
				clickAnimationControl(t, w, "duration")
				e.InputField.SelectAll(e.Input)
				send(image.Point{}, interaction.Input{Text: []rune(hold)})
				key("Enter")
			}
			want := []actor.Frame{{Sprite: face, Ticks: 3}, {Sprite: edge, Ticks: 9}}
			if !slices.Equal(e.SelectedAnimation().Frames, want) {
				t.Fatal("turn", e.SelectedAnimation())
			}

			w.selectTab(shell.EntitiesTab)
			l := w.actorLayout()
			click(actorListRow(l, 3).Min)
			click(ui.PanelButtonBounds(l.Right, actorview.GraphicTop, 0, 1, ui.DropdownTriggerHeight).Min)
			key("ArrowDown")
			key("Enter")
			if d := e.SelectedDefinition(); d.ID != "spinning-coin" || d.Animation != turn {
				t.Fatal("assignment", d, e.GraphicPicker)
			}
			w.selectTab(shell.MapTab)
			r := &w.Map.Room
			tree := image.Pt(22, 19)
			w.Map.EntityAction("entity_brush", "remove")
			w.Map.EntityPointer(tree)
			// Enter entity placement before the picker chooses a pickup brush.
			r.Tool = mapeditor.PlaceSpawn
			r.Entities.Filter = "pickup"
			r.Entities.Query = "spinning"
			ml := w.Map.Layout()
			w.Map.PickEntity(ml.EntityOption(0).Min, ml)
			w.Map.EntityPointer(tree)
			p, ok := r.Instance()
			if !ok || p.DefinitionID != "spinning-coin" || p.Row != 19 || p.Column != 22 {
				t.Fatal("tree pickup", p, r.Placements, w.Map.EntityChoices(), w.Logs.Latest.Text)
			}
			if err := w.save(); err != nil {
				t.Fatal(err)
			}
			if err := w.open(w.project.Root); err != nil {
				t.Fatal(err)
			}
			d, _ := e.Library.Entity("spinning-coin")
			a, ok := e.Library.Animation(d.Animation)
			if !ok || a.ID != turn || !a.Loop || !slices.Equal(a.Frames, want) || w.hasUnsavedChanges() {
				t.Fatal("reopened turn", a)
			}
			for tick, slot := range map[uint32]int{0: 1, 2: 1, 3: 190, 11: 190, 12: 1} {
				s, ok := e.Library.Graphic(d, tick)
				if !ok || !slices.Equal(s.Parts, []actor.Part{{Tile: slot}}) {
					t.Fatal("pose", tick, s)
				}
			}
			g := w.tiles.Snapshot()
			_, sprites := r.RasterScene(g, e.Library)
			if r.SceneSprites != 10 || r.PeakScanline != 5 {
				t.Fatal("initial demand", r.SceneSprites, r.PeakScanline)
			}
			visible := func(at image.Point) int {
				n := 0
				for y := range 8 {
					for x := range 8 {
						if sprites.RGBAAt(at.X*8+x, at.Y*8+y).A != 0 {
							n++
						}
					}
				}
				return n
			}
			// The open cell also contains five visible pixels from the adjacent gem.
			if masked, open := visible(tree), visible(image.Pt(13, 10)); masked != 4 || open != 37 {
				t.Fatal("unexpected visible pixels behind the tree and in the open", masked, open)
			}
			w.selectTab(shell.TilesTab)
			w.History.Begin(w.historyKind())
			state := w.tiles.CaptureHistory()
			state.Project.Tiles[1][0] ^= 1
			w.tiles.RestoreHistory(state)
			w.History.Finish(w.historyKind())
			_, edited := r.RasterScene(w.tiles.Snapshot(), e.Library)
			for _, pt := range []image.Point{{13, 10}, {22, 8}} {
				if edited.RGBAAt(pt.X*8, pt.Y*8) == sprites.RGBAAt(pt.X*8, pt.Y*8) {
					t.Fatal("stale shared tile", pt)
				}
			}
			w.restore(false)
			if w.hasUnsavedChanges() || w.tiles.Snapshot().Tiles[1] != g.Tiles[1] {
				t.Fatal("shared tile undo")
			}
			if err := w.build(true); err != nil {
				t.Fatal(err)
			}
			t.Cleanup(func() {
				if err := w.closePlayback(); err != nil {
					t.Error(err)
				}
			})
			records, err := os.ReadFile(filepath.Join(w.project.Root, "build", "assets", "actors.bin"))
			if err != nil {
				t.Fatal(err)
			}
			encoded, err := e.Library.Encode(g.Tiles)
			if err != nil || !bytes.Equal(records, encoded) || !bytes.Contains(w.playingROM, records) {
				t.Fatal("Build & Play changed actor records", err)
			}
			checkPickupTiming(t, w, a)
		})
	}
}

// Return one 8x8 cell in RGB order, matching the emulated frame.
func pickupCell(at image.Point, sample func(x, y int) [3]byte) [64][3]byte {
	var cell [64][3]byte
	for i := range cell {
		cell[i] = sample(at.X*8+i%8, at.Y*8+i/8)
	}
	return cell
}

func mapPickupCell(background, sprites *image.RGBA, at image.Point) [64][3]byte {
	return pickupCell(at, func(x, y int) [3]byte {
		c := sprites.RGBAAt(x, y)
		if c.A == 0 {
			c = background.RGBAAt(x, y)
		}
		return [3]byte{c.R, c.G, c.B}
	})
}

func romPickupCell(m *emulator.Machine, at image.Point) [64][3]byte {
	f := m.CompletedFrame()
	return pickupCell(at, func(x, y int) [3]byte {
		i := (y*int(f.Width) + x) * 3
		return [3]byte(f.Pixels[i : i+3])
	})
}

func runPickupFrames(t *testing.T, m *emulator.Machine, n uint64) {
	t.Helper()
	end := m.FrameNumber() + n
	for m.FrameNumber() < end {
		if _, err := m.Step(); err != nil {
			t.Fatal(err)
		}
	}
	m.DrainAudio()
}

func checkPickupTiming(t *testing.T, w *workspace, a actor.Animation) {
	t.Helper()
	m, err := emulator.NewROMMachine(emulator.DefaultConfig(), w.playingROM)
	if err != nil {
		t.Fatal(err)
	}
	// Render both poses with the same Map compositor. Map itself shows only tick zero.
	points := []image.Point{{13, 10}, {22, 19}}
	var poses [2][2][64][3]byte
	for i, f := range a.Frames {
		lib := w.actors.Library
		lib.Entities = slices.Clone(lib.Entities)
		lib.Entities[3].Animation = ""
		lib.Entities[3].Sprite = f.Sprite
		bg, sp := w.Map.Room.RasterScene(w.tiles.Snapshot(), lib)
		for j, p := range points {
			poses[i][j] = mapPickupCell(bg, sp, p)
		}
	}
	for i := range points {
		if poses[0][i] == poses[1][i] {
			t.Fatal("poses indistinguishable", points[i])
		}
	}
	runPickupFrames(t, m, 45)
	// Align on the first observed edge-to-face transition after startup.
	previous := -1
	var start uint64
	for range 50 {
		runPickupFrames(t, m, 1)
		var cells [2][64][3]byte
		for j, p := range points {
			cells[j] = romPickupCell(m, p)
		}
		i := slices.Index(poses[:], cells)
		if i < 0 {
			t.Fatalf("poses disagree with Map or each other at frame %d", m.FrameNumber())
		}
		if start == 0 && previous == 1 && i == 0 {
			start = m.FrameNumber()
		}
		if start != 0 && a.IndexAt(uint32(m.FrameNumber()-start)) != i {
			t.Fatalf("incorrect hold at frame %d from start %d", m.FrameNumber(), start)
		}
		previous = i
	}
	if start == 0 {
		t.Fatal("animation never wrapped")
	}
	t.Logf("first full turn after warmup starts on frame %d", start)
}

func TestPickupRoomSpriteCapacity(t *testing.T) {
	for _, tc := range []struct {
		demand, peak int
		visible      bool
	}{
		{8, 8, true}, {9, 9, false}, {63, 8, true}, {64, 8, true}, {65, 8, false},
	} {
		t.Run(fmt.Sprint(tc.demand), func(t *testing.T) {
			w := openGraphicsFixture(t, "gopickuproom")
			cfg, err := w.project.ReadConfig()
			if err != nil {
				t.Fatal(err)
			}
			// Only the player and the coin to its right. Spread large actors across
			// eight tile rows so total capacity is independent of line overflow.
			cfg.Placements = cfg.Placements[:2]
			cfg.Placements[1].Column, cfg.Placements[1].Row = 11, 11
			parts := make([]actor.Part, tc.demand-1)
			for i := range parts {
				parts[i] = actor.Part{Tile: 3, X: -(i % 8) * 8}
				if tc.demand > 9 {
					parts[i].Y = -(1 + i/8) * 8
				}
			}
			cfg.ActorLibrary.Sprites[0].Parts = parts
			if err := w.project.SaveConfig(cfg); err != nil {
				t.Fatal(err)
			}
			if err := w.open(w.project.Root); err != nil {
				t.Fatal(err)
			}
			r := &w.Map.Room
			bg, sp := r.RasterScene(w.tiles.Snapshot(), w.actors.Library)
			at := image.Pt(11, 11)
			visible := sp.RGBAAt(at.X*8+3, at.Y*8+3).A != 0
			if r.SceneSprites != tc.demand || r.PeakScanline != tc.peak || visible != tc.visible {
				t.Fatal("wrong Map estimate", r.SceneSprites, r.PeakScanline)
			}
			if err := w.build(false); err != nil {
				t.Fatal(err)
			}
			data, err := os.ReadFile(w.project.Output)
			if err != nil {
				t.Fatal(err)
			}
			m, err := emulator.NewROMMachine(emulator.DefaultConfig(), data)
			if err != nil {
				t.Fatal(err)
			}
			runPickupFrames(t, m, 100)
			if romPickupCell(m, at) != mapPickupCell(bg, sp, at) {
				t.Fatal("Map and game disagree on pickup visibility")
			}
			counter := image.Pt(30, 23)
			zero := romPickupCell(m, counter)
			m.SetState(input.Port1, input.ControllerState{Buttons: input.Buttons(input.ButtonRight)})
			runPickupFrames(t, m, 20)
			if romPickupCell(m, counter) == zero {
				t.Fatal("pickup not collected")
			}
		})
	}
}

func TestPickupRoomRejectsMissingSpritePattern(t *testing.T) {
	w := openGraphicsFixture(t, "gopickuproom")
	if err := w.build(true); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if err := w.closePlayback(); err != nil {
			t.Error(err)
		}
	})
	before := bytes.Clone(w.playingROM)
	cfg, err := w.project.ReadConfig()
	if err != nil {
		t.Fatal(err)
	}
	g, _, err := cfg.Graphics()
	if err != nil {
		t.Fatal(err)
	}
	if err := g.AddTiles(1, make([]tile.Tile, 257-len(g.Tiles))); err != nil {
		t.Fatal(err)
	}
	s := &cfg.ActorLibrary.Sprites[1]
	s.OriginX, s.OriginY = 5, -3
	s.Parts[0] = actor.Part{Tile: 256, X: 3, Y: 1}
	// Emulate an external project edit, bypassing the editor's stamp guard.
	write := func(pattern tile.Tile) {
		t.Helper()
		g.Tiles[256] = pattern
		if err := cfg.SetGraphics(g); err != nil {
			t.Fatal(err)
		}
		data, err := json.Marshal(cfg)
		if err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(w.project.Manifest, data, 0644); err != nil {
			t.Fatal(err)
		}
	}
	write(tile.Tile{1, 2, 3, 4, 5})
	if err := w.build(true); err == nil || !strings.Contains(err.Error(), "outside sprite slots") {
		t.Fatal("expected sprite bank rejection", err)
	}
	previous, err := os.ReadFile(w.project.Output)
	if err != nil || !bytes.Equal(previous, before) || !bytes.Equal(before, w.playingROM) {
		t.Fatal("failed build replaced previous game", err)
	}
	write(g.Tiles[1])
	if err := w.build(true); err != nil {
		t.Fatal(err)
	}
	records, err := os.ReadFile(filepath.Join(w.project.Root, "build", "assets", "actors.bin"))
	if err != nil {
		t.Fatal(err)
	}
	directory := 3 + 8*int(records[0])
	offset := int(binary.LittleEndian.Uint16(records[directory+2:]))
	if !bytes.Equal(records[offset:offset+4], []byte{1, 0xfe, 4, 1}) || !bytes.Contains(w.playingROM, records) {
		t.Fatal("expected signed offsets (-2,4) and pattern 1")
	}
}
