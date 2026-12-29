package maps

import (
	"fmt"
	"image"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/marciodojr/mastersystem-design/internal/frontend/tilepreview"
	"github.com/marciodojr/mastersystem-design/internal/frontend/ui"
	"github.com/marciodojr/mastersystem-design/internal/romkit/artwork"
	"github.com/marciodojr/mastersystem-design/internal/romkit/tile"
)

// The preview owns an uncommitted copy. Closing it leaves all assets alone.
type colorComparison struct {
	set         tile.TileSet
	next        tile.Project
	adapted     tile.SetID
	approximate int
	images      [3]*ebiten.Image
}

func (w *Editor) colorSet(p tile.Project) (tile.TileSet, bool) {
	if w.Palettes != nil && p.Catalog != nil {
		for _, s := range p.Catalog.Sets {
			if s.ID == w.Room.group.set {
				return s, true
			}
		}
	}
	return tile.TileSet{}, false
}

func (w *Editor) compareColors() {
	p := w.Graphics()
	set, ok := w.colorSet(p)
	if !ok {
		return
	}
	catalog := w.Palettes.Catalog
	pair, err := catalog.ArtworkPair(set)
	game := w.Room.MapPalettes(p)
	if err != nil || pair == game && !w.Room.overridePalette {
		return
	}
	next, id, count, err := artwork.AdaptSheet(p, set, pair, game, [2]tile.PaletteID(catalog.Slots))
	if err != nil {
		w.Warn(err)
		return
	}
	c := &colorComparison{set: set, next: next, adapted: id, approximate: count}
	src := sourceFor(p, set.ID)
	for i, colors := range []tile.PalettePair{pair, game, game} {
		var override *byte
		if i == 1 {
			override = w.Room.brushPalette()
		}
		if i == 2 {
			src = sourceFor(next, id)
		}
		img := image.NewRGBA(image.Rect(0, 0, 232, 176))
		src.Paint(img, img.Bounds().Inset(4), w.Room.group.region, tilepreview.Colors(colors), w.Room.Transform, override)
		c.images[i] = ebiten.NewImageFromImage(img)
	}
	w.Room.SearchField.Blur()
	w.comparison = c
}

func (w *Editor) closeComparison() {
	if c := w.comparison; c != nil {
		for _, img := range c.images {
			img.Dispose()
		}
		w.comparison = nil
	}
}

func (w *Editor) comparisonLayout() (ui.Dialog, [2]image.Rectangle) {
	d := ui.LayoutDialog(w.ContentBounds().Size(), 780, 296)
	d.Cancel = image.Rectangle{}
	d.Confirm = image.Rect(d.Body.Min.X, d.Confirm.Min.Y, d.Body.Max.X, d.Confirm.Max.Y)
	var actions [2]image.Rectangle
	for i := range actions {
		actions[i] = ui.PanelButtonBounds(d.Bounds, d.Body.Max.Y-d.Bounds.Min.Y-ui.PanelButtonHeight, i, 2, ui.PanelButtonHeight)
	}
	return d, actions
}

func (w *Editor) compareInput(cursor image.Point, click bool) {
	w.PointerClaimed = true
	d, actions := w.comparisonLayout()
	c := w.comparison
	switch {
	case w.Events.Pressed("cancel"), w.Events.Right.Clicked, click && cursor.In(d.Confirm):
		w.closeComparison()
	case click && cursor.In(actions[0]) && w.AdoptArtwork != nil:
		w.closeComparison()
		w.AdoptArtwork(c.set)
	case click && cursor.In(actions[1]) && w.KeepAdapted != nil:
		w.closeComparison()
		if err := w.KeepAdapted(c.next, c.adapted); err != nil {
			w.Warn(err)
		}
	}
}

func (w *Editor) drawComparison(screen *ebiten.Image) {
	d, actions := w.comparisonLayout()
	c := w.comparison
	w.drawMapDialogSurface(screen, d)
	w.Label(screen, "Group colors · "+w.Room.group.name, d.Body.Min.X, d.Bounds.Min.Y+12, theme.Text)
	theme.DrawActionFormat(screen, w.Face.Source, d.Confirm, ui.IconOnly, "Keep game colors and close", "Apply", ui.ButtonSelected)
	for i, title := range []string{"Artwork", "Game · unchanged indices", "Adapted copy"} {
		x, y := d.Body.Min.X+i*d.Body.Dx()/3, d.Body.Min.Y
		w.Label(screen, title, x+6, y, theme.Text)
		var op ebiten.DrawImageOptions
		op.GeoM.Translate(float64(x+6), float64(y+26))
		screen.DrawImage(c.images[i], &op)
	}
	msg := "Adapt creates a separate tile set using the game palettes."
	if c.approximate > 0 {
		msg = fmt.Sprintf("Adapt creates a copy. %d pixels across the tile set use the nearest game color.", c.approximate)
	}
	w.Label(screen, msg, d.Body.Min.X+4, d.Body.Min.Y+218, theme.SecondaryText)
	for i, label := range []string{"Assign artwork palettes…", "Adapt to game colors"} {
		theme.DrawActionFormat(screen, w.Face.Source, actions[i], ui.IconOnly, label, []string{"Palettes", "Duplicate"}[i], ui.SelectionState(false, w.DrawCursor(screen).In(actions[i])))
		ui.Hint(screen, actions[i], []string{"Review the effect on rooms and sprites before applying", "Open the adapted tile set in Tiles and keep the original"}[i])
	}
	ui.Hint(screen, d.Confirm, "Return to the brush with unchanged indices and game palettes")
}
