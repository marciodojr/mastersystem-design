package editor

import (
	"fmt"
	"image"
	"image/draw"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/marciodojr/mastersystem-design/internal/frontend/ui"
	"github.com/marciodojr/mastersystem-design/internal/romkit/tile"
	"github.com/marciodojr/mastersystem-design/internal/romkit/tilemap"
	"github.com/marciodojr/mastersystem-design/internal/romkit/tileset"
	"github.com/marciodojr/mastersystem-design/internal/smsengine/gui/editor/maps"
	"github.com/marciodojr/mastersystem-design/internal/smsengine/gui/editor/project"
	"github.com/marciodojr/mastersystem-design/internal/smsengine/gui/editor/shell"
	"github.com/marciodojr/mastersystem-design/internal/smsengine/history"
)

type sheetPlacement struct {
	maps.Viewport
	graphics   tile.Project
	skipBlank  bool
	sourceMask map[image.Point]bool
	mask       map[image.Point]bool
	cfg        project.Config
	set        tile.SetID
	region     image.Rectangle
	where      tileset.Placement
	layers     tilemap.Layers
	message    string
	valid      bool
	scene      *ebiten.Image
}

var placementActions = []string{"base", "scenery", "skipBlank", "cancel", "apply"}

func (w *workspace) beginSheetPlacement(id tile.SetID, r image.Rectangle) {
	w.beginSelectionPlacement(id, r, nil)
}

func (w *workspace) beginSelectionPlacement(id tile.SetID, r image.Rectangle, mask map[image.Point]bool) {
	if w.Map.Room.Visual == nil {
		w.Logs.Notifier("MAP")("Create a room in Map before placing a sheet.", true)
		return
	}
	g, layout := w.tiles.Snapshot()
	cfg, err := w.sheetConfig(g, layout)
	if err != nil {
		w.Logs.Warn(err)
		return
	}
	name := cfg.RoomID
	if i := w.Map.Rooms.Active; i > 0 {
		name = cfg.Rooms[i-1].ID
	}
	w.selectTab(shell.MapTab)
	w.placing = &sheetPlacement{sourceMask: mask, cfg: cfg, set: id, region: r, where: tileset.Placement{Room: name, Layer: "base"}}
	w.placementToolbar()
	w.previewPlacement()
}

func (w *workspace) placementToolbar() ui.EditorToolbar {
	c := w.ContentBounds()
	bar, body := ui.LayoutWorkspaceToolbar(c.Size())
	bar.Bounds = bar.Bounds.Add(c.Min)
	bar.Format = ui.IconName
	p := w.placing
	p.SetPanel(ui.EditorCanvas.Layout(ui.WorkspaceBody(body).Add(c.Min)))
	if p.Zoom == 0 {
		p.Zoom = max(1, min(p.Panel.Viewport.Dx()/256, p.Panel.Viewport.Dy()/192))
	}
	return bar
}

func (w *workspace) previewPlacement() {
	p := w.placing
	p.valid = false
	p.graphics, _ = w.tiles.Snapshot()
	p.layers = w.Map.Room.Layers
	if p.scene != nil {
		p.scene.Dispose()
		p.scene = nil
	}
	p.mask = p.sourceMask
	if p.skipBlank {
		var err error
		p.mask, err = p.graphics.NonblankCells(p.set, p.region, p.sourceMask)
		if err != nil {
			p.message = err.Error()
			return
		}
	}
	plan, err := tileset.PlanSelection(p.cfg, p.set, p.region, p.mask, p.where)
	if err != nil {
		p.message = err.Error()
		return
	}
	g, _, err := plan.Manifest.Graphics()
	if err != nil {
		p.message = err.Error()
		return
	}
	p.graphics = g
	var layers tilemap.Layers
	if i := w.Map.Rooms.Active; i == 0 {
		layers, err = plan.Manifest.RoomLayers()
	} else {
		layers, err = plan.Manifest.Rooms[i-1].Layers(g)
	}
	if err != nil {
		p.message = err.Error()
		return
	}
	p.layers = layers
	p.valid = len(plan.Changes) > 0
	p.message = fmt.Sprintf("%d changed cells · %d free slots · Click to position · Enter to apply · Esc to cancel", len(plan.Changes), plan.Budget.Remaining)
}

func (w *workspace) updateSheetPlacement() {
	p, in := w.placing, w.Events
	bar := w.placementToolbar()
	action := ""
	if in.Pressed("cancel") {
		action = "cancel"
	} else if in.Pressed("confirm") {
		action = "apply"
	} else if in.Left.Clicked {
		for i, id := range placementActions {
			if in.Cursor.In(bar.CenteredButton(i, len(placementActions))) {
				action = id
			}
		}
	}
	switch action {
	case "skipBlank":
		p.skipBlank = !p.skipBlank
		w.previewPlacement()
	case "base", "scenery":
		p.where.Layer = action
		w.previewPlacement()
	case "cancel", "apply":
		if action == "apply" {
			if !p.valid {
				return
			}
			if err := w.installPlacementPatterns(p.graphics); err != nil {
				p.message = err.Error()
				return
			}
			w.Map.Room.RecordEdit()
			w.Map.Room.Layers = p.layers
			w.Logs.Success("MAP", "Placed sheet on "+p.where.Layer)
		}
		if p.scene != nil {
			p.scene.Dispose()
		}
		w.placing = nil
		if action == "cancel" {
			w.selectTab(shell.TilesTab)
		}
		w.PointerClaimed = true
	default:
		if p.UpdateViewport(in.Cursor, in.Left.Clicked, in.Left.Down) {
			return
		}
		if delta, held := p.Pan.Update(in, p.Panel.Viewport, in.Cursor); held {
			p.SetOffset(p.Offset.Sub(delta))
			return
		}
		p.ZoomByWheel(in.Cursor, in.WheelY)
		if at, ok := p.CellAt(in.Cursor); ok && in.Left.Clicked {
			p.where.X, p.where.Y = at.X, at.Y
			w.previewPlacement()
		}
	}
}

func (w *workspace) drawSheetPlacement(screen *ebiten.Image) {
	p := w.placing
	bar := w.placementToolbar()
	ui.FillRect(screen, bar.Bounds, theme.Panel)
	for i, id := range placementActions {
		r := bar.CenteredButton(i, len(placementActions))
		state := ui.SelectionState(p.where.Layer == id || id == "skipBlank" && p.skipBlank, w.Events.Cursor.In(r))
		if id == "apply" && !p.valid {
			state = ui.ButtonDisabled
		}
		w.tiles.DrawImportTool(screen, r, bar.Format, id, state)
	}
	title := fmt.Sprintf("%s · %s · %d × %d tiles at %d,%d · %d×", w.Map.RoomID(w.Map.Rooms.Active), p.where.Layer, p.region.Dx(), p.region.Dy(), p.where.X, p.where.Y, p.Zoom)
	view := theme.DrawCanvas(screen, w.Face.Source, p.Panel, title, p.message)
	if p.scene == nil {
		g := p.graphics
		var preview maps.Preview
		scene, sprites := preview.Raster(p.layers, g, w.actors.Library, w.Map.Room.MapPalettes(g), func(bool) bool { return true })
		draw.Draw(scene, scene.Bounds(), sprites, image.Point{}, draw.Over)
		p.scene = ebiten.NewImageFromImage(scene)
	}
	maps.DrawScaled(view, p.scene, p.ContentOrigin(), float64(p.Zoom))
	origin := p.ContentOrigin().Add(image.Pt(p.where.X, p.where.Y).Mul(p.CellSize()))
	selected := func(pt image.Point) bool { return pt.In(p.region) && (p.mask == nil || p.mask[pt]) }
	for y := p.region.Min.Y; y < p.region.Max.Y; y++ {
		for x := p.region.Min.X; x < p.region.Max.X; x++ {
			ui.DrawSelectedCell(view, origin.Sub(p.region.Min.Mul(p.CellSize())), p.CellSize(), image.Pt(x, y), selected)
		}
	}
	theme.DrawCanvasScrollbars(screen, p.Content())
	ui.CursorTarget(view, p.Content().Bounds, ebiten.CursorShapeCrosshair)
	p.Pan.Cursor(screen, p.Panel.Viewport)
}

func (w *workspace) commitMapBrush(g tile.Project) error {
	if _, err := w.checkSheet(g); err != nil {
		return err
	}
	return w.installPlacementPatterns(g)
}
func (w *workspace) installPlacementPatterns(g tile.Project) error {
	old, layout := w.tiles.Snapshot()
	if len(old.Tiles) == len(g.Tiles) {
		return nil
	}
	commit, err := w.tiles.PrepareRestore(history.TileState{Project: g, Layout: layout, Selected: w.tiles.SelectedTile()})
	if err != nil {
		return err
	}
	before := w.History.Checkpoint(history.Tiles)
	commit(false)
	w.History.Record(history.Tiles, *before)
	return nil
}
