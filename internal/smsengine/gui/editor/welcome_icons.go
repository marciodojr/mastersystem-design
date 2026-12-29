package editor

import (
	"fmt"
	"hash/crc32"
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

// Older projects display a temporary icon until the user chooses one.
// Start the picker on that same picture without writing anything on browse.
func (w *workspace) recentIconID(path string) int {
	if id := w.desktop.Icons[path]; id != 0 {
		return id
	}
	if path == w.desktop.Practice[w.desktop.Course] {
		return 1
	}
	return 1 + int(crc32.ChecksumIEEE([]byte(path))%uint32(iconPages*iconsPerPage))
}

func (w *workspace) chooseProjectIcon(id int, dir string) {
	w.welcomePush("icons")
	w.hub.icon, w.hub.iconDir = id, dir
	w.hub.first = (id - 1) / iconsPerPage
	w.hub.focus = (id - 1) % iconsPerPage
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

func (p welcomePainter) recentIcon(c welcomeControl, active bool) {
	r := c.bounds
	path := p.desktop.Recent[c.index]
	id := p.recentIconID(path)
	p.surface(r, ink.Blue, nil)
	p.projectIcon(r, id)
	if active {
		const pencil = 219 // Art, third cell in the permanent icon sheet
		mark := boxAt(r.Max.X-20, r.Max.Y-20, 20, 20)
		p.surface(mark, ink.Card, ink.Primary)
		p.stampIcon(mark.Inset(2), pencil)
	}
	action := shell.Projects["recentIcon"]
	label := action.Title
	if p.desktop.Icons[path] == 0 {
		label = action.Message
	}
	ui.Hint(p.dst, r, label+" · "+iconName(id))
}

func (p welcomePainter) stampIcon(r image.Rectangle, id int) {
	cell := boxAt((id-1)%iconColumns*16, (id-1)/iconColumns*16, 16, 16)
	p.stamp(p.welcome.art["project-icons"].SubImage(cell).(*ebiten.Image), r, nil)
}

func (p welcomePainter) projectIcon(r image.Rectangle, id int) {
	center := r.Min.Add(r.Max).Div(2)
	p.stampIcon(boxAt(center.X-16, center.Y-16, 32, 32), id)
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
