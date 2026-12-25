package editor

import (
	"fmt"
	"image"
	"math"
	"strings"
	"time"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/marciodojr/mastersystem-design/internal/frontend/interaction"
	"github.com/marciodojr/mastersystem-design/internal/frontend/ui"
	"github.com/marciodojr/mastersystem-design/internal/romkit/tile"
	"github.com/marciodojr/mastersystem-design/internal/smsengine/gui/editor/actorview"
	"github.com/marciodojr/mastersystem-design/internal/smsengine/gui/editor/animations"
	"github.com/marciodojr/mastersystem-design/internal/smsengine/gui/editor/entities"
	mapeditor "github.com/marciodojr/mastersystem-design/internal/smsengine/gui/editor/maps"
	"github.com/marciodojr/mastersystem-design/internal/smsengine/gui/editor/shell"
	"github.com/marciodojr/mastersystem-design/internal/smsengine/gui/editor/sprites"
)

func (w *workspace) actorLayout() actorview.Layout {
	view := w.actorView()
	if w.Tab != shell.SpritesTab {
		toolbar, columns := w.Columns(ui.AssetListWidth, mapeditor.InspectorWidth(w.ContentBounds().Dx()))
		return actorview.Layout{View: view, Canvas: view.Canvas.Layout(columns.Center), Toolbar: toolbar.WithZoomGrid().WithoutZoom(), List: columns.Left, Right: columns.Right}
	}
	b := w.actors.Browser(view.Kind)
	height := b.Height
	if height == 0 {
		height = 108
	}
	reserve := 0
	if view.Kind == actorview.Animation && w.actors.SelectedAnimation() != nil {
		reserve = 148
	}
	bar, c, bottom := ui.LayoutArtworkRows(w.ContentBounds().Size(), height, 0, 240+reserve/2)
	var strip image.Rectangle
	if reserve != 0 {
		// Keep the preview usable while the library grows.
		strip = image.Rect(bottom.Min.X+8, c.Center.Max.Y-reserve+4, bottom.Max.X-8, c.Center.Max.Y)
		c.Center.Max.Y -= reserve
		c.Right.Max.Y -= reserve
		c.Left.Max.Y -= reserve
	}
	var tabs image.Rectangle
	if view.Kind == actorview.Sprite {
		tabs = ui.LayoutDocumentTabs(&c.Center, len(w.spriteTabs.ids))
	}
	l := actorview.Layout{Strip: strip, View: view, Tabs: tabs, Canvas: view.Canvas.Layout(c.Center), Toolbar: bar.WithZoomGrid().WithoutZoom(), List: c.Left, Right: c.Right, Bottom: bottom, Groups: w.spriteSource.Groups}
	if reserve > 0 && c.Center.Dy() < 250 {
		canvas := view.Canvas
		canvas.Padding = 5
		canvas.HeaderHeight = 23
		canvas.StatusHeight = 23
		l.Canvas = canvas.Layout(c.Center)
	}
	frames := 0
	if a := w.actors.SelectedAnimation(); a != nil {
		frames = len(a.Frames)
	}
	inspector := &w.actors.Inspectors[view.Kind]
	if view.Kind == actorview.Animation {
		l.Rows = w.animationEditor().ExplorerRows()
		list := &w.actors.Browsers[actorview.Animation]
		inspector.Layout(&l, 0, frames)
		if list.Reveal || list.LastSize != l.Right.Size() {
			for i, row := range l.Rows {
				if row.Index == w.actors.Animation && frames > 0 && !l.AnimationRow(i).In(l.Clip) {
					inspector.Reveal(l, l.AnimationRow(i))
					inspector.Layout(&l, 0, frames)
					break
				}
			}
			list.Reveal = false
			list.LastSize = l.Right.Size()
		}
		if frames > 0 {
			w.animationEditor().LayoutTrack(&l)
		}
	} else {
		inspector.Layout(&l, w.spriteSource.Height(c.Right), 0)
	}
	return l
}

func actorPanelButton(area image.Rectangle, top, column, columns int) image.Rectangle {
	return ui.PanelButtonBounds(area, top, column, columns, ui.PanelButtonHeight)
}

func actorListRow(layout actorview.Layout, index int) image.Rectangle {
	return actorPanelButton(layout.List, 36+index*(ui.PanelButtonHeight+ui.PanelButtonGap), 0, 1)
}

func actorListAction(layout actorview.Layout, index int) image.Rectangle {
	if !layout.Bottom.Empty() {
		return layout.BrowserButton(index)
	}
	top := layout.List.Dy() - ui.PanelPadding - (2-index/2)*ui.PanelButtonHeight - (1-index/2)*ui.PanelButtonGap
	return actorPanelButton(layout.List, top, index%2, 2)
}

func (w *workspace) blurActorSearch() {
	w.spriteSource.GroupSearch.Field.Blur()
	w.actors.FrameBrowser.Field.Blur()
	for i := range w.actors.Browsers {
		w.actors.Browsers[i].Field.Blur()
	}
}

func (w *workspace) actorSearching() bool {
	return w.Tab == shell.SpritesTab && (w.actors.Browsers[actorview.Animation].Field.Focused() || w.spriteSource.GroupSearch.Field.Focused() || w.actors.Browser(w.actorView().Kind).Field.Focused())
}

// actorNavigating excludes part moves, which own a history transaction.
func (w *workspace) actorNavigating(kind actorview.Kind) bool {
	e := &w.actors
	b := e.Browser(kind)
	return b.Resizing || b.Scroll.Dragging() || e.Inspectors[kind].Drag.Dragging() ||
		kind == actorview.Sprite && w.spriteSource.Picker().Browser.Dragging ||
		e.CanvasScroll.Dragging() || e.CanvasPan.Active()
}

func (w *workspace) updateActors(cursor image.Point) {
	editor, layout := &w.actors, w.actorLayout()
	if w.Tab == shell.EntitiesTab {
		editor.EntityTicks++
	} else if editor.AnimationMode && editor.Playing {
		// Handle Pause and edits against the pose on screen. A newly started
		// preview must also show its first tick for a full update.
		defer w.animationEditor().Advance()
	}
	if layout.View.Kind == actorview.Animation && editor.Field == "" && (editor.Track.Drag.Kind != "" || editor.Track.Scroll.Dragging()) {
		w.animationEditor().TrackInput(layout, cursor)
		return
	}
	clicked := w.Events.Left.Clicked
	pressed := w.Events.Left.Down
	wheel := w.Events.WheelY
	if layout.View.Kind == actorview.Sprite && editor.Dragging {
		w.handleActorTool(cursor, layout, false)
		return
	}
	// Keep a grabbed scrollbar or divider ahead of the surface it crosses,
	// including the release over a different panel.
	if w.Tab == shell.SpritesTab && w.actorNavigating(layout.View.Kind) {
		inspector := &editor.Inspectors[layout.View.Kind]
		browser := editor.Browser(layout.View.Kind)
		switch {
		case w.Events.Pressed("cancel"):
			w.cancelActorNavigation()
			return
		case inspector.Drag.Dragging():
			inspector.Handle(layout, w.Events, cursor)
			return
		case browser.Resizing || browser.Scroll.Dragging():
			w.handleActorBrowser(cursor, layout)
			return
		case layout.View.Kind == actorview.Sprite && w.spriteSource.Picker().Browser.Dragging:
			w.spriteEditor().HandleSource(cursor, layout)
			return
		}
		// Canvas gestures continue through updateActorPan below.
	}
	if clicked && w.Tab == shell.SpritesTab {
		if !cursor.In(layout.AnimationSearch()) || !cursor.In(layout.Clip) {
			editor.Browsers[actorview.Animation].Field.Blur()
		}
		if !cursor.In(layout.Bottom) {
			editor.Browser(layout.View.Kind).Field.Blur()
		}
		if !cursor.In(layout.Right) {
			w.spriteSource.GroupSearch.Field.Blur()
		}
	}
	if w.Tab == shell.SpritesTab && !editor.AnimationMode && editor.Field == "" {
		if !w.spriteSource.Picker().Filter.Open && w.spritePaletteMenu(nil, layout, cursor, clicked) {
			return
		}
		if w.spriteEditor().HandleSetMenu(cursor, layout) {
			return
		}
		if w.Events.Pressed("cancel") && !w.actorSearching() {
			w.spriteEditor().ClearPick()
			return
		}
		if !w.actorNavigating(layout.View.Kind) && (clicked || wheel != 0) && w.spriteTabBar(nil, layout, cursor) {
			return
		}
		// A hovered overview must not swallow Escape or focused search input.
		navigate := !w.actorSearching() || wheel != 0 || w.Events.WheelX != 0
		if navigate && !w.Events.Pressed("cancel") && !w.Events.Pressed("sprite.select_parts") && w.spriteEditor().Navigate(cursor, layout) {
			return
		}
	}
	if w.Tab == shell.EntitiesTab && w.entityEditor().UpdatePicker(cursor, layout, clicked, wheel) {
		return
	}
	if editor.Field == "" {
		zoom, hidden := &editor.Zoom, &editor.HideGrid
		if w.Tab == shell.EntitiesTab {
			zoom, hidden = &editor.EntityZoom, &editor.EntityGridHidden
		} else if editor.AnimationMode {
			zoom = &editor.AnimationZoom
		}
		if *zoom == 0 {
			*zoom = actorview.DefaultZoom
		}
		if clicked && cursor.In(layout.GridButton()) {
			*hidden = !*hidden
			return
		}
		scrollX, scrollY, zoomWheel := w.Events.CanvasWheelAt(cursor, layout.Canvas.Viewport)
		if next := ui.ZoomByWheel(*zoom, zoomWheel); next != *zoom {
			origin, _ := w.actorViewport(layout.Canvas, *zoom)
			// Negative offsets belong to the pixel on the left or above.
			// Truncating toward zero can cross the origin when zooming out.
			scale := func(n int) int { return int(math.Floor(float64(n*next) / float64(*zoom))) }
			delta := cursor.Sub(origin)
			position := image.Pt(scale(delta.X), scale(delta.Y))
			center := layout.Canvas.Viewport.Min.Add(layout.Canvas.Viewport.Size().Div(2))
			*w.actorPan() = center.Add(position).Sub(cursor)
			*zoom = next
		}
		if !(layout.View.Kind == actorview.Sprite && editor.Fit) && w.updateActorPan(layout.Canvas, *zoom, cursor, clicked, pressed, scrollX, scrollY) {
			editor.Dragging = false
			return
		}
	}
	if editor.Field != "" {
		switch {
		case w.Events.Pressed("cancel"):
			editor.Field = ""
		case w.Events.Pressed("confirm"):
			w.finishActorField()
		default:
			bounds := actorInputBounds(layout)
			if !editor.InputField.Focused() {
				editor.InputField.Focus(editor.Input)
			}
			if editor.Field == "sprite name" || editor.Field == "animation name" {
				value, err := w.EditLine(&editor.InputField, bounds, cursor, clicked && cursor.In(bounds), editor.Input, 96)
				if err != nil {
					w.warnSprite(err)
					return
				}
				editor.Input = value
			} else {
				editor.Input, _ = ui.EditTextInput(w.Face.Source, &editor.InputField, w.Events, bounds, cursor, clicked && cursor.In(bounds), editor.Input, 96, nil)
			}
		}
		return
	}
	if w.Tab == shell.SpritesTab {
		if clicked && cursor.In(layout.List) {
			for i := range 2 {
				if cursor.In(ui.ToolButtonBounds(layout.List, i)) && editor.AnimationMode != (i == 1) {
					editor.AnimationMode = i == 1
					editor.PreviewPalette = 0
					editor.Playing = false
					editor.Dragging = false
					editor.MovePose = false
					editor.Browsers[i].Reveal = true
					w.spriteSource.Picker().Browser.Dragging = false
				}
			}
			return
		}
		if editor.AnimationMode && w.animationEditor().Explore(nil, layout, cursor) {
			return
		}
		if editor.AnimationMode && clicked && cursor.In(layout.Toolbar.Bounds) {
			if w.animationEditor().Tools(nil, layout, cursor) {
				return
			}
			for i := range actorview.ActorLibrary {
				if cursor.In(layout.BrowserButton(i)) {
					w.animationLibraryAction(i, layout)
					return
				}
			}
		}
		if editor.AnimationMode && !w.actorSearching() && w.animationEditor().TrackInput(layout, cursor) {
			return
		}
		if w.handleActorBrowser(cursor, layout) {
			return
		}
		if !editor.AnimationMode {
			tool := w.spriteEditor()
			if tool.HandleSource(cursor, layout) {
				return
			}
			if w.Events.Pressed("sprite.select_parts") {
				tool.SelectTool(!editor.SelectParts)
				return
			}
		}
		if editor.Inspectors[layout.View.Kind].Handle(layout, w.Events, cursor) {
			return
		}
	} else if cursor.In(layout.List) {
		editor.ListOffset = min(max(0, editor.ListOffset-int(wheel)), max(0, len(editor.Library.Entities)-actorListHeight(layout)))
		if clicked {
			w.clickActorLibrary(cursor, layout)
			return
		}
	}
	w.handleActorTool(cursor, layout, clicked)
	if editor.Field != "" {
		editor.InputField.Focus(editor.Input)
	}
}

// A stamp on empty space commits on press. An occupied cell waits for
// release to distinguish a click from a move. Protect both from double clicks.
func (w *workspace) handleActorTool(cursor image.Point, layout actorview.Layout, clicked bool) {
	stamp := layout.View.Kind == actorview.Sprite && cursor.In(layout.Canvas.Viewport) &&
		w.spriteSource.Groups && w.spriteSource.Active()
	w.actorTool().Handle(cursor, layout, clicked)
	if stamp && !w.spriteSource.Active() {
		w.dismissClick.Start(time.Now(), w.Events.Cursor)
	}
}

func actorListHeight(layout actorview.Layout) int {
	available := actorListAction(layout, 0).Min.Y - actorListRow(layout, 0).Min.Y
	return max(1, available/(ui.PanelButtonHeight+ui.PanelButtonGap))
}

func (w *workspace) clickActorLibrary(point image.Point, layout actorview.Layout) {
	if w.Tab == shell.SpritesTab {
		w.clickCards(point, layout)
		return
	}
	editor := &w.actors
	index := (point.Y-actorListRow(layout, 0).Min.Y)/(ui.PanelButtonHeight+ui.PanelButtonGap) + editor.ListOffset
	if index >= editor.ListOffset && index < len(editor.Library.Entities) && index < editor.ListOffset+actorListHeight(layout) && point.In(actorListRow(layout, index-editor.ListOffset)) {
		editor.Entity = index
		return
	}
	action := ""
	for i, button := range actorview.ActorLibrary {
		if point.In(actorListAction(layout, i)) {
			action = button.Action
		}
	}
	if action == "" {
		return
	}
	w.actorTool().EditLibrary(action)
}

func (w *workspace) finishActorField() {
	e := &w.actors
	value := strings.TrimSpace(e.Input)
	field := e.Field
	name := field == "sprite name" || field == "animation name"
	if name && value == "" {
		if field == "animation name" {
			w.warnSprite(fmt.Errorf("enter an animation name or press Esc to cancel"))
		} else {
			w.warnSprite(fmt.Errorf("enter a sprite name or press Esc to cancel"))
		}
		return
	}
	e.Field = ""
	if w.actorTool().FinishField(field, value) {
		if name {
			b := &e.Browsers[w.actorView().Kind]
			if matches := actorNameFilter(b.Query); !matches(value) {
				b.Query = ""
			}
			b.Reveal = true
		}
		return
	}
	if field == "frame duration" {
		e.Field = field
		e.InputField.SelectAll(e.Input)
		return
	}
	w.Logs.Warn(fmt.Errorf("invalid value for %s", field))
}

func (w *workspace) drawActors(screen *ebiten.Image) {
	e, layout := &w.actors, w.actorLayout()
	ui.FillRect(screen, layout.Toolbar.Bounds, theme.Panel)
	ui.FillRect(screen, layout.List, theme.Panel)
	ui.FillRect(screen, layout.Right, theme.Panel)
	var headerHint, statusHint string
	title, status := layout.View.Title, strings.ReplaceAll(layout.View.Status, "{remove}", interaction.Shortcut("sprite.delete_part").Primary())
	if layout.View.Kind == actorview.Sprite {
		if sp := e.SelectedSprite(); sp != nil {
			headerHint = sp.Name
			size := sp.Bounds().Size()
			scale := fmt.Sprintf("%d×", e.Zoom)
			if e.Fit {
				scale = "Fit"
			}
			title = fmt.Sprintf("%s  ·  %d × %d px  ·  %s", w.Short(sp.Name, layout.Canvas.Header.Dx()-268), size.X, size.Y, scale)
		} else {
			status = "Choose a source, then + to create a sprite"
		}
		if e.MovePose && e.SelectedSprite() != nil {
			status = "Move pose · Drag any part to move all parts"
		} else if (e.SelectParts || !layout.Groups && e.Pattern < 0) && e.SelectedSprite() != nil {
			status = w.spriteEditor().SelectionStatus()
		} else if layout.Groups && e.SelectedSprite() != nil {
			status = "Choose a group · click to stamp"
			if w.spriteSource.Active() {
				status = "Stamp or replace · + from group · Esc clears"
				if err := w.spriteSource.Availability(); err != nil {
					status = w.Short(err.Error(), layout.Canvas.Status.Dx())
				}
			}
		}
		status = w.spriteEditor().CanvasStatus(layout.Canvas, status)
	} else if layout.View.Kind == actorview.Animation {
		if a := e.SelectedAnimation(); a != nil {
			headerHint = a.Name
			title = fmt.Sprintf("%s  ·  %s  ·  %s", w.Short(a.Name, layout.Canvas.Header.Dx()-184), actorview.Count(len(a.Frames), "frame"), actorview.Count(int(a.Duration()), "tick"))
			frame := a.Frames[e.Frame]
			sp, _ := e.Library.Sprite(frame.Sprite)
			statusHint = sp.Name
			status = fmt.Sprintf("Frame %d of %d  ·  %s  ·  %s", e.Frame+1, len(a.Frames), w.Short(sp.Name, layout.Canvas.Status.Dx()-206), actorview.Count(int(frame.Ticks), "tick"))
			if layout.Canvas.Header.Dx() < 360 {
				title = fmt.Sprintf("%s · %d frames · %d t", w.Short(a.Name, layout.Canvas.Header.Dx()-136), len(a.Frames), a.Duration())
				status = fmt.Sprintf("F%d/%d · %s · %d t", e.Frame+1, len(a.Frames), w.Short(sp.Name, layout.Canvas.Status.Dx()-128), frame.Ticks)
			}
			if e.Playing || e.PreviewTicks != 0 {
				shown, _ := e.Library.Sprite(a.FrameAt(e.PreviewTicks))
				statusHint = shown.Name
				status = fmt.Sprintf("Tick %d · F%d · %s", e.PreviewTicks, e.Frame+1, w.Short(shown.Name, layout.Canvas.Status.Dx()-132))
			}
		} else {
			status = "Select sprites below, then click + to create an animation"
			if e.Track.Closed {
				status = "Open an animation on the right or create one below"
			}
			if e.SelectedSprite() == nil {
				status = "Create a sprite first"
			}
		}
		if e.Field == "animation name" {
			status, statusHint = "Enter to confirm · Esc to cancel animation name", ""
		}
	}
	panel := layout.Canvas
	if layout.View.Kind == actorview.Sprite {
		panel.Header.Max.X -= 116
	}
	view := theme.DrawCanvas(screen, w.Face.Source, panel, title, status)
	ui.Hint(screen, panel.Header, headerHint)
	ui.Hint(screen, panel.Status, statusHint)
	e.CanvasPan.Cursor(screen, layout.Canvas.Viewport)
	if w.Tab == shell.SpritesTab {
		b := e.Browser(layout.View.Kind)
		switch {
		case b.Resizing:
			ui.CaptureCursor(ebiten.CursorShapeNSResize)
		case e.Dragging || w.actorNavigating(layout.View.Kind):
			ui.CaptureCursor(ebiten.CursorShapePointer)
		}
	}
	grid := layout.GridButton()
	hidden := e.HideGrid
	if w.Tab == shell.SpritesTab {
		for i, mode := range []*actorview.Definition{&actorview.SpriteView, &actorview.AnimationView} {
			r := ui.ToolButtonBounds(layout.List, i)
			state := ui.SelectionState(mode == layout.View, ui.Hovered(screen, r))
			hint := mode.ModeHint
			if mode != layout.View && e.Field != "" {
				state = ui.ButtonDisabled
				hint = "Enter to confirm or Esc to cancel " + e.Field
			} else if mode.Kind == actorview.Animation {
				if sp := e.FrameSource(); sp != nil {
					hint += " · Frame source: " + sp.Name
				}
			} else if sp := e.SelectedSprite(); sp != nil {
				hint += " · " + sp.Name
			}
			theme.DrawActionButtonWithIcon(screen, w.Face.Source, r, mode.Title, mode.Title, state)
			ui.Hint(screen, r, hint)
		}
		w.drawActorBrowser(screen, layout)
		if e.AnimationMode {
			for i, c := range actorview.ActorLibrary {
				if c.Action == "create" {
					continue
				}
				r := layout.BrowserButton(i)
				hint, enabled := w.animationCommand(c, layout)
				state := ui.SelectionState(false, ui.Hovered(screen, r))
				if !enabled {
					state = ui.ButtonDisabled
				}
				theme.DrawActionFormat(screen, w.Face.Source, r, ui.IconOnly, hint, c.Icon, state)
				ui.Hint(screen, r, hint)
			}
		}
	} else {
		hidden = e.EntityGridHidden
		w.Label(screen, layout.View.Title, layout.List.Min.X+ui.PanelPadding, layout.List.Min.Y+ui.PanelPadding, theme.Text)
		for i := e.ListOffset; i < min(len(e.Library.Entities), e.ListOffset+actorListHeight(layout)); i++ {
			name := e.Library.Entities[i].Name
			w.Button(screen, actorListRow(layout, i-e.ListOffset), w.Short(name, 140), i == e.Entity)
			ui.Hint(screen, actorListRow(layout, i-e.ListOffset), "Select "+name)
		}
		for i, button := range actorview.ActorLibrary {
			w.Button(screen, actorListAction(layout, i), button.Label, false)
			ui.Hint(screen, actorListAction(layout, i), button.Hint)
		}
	}
	theme.DrawGridFormat(screen, w.Face.Source, grid, ui.IconOnly, !hidden, w.DrawCursor(screen).In(grid))
	w.actorTool().Render(screen, view, layout)
	w.spriteTabBar(screen, layout, w.DrawCursor(screen))
	if layout.View.Kind == actorview.Animation && e.Track.Draft.Kind != "" {
		w.animationEditor().Modal(screen, w.ContentBounds().Size())
	}
	if layout.View.Kind == actorview.Sprite {
		w.spritePaletteMenu(screen, layout, image.Point{}, false)
	}
	if e.Field != "" {
		field := actorInputBounds(layout)
		theme.DrawTextInput(screen, w.Face.Source, field, e.InputField, e.Input, "", true)
		ui.Hint(screen, field, "Edit "+e.Field)
		w.Label(screen, e.Field+" · Enter to apply", field.Min.X, field.Max.Y+4, theme.Text)
	}
}

func actorInputBounds(layout actorview.Layout) image.Rectangle {
	area := layout.Canvas.Viewport.Inset(ui.PanelPadding)
	return image.Rect(area.Min.X, area.Min.Y, min(area.Min.X+360, area.Max.X), area.Min.Y+36)
}

func (w *workspace) spritePalette(graphics tile.Project) [tile.Colors]byte {
	return w.Map.Room.MapPalettes(graphics)[1]
}

func (w *workspace) actorView() *actorview.Definition {
	if w.Tab == shell.EntitiesTab {
		return &actorview.EntityView
	}
	if w.actors.AnimationMode {
		return &actorview.AnimationView
	}
	return &actorview.SpriteView
}

// Each actor tool uses the same list, history, viewport and text input.
type actorTool interface {
	Handle(image.Point, actorview.Layout, bool)
	EditLibrary(string)
	FinishField(string, string) bool
	Render(*ebiten.Image, *ebiten.Image, actorview.Layout)
}

func (w *workspace) actorTool() actorTool {
	switch w.actorView().Kind {
	case actorview.Entity:
		return w.entityEditor()
	case actorview.Animation:
		return w.animationEditor()
	default:
		return w.spriteEditor()
	}
}

func (w *workspace) actorHost() actorview.Host {
	return actorview.Host{
		Events: w.Events, Cursor: w.Events.Cursor.Sub(w.ContentBounds().Min),
		State: &w.actors, Face: w.Face,
		Warn: w.Logs.Warn, Label: w.Label, Button: w.Button, Short: w.Short,
		Viewport: w.actorViewport, Palette: w.spritePalette,
		Graphics: w.tiles.Snapshot,
	}
}

// Show the reason directly so the dependency ID fits in the compact footer.
// Keep the structured event and full detail in Log.
func (w *workspace) warnSprite(err error) {
	w.Logs.Warn(err)
	w.Logs.Latest.Footer = err.Error()
}

func (w *workspace) spriteEditor() sprites.Editor {
	host := w.actorHost()
	host.Warn = w.warnSprite
	host.Palette = w.spritePreviewColors
	return sprites.Editor{Host: host, Source: &w.spriteSource, PreviewOpen: w.palettes.Menu != 0}
}

func (w *workspace) animationEditor() animations.Editor {
	host := w.actorHost()
	host.Warn = w.warnSprite
	return animations.Editor{Host: host}
}

func (w *workspace) entityEditor() entities.Editor {
	host := w.actorHost()
	host.ListHeight = actorListHeight(w.actorLayout())
	return entities.Editor{Host: host, PrepareChange: w.prepareEntityChange}
}

// A definition in use cannot change kind or be deleted. Discard obsolete
// history only after checking every room.
func (w *workspace) prepareEntityChange(id string) (string, bool) {
	for i := range w.Map.RoomCount() {
		for _, p := range w.Map.RoomAt(i).Placements {
			if p.DefinitionID == id {
				return p.ID, true
			}
		}
	}
	for i := range w.Map.RoomCount() {
		w.Map.RoomAt(i).ForgetDefinitionHistory(id)
	}
	return "", false
}
