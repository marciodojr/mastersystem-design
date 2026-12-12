package tileeditor

import (
	"encoding/json"
	"fmt"
	"image"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/inpututil"
	"github.com/marciodojr/mastersystem-design/internal/frontend/tilepreview"
	"github.com/marciodojr/mastersystem-design/internal/frontend/ui"
	"github.com/marciodojr/mastersystem-design/internal/romkit/assetgen"
	"github.com/marciodojr/mastersystem-design/internal/romkit/tile"
)

const terrainCount = 8

var (
	visualRoles      = []string{"Terrain", "Prop", "Pickup", "Hazard"}
	terrainMaterials = assetgen.VisualTypes("Terrain")
)

type terrainPanel struct {
	open          bool
	role          int
	assetType     int
	material      int
	seed          uint64
	roomSeed      uint64
	candidates    []tile.Project
	selected      int
	previewZoom   int
	previewOffset image.Point
	previewScroll ui.CanvasScroll
	layout        [][]int
}

func (editor *editor) openGeneration() {
	if len(editor.generation.candidates) == 0 {
		if !editor.generateVisual(0, 0, 0, 42) {
			return
		}
	}
	editor.generation.open = true
	editor.report("", false)
}

func (editor *editor) generateVisual(role, assetType, material int, seed uint64) bool {
	roleName := visualRoles[role]
	typeName := assetgen.VisualTypes(roleName)[assetType]
	roomSeed := editor.generation.roomSeed
	if roleName == "Terrain" {
		roomSeed = seed
	}
	projects, layout, err := assetgen.VisualCandidates(roleName, typeName, terrainMaterials[material], seed, roomSeed, terrainCount)
	if err != nil {
		editor.report("Generation failed: "+err.Error(), true)
		return false
	}
	editor.generation.role = role
	editor.generation.assetType = assetType
	editor.generation.material = material
	editor.generation.seed = seed
	editor.generation.roomSeed = roomSeed
	editor.generation.candidates = projects
	editor.generation.selected = 0
	editor.generation.layout = layout
	editor.report("", false)
	return true
}

func (editor *editor) drawGenerationInspector(screen *ebiten.Image, layout editorLayout) {
	panel := &editor.generation
	x, y := layout.inspector.Min.X+12, layout.inspector.Min.Y
	editor.label(screen, "Tile role", x, y+8, ui.CompactFontSize, theme.SecondaryText)
	for index, role := range visualRoles {
		editor.button(screen, layout.filter(0, index), role, index == panel.role)
	}
	typeLabel := "Asset type"
	if panel.role == 0 {
		typeLabel = "Terrain material"
	}
	editor.label(screen, typeLabel, x, y+85, ui.CompactFontSize, theme.SecondaryText)
	types := assetgen.VisualTypes(visualRoles[panel.role])
	for index, name := range types {
		editor.button(screen, layout.filter(1, index), name, index == panel.assetType)
	}
	if panel.role != 0 {
		editor.label(screen, "Room material", x, y+162, ui.CompactFontSize, theme.SecondaryText)
		for index, material := range terrainMaterials {
			editor.button(screen, layout.filter(2, index), material, index == panel.material)
		}
	}
	editor.button(screen, layout.generationAction(0), "New batch", false)
	editor.button(screen, layout.generationAction(1), editor.candidateActionLabel(), true)
}

func (editor *editor) drawGenerationPreview(screen *ebiten.Image, layout editorLayout) {
	panel := &editor.generation
	editor.label(screen, fmt.Sprintf("Room preview · seed %d", panel.seed), layout.canvas.Min.X+12, layout.canvas.Min.Y+9, ui.BodyFontSize, theme.Text)
	area := layout.roomPreview()
	zoom := panel.previewZoom
	if zoom == 0 {
		zoom = fitRoomZoom(area, panel.layout)
	}
	drawRoom(screen, area, panel.layout, panel.candidates[panel.selected], panel.previewOffset, zoom)
}

func (editor *editor) drawCandidateBrowser(screen *ebiten.Image, layout editorLayout) {
	panel := &editor.generation
	editor.label(screen, "Candidates", layout.browser.Min.X+12, layout.browser.Min.Y+10, ui.BodyFontSize, theme.Text)
	for index, candidate := range panel.candidates {
		editor.drawCandidate(screen, layout.candidate(index), candidate, fmt.Sprint(index+1), index == panel.selected)
	}
}

func (editor *editor) drawCandidate(screen *ebiten.Image, bounds image.Rectangle, project tile.Project, caption string, selected bool) {
	rect(screen, bounds, theme.Control)
	if selected {
		border(screen, bounds, 2, theme.Focus)
	}
	pattern := min(1, len(project.Tiles)-1)
	if pattern >= 0 {
		tilepreview.Draw(screen, bounds.Min.Add(image.Pt(6, 7)), 4, project.Tiles[pattern], project.Palette, false)
	}
	ui.DrawButtonLabel(screen, editor.face, caption, bounds.Min.Add(image.Pt(44, 17)), theme.Text)
}

func (editor *editor) updateGeneration(cursor image.Point, layout editorLayout) {
	if inpututil.IsKeyJustPressed(ebiten.KeyEscape) {
		editor.closeGeneration()
		return
	}
	panel := &editor.generation
	if updateRoomScroll(layout.roomPreview(), panel.layout, &panel.previewZoom, &panel.previewOffset, &panel.previewScroll, cursor,
		inpututil.IsMouseButtonJustPressed(ebiten.MouseButtonLeft), ebiten.IsMouseButtonPressed(ebiten.MouseButtonLeft)) {
		return
	}
	if !inpututil.IsMouseButtonJustPressed(ebiten.MouseButtonLeft) {
		return
	}
	if editor.clickVisualFilters(cursor, layout) {
		return
	}
	switch {
	case cursor.In(layout.generationAction(0)):
		editor.generateVisual(panel.role, panel.assetType, panel.material, panel.seed+1)
	case cursor.In(layout.generationAction(1)):
		editor.useTerrainCandidate()
	default:
		if panel.role != 0 {
			for index := range terrainMaterials {
				if cursor.In(layout.filter(2, index)) && index != panel.material {
					editor.generateVisual(panel.role, panel.assetType, index, panel.seed)
					return
				}
			}
		}
		for index := range panel.candidates {
			if cursor.In(layout.candidate(index)) {
				panel.selected = index
				editor.report("", false)
				return
			}
		}
	}
}

func (editor *editor) clickVisualFilters(cursor image.Point, layout editorLayout) bool {
	panel := &editor.generation
	for index := range visualRoles {
		if cursor.In(layout.filter(0, index)) {
			if index != panel.role {
				editor.generateVisual(index, 0, panel.material, panel.seed)
			}
			return true
		}
	}
	for index := range assetgen.VisualTypes(visualRoles[panel.role]) {
		if cursor.In(layout.filter(1, index)) {
			if index != panel.assetType {
				editor.generateVisual(panel.role, index, panel.material, panel.seed)
			}
			return true
		}
	}
	return false
}

func (editor *editor) closeGeneration() {
	editor.generation.open = false
	editor.report("", false)
}

func (editor *editor) candidateActionLabel() string {
	if editor.embedded {
		return "Add tiles"
	}
	return "Use candidate"
}

func (editor *editor) useTerrainCandidate() {
	panel := &editor.generation
	editor.openVisualProject(panel, panel.candidates[panel.selected])
}

func (editor *editor) openVisualProject(panel *terrainPanel, project tile.Project) {
	if editor.embedded {
		editor.addVisualProject(panel, project)
		return
	}
	if editor.dirty {
		editor.report("Save your changes before opening a new project.", true)
		return
	}
	project.EnsureCatalog()
	path, err := saveTerrainCandidate(editor.terrainDir, panel, project)
	if err != nil {
		editor.report("Save candidate failed: "+err.Error(), true)
		return
	}
	editor.projectPath = path
	if editor.defaultExport {
		editor.exportDir = filepath.Dir(path)
	}
	editor.project = project
	editor.tileFilter = TileSetFilter{}
	editor.project.Tiles = append([]tile.Tile(nil), project.Tiles...)
	editor.previewLayout = panel.layout
	editor.previewOffset = image.Point{}
	editor.roomZoom = 0
	editor.showRoom = true
	editor.selectedTile = 0
	if panel.role != 0 {
		editor.selectedTile = len(project.Tiles) - 1
	}
	editor.selectedColor = 1
	editor.confirmClose = false
	editor.closeGeneration()
	editor.report("Created "+filepath.Base(editor.projectPath), false)
}

func (editor *editor) addVisualProject(panel *terrainPanel, project tile.Project) {
	limit := tile.MaxTiles
	if editor.tileLimit != nil {
		limit = editor.tileLimit()
	}
	start := len(editor.project.Tiles)
	if start+len(project.Tiles) > limit {
		editor.report(fmt.Sprintf("Adding this candidate would exceed the workspace's %d tile slots.", limit), true)
		return
	}

	palette := editor.project.Palette
	var occupied [tile.Colors]bool
	occupied[0] = true
	for _, pattern := range editor.project.Tiles {
		for _, index := range pattern {
			occupied[index] = true
		}
	}
	var used [tile.Colors]bool
	for _, pattern := range project.Tiles {
		for _, index := range pattern {
			used[index] = true
		}
	}
	var remap [tile.Colors]byte
	approximated := false
	for i, value := range project.Palette {
		if !used[i] {
			continue
		}
		index := slices.Index(palette[:], value)
		if index < 0 {
			index = slices.Index(occupied[:], false)
			if index >= 0 {
				palette[index] = value
			} else {
				index = nearestColor(palette, value)
				approximated = true
			}
		}
		occupied[index] = true
		remap[i] = byte(index)
	}
	patterns := slices.Clone(project.Tiles)
	for slot, pattern := range patterns {
		for i, index := range pattern {
			pattern[i] = remap[index]
		}
		patterns[slot] = pattern
	}
	set := editor.project.SetForSlot(editor.selectedTile)
	if err := editor.project.AddTiles(set.ID, patterns); err != nil {
		editor.report(err.Error(), true)
		return
	}
	editor.project.Palette = palette
	editor.previewLayout = nil
	editor.previewOffset = image.Point{}
	editor.roomZoom = 0
	for i, row := range panel.layout {
		editor.previewLayout = append(editor.previewLayout, make([]int, len(row)))
		for j, index := range row {
			editor.previewLayout[i][j] = start + index
		}
	}
	editor.showRoom = len(editor.previewLayout) > 0
	editor.selectedTile = start
	if panel.role != 0 {
		editor.selectedTile = len(editor.project.Tiles) - 1
	}
	editor.closeGeneration()
	editor.markDirty()
	message := fmt.Sprintf("Added %d generated tiles", len(project.Tiles))
	if approximated {
		message += " using the closest available colors"
	}
	editor.report(message, false)
}

func nearestColor(palette [tile.Colors]byte, value byte) int {
	best, bestDistance := 0, 3*3*3+1
	for i, candidate := range palette {
		distance := 0
		for shift := range 3 {
			delta := int(value>>(shift*2)&3) - int(candidate>>(shift*2)&3)
			distance += delta * delta
		}
		if distance < bestDistance {
			best, bestDistance = i, distance
		}
	}
	return best
}

func saveTerrainCandidate(parent string, panel *terrainPanel, project tile.Project) (string, error) {
	if err := os.MkdirAll(parent, 0o755); err != nil {
		return "", err
	}
	role := visualRoles[panel.role]
	assetType := assetgen.VisualTypes(role)[panel.assetType]
	typeID := strings.ReplaceAll(strings.ToLower(assetType), " ", "-")
	name := fmt.Sprintf("%s-%02d", typeID, panel.selected+1)
	roomMaterial := ""
	var roomSeed *uint64
	if role != "Terrain" {
		roomSeed = &panel.roomSeed
		roomMaterial = terrainMaterials[panel.material]
		name = fmt.Sprintf("%s-%s-on-%s-%02d", strings.ToLower(role), typeID, strings.ToLower(roomMaterial), panel.selected+1)
	}
	dir, err := os.MkdirTemp(parent, name+"-")
	if err != nil {
		return "", err
	}
	manifest := struct {
		Recipe        string  `json:"recipe"`
		Role          string  `json:"role"`
		AssetType     string  `json:"assetType"`
		RoomMaterial  string  `json:"roomMaterial,omitempty"`
		RoomSeed      *uint64 `json:"roomSeed,omitempty"`
		RecipeVersion int     `json:"recipeVersion"`
		Seed          uint64  `json:"seed"`
		Candidate     string  `json:"candidate"`
		Layout        [][]int `json:"layout"`
	}{typeID, strings.ToLower(role), assetType, roomMaterial, roomSeed, assetgen.RecipeVersion, panel.seed, name, panel.layout}
	data, err := json.MarshalIndent(manifest, "", "  ")
	if err != nil {
		os.Remove(dir)
		return "", err
	}
	path := filepath.Join(dir, name+".json")
	layoutPath := path + ".layout.json"
	if err := os.WriteFile(layoutPath, append(data, '\n'), 0o644); err != nil {
		os.Remove(layoutPath)
		os.Remove(dir)
		return "", err
	}
	if err := project.Save(path); err != nil {
		os.Remove(layoutPath)
		os.Remove(dir)
		return "", err
	}
	return path, nil
}
