package tileeditor

import (
	"encoding/json"
	"fmt"
	"image"
	"math/rand/v2"
	"os"
	"path/filepath"
	"slices"
	"strconv"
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
	view, seedText       string
	field                ui.TextInput
	grid, typing, locked bool
	chosen               [terrainCount]bool
	count                int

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
	if editor.generation.count == 0 {
		editor.generation.count = terrainCount
	}
	projects, layout, err := assetgen.VisualCandidates(roleName, typeName, terrainMaterials[material], seed, roomSeed, editor.generation.count)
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
	editor.generation.field.Blur()
	editor.generation.typing = false
	editor.generation.selected = 0
	editor.generation.chosen = [terrainCount]bool{true}
	editor.generation.seedText = strconv.FormatUint(seed, 10)
	if editor.generation.view == "" {
		editor.generation.view = "room"
	}
	editor.generation.layout = layout
	editor.report("", false)
	return true
}

func (editor *editor) closeGeneration() {
	editor.generation.open = false
	editor.report("", false)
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
	editor.resetArt()
	editor.history = localHistory{}
	editor.tileFilter = TileSetFilter{}
	editor.project.Tiles = append([]tile.Tile(nil), project.Tiles...)
	editor.previewLayout = slices.Clone(panel.layout)
	for i := range editor.previewLayout {
		editor.previewLayout[i] = slices.Clone(panel.layout[i])
	}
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
	editor.resetArt()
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

func (p *terrainPanel) pattern() int {
	if p.role != 0 {
		return len(p.candidates[p.selected].Tiles) - 1
	}
	return 1
}

func (p *terrainPanel) scene() [][]int {
	n := p.pattern()
	switch p.view {
	case "single":
		return [][]int{{n}}
	case "repeat":
		return [][]int{{n, n, n}, {n, n, n}, {n, n, n}}
	case "collection":
		var rows [][]int
		for i := range p.candidates[p.selected].Tiles {
			if i%3 == 0 {
				rows = append(rows, []int{})
			}
			rows[i/3] = append(rows[i/3], i)
		}
		return rows
	}
	return p.layout
}

func (e *editor) generatorAction(id string, delta int, l editorLayout) {
	p := &e.generation
	switch id {
	case "grid":
		p.grid = !p.grid
		return
	case "plus", "minus":
		if p.previewZoom == 0 {
			p.previewZoom = fitRoomZoom(l.panel.Viewport, p.scene())
		}
		p.previewZoom = max(1, min(128, p.previewZoom+delta))
		return
	case "fit":
	default:
		p.view = id
	}
	p.previewZoom = 0
	p.previewOffset = image.Point{}
}

func (e *editor) drawGenerationPreview(s *ebiten.Image, l editorLayout) {
	p := &e.generation
	scene := p.scene()
	area := l.panel.Viewport
	z := p.previewZoom
	if z == 0 {
		z = fitRoomZoom(area, scene)
	}
	e.caption(s, box(area.Min.X, l.canvas.Min.Y+6, area.Dx(), 30), fmt.Sprintf("Candidate %d     Seed %d     %d×", p.selected+1, p.seed, z))
	drawRoom(s, l.panel, scene, p.candidates[p.selected], p.previewOffset, z)
	if p.grid {
		bounds := roomGeometryAtZoom(area, scene, p.previewOffset, z)
		tilepreview.Grid(s.SubImage(area).(*ebiten.Image), bounds.Min, 8*z, len(scene[0]), len(scene), true, theme.Focus)
	}
}

func (e *editor) drawCandidateBrowser(s *ebiten.Image, l editorLayout) {
	p := &e.generation
	e.caption(s, box(l.browser.Min.X+12, l.browser.Min.Y+6, l.browser.Dx()-24, 24), "Candidates    ·    Ctrl + click to compare and add multiple")
	for i, project := range p.candidates {
		r := l.candidate(i, len(p.candidates))
		fill := theme.Control
		if e.cursor.In(r) {
			fill = theme.Hover
		}
		rect(s, r, fill)
		if p.chosen[i] {
			border(s, r, 2, theme.Focus)
		}
		if p.selected == i {
			border(s, r, 2, theme.Caution)
		}
		z := max(1, min(r.Dx()-32, r.Dy()-8)/8)
		tilepreview.Draw(s, r.Min.Add(image.Pt((r.Dx()-8*z+16)/2, (r.Dy()-8*z)/2)), z, project.Tiles[p.pattern()], project.Palette, false)
		e.caption(s, box(r.Min.X+6, r.Min.Y+4, 22, 20), fmt.Sprint(i+1))
	}
}

func (e *editor) drawGenerationInspector(s *ebiten.Image, l editorLayout) {
	e.generationPanel(s, l, false)
}

func (e *editor) updateGeneration(c image.Point, l editorLayout) {
	p := &e.generation
	clicked := inpututil.IsMouseButtonJustPressed(ebiten.MouseButtonLeft)
	if !p.typing && inpututil.IsKeyJustPressed(ebiten.KeyEscape) {
		e.closeGeneration()
		return
	}
	if e.generationPanel(nil, l, clicked) {
		return
	}
	if updateRoomScroll(l.panel, p.scene(), &p.previewZoom, &p.previewOffset, &p.previewScroll, c, clicked, mouseHeld()) {
		return
	}
	if clicked {
		for i := range p.candidates {
			if c.In(l.candidate(i, len(p.candidates))) {
				if !modifier() {
					p.chosen = [terrainCount]bool{}
				}
				p.chosen[i] = !p.chosen[i]
				p.selected = i
				if !p.chosen[i] {
					if k := slices.Index(p.chosen[:], true); k >= 0 {
						p.selected = k
					} else {
						p.chosen[i] = true
					}
				}
				return
			}
		}
	}
}

func (e *editor) generationPanel(s *ebiten.Image, l editorLayout, click bool) bool {
	p := &e.generation
	inner := l.inspector.Inset(4)
	x, y, w := inner.Min.X, inner.Min.Y, inner.Dx()
	gap := max(0, min(14, (inner.Dy()-292)/8))
	button := func(r image.Rectangle, label string, on bool) bool {
		if s != nil {
			e.button(s, r, label, on)
		}
		return click && e.cursor.In(r)
	}
	label := func(name string) {
		if s != nil {
			e.caption(s, box(x, y, w, 20), name)
		}
		y += 20
	}
	group := func(names []string, active int) int {
		chosen := active
		for i, name := range names {
			if button(box(x+i*w/len(names), y, w/len(names)-3, 24), name, i == active) {
				chosen = i
			}
		}
		y += 27 + gap
		return chosen
	}
	label(tileLabels["role"])
	role := group(visualRoles, p.role)
	if role != p.role {
		return e.generateVisual(role, 0, p.material, p.seed)
	}
	if role == 0 {
		label(tileLabels["terrain"])
	} else {
		label(tileLabels["asset"])
	}
	kind := group(assetgen.VisualTypes(visualRoles[role]), p.assetType)
	material := p.material
	if role != 0 {
		label(tileLabels["material"])
		material = group(terrainMaterials, material)
	}
	if kind != p.assetType || material != p.material {
		return e.generateVisual(role, kind, material, p.seed)
	}
	label(tileLabels["seed"])
	field := box(x, y, w-130, 26)
	if s != nil {
		theme.DrawTextInput(s, e.face, field, p.field, p.seedText, tileLabels["placeholder"], !p.locked)
	} else if !p.locked {
		var captured bool
		p.seedText, captured = p.field.Update(field, e.cursor, click, p.seedText, 20, func(r rune) bool { return r >= '0' && r <= '9' })
		p.typing = captured && !inpututil.IsKeyJustPressed(ebiten.KeyEnter) && !inpututil.IsKeyJustPressed(ebiten.KeyEscape)
		if captured && !p.typing {
			if seed, err := strconv.ParseUint(p.seedText, 10, 64); err == nil && inpututil.IsKeyJustPressed(ebiten.KeyEnter) {
				e.generateVisual(role, kind, material, seed)
			}
			p.seedText = strconv.FormatUint(p.seed, 10)
		}
		if captured {
			return true
		}
	}
	left := field.Max.X + ui.ButtonMargin
	for _, item := range seedOps {
		width := 48
		if item.id == "random" {
			width = 74
		}
		bounds := box(left, y, width, field.Dy())
		left += width + ui.ButtonMargin
		if item.id == "lock" {
			if button(bounds, item.label, p.locked) {
				p.locked = !p.locked
			}
		} else if p.locked {
			if s != nil {
				theme.DrawCenteredButton(s, e.face, bounds, item.label, ui.ButtonDisabled, 1)
			}
		} else if button(bounds, item.label, false) {
			return e.generateVisual(role, kind, material, rand.Uint64())
		}
	}
	y += 30 + gap
	if s != nil {
		project := p.candidates[p.selected]
		var used [16]bool
		for _, t := range project.Tiles {
			for _, v := range t {
				used[v] = true
			}
		}
		for i, v := range project.Palette {
			if used[i] {
				rect(s, box(x+i*w/16, y, w/16-1, 16), tilepreview.Color(v))
			}
		}
	}
	y += 20 + gap
	if s != nil {
		e.caption(s, box(x, y, 98, 24), tileLabels["candidates"])
	}
	for i, item := range countsOps {
		n := map[string]int{"two": 2, "four": 4, "eight": 8}[item.id]
		if button(box(x+100+i*(w-100)/3, y, (w-100)/3-3, 24), item.label, p.count == n) {
			p.count = n
			return e.generateVisual(role, kind, material, p.seed)
		}
	}
	y += 28 + gap
	for i, item := range batchOps {
		if button(box(x+i%2*w/2, y+i/2*28, w/2-4, 25), item.label, item.id == "selected") {
			switch item.id {
			case "batch":
				seed := p.seed
				if !p.locked {
					seed++
				}
				e.generateVisual(role, kind, material, seed)
			case "open":
				e.useTerrainCandidate()
				if !p.open {
					e.showRoom = false
				}
			default:
				e.addCandidates(item.id == "all")
			}
			return true
		}
	}
	return false
}

func (e *editor) addCandidates(all bool) {
	p := &e.generation
	count := len(e.project.Tiles)
	limit := tile.MaxTiles
	if e.tileLimit != nil {
		limit = e.tileLimit()
	}
	for i, c := range p.candidates {
		if all || p.chosen[i] {
			count += len(c.Tiles)
		}
	}
	if count > limit {
		e.report(fmt.Sprintf("Batch exceeds the %d tile limit.", limit), true)
		return
	}
	for i, c := range p.candidates {
		if all || p.chosen[i] {
			e.addVisualProject(p, c)
		}
	}
}
