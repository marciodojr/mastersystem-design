package sprites

import (
	"fmt"
	"image"
	"slices"
	"strings"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/marciodojr/mastersystem-design/internal/frontend/ui"
	"github.com/marciodojr/mastersystem-design/internal/romkit/actor"
	"github.com/marciodojr/mastersystem-design/internal/romkit/tile"
	"github.com/marciodojr/mastersystem-design/internal/smsengine/gui/editor/actorview"
	"github.com/marciodojr/mastersystem-design/internal/smsengine/gui/editor/groupgrid"
	"github.com/marciodojr/mastersystem-design/internal/smsengine/gui/editor/view"
)

type group struct {
	tile.SheetGroup
	set   tile.SetID
	sheet string
}

// Picker keeps the two sources' navigation and image caches independent.
type Picker struct {
	Browser           groupgrid.Browser
	Filter            view.TileSetFilter
	filtered          []int
	zoom, visibleRows int
	dirty             bool
}

// Source holds only session state. Named groups include pose-only rectangles;
// single tiles use the existing actor pattern slot, not the sheet cell index.
type Source struct {
	groups, tiles Picker
	Groups        bool
	initialized   bool
	choices       []group
	GroupSearch   actorview.Search
	selected      int
	parts         []actor.Part
	err           error
}

func (s *Source) Picker() *Picker {
	if s.Groups {
		return &s.groups
	}
	return &s.tiles
}

func (s *Source) Reset() {
	s.groups.Browser.Dispose()
	s.tiles.Browser.Dispose()
	*s = Source{}
}

func (w Editor) RefreshSource(p tile.Project) {
	s := w.Source
	var previous group
	if s.Active() {
		previous = s.choices[s.selected]
	}
	s.choices = s.choices[:0]
	if p.Catalog != nil {
		for _, set := range p.Catalog.Sets {
			sheet, _ := p.SheetFor(set.ID)
			for _, g := range sheet.Groups {
				s.choices = append(s.choices, group{g, set.ID, set.Name})
			}
		}
	}
	if !s.initialized || len(s.choices) == 0 {
		s.Groups = len(s.choices) > 0
	}
	s.initialized = true
	for _, picker := range []*Picker{&s.groups, &s.tiles} {
		if picker.zoom == 0 {
			picker.zoom = groupgrid.DefaultZoom
		}
		picker.Filter.Open = false
		if picker.Filter.Set != 0 && !slices.ContainsFunc(view.TileSetChoices(p), func(set tile.TileSet) bool {
			return set.ID == picker.Filter.Set
		}) {
			picker.Filter = view.TileSetFilter{}
		}
	}
	s.filterGroups()
	w.filterTiles(p, len(s.tiles.filtered) == 0)
	s.choose(p, slices.IndexFunc(s.choices, func(g group) bool { return g.set == previous.set && g.ID == previous.ID }))
}

func (s *Source) Active() bool      { return s.selected >= 0 && s.selected < len(s.choices) }
func (s *Source) name(i int) string { g := s.choices[i]; return g.Name + " · " + g.sheet }
func (s *Source) filterGroups() {
	b := &s.groups
	b.dirty = true
	b.filtered = groupgrid.Filter(b.filtered, s.GroupSearch.Query, len(s.choices), func(i int) string {
		return s.choices[i].Name
	})
	if set := b.Filter.Set; set != 0 {
		b.filtered = slices.DeleteFunc(b.filtered, func(i int) bool { return s.choices[i].set != set })
	}
}

// The picker indexes original project slots, never ordinals within a set.
func (w Editor) filterTiles(p tile.Project, changedSet bool) {
	b := &w.Source.tiles
	b.dirty = true
	b.filtered = p.AppendSetSlots(b.filtered[:0], b.Filter.Set, len(p.Tiles))
	// A cleared brush stays clear on tab changes and graphics refresh.
	if (changedSet || w.State.Pattern >= 0) && !slices.Contains(b.filtered, w.State.Pattern) {
		w.State.Pattern = -1
		if len(b.filtered) > 0 {
			w.State.Pattern = b.filtered[0]
		}
		b.Browser.ResetScroll()
	}
}

// TileAvailability uses the same bank resolution for Create and canvas placement.
// Store the project slot, even when export will use an identical low pattern.
func (w Editor) TileAvailability() error {
	slot := w.State.Pattern
	if slot < 0 {
		if len(w.Source.tiles.filtered) == 0 {
			return fmt.Errorf("choose a set with project tiles")
		}
		return fmt.Errorf("choose a tile to place")
	}
	if _, ok := actor.SpriteSlot(w.Graphics().Tiles, slot); !ok {
		return fmt.Errorf("tile %d needs matching artwork in slots 0–255", slot)
	}
	return nil
}

func (w Editor) sourceIndex() int {
	if w.Source.Groups {
		return w.Source.selected
	}
	return w.State.Pattern
}

func (s *Source) choose(p tile.Project, i int) {
	s.selected = i
	s.parts, s.err = nil, nil
	if s.Active() {
		s.parts, s.err = s.resolve(p)
	}
}
func (s *Source) resolve(p tile.Project) ([]actor.Part, error) {
	if !s.Active() {
		return nil, fmt.Errorf("select a group or switch to Tiles")
	}
	g := s.choices[s.selected]
	return actor.GroupParts(p, g.set, g.ID)
}
func (s *Source) Name() string {
	if s.Active() {
		return s.choices[s.selected].Name
	}
	return "Groups"
}

const (
	previewTop = ui.PanelButtonHeight + ui.PanelButtonGap
	costHeight = 22
)

func previewHeight(height int) int {
	if height < 400 {
		return 36
	}
	return 56
}

// Reserve full pictures and the cost line before the inspector lays out its
// sections. A taller inspector can show more rows without changing cell size.
func (s *Source) Height(right image.Rectangle) int {
	width := right.Dx() - 2*(ui.PanelPadding+ui.PanelButtonGap)
	panel := image.Rect(0, 0, width, groupgrid.PreferredHeight(width, 0))
	cell := groupgrid.New(panel, s.Picker().zoom).Cell
	header := previewTop + previewHeight(right.Dy()) + 2*ui.PanelButtonGap + groupgrid.SearchHeight + costHeight
	if right.Dy() < 400 {
		return header + 2*cell
	}
	// Keep the usual four rows at the default zoom on a tall inspector.
	// Sprite details can fold when the full palette would displace them.
	space := actorview.SpriteSourceSpace(right.Dy()) - header
	if right.Dy() >= 500 {
		space = max(space, 4*groupgrid.New(panel, groupgrid.DefaultZoom).Cell)
	}
	space = min(panel.Dy(), space)
	return header + max(1, space/cell)*cell
}

type PickerRow struct {
	groupgrid.SearchRow
	Set ui.Dropdown
}

func (w Editor) PickerBounds(l actorview.Layout) (PickerRow, groupgrid.Layout) {
	s := w.Source.Picker()
	r := l.Panels[0].Content
	row := PickerRow{SearchRow: groupgrid.SearchBounds(r, r.Min.Y+previewTop+previewHeight(l.Right.Dy())+ui.PanelButtonGap)}
	set := row.Search
	if w.Source.Groups {
		// Leave space for “Find group” even in the narrow inspector.
		set.Max.X = min(set.Min.X+ui.ToolbarDropdownWidth, set.Max.X-76-ui.ToolbarButtonGap)
		row.Search.Min.X = set.Max.X + ui.ToolbarButtonGap
	} else {
		row.Search = image.Rectangle{}
	}
	row.Set = ui.NewDropdown(set).WithRowLimit(max(1, (l.Clip.Max.Y-set.Max.Y)/ui.DropdownRowHeight))
	r.Min.Y = row.Grid.Max.Y + ui.PanelButtonGap
	r.Max.Y -= costHeight
	full := r
	full.Max.Y = full.Min.Y + groupgrid.PreferredHeight(full.Dx(), 0)
	grid := groupgrid.New(full, s.zoom).ClipRows(r)
	// When resizing to fewer rows, keep a visible choice onscreen.
	// Zoom has its own pointer anchor, so do not override that scroll.
	if grid.Rows < s.visibleRows {
		if i := slices.Index(s.filtered, w.sourceIndex()); i >= 0 {
			selectedRow := i / grid.Columns
			if selectedRow < s.Browser.PickerRow+s.visibleRows {
				s.Browser.PickerRow = max(s.Browser.PickerRow, selectedRow-grid.Rows+1)
			}
		}
	}
	s.visibleRows = grid.Rows
	return row, grid
}

// HandleSetMenu captures the open list before the canvas and inspector.
func (w Editor) HandleSetMenu(cursor image.Point, l actorview.Layout) bool {
	s := w.Source
	b := s.Picker()
	in := w.Events
	if l.Panels[0].Body.Empty() || !b.Filter.Open && !in.Left.Clicked {
		return false
	}
	row, grid := w.PickerBounds(l)
	if !b.Filter.Open && !cursor.In(row.Set.Trigger().Intersect(l.Clip)) {
		return false
	}
	s.GroupSearch.Field.Blur()
	if in.Pressed("cancel") || in.Right.Clicked || in.Left.Clicked && !cursor.In(l.Clip) {
		b.Filter.Open = false
		return true
	}
	p := w.Graphics()
	if cursor.In(l.Clip) {
		b.Filter.ScrollMenu(row.Set, cursor, p, in.WheelY)
	}
	if in.Left.Clicked && b.Filter.ClickMenu(cursor, row.Set, p) {
		if s.Groups {
			s.filterGroups()
			if s.Active() && b.Filter.Set != 0 && s.choices[s.selected].set != b.Filter.Set {
				s.choose(p, -1)
			}
		} else {
			w.filterTiles(p, true)
		}
		w.revealSource(grid)
	}
	return true
}

func (w Editor) revealSource(grid groupgrid.Layout) {
	b := w.Source.Picker()
	b.Browser.ResetScroll()
	if index := slices.Index(b.filtered, w.sourceIndex()); index >= 0 {
		b.Browser.PickerRow = max(0, index/grid.Columns-grid.Rows+1)
	}
}

// HandleSource runs before inspector scrolling so wheel and zoom over the
// pictures behave just like Map and Tiles. Keep all input panel-local.
func (w Editor) HandleSource(cursor image.Point, l actorview.Layout) bool {
	source := w.Source
	s := source.Picker()
	if l.Panels[0].Body.Empty() {
		source.GroupSearch.Field.Blur()
		return false
	}
	in := w.Events
	row, grid := w.PickerBounds(l)
	query := source.GroupSearch.Query
	if source.Groups && source.GroupSearch.Update(w.Face.Source, in, cursor, row.Search.Intersect(l.Clip)) {
		if query != source.GroupSearch.Query {
			source.filterGroups()
			if strings.TrimSpace(source.GroupSearch.Query) == "" {
				w.revealSource(grid)
			} else {
				s.Browser.ResetScroll()
			}
		}
		return true
	}
	s.Browser.Clamp(grid, len(s.filtered))
	click := in.Left.Clicked && cursor.In(l.Clip)
	if s.Browser.Drag(cursor, click, in.Left.Down, s.Browser.Scrollbar(grid, len(s.filtered))) {
		return true
	}
	if s.Browser.Wheel(in, cursor, l.Clip, grid, len(s.filtered), s.zoom, func(z int) groupgrid.Layout {
		s.visibleRows = 0
		s.zoom = z
		_, next := w.PickerBounds(l)
		return next
	}) {
		return true
	}
	if click && cursor.In(row.Grid) {
		s.Browser.HideGrid = !s.Browser.HideGrid
		return true
	}
	if click && cursor.In(grid.Bounds) && cursor.In(grid.Panel) {
		index := grid.Index(cursor, s.Browser.PickerRow)
		if index < len(s.filtered) {
			w.SelectTool(false)
			w.State.MovePose = false
			if source.Groups {
				source.choose(w.Graphics(), s.filtered[index])
			} else {
				w.State.Pattern = s.filtered[index]
			}
		}
		return true
	}

	return false
}

func (w Editor) drawSource(screen *ebiten.Image, l actorview.Layout, p tile.Project, palette [tile.Colors]byte) {
	s := w.Source
	b := s.Picker()
	r := l.Panels[0].Content
	row, grid := w.PickerBounds(l)
	pair := tile.PalettePair{1: palette}
	items := groupgrid.Items{Slots: b.filtered, Selected: w.sourceIndex(), Colors: pair, Dirty: b.dirty}
	preview := groupgrid.Preview{Colors: pair, Transform: tile.Identity}
	toggle, label := "Toggle tile borders", "1 part · 8 × 8 px"
	if s.Groups {
		toggle, label = "Toggle group borders", s.groupCost()
		s.groupPictures(&items, &preview, p)
	} else {
		tilePictures(&items, &preview, p)
		if len(b.filtered) == 0 {
			label = "No project tiles in this set"
		} else if err := w.TileAvailability(); err != nil {
			label = err.Error()
		} else {
			label = fmt.Sprintf("Next tile %d · 1 part · 8 × 8 px", items.Selected)
		}
	}
	left, right := groupgrid.PreviewBounds(r.Add(image.Pt(0, previewTop)), previewHeight(l.Right.Dy()))
	if !s.Groups && items.Selected < 0 {
		hint := "Choose a tile"
		if len(b.filtered) == 0 {
			hint = "Choose another set"
		}
		theme.DrawCaption(screen, w.Face.Source, left, hint)
	} else {
		b.Browser.DrawPreview(screen, theme, w.Face.Source, left, right, preview, b.dirty, func() groupgrid.Source { src, _ := items.Picture(items.Selected); return src })
	}
	if s.Groups {
		theme.DrawTextInput(screen, w.Face.Source, row.Search, s.GroupSearch.Field, s.GroupSearch.Query, l.View.GroupSearch, true)
	}
	b.Browser.DrawGridToggle(screen, theme, w.Face.Source, row.Grid, toggle)
	b.Browser.Clamp(grid, len(b.filtered))
	if visible := screen.Bounds().Intersect(grid.Panel); !visible.Empty() {
		b.Browser.Draw(screen.SubImage(visible).(*ebiten.Image), theme, grid, items)
		b.dirty = false
	}
	cost := image.Rect(r.Min.X, r.Max.Y-costHeight, r.Max.X, r.Max.Y)
	theme.DrawCaption(screen, w.Face.Source, cost, w.Short(label, cost.Dx()))
	ui.Hint(screen, cost, label)
	b.Filter.DrawMenu(screen, w.Face.Source, row.Set, p)
}

func tilePictures(items *groupgrid.Items, preview *groupgrid.Preview, p tile.Project) {
	cell := tile.Sheet{Columns: 1, Rows: 1, Cells: []tile.SheetCell{{}}}
	region := image.Rect(0, 0, 1, 1)
	items.Picture = func(i int) (groupgrid.Source, image.Rectangle) {
		return groupgrid.Source{Sheet: cell, Pixels: p.Tiles[i : i+1], Sprite: true}, region
	}
	items.Hint = func(i int) string { return fmt.Sprintf("Tile %d · %s · 8 × 8 px", i, p.SetForSlot(i).Name) }
	if i := items.Selected; i >= 0 && i < len(p.Tiles) {
		preview.Name, preview.SetName, preview.Region = fmt.Sprintf("Tile %d", i), p.SetForSlot(i).Name, region
	}
}

func (s *Source) groupPictures(items *groupgrid.Items, preview *groupgrid.Preview, p tile.Project) {
	sources := map[tile.SetID]groupgrid.Source{}
	items.Picture = func(i int) (groupgrid.Source, image.Rectangle) {
		g := s.choices[i]
		if _, ok := sources[g.set]; !ok {
			sheet, _ := p.SheetFor(g.set)
			pixels, _ := p.SheetPixels(g.set)
			sources[g.set] = groupgrid.Source{Sheet: sheet, Pixels: pixels, Sprite: true}
		}
		return sources[g.set], g.Bounds()
	}
	items.Hint = func(i int) string {
		hint := groupgrid.ThumbnailHint(s.name(i), s.choices[i].Bounds())
		if s.choices[i].PoseOnly {
			hint += " · Pose only"
		}
		return hint
	}
	if s.Active() {
		g := s.choices[s.selected]
		preview.Name, preview.SetName, preview.Region = g.Name, g.sheet, g.Bounds()
	}
}

func (s *Source) groupCost() string {
	switch {
	case len(s.choices) == 0:
		return "Create a group in Tiles or use Tiles here"
	case len(s.groups.filtered) == 0:
		if s.Active() {
			return "No matches · selected group retained"
		}
		return "No matching groups"
	case s.err != nil:
		return s.err.Error()
	case s.Active():
		return fmt.Sprintf("%s · peak %d per scanline", actorview.Count(len(s.parts), "part"), actor.PeakParts(s.parts))
	}
	return "Choose a group to stamp"
}

func (s *Source) Availability() error {
	if !s.Active() {
		return fmt.Errorf("select a group or switch to Tiles")
	}
	return s.err
}
