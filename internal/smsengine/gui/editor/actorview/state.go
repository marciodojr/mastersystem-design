package actorview

import (
	"fmt"
	"image"
	"image/color"
	"reflect"
	"slices"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/text/v2"
	"github.com/hajimehoshi/ebiten/v2/vector"
	"github.com/marciodojr/mastersystem-design/internal/edit"
	"github.com/marciodojr/mastersystem-design/internal/frontend/interaction"
	"github.com/marciodojr/mastersystem-design/internal/frontend/tilepreview"
	"github.com/marciodojr/mastersystem-design/internal/frontend/ui"
	"github.com/marciodojr/mastersystem-design/internal/romkit/actor"
	"github.com/marciodojr/mastersystem-design/internal/romkit/projectassets"
	"github.com/marciodojr/mastersystem-design/internal/romkit/tile"
)

// Host supplies shared project services to sprite, animation and entity tools.
type Host struct {
	Events   interaction.Input
	Cursor   image.Point
	State    *State
	Face     *text.GoTextFace
	Warn     func(error)
	Label    func(*ebiten.Image, string, int, int, color.Color)
	Button   func(*ebiten.Image, image.Rectangle, string, bool)
	Short    func(string, int) string
	Viewport func(ui.CanvasPanel, int) (image.Point, ui.CanvasContent)
	Graphics func() tile.Project
	Palette  func(tile.Project) [tile.Colors]byte
}

var theme = ui.DefaultTheme()

const DefaultZoom = 4

// Draft belongs to the current view, never to a history checkpoint or a save.
type Draft struct {
	Field, Input string
	InputField   interaction.TextInput
}

type OnionSettings struct{ Depth, Opacity, PrevTint, NextTint int }

type GenerationDraft struct {
	OnionSettings
	PreviewFirst               int
	Correct                    int
	EditGroup                  string
	Correction                 interaction.TextInput
	Event                      actor.Event
	Set, Operation, Directions string
	Template, Group            int
	Variants                   []actor.Variant
	DirectionField             interaction.TextInput

	Kind                    string
	Config                  actor.Generation
	Sources                 []actor.Sprite
	Target, Selected, First int
	Name, Ticks             interaction.TextInput
	Duration, Problem       string
	Confirm                 bool
}

// TimelineState contains only view, clipboard and gesture data. No project changes
// are made until a command completes or a drag is released.
type TimelineState struct {
	AllEvents bool
	EventCopy []actor.Event

	Event           int
	ClipboardEvents []actor.Event
	Usage           actor.Usage
	UsageTiles      []tile.Tile
	UsageID         string
	UsageRevision   uint64
	Closed          bool
	Finished        bool // A one-shot ran to completion, distinct from seeking to its last tick.
	Folded          map[string]bool

	Draft GenerationDraft
	Onion int
	OnionSettings
	Boundaries                     bool
	Selection                      interaction.Selection
	Sources                        []string
	SourceAnchor                   int
	Clipboard                      []actor.Frame
	Drag                           interaction.TrackDrag
	Scroll                         ui.CanvasScroll
	Scale, Offset, Speed, Fraction int
}

type State struct {
	Track TimelineState
	Draft
	SuspendedSpriteDraft Draft

	Inspectors [3]Inspector
	Browsers   [3]Browser

	// Frame picking is view state, independent of sprite tabs and undo snapshots.
	FrameBrowser  Browser
	FrameSourceID string

	PreviewPalette                      projectassets.PaletteID
	PatternColors                       [tile.Colors]byte
	Versions                            edit.SavePoint
	Patterns                            map[tile.TileID]tilepreview.SpritePattern
	SpritePan, AnimationPan, EntityPan  image.Point
	CanvasScroll                        ui.CanvasScroll
	CanvasPan                           ui.CanvasPan
	GraphicPicker                       Picker
	EditRevision                        uint64
	AnimationMode, Playing, RevealFrame bool
	Animation, Frame                    int
	PreviewTicks, EntityTicks           uint32
	Library                             actor.Library
	// Saving a single sprite or definition can produce a disk state that never existed as
	// a complete undo checkpoint. Keep an owned baseline for that case.
	Saved                           actor.Library
	PartialSave                     bool
	Sprite, Entity, Pattern, Part   int
	EditHitbox, EntityPlaying       bool
	HitDrag                         *HitboxDrag
	Zoom, AnimationZoom, EntityZoom int

	Snap, MovePose, Fit, Dragging, HideGrid, EntityGridHidden bool
	Grab                                                      image.Point
	SelectParts, BoxDrag, ToggleBox, PaintClick               bool
	PartMask                                                  uint64 // Selected indices in the current pose (up to 64 parts).
	Dirty                                                     bool
}

func (editor *State) Changed() {
	editor.Versions.Advance()
	editor.EditRevision++
	editor.UpdateDirty()
}

// The manifest omits empty lists. Deleting the last entry leaves an empty
// slice in memory while a freshly read manifest has a nil slice.
func sameEntries[T any](a, b []T) bool {
	return len(a) == 0 && len(b) == 0 || reflect.DeepEqual(a, b)
}

func (editor *State) UpdateDirty() {
	if editor.PartialSave {
		current, saved := editor.Library, editor.Saved
		editor.Dirty = !sameEntries(current.Sprites, saved.Sprites) ||
			!sameEntries(current.Animations, saved.Animations) ||
			!sameEntries(current.Sets, saved.Sets) || !sameEntries(current.Templates, saved.Templates) ||
			!sameEntries(current.Entities, saved.Entities)
		return
	}
	editor.Dirty = editor.Versions.Dirty()
}

func (editor *State) Swap(from, to int) {
	changed := false
	for i := range editor.Library.Sprites {
		for j := range editor.Library.Sprites[i].Parts {
			part := &editor.Library.Sprites[i].Parts[j]
			switch part.Tile {
			case from:
				part.Tile = to
				changed = true
			case to:
				part.Tile = from
				changed = true
			}
		}
	}
	if changed {
		editor.Changed()
	}
}

func NextID(prefix string, exists func(string) bool) string {
	for i := 1; ; i++ {
		id := fmt.Sprintf("%s-%d", prefix, i)
		if !exists(id) {
			return id
		}
	}
}

// Resolve by ID so deleting or reordering other sprites cannot retarget it.
func (e *State) FrameSourceIndex() int {
	if e.FrameSourceID == "" {
		return -1
	}
	return slices.IndexFunc(e.Library.Sprites, func(s actor.Sprite) bool { return s.ID == e.FrameSourceID })
}

func (e *State) FrameSource() *actor.Sprite {
	i := e.FrameSourceIndex()
	if i < 0 || i >= len(e.Library.Sprites) {
		return nil
	}
	return &e.Library.Sprites[i]
}

func (editor *State) SelectedSprite() *actor.Sprite {
	if editor.Sprite >= len(editor.Library.Sprites) {
		return nil
	}
	return &editor.Library.Sprites[editor.Sprite]
}

func (editor *State) SelectedDefinition() *actor.Definition {
	if editor.Entity < 0 || editor.Entity >= len(editor.Library.Entities) {
		return nil
	}
	return &editor.Library.Entities[editor.Entity]
}

func (editor *State) EntityPreviewZoom() int {
	if editor.EntityZoom == 0 {
		return DefaultZoom
	}
	return editor.EntityZoom
}

func DrawGrid(canvas *ebiten.Image, bounds image.Rectangle, center image.Point, zoom int) {
	for y := center.Y - (center.Y-bounds.Min.Y)/(8*zoom)*(8*zoom); y < bounds.Max.Y; y += 8 * zoom {
		vector.StrokeLine(canvas, float32(bounds.Min.X), float32(y), float32(bounds.Max.X), float32(y), 1, theme.Panel, false)
	}
	for x := center.X - (center.X-bounds.Min.X)/(8*zoom)*(8*zoom); x < bounds.Max.X; x += 8 * zoom {
		vector.StrokeLine(canvas, float32(x), float32(bounds.Min.Y), float32(x), float32(bounds.Max.Y), 1, theme.Panel, false)
	}
}

func (e *State) SpritePattern(graphics tile.Project, slot int, palette [tile.Colors]byte) tilepreview.SpritePattern {
	if graphics.Catalog == nil {
		return tilepreview.DecodeSprite(graphics.Tiles[slot], palette)
	}
	// The same pattern can appear in Sprites and Entities with different colors.
	if e.PatternColors != palette {
		clear(e.Patterns)
		e.PatternColors = palette
	}
	id := graphics.Catalog.Slots[slot].ID
	if pattern, ok := e.Patterns[id]; ok {
		return pattern
	}
	if e.Patterns == nil {
		e.Patterns = make(map[tile.TileID]tilepreview.SpritePattern)
	}
	pattern := tilepreview.DecodeSprite(graphics.Tiles[slot], palette)
	e.Patterns[id] = pattern
	return pattern
}

func (e *State) DrawSpriteComposition(screen *ebiten.Image, origin image.Point, zoom int, sprite actor.Sprite, graphics tile.Project, palette [tile.Colors]byte, selected int) {
	for i, part := range sprite.Parts {
		at := origin.Add(image.Pt(part.X*zoom, part.Y*zoom))
		if part.Tile >= 0 && part.Tile < len(graphics.Tiles) {
			e.SpritePattern(graphics, part.Tile, palette).Draw(screen, at, zoom)
		}
		if i == selected {
			vector.StrokeRect(screen, float32(at.X), float32(at.Y), float32(8*zoom), float32(8*zoom), 2, theme.Text, false)
		}
	}
	anchor := origin.Add(image.Pt(sprite.OriginX*zoom, sprite.OriginY*zoom))
	bounds := sprite.Bounds()
	top := anchor.Add(bounds.Min.Mul(zoom))
	if !bounds.Empty() {
		vector.StrokeRect(screen, float32(top.X), float32(top.Y), float32(bounds.Dx()*zoom), float32(bounds.Dy()*zoom), 1, theme.SecondaryText, false)
	}
	x, y := float32(anchor.X), float32(anchor.Y)
	vector.StrokeLine(screen, x-6, y, x+6, y, 2, theme.Warning, true)
	vector.StrokeLine(screen, x, y-6, x, y+6, 2, theme.Warning, true)
}

// SeekPreview stops at a new position. Pausing in place preserves fractional ticks.
func (e *State) SeekPreview(tick uint32) {
	e.Playing = false
	e.PreviewTicks = tick
	e.Track.Fraction = 0
	e.Track.Finished = false
}

func (e *State) SelectedAnimation() *actor.Animation {
	if e.Track.Closed || e.Animation >= len(e.Library.Animations) {
		return nil
	}
	return &e.Library.Animations[e.Animation]
}

type Picker struct {
	Search
	Open          bool
	First, Active int
}

type Choice struct {
	ID, Label string
	Animation bool
}

func (e *State) GraphicChoice(index int) Choice {
	if index == 0 {
		return Choice{Label: "No graphic"}
	}
	index--
	if index < len(e.Library.Sprites) {
		sprite := e.Library.Sprites[index]
		return Choice{ID: sprite.ID, Label: "Sprite · " + sprite.Name}
	}
	animation := e.Library.Animations[index-len(e.Library.Sprites)]
	return Choice{ID: animation.ID, Label: "Animation · " + animation.Name, Animation: true}
}

func (e *State) GraphicChoiceCount() int {
	return 1 + len(e.Library.Sprites) + len(e.Library.Animations)
}

func (e *State) SelectedGraphicChoice(entity actor.Definition) int {
	if entity.Animation != "" {
		for i, animation := range e.Library.Animations {
			if animation.ID == entity.Animation {
				return 1 + len(e.Library.Sprites) + i
			}
		}
	}
	for i, sprite := range e.Library.Sprites {
		if sprite.ID == entity.Sprite {
			return 1 + i
		}
	}
	return 0
}

func (e *State) SetEntityGraphic(entity *actor.Definition, choice Choice) {
	entity.Sprite, entity.Animation = "", ""
	if choice.Animation {
		entity.Animation = choice.ID
	} else {
		entity.Sprite = choice.ID
	}
	e.EntityTicks, e.EntityPlaying = 0, false
	e.CenterEntityGraphic()
	e.Changed()
}

// CenterEntityGraphic frames the first pose once, so later frames and edits
// never move the origin underneath the cursor.
func (e *State) CenterEntityGraphic() {
	e.EntityPan = image.Point{}
	if d := e.SelectedDefinition(); d != nil {
		if sp, ok := e.Library.Graphic(*d, 0); ok {
			b := sp.Bounds()
			e.EntityPan = b.Min.Add(b.Max).Mul(e.EntityPreviewZoom()).Div(2)
		}
	}
}

func (e *State) Thumbnail(screen *ebiten.Image, thumb image.Rectangle, sp actor.Sprite, graphics tile.Project, palette [tile.Colors]byte) {
	e.DrawThumbnail(screen, thumb, sp, graphics, palette, 2)
}

func (e *State) DrawThumbnail(screen *ebiten.Image, thumb image.Rectangle, sp actor.Sprite, graphics tile.Project, palette [tile.Colors]byte, maxScale int) {
	bounds := sp.Bounds().Add(image.Pt(sp.OriginX, sp.OriginY))
	size := bounds.Size()
	if !bounds.Empty() {
		numerator, denominator := maxScale, 1
		for _, dim := range [][2]int{{thumb.Dx(), size.X}, {thumb.Dy(), size.Y}} {
			if dim[0]*denominator < dim[1]*numerator {
				numerator, denominator = dim[0], dim[1]
			}
		}
		base := thumb.Min.Add(thumb.Size().Sub(size.Mul(numerator).Div(denominator)).Div(2))
		for _, p := range sp.Parts {
			at := image.Pt(p.X, p.Y).Sub(bounds.Min)
			e.SpritePattern(graphics, p.Tile, palette).DrawScaled(screen, base, at, numerator, denominator)
		}
	}

}

func (e *State) GraphicName(d actor.Definition) string {
	if d.Animation != "" {
		if a, ok := e.Library.Animation(d.Animation); ok {
			return a.Name
		}
	}
	if d.Sprite != "" {
		if sp, ok := e.Library.Sprite(d.Sprite); ok {
			return sp.Name
		}
	}
	return "No graphic"
}
