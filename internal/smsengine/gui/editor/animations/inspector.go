package animations

import (
	"fmt"
	"image"
	"slices"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/marciodojr/mastersystem-design/internal/frontend/tilepreview"
	"github.com/marciodojr/mastersystem-design/internal/frontend/ui"
	"github.com/marciodojr/mastersystem-design/internal/romkit/actor"
)

func (w Editor) hardware(screen *ebiten.Image, r image.Rectangle, inspectorWidth int) {
	if r.Empty() || !r.Overlaps(screen.Bounds()) {
		return
	}
	e := w.State
	a := e.SelectedAnimation()
	t := &e.Track
	g := w.Graphics()
	tiles := g.Tiles
	grid := tilepreview.PaletteBounds(r, r.Min.Y+150, inspectorWidth)
	tilepreview.DrawPaletteGrid(screen, w.Face.Source, grid, w.Palette(g), true)
	if t.UsageID != a.ID || t.UsageRevision != e.EditRevision || !slices.Equal(t.UsageTiles, tiles) {
		t.Usage = e.Library.Usage(*a, tiles)
		t.UsageRevision = e.EditRevision
		t.UsageID = a.ID
		t.UsageTiles = slices.Clone(tiles)
	}
	u := t.Usage
	b := u.Frames[e.Frame]
	lines := []string{
		fmt.Sprintf("F%d · %d × %d px · %d/%d parts", e.Frame+1, b.Size.X, b.Size.Y, b.Parts, actor.MaxParts),
		fmt.Sprintf("Peak %d/%d per line · 8×8", b.Peak, actor.PartsPerLine),
		fmt.Sprintf("Sprite palette · %d B · %d reused", b.Patterns*actor.PatternBytes, b.Reused),
		fmt.Sprintf("New patterns · %d B estimate", (b.Patterns-b.Reused)*actor.PatternBytes),
		fmt.Sprintf("All · %d parts max · %d slots", u.MaxParts, u.Patterns),
		fmt.Sprintf("Peak %d/line · %d flagged", u.Peak, u.Warnings),
		"Scene usage excluded",
	}
	if u.Warnings > 0 {
		i := u.FirstWarning
		if b.Warn() {
			i = e.Frame
		}
		bad := u.Frames[i]
		issue := fmt.Sprintf("lines %d to %d", bad.FirstLine, bad.LastLine)
		if bad.BadPosition {
			issue = "offset outside −128…127"
		} else if bad.BadPattern {
			issue = "pattern outside sprite bank"
		} else if bad.Parts > actor.MaxParts {
			issue = "too many parts"
		}
		lines[6] = fmt.Sprintf("F%d · %s", i+1, issue)
	}
	for i, v := range lines {
		cell := image.Rect(r.Min.X, r.Min.Y+21*i, r.Max.X, r.Min.Y+21*i+21)
		if i == 6 && u.Warnings > 0 {
			ui.FillRect(screen, cell, theme.Accent)
		}
		theme.DrawCaption(screen, w.Face.Source, cell, v)
		ui.Hint(screen, cell, v+" · Local animation only · Transfer estimate assumes no retained cache beyond the last pose")
	}
}
