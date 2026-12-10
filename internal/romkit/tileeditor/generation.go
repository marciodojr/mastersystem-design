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
	"github.com/marciodojr/mastersystem-design/internal/romkit/assetgen"
	"github.com/marciodojr/mastersystem-design/internal/romkit/tile"
)

const terrainCount = 8

var (
	visualRoles      = []string{"Terrain", "Prop", "Pickup", "Hazard"}
	terrainMaterials = assetgen.VisualTypes("Terrain")
	generateBounds   = image.Rect(440, 28, 558, 67)
	terrainBack      = image.Rect(824, 28, 956, 67)
	terrainRoom      = image.Rect(352, 247, 936, 585)
	terrainNext      = image.Rect(352, 607, 480, 646)
	terrainOpen      = image.Rect(744, 607, 936, 646)
)

type terrainPanel struct {
	open       bool
	role       int
	assetType  int
	material   int
	seed       uint64
	roomSeed   uint64
	candidates []tile.Project
	selected   int
	layout     [][]int
	curation   visualCuration
}

func (editor *editor) openGeneration() {
	if len(editor.generation.candidates) == 0 && !editor.generateVisual(0, 0, 0, 42) {
		return
	}
	editor.generation.open = true
	editor.report("", false)
	editor.refreshVisualLibrary()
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

func pickerBounds(row, index int) image.Rectangle {
	y := 82 + row*47
	return image.Rect(194, y, 322, y+34).Add(image.Pt(index*140, 0))
}

func terrainCandidateBounds(index int) image.Rectangle {
	return image.Rect(42, 247, 310, 283).Add(image.Pt(0, index*43))
}

func (editor *editor) drawGeneration(screen *ebiten.Image) {
	panel := &editor.generation
	title := "Generate tiles"
	if panel.curation.open {
		title = "Tile library"
	}
	editor.label(screen, title, 24, 19, 30, ink)
	editor.button(screen, terrainBack, "Back to editor", false)
	tab := "Library"
	if panel.curation.open {
		tab = "Generate"
	}
	editor.button(screen, tileLibraryButton, tab, panel.curation.open)
	editor.label(screen, "Tile role", 42, 90, 16, muted)
	for index, role := range visualRoles {
		label := role
		if panel.curation.open {
			label = fmt.Sprintf("%s (%d)", role, panel.curation.roles[role])
		}
		editor.button(screen, pickerBounds(0, index), label, index == panel.role)
	}
	typeLabel := "Asset type"
	if panel.role == 0 {
		typeLabel = "Terrain material"
	}
	editor.label(screen, typeLabel, 42, 137, 16, muted)
	types := assetgen.VisualTypes(visualRoles[panel.role])
	for index, name := range types {
		label := name
		if panel.curation.open {
			label = fmt.Sprintf("%s (%d)", name, panel.curation.types[name])
		}
		editor.button(screen, pickerBounds(1, index), label, index == panel.assetType)
	}
	if panel.curation.open {
		editor.drawVisualLibrary(screen)
		return
	}
	if panel.role != 0 {
		editor.label(screen, "Room material", 42, 184, 16, muted)
		for index, material := range terrainMaterials {
			editor.button(screen, pickerBounds(2, index), material, index == panel.material)
		}
	}
	editor.label(screen, "Candidates", 42, 212, 20, ink)
	previewTitle := fmt.Sprintf("Room preview  ·  terrain seed %d", panel.seed)
	if panel.role != 0 {
		previewTitle = fmt.Sprintf("Room preview  ·  asset seed %d  ·  room seed %d", panel.seed, panel.roomSeed)
	}
	editor.label(screen, previewTitle, 352, 212, 20, ink)
	for index := range panel.candidates {
		label := fmt.Sprintf("%s %02d", types[panel.assetType], index+1)
		editor.button(screen, terrainCandidateBounds(index), label, index == panel.selected)
	}
	drawRoom(screen, terrainRoom, panel.layout, panel.candidates[panel.selected])
	editor.button(screen, terrainNext, "New batch", false)
	editor.button(screen, approveTileButton, "Approve", false)
	editor.button(screen, terrainOpen, editor.candidateActionLabel(), true)
	editor.drawGenerationStatus(screen)
}

func (editor *editor) updateGeneration(cursor image.Point) {
	if inpututil.IsKeyJustPressed(ebiten.KeyEscape) {
		editor.closeGeneration()
		return
	}
	if !inpututil.IsMouseButtonJustPressed(ebiten.MouseButtonLeft) {
		return
	}
	if cursor.In(tileLibraryButton) {
		editor.generation.curation.open = !editor.generation.curation.open
		editor.refreshVisualLibrary()
		return
	}
	if editor.clickVisualFilters(cursor) {
		return
	}
	if editor.generation.curation.open && !cursor.In(terrainBack) {
		editor.clickVisualLibrary(cursor)
		return
	}
	switch {
	case cursor.In(terrainBack):
		editor.closeGeneration()
	case cursor.In(terrainNext):
		editor.generateVisual(editor.generation.role, editor.generation.assetType, editor.generation.material, editor.generation.seed+1)
	case cursor.In(terrainOpen):
		editor.useTerrainCandidate()
	case cursor.In(approveTileButton):
		editor.approveTile()
	default:
		panel := &editor.generation
		if panel.role != 0 {
			for index := range terrainMaterials {
				if cursor.In(pickerBounds(2, index)) && index != panel.material {
					editor.generateVisual(panel.role, panel.assetType, index, panel.seed)
					return
				}
			}
		}
		for index := range editor.generation.candidates {
			if cursor.In(terrainCandidateBounds(index)) {
				editor.generation.selected = index
				editor.report("", false)
				return
			}
		}
	}
}

func (editor *editor) clickVisualFilters(cursor image.Point) bool {
	panel := &editor.generation
	for index := range visualRoles {
		if cursor.In(pickerBounds(0, index)) {
			if index != panel.role {
				editor.generateVisual(index, 0, panel.material, panel.seed)
				editor.refreshVisualLibrary()
			}
			return true
		}
	}
	for index := range assetgen.VisualTypes(visualRoles[panel.role]) {
		if cursor.In(pickerBounds(1, index)) {
			if index != panel.assetType {
				editor.generateVisual(panel.role, index, panel.material, panel.seed)
				editor.refreshVisualLibrary()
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
		return "Add to workspace"
	}
	return "Use in new project"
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
		editor.report("Use Back to editor and save your changes before opening a new project.", true)
		return
	}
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
	editor.project.Tiles = append([]tile.Tile(nil), project.Tiles...)
	editor.previewLayout = panel.layout
	editor.showRoom = true
	editor.selectedTile = 0
	if panel.role != 0 {
		editor.selectedTile = len(project.Tiles) - 1
	}
	editor.selectedColor = 1
	editor.confirmClose = false
	editor.confirmReopen = false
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

	palette := &editor.project.Palette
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
				index = nearestColor(*palette, value)
				approximated = true
			}
		}
		occupied[index] = true
		remap[i] = byte(index)
	}
	for _, pattern := range project.Tiles {
		for i, index := range pattern {
			pattern[i] = remap[index]
		}
		editor.project.Tiles = append(editor.project.Tiles, pattern)
	}
	editor.previewLayout = nil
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
