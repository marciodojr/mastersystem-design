// Command maps makes a playable copy of the three rooms from Lesson 3.
package main

import (
	"embed"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"

	"github.com/marciodojr/mastersystem-design/internal/romkit/rombuild"
)

//go:embed cmd/*.go
var flight embed.FS

func main() {
	if len(os.Args) != 3 {
		fmt.Fprintln(os.Stderr, "usage: maps path/to/smsengine.json new-folder")
		os.Exit(2)
	}
	if err := prepare(os.Args[1], os.Args[2]); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func prepare(source, dest string) error {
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
	// Terrain may follow World. Only World needs fixed slot numbers.
	sheet, ok := g.SheetFor(g.SetForSlot(first).ID)
	if !ok || g.SetForSlot(first).Name != "World" || sheet.Columns != width || sheet.Rows != height ||
		len(sheet.Cells) != width*height || len(plan.After) < first+width*height {
		return fmt.Errorf("expected Ink samples, Crew and the 8 × 34 World sheet from Lesson 2")
	}
	for i, cell := range sheet.Cells {
		if cell.TileID != plan.After[first+i] || cell.Transform != "" {
			return fmt.Errorf("use the original World sheet from Lesson 2 with one drawing per position")
		}
		m.Tiles.Catalog.Slots[first+i].SheetOnly = false
	}
	m.Name = "Escape the Red Suns · Map flight"
	m.Sources = []string{"cmd/main.go"}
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
	if err := os.CopyFS(dest, flight); err != nil {
		return err
	}
	return os.WriteFile(filepath.Join(dest, "smsengine.json"), append(data, '\n'), 0644)
}
