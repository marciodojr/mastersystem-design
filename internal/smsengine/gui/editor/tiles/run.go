package tiles

import (
	"image"

	"github.com/marciodojr/mastersystem-design/internal/frontend/ui"
	"github.com/marciodojr/mastersystem-design/internal/romkit/assetlibrary"
	"github.com/marciodojr/mastersystem-design/internal/romkit/projectassets"
	"github.com/marciodojr/mastersystem-design/internal/romkit/tile"
)

// View is the tile editor for an open workspace project.
type View struct{ *editor }

// NewEmbedded opens editable workspace tiles without a separate project file.
func NewEmbedded(project tile.Project, layout [][]int, sharedDir string, report func(string, bool)) (*View, error) {
	module, err := NewModule()
	if err != nil {
		return nil, err
	}
	view, err := module.PrepareEmbedded(project, layout, sharedDir, report)
	if err != nil {
		return nil, err
	}
	view.Activate()
	return view, nil
}

// PrepareEmbedded constructs an inactive session. The host activates it after
// all project views have been constructed successfully.
func (m *Module) PrepareEmbedded(project tile.Project, layout [][]int, sharedDir string, report func(string, bool)) (*View, error) {
	if _, _, err := project.Encode(); err != nil {
		return nil, err
	}
	if len(layout) > 0 {
		if _, err := validatePreviewLayout(layout); err != nil {
			return nil, err
		}
	}
	face, err := ui.DefaultFont()
	if err != nil {
		return nil, err
	}
	project = project.Clone()
	if err := project.EnsureSheets(); err != nil {
		return nil, err
	}
	return m.prepare(&editor{project: project, face: face, tileSets: assetlibrary.Library{Dir: sharedDir}, notify: report, previewLayout: layout})
}

// SetPalettes attaches the workspace catalog shared with Palettes and Map.
func (v *View) SetPalettes(p *projectassets.Palettes) {
	v.palettes = p
	p.BindSets(&v.project)
	p.BindSets(&v.tabs.saved)
}

func (v *View) ArtworkPalette(slot int) tile.PaletteID {
	return v.activeSet().PaletteIDs[slot]
}

// Snapshot returns the current editable data for workspace Save.
func (view *View) Snapshot() (tile.Project, [][]int) {
	if view.changes.Delivering() {
		state := view.CaptureHistory()
		return state.Project, state.Layout
	}
	return view.project, view.previewLayout
}

// OnTilesChanged registers a read-only preview callback until Dispose.
func (view *View) OnTilesChanged(f func(projectassets.TileChange)) { view.changes.Subscribe(f) }

// SetTileChangeHandlers coordinates edits with an embedded workspace.
func (view *View) SetTileChangeHandlers(limit func() int, remap func(projectassets.Removal) error) {
	view.tileLimit = limit
	view.remapTiles = remap
}

// SelectedTile returns the tile selected in the editor.
func (view *View) SelectedTile() int { return view.selectedTile }

// MarkSaved clears pending edits after the workspace has saved.
func (view *View) MarkSaved() {
	if view.changes.Delivering() || view.state == disposed {
		return
	}
	view.tabs.markSaved(view.project)
	view.dirty = false
}

// HistoryButton returns a workspace-local Undo or Redo button bound.
func (view *View) HistoryButton(index int) image.Rectangle {
	toolbar, _ := ui.LayoutWorkspaceToolbar(view.editor.size)
	slot := historyIndex(index == 1)
	var bounds image.Rectangle
	view.visitTools(toolbar.Bounds.Dx(), func(i int, r image.Rectangle, _ bool) {
		if i == slot {
			bounds = r
		}
	})
	return bounds
}

func historyIndex(redo bool) int {
	if redo {
		return historyOps.index("redo")
	}
	return historyOps.index("undo")
}

func (view *View) HistoryLabel(redo, enabled, search bool) string {
	op := historyOps[historyIndex(redo)]
	if enabled && search {
		return tileLabels["search_"+op.id]
	}
	if !enabled && (!view.HasTextFocus() || view.SearchFocused()) {
		return tileLabels["empty_"+op.id]
	}
	return op.label
}

// OnImportArtwork routes the left rail and Set toolbar to the workspace's import review.
func (v *View) OnImportArtwork(open func(), canResume func() bool) {
	v.importArtwork = open
	v.canResumeImport = canResume
}

func ImportLabel(id string) string { return importerOps[importerOps.index(id)].label }

func ImportHint(id string) string { return importerOps[importerOps.index(id)].hint }

// ActiveSheet returns the visible sheet ID.
func (v *View) ActiveSheet() tile.SetID {
	if v.sheet == nil {
		return 0
	}
	return v.sheet.layout.Set
}

func (v *View) RevealImportedSet(id tile.SetID) {
	v.selectMode(tileModeEditor)
	v.showRoom = false
	v.RestoreSheetQuery("")
	v.chooseSet(id)
}
