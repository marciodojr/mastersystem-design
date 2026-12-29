package editor

import (
	"fmt"
	"image"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/marciodojr/mastersystem-design/internal/frontend/ui"
	"github.com/marciodojr/mastersystem-design/internal/smsengine/gui/editor/shell"
)

const (
	iconColumns  = 8
	iconRows     = 8
	iconsPerPage = iconColumns * iconRows
	iconPages    = len(shell.ProjectIcons) / iconRows
)

func iconName(id int) string {
	return shell.ProjectIcons[(id-1)/iconColumns].Names[(id-1)%iconColumns]
}

// Give each new game a distinct starting suggestion, even if its creator
// skips the picker. Existing projects retain their portable slot.
func (w *workspace) defaultProjectIcon() int {
	used := make(map[int]bool)
	for _, id := range w.desktop.Icons {
		used[id] = true
	}
	for id := 1; id <= iconPages*iconsPerPage; id++ {
		if !used[id] {
			return id
		}
	}
	return 1
}

func (w *workspace) iconPanel() welcomeLayout {
	x, y := (w.Size.X-660)/2, (w.Size.Y-558)/2
	l := welcomeLayout{panel: boxAt(x, y, 660, 558)}
	for i := range iconsPerPage {
		r := boxAt(x+163+60*(i%iconColumns), y+72+50*(i/iconColumns), 52, 44)
		l.indexed("icon", w.hub.first*iconsPerPage+i+1, r)
	}
	l.add("prevIcons", boxAt(x+506, y+20, 37, 32))
	l.add("nextIcons", boxAt(x+598, y+20, 37, 32))
	l.add("cancel", boxAt(x+429, y+500, 92, 38))
	l.add("useIcon", boxAt(x+529, y+500, 106, 38))
	return l
}

func (h *projectHub) turnIcons(delta int) {
	h.first = (h.first + delta + iconPages) % iconPages
}

func (p welcomePainter) projectIcon(r image.Rectangle, id int) {
	cell := boxAt((id-1)%iconColumns*16, (id-1)/iconColumns*16, 16, 16)
	src := p.welcome.art["project-icons"].SubImage(cell).(*ebiten.Image)
	center := r.Min.Add(r.Max).Div(2)
	p.stamp(src, boxAt(center.X-16, center.Y-16, 32, 32), nil)
	ui.Hint(p.dst, r, iconName(id))
}

func (p welcomePainter) iconPanelLabels(l welcomeLayout) {
	x, y := l.panel.Min.X+25, l.panel.Min.Y
	h := p.hub
	p.caption(boxAt(x+519, y+20, 54, 32), "", fmt.Sprintf("%d / %d", h.first+1, iconPages), "", 14, false, theme.Text)
	for row := range iconRows {
		r := l.controls[row*iconColumns].bounds
		p.line(boxAt(x, r.Min.Y, 134, r.Dy()), 15, shell.ProjectIcons[h.first*iconRows+row].Category, theme.SecondaryText, false)
	}
	ui.FillRect(p.dst, boxAt(x, y+483, 610, 1), theme.Border)
	p.projectIcon(boxAt(x, y+500, 32, 38), h.icon)
	p.line(boxAt(x+42, y+500, 340, 38), 16, iconName(h.icon), theme.Text, true)
	if h.keyboard && h.focus >= 0 && h.focus < iconsPerPage {
		id := l.controls[h.focus].index
		if id != h.icon {
			p.line(boxAt(x+277, y+21, 190, 32), 14, iconName(id), ink.Primary, false)
		}
	}
}

func (p welcomePainter) iconCell(c welcomeControl, active bool) {
	r := c.bounds
	bg := ink.Base
	if active {
		bg = theme.Hover
	}
	if c.index == p.hub.icon {
		p.surface(r, ink.Primary, nil)
		r = r.Inset(2)
		bg = ink.Blue
	}
	p.surface(r, bg, nil)
	p.projectIcon(c.bounds, c.index)
}
