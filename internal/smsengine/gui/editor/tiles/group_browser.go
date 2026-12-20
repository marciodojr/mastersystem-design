package tiles

import (
	"image"
	"time"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/marciodojr/mastersystem-design/internal/frontend/interaction"
	"github.com/marciodojr/mastersystem-design/internal/frontend/ui"
	"github.com/marciodojr/mastersystem-design/internal/romkit/tile"
	"github.com/marciodojr/mastersystem-design/internal/smsengine/gui/editor/groupgrid"
)

type groupBrowser struct {
	groupgrid.Browser
	cached        groupCache
	search        interaction.TextInput
	delay         searchDelay
	query, filter string
	zoom          int
	slots         []int
}

type groupCache struct {
	sheet           *sheetView
	revision        uint64
	filter          string
	sprite, drawing bool
}

const (
	groupActionTop = groupgrid.PreviewHeight + groupgrid.Gap
	groupSearchTop = groupActionTop + 3*32
	groupHeader    = groupSearchTop + groupgrid.SearchHeight + groupgrid.Gap
)

func (b *groupBrowser) applySearch() {
	b.filter = b.query
	b.delay.Cancel()
	b.ResetScroll()
}

func (b *groupBrowser) pickerZoom() int {
	if b.zoom == 0 {
		return groupgrid.DefaultZoom
	}
	return b.zoom
}

func (b *groupBrowser) layout(body image.Rectangle) groupgrid.Layout {
	body.Min.Y += groupHeader
	body.Max.Y = max(body.Max.Y, body.Min.Y+groupgrid.MinHeight)
	return groupgrid.New(body, b.pickerZoom())
}

type groupSearchRow struct {
	groupgrid.SearchRow
	Zoom image.Rectangle
}

func groupSearch(body image.Rectangle) groupSearchRow {
	row := groupgrid.SearchBounds(body, body.Min.Y+groupSearchTop)
	zoom := row.Grid.Sub(image.Pt(ui.IconOnlyButtonSize+ui.ToolbarButtonGap, 0))
	row.Search.Max.X = zoom.Min.X - ui.ToolbarButtonGap
	return groupSearchRow{row, zoom}
}

func (e *editor) endGroupZoom() {
	if e.sheet != nil {
		e.sheet.framedGroup = 0
	}
}

// Keep Return available while the artist clears the selection to draw.
func (e *editor) returningToCanvas(active int) bool {
	id := e.sheet.framedGroup
	return id != 0 && (active < 0 || e.sheet.layout.Groups[active].ID == id)
}

func (e *editor) toggleGroupZoom(l editorLayout) {
	active := e.activeGroup(e.selectedRegion())
	if e.returningToCanvas(active) {
		e.zoomCanvas(l, 0)
		return
	}
	if active < 0 {
		return
	}
	viewport := l.panel.Viewport.Inset(ui.PanelPadding).Size()
	size := e.art.selection.Size()
	e.zoomStep = max(1, min(maxCanvasZoom, viewport.X/size.X, viewport.Y/size.Y))
	e.centerSelection()
	e.sheet.framedGroup = e.sheet.layout.Groups[active].ID
}

func (e *editor) groupAt(index int) tile.SheetGroup {
	s := e.sheet.layout
	if index == 0 {
		return tile.SheetGroup{Name: sheetLabel("whole"), Width: s.Columns, Height: s.Rows}
	}
	return s.Groups[index-1]
}

func (e *editor) groupName(index int) string {
	g := e.groupAt(index)
	if g.PoseOnly {
		return g.Name + " · Pose"
	}
	return g.Name
}

func (e *editor) groupHint(index int) string {
	return groupgrid.ThumbnailHint(e.groupName(index), e.groupAt(index).Bounds())
}

func (e *editor) groupInput(l editorLayout, clicked bool) bool {
	b := &e.groups
	clip := l.inspector.Inset(8)
	body := e.inspectorLayout(clip).section("groups").Content
	if body.Empty() {
		b.search.Blur()
		b.Dragging = false
		return false
	}
	in := e.Events
	old := b.query
	if b.search.Focused() && in.Pressed("confirm") {
		in.Keys = nil
	}
	row := groupSearch(body)
	var captured bool
	b.query, captured = e.editSearch(in, &b.search, row.Search.Intersect(clip), clicked, b.query)
	if b.delay.ready(time.Now(), old, b.query, in, captured) {
		b.applySearch()
	}
	if captured {
		e.browser.sheets.search.Blur()
		if in.WheelY == 0 {
			return true
		}
	}
	if clicked && e.cursor.In(row.Zoom.Intersect(clip)) {
		e.browser.sheets.search.Blur()
		e.toggleGroupZoom(l)
		return true
	}
	if clicked && e.cursor.In(row.Grid.Intersect(clip)) {
		b.HideGrid = !b.HideGrid
		e.browser.sheets.search.Blur()
		return true
	}
	count := len(e.sheet.layout.Groups) + 1
	grid := b.layout(body).ClipRows(clip)
	b.slots = groupgrid.Filter(b.slots, b.filter, count, e.groupName)
	n := len(b.slots)
	b.Clamp(grid, n)
	if b.Drag(e.cursor, clicked && e.cursor.In(clip), in.Left.Down, b.Scrollbar(grid, n)) {
		return true
	}
	if b.Wheel(in, e.cursor, clip, grid, n, b.pickerZoom(), func(zoom int) groupgrid.Layout {
		b.zoom = zoom
		return b.layout(body).ClipRows(clip)
	}) {
		return true
	}
	if clicked && e.cursor.In(grid.Bounds.Intersect(clip)) {
		i := grid.Index(e.cursor, b.PickerRow)
		if i < n {
			g := e.groupAt(b.slots[i])
			e.browser.sheets.search.Blur()
			if e.sheet.framedGroup != g.ID {
				e.endGroupZoom()
			}
			e.art.selectionSource = selectionSource{wholeSet: b.slots[i] == 0, focusedGroup: g.ID}
			e.focusGroup(g.Bounds())
		}
		return true
	}
	return false
}

func (e *editor) drawGroupGrid(screen *ebiten.Image, body image.Rectangle, active int) {
	b := &e.groups
	row := groupSearch(body)
	search := row.Search
	framed := e.returningToCanvas(active)
	icon, hint := "Fit", sheetHint("zoomGroup")
	state := ui.SelectionState(framed, ui.Hovered(screen, row.Zoom))
	if framed {
		icon, hint = "Back", sheetHint("returnCanvas")
	} else if active < 0 {
		state = ui.ButtonDisabled
		hint = tileLabels["zoom_group_selection"]
	}
	theme.DrawActionFormat(screen, e.face, row.Zoom, ui.IconOnly, hint, icon, state)
	ui.Hint(screen, row.Zoom, hint)
	b.DrawGridToggle(screen, theme, e.face, row.Grid, sheetHint("groupGrid"))
	theme.DrawTextInput(screen, e.face, search, b.search, b.query, sheetLabel("findGroup"), true)
	ui.Hint(screen, search, sheetHint("findGroup"))
	count := len(e.sheet.layout.Groups) + 1
	grid := b.layout(body).ClipRows(screen.Bounds())
	b.slots = groupgrid.Filter(b.slots, b.filter, count, e.groupName)
	b.Clamp(grid, len(b.slots))
	selected := active + 1
	if selected == 0 && e.selectedRegion() != e.groupAt(0).Bounds() {
		selected = -1
	}
	key := groupCache{e.sheet, e.editRevision, b.filter, e.spritePreview(), e.gesture.Active()}
	src := groupgrid.Source{Sheet: e.sheet.layout, Pixels: e.sheet.pixels, Sprite: key.sprite}
	colors := e.artworkPair(e.activeSet())
	dirty := b.cached != key || key.drawing
	picture, info := groupgrid.PreviewBounds(body, groupgrid.PreviewHeight)
	preview := groupgrid.Preview{SetName: e.activeSet().Name, Region: e.selectedRegion(), Colors: colors, Name: "Selection"}
	if selected >= 0 {
		preview.Name = e.groupName(selected)
	}
	b.DrawPreview(screen, theme, e.face, picture, info, preview, dirty, func() groupgrid.Source { return src })
	b.Browser.Draw(screen, theme, grid, groupgrid.Items{
		Slots: b.slots, Selected: selected, Hint: e.groupHint,
		Colors: colors, Dirty: dirty,
		Picture: func(index int) (groupgrid.Source, image.Rectangle) { return src, e.groupAt(index).Bounds() },
	})
	b.cached = key
}
