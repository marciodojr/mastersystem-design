// Package redsuns builds standalone course projects using the supplied lesson data.
package redsuns

import (
	"bytes"
	"embed"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"slices"

	"github.com/marciodojr/mastersystem-design/internal/romkit/rombuild"
	"github.com/marciodojr/mastersystem-design/internal/romkit/tile"
)

//go:embed maps/cmd/*.go starter/smsengine.json starter/cmd/*.go checkpoints/*.json
var flight embed.FS

type Mode int

const (
	Terrain Mode = iota
	Entities
	Sounds
	ShortRoute
)

// Prepare creates a fresh playable project from saved artwork and rules.
func Prepare(source, dest string, mode Mode) (err error) {
	if mode < Terrain || mode > ShortRoute {
		return fmt.Errorf("unknown Red Suns activity")
	}
	m, err := rombuild.ReadProject(source)
	if err != nil {
		return err
	}
	if m.RoomID != "main" || len(m.Rooms) != 2 || m.Rooms[0].ID != "room2" || m.Rooms[1].ID != "room3" {
		return fmt.Errorf("save Cinder, Shoal and Shard together in Lesson 3 first")
	}
	// Map stamps allocate World out of order and omit unplaced artwork
	// like Earth. Keep the sample and sprite banks, then lay out World
	// in reading order so the flight code can use sheet coordinates.
	const first = 17 + 20
	const width, height = 8, 34
	if m.Tiles == nil || m.Tiles.Catalog == nil || len(m.Tiles.Catalog.Slots) < first {
		return fmt.Errorf("allocate Crew as shown in Lesson 2 first")
	}
	for i := range first {
		m.Tiles.Catalog.Slots[i].SheetOnly = false
	}
	plan, err := m.PlanPatterns("World", true, false)
	if err != nil {
		return err
	}
	m = plan.Project
	g, _, err := m.Graphics()
	if err != nil {
		return err
	}
	// Pin World in reading order before inserting Flight ahead of it.
	sheet, ok := g.SheetFor(g.SetForSlot(first).ID)
	if !ok || g.SetForSlot(first).Name != "World" || sheet.Columns != width || sheet.Rows != height ||
		len(sheet.Cells) != width*height || len(plan.After) < first+width*height {
		return fmt.Errorf("expected Ink samples, Crew and the 8 × 34 World sheet from Lesson 2")
	}
	for i, cell := range sheet.Cells {
		if cell.TileID != plan.After[first+i] || cell.Transform != "" {
			return fmt.Errorf("use the original World sheet from Lesson 2 with one drawing per position")
		}
		g.Catalog.Slots[first+i].SheetOnly = false
	}
	if err := addFlight(&g, first); err != nil {
		return err
	}
	if err := m.SetGraphics(g); err != nil {
		return err
	}
	m.Name = "Escape the Red Suns · Map flight"
	m.Sources = []string{"cmd/flight.go", "cmd/main.go"}
	if mode != Terrain {
		if err := CheckCrew(m); err != nil {
			return err
		}
		m.Name = "Escape the Red Suns"
		m.Assets = append(m.Assets, rombuild.Asset{Name: "Crew", Type: "actorlib", Path: "build/assets/actorlib.bin"})
		m.Sources = []string{"cmd/flight.go", "cmd/game.go", "cmd/crew.go"}
	}
	if mode == Sounds || mode == ShortRoute {
		if err := BindSounds(&m); err != nil {
			return err
		}
		m.Sources = append(m.Sources, "cmd/sound.go")
	} else {
		m.Sources = append(m.Sources, "cmd/quiet.go")
	}
	if err := m.ValidateWorkspace(); err != nil {
		return err
	}
	data, err := json.MarshalIndent(m, "", "  ")
	if err != nil {
		return err
	}
	if err := os.Mkdir(dest, 0755); err != nil {
		return err
	}
	defer func() {
		if err != nil {
			os.RemoveAll(dest)
		}
	}()
	manifest := filepath.Join(dest, "smsengine.json")
	if err := os.WriteFile(manifest, append(data, '\n'), 0644); err != nil {
		return err
	}
	if err := os.Mkdir(filepath.Join(dest, "cmd"), 0755); err != nil {
		return err
	}
	for _, name := range m.Sources {
		source, err := flight.ReadFile("maps/" + name)
		if err != nil {
			return err
		}
		// The repository keeps both entry points together for Go tooling.
		// A playable copy has only one, so it needs only the smsrom tag.
		_, body, ok := bytes.Cut(source, []byte("\n"))
		if !ok || !bytes.HasPrefix(source, []byte("//go:build smsrom")) {
			return fmt.Errorf("%s needs the smsrom build constraint", name)
		}
		if mode == ShortRoute && name == "cmd/game.go" {
			stops := []byte("\t\tvisit(shoal)\n\t\tvisit(shard)\n")
			if bytes.Count(body, stops) != 1 {
				return fmt.Errorf("Create game copy needs the three-planet game template")
			}
			body = bytes.Replace(body, stops, nil, 1)
		}
		source = append([]byte("//go:build smsrom\n"), body...)
		if err := os.WriteFile(filepath.Join(dest, name), source, 0644); err != nil {
			return err
		}
	}
	decl, err := rombuild.GoAssetDeclarations(manifest)
	if err != nil {
		return err
	}
	return os.WriteFile(filepath.Join(dest, "cmd", "manifest_assets.go"), decl, 0644)
}

// Copy the learner's Rocket and Exhaust into the sprite bank. Dusk 1
// is the pad behind the ship. Dusk 0 outlines the window and feet, so
// map it to opaque black (Suit 1). Reserve Suit 0 for the background.
func addFlight(g *tile.Project, first int) error {
	suit := [16]byte{1, 0, 15, 3, 4, 7, 5, 6, 10, 10, 10, 9, 8, 6, 5, 3}
	var pose [12]tile.Tile
	for i := range pose {
		if i == 9 || i == 11 {
			continue // Transparent corners beside the flame.
		}
		src := first + (6+i/3)*8 + i%3
		if i == 10 {
			src = first + 8*8 + 5
		}
		for j, ink := range g.Tiles[src] {
			pose[i][j] = suit[ink]
		}
	}
	sheet, err := g.StoreSet(tile.TileSet{Name: "Flight"}, pose[:])
	if err != nil {
		return err
	}
	sheet.Columns, sheet.Rows = 3, 4
	sheet.Groups = []tile.SheetGroup{
		{ID: 1, Name: "Rocket", Width: 3, Height: 3, PoseOnly: true},
		{ID: 2, Name: "Exhaust", X: 1, Y: 3, Width: 1, Height: 1, PoseOnly: true},
	}
	// Pin Flight before World so every sprite pattern fits in a byte.
	var slots []tile.TileSlot
	for _, pattern := range sheet.Stored {
		slots = append(slots, tile.TileSlot{ID: pattern.ID, Set: sheet.Set})
		sheet.Cells = append(sheet.Cells, tile.SheetCell{TileID: pattern.ID, Palette: 1})
	}
	sheet.Stored = nil
	g.Catalog.Sheets = append(g.Catalog.Sheets, sheet)
	g.Catalog.Slots = slices.Insert(g.Catalog.Slots, first, slots...)
	g.Tiles = slices.Insert(g.Tiles, first, pose[:]...)
	return nil
}
