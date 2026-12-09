package tileeditor

import (
	"fmt"
	"image"
	"slices"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/marciodojr/mastersystem-design/internal/romkit/assetgen"
	"github.com/marciodojr/mastersystem-design/internal/romkit/assetlibrary"
	"github.com/marciodojr/mastersystem-design/internal/romkit/tile"
)

var (
	tileLibraryButton = image.Rect(684, 28, 814, 67)
	approveTileButton = image.Rect(494, 607, 627, 646)
	tilePageBack      = image.Rect(42, 607, 104, 646)
	tilePageNext      = image.Rect(116, 607, 178, 646)
)

type visualCuration struct {
	open    bool
	total   int
	roles   map[string]int
	types   map[string]int
	entries []assetlibrary.Entry
	page    int
	pick    *assetlibrary.Entry
	project tile.Project
}

func (editor *editor) approveTile() {
	panel := &editor.generation
	role := visualRoles[panel.role]
	assetType := assetgen.VisualTypes(role)[panel.assetType]
	entry := assetlibrary.Entry{
		Name: fmt.Sprintf("%s %02d · %d", assetType, panel.selected+1, panel.seed),
		Role: role, AssetType: assetType, RecipeVersion: assetgen.RecipeVersion,
		Seed: panel.seed, Candidate: panel.selected + 1, Layout: panel.layout,
	}
	if panel.role != 0 {
		entry.RoomMaterial = terrainMaterials[panel.material]
		entry.RoomSeed = &panel.roomSeed
	}
	added, err := editor.library.ApproveTile(entry, panel.candidates[panel.selected])
	editor.reportApproval(entry.Name, added, err)
}

func (editor *editor) reportApproval(name string, added bool, err error) {
	switch {
	case err != nil:
		editor.report("Approval failed: "+err.Error(), true)
	case added:
		editor.report("Approved "+name, false)
	default:
		editor.report("This candidate is already approved.", false)
	}
}

func (editor *editor) refreshVisualLibrary() {
	panel := &editor.generation
	editor.report("", false)
	entries, err := editor.library.Entries("tiles")
	if err != nil {
		editor.report("Read library failed: "+err.Error(), true)
		return
	}
	panel.curation.total = len(entries)
	panel.curation.page = 0
	panel.curation.pick = nil
	panel.curation.entries = nil
	panel.curation.roles = make(map[string]int)
	panel.curation.types = make(map[string]int)
	role := visualRoles[panel.role]
	assetType := assetgen.VisualTypes(role)[panel.assetType]
	for _, entry := range entries {
		panel.curation.roles[entry.Role]++
		if entry.Role == role {
			panel.curation.types[entry.AssetType]++
			if entry.AssetType == assetType {
				panel.curation.entries = append(panel.curation.entries, entry)
			}
		}
	}
}

func (editor *editor) drawVisualLibrary(screen *ebiten.Image) {
	library := &editor.generation.curation
	editor.label(screen, fmt.Sprintf("%d of 240 approved visual entries", library.total), 42, 185, 20, ink)
	editor.label(screen, fmt.Sprintf("%d in this role and type", len(library.entries)), 42, 215, 15, muted)
	start := library.page * terrainCount
	for index, entry := range library.entries[start:min(start+terrainCount, len(library.entries))] {
		editor.button(screen, terrainCandidateBounds(index), entry.Name, library.pick != nil && library.pick.ID == entry.ID)
	}
	if len(library.entries) == 0 {
		editor.label(screen, "Approve a candidate to see it here.", 42, 253, 15, muted)
	}
	editor.moveButton(screen, tilePageBack, "<", library.page > 0)
	editor.moveButton(screen, tilePageNext, ">", start+terrainCount < len(library.entries))
	if library.pick != nil {
		drawRoom(screen, terrainRoom, library.pick.Layout, library.project)
		editor.button(screen, terrainOpen, editor.candidateActionLabel(), true)
	}
	editor.drawGenerationStatus(screen)
}

func (editor *editor) drawGenerationStatus(screen *ebiten.Image) {
	messageColor := muted
	if editor.failed {
		messageColor = errorInk
	}
	if !editor.embedded {
		editor.label(screen, editor.status, 42, 671, 15, messageColor)
	}
}

func (editor *editor) clickVisualLibrary(cursor image.Point) {
	panel := &editor.generation
	library := &panel.curation
	start := library.page * terrainCount
	switch {
	case cursor.In(tilePageBack) && library.page > 0:
		library.page--
	case cursor.In(tilePageNext) && start+terrainCount < len(library.entries):
		library.page++
	case cursor.In(terrainOpen) && library.pick != nil:
		source := *panel
		source.selected = library.pick.Candidate - 1
		source.seed = library.pick.Seed
		source.roomSeed = source.seed
		if library.pick.RoomSeed != nil {
			source.roomSeed = *library.pick.RoomSeed
		}
		source.layout = library.pick.Layout
		if material := slices.Index(terrainMaterials, library.pick.RoomMaterial); material >= 0 {
			source.material = material
		}
		editor.openVisualProject(&source, library.project)
	default:
		for index, entry := range library.entries[start:min(start+terrainCount, len(library.entries))] {
			if cursor.In(terrainCandidateBounds(index)) {
				editor.selectApprovedTile(entry)
				return
			}
		}
	}
}

func (editor *editor) selectApprovedTile(entry assetlibrary.Entry) {
	if _, err := validatePreviewLayout(entry.Layout); err != nil {
		editor.report("Open library layout failed: "+err.Error(), true)
		return
	}
	project, err := editor.library.LoadTile(entry)
	if err != nil {
		editor.report("Open library asset failed: "+err.Error(), true)
		return
	}
	editor.generation.curation.pick = &entry
	editor.generation.curation.project = project
	editor.report("Selected "+entry.Name, false)
}
