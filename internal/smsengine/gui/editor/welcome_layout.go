package editor

import (
	"fmt"
	"image"
	"path/filepath"

	"github.com/marciodojr/mastersystem-design/internal/smsengine/gui/editor/shell"
	"github.com/marciodojr/mastersystem-design/romkit/examples/tidewatch"
)

var walkthroughs = [...]struct {
	key, icon string
	lesson    int
}{
	{"guideTiles", "tiles", 2}, {"guideSprite", "sprite", 4}, {"guideSound", "sound", 6},
}

type welcomeControl struct {
	key    string
	index  int
	bounds image.Rectangle
}

type welcomeLayout struct {
	compact                                    bool
	left, right, feature, brand, footer, empty image.Rectangle
	controls                                   []welcomeControl
	panel, field                               image.Rectangle
	first, count                               int
}

func boxAt(x, y, width, height int) image.Rectangle { return image.Rect(x, y, x+width, y+height) }

func (l *welcomeLayout) add(key string, r image.Rectangle) {
	l.controls = append(l.controls, welcomeControl{key: key, bounds: r})
}

func (l *welcomeLayout) indexed(key string, index int, r image.Rectangle) {
	l.controls = append(l.controls, welcomeControl{key, index, r})
}

// Keep each open action first for Enter, followed by its editable picture.
// View all uses the same two controls per row when scrolling and resizing.
func (l *welcomeLayout) recentProject(index int, r image.Rectangle) {
	size := 45
	if l.compact {
		size = 36
	}
	badge := boxAt(r.Min.X+10, r.Min.Y+(r.Dy()-size)/2, size, size)
	r.Min.X = badge.Max.X + 6
	l.indexed("entry", index, r)
	l.indexed("recentIcon", index, badge)
}

func (l welcomeLayout) hit(p image.Point) int {
	// The course actions sit above the clickable illustration.
	for i, c := range l.controls {
		if p.In(c.bounds) {
			return i
		}
	}
	return -1
}

func (l welcomeLayout) next(from, step int, dir image.Point) int {
	n := len(l.controls)
	if step != 0 {
		return (from + n + step) % n
	}
	a := l.controls[from].bounds
	best, score := from, int(^uint(0)>>1)
	for i, c := range l.controls {
		b := c.bounds
		delta := b.Min.Add(b.Max).Sub(a.Min.Add(a.Max))
		along := dir.X*delta.X + dir.Y*delta.Y
		across := dir.X*delta.Y + dir.Y*delta.X
		// Ignore tiny center offsets between controls sharing a row.
		if along <= 0 || (dir.Y != 0 && a.Min.Y < b.Max.Y && b.Min.Y < a.Max.Y && !a.Overlaps(b)) {
			continue
		}
		if cost := along + max(across, -across); cost < score {
			best, score = i, cost
		}
	}
	return best
}

// The same rectangles serve drawing, focus navigation and pointer dispatch.
// Keep both columns and all four recent slots visible even at 848 x 620.
func (w *workspace) welcomeLayout() welcomeLayout {
	width, height := w.Size.X, w.Size.Y
	compact := width < 1080 || height < 800
	margin, gap, hero, foot := 70, 72, 213, 59
	start, row, card, feature, pad := 58, 70, 80, 164, 14
	top, heading, recentGap := 26, 49, 35
	if compact {
		margin, gap, hero, foot = 38, 44, 157, 46
		start, row, card, feature, pad = 45, 54, 62, 126, 10
		top, heading, recentGap = 15, 38, 24
	}
	// Give the skyline extra room on large displays. Limit the width of
	// the walkthroughs so a short, wide window keeps the astronaut in proportion.
	maxContent, baseHeight := 1060, 820
	if compact {
		maxContent, baseHeight = 812, 620
	}
	hero += max(0, min(height-baseHeight, width*213/1160-hero))
	margin = max(margin, (width-maxContent)/2)
	col := (width - margin*2 - gap) * 48 / 100
	x, y := margin, hero+top
	y += max(0, (height-foot-y-heading-feature-3*(pad+card)-top)/2)
	right := x + col + gap
	l := welcomeLayout{
		compact: compact,
		left:    boxAt(x, y, col, heading), right: boxAt(right, y, width-margin-right, heading),
		feature: boxAt(right, y+heading, width-margin-right, feature),
		brand:   boxAt(x, hero*24/100, col, hero), footer: boxAt(0, height-foot, width, foot),
	}
	half := (col - 12) / 2
	l.add("new", boxAt(x, y+heading, half, start))
	l.add("open", boxAt(x+col-half, y+heading, half, start))
	recentY := y + heading + start + recentGap
	l.empty = boxAt(x, recentY+heading, col, 4*row)
	for i := 0; i < min(len(w.desktop.Recent), 4); i++ {
		l.recentProject(i, boxAt(x-9, l.empty.Min.Y+i*row, col+18, row))
	}
	if len(w.desktop.Recent) > 4 {
		l.add("recent", boxAt(x+col-100, recentY, 100, 30))
	}
	selectorHeight, arrow, red, tide := 32, 34, 88, 99
	if compact {
		selectorHeight, arrow, red, tide = 28, 28, 71, 80
	}
	ax := l.right.Max.X - 2*arrow - red - tide - 10
	ay := l.right.Min.Y - 2
	l.add("coursePrev", boxAt(ax, ay, arrow, selectorHeight))
	ax += arrow + 4
	l.add("redChoice", boxAt(ax, ay, red, selectorHeight))
	ax += red + 2
	l.add("tideChoice", boxAt(ax, ay, tide, selectorHeight))
	l.add("courseNext", boxAt(ax+tide+4, ay, arrow, selectorHeight))
	bx, by, bw, bh := right+24, l.feature.Min.Y+99, 165, 37
	if compact {
		bx, by, bw, bh = right+17, l.feature.Min.Y+74, 141, 32
	}
	if w.selectedCourseRoot() == "" {
		l.add("setup", boxAt(bx, by, bw, bh))
	} else {
		l.add("practice", boxAt(bx, by, bw-20, bh))
		l.add("tools", boxAt(bx+bw-12, by, bh, bh))
	}
	l.add("lessons", l.feature)
	for i, g := range walkthroughs {
		l.indexed(g.key, i, boxAt(right, l.feature.Max.Y+pad+i*(card+pad), l.feature.Dx(), card))
	}
	if compact {
		l.add("release", boxAt(x, l.brand.Min.Y+76, 328, 30))
	} else {
		l.add("release", boxAt(x, l.brand.Min.Y+102, 360, 32))
	}
	fy := height - (foot+34)/2
	if w.project.Root == "" {
		l.add("docs", boxAt(width-margin-250, fy, 176, 34))
		l.add("back", boxAt(width-margin-64, fy, 64, 34))
	} else {
		l.add("back", boxAt(x, fy, 218, 34))
		l.add("copy", boxAt(x+226, fy, 172, 34))
		l.add("docs", boxAt(width-margin-176, fy, 176, 34))
	}
	return l
}

func welcomeTitle(key string) string {
	switch key {
	case "recent":
		return shell.Projects["all"].Title
	case "practice":
		return shell.Projects["tools"].Confirm
	}
	return shell.Projects[key].Title
}

func (w *workspace) welcomePanel() welcomeLayout {
	h := w.hub
	height := 375
	switch h.page {
	case "icons":
		return w.iconPanel()
	case "importProject":
		height = 320
	case "release":
		height = 500
	case "lessons":
		height = 544
	case "recent":
		height = min(w.Size.Y-48, 118+len(w.desktop.Recent)*55)
	case "tools":
		height = 360
	case "recover":
		if h.lesson == 0 {
			height = 417
			if h.tide {
				height = 129 + 49*tidewatch.LessonCount
			}
		}
	case "missing", "leave", "open":
		height = 226
	}
	x, y := (w.Size.X-508)/2, (w.Size.Y-height)/2
	l := welcomeLayout{panel: boxAt(x, y, 508, height)}
	x += 26
	bottom := l.panel.Max.Y - 64
	action := func(key string, width int) { l.add(key, boxAt(x+456-width, bottom, width, 39)) }
	secondary := func(key string, width int) { l.add(key, boxAt(x, bottom, width, 39)) }
	list := func(key string, i int) { l.indexed(key, i, boxAt(x, y+108+i*49, 456, 43)) }
	switch h.page {
	case "recent":
		l.count = min(len(w.desktop.Recent), max(1, (height-94)/55))
		l.first = min(h.first, len(w.desktop.Recent)-l.count)
		for i := range l.count {
			l.recentProject(i+l.first, boxAt(x, y+69+i*55, 456, 54))
		}
	case "tools":
		keys := []string{"practice", "imports", "recover", "setup", "lessons"}
		if h.tide {
			keys[4] = "tidePlay"
		}
		for i, key := range keys {
			list(key, i)
		}
	case "lessons":
		for i := range h.lessonPages() {
			list("lessonURL", i)
		}
		secondary("playFirst", 125)
		if h.courseRoot(w.desktop) != "" {
			action("tools", 165)
		} else {
			action("setup", 165)
		}
	case "release":
		secondary("notes", 185)
		action("downloads", 150)
	case "guideTiles", "guideSprite", "guideSound":
		if w.desktop.Course != "" {
			secondary("tools", 175)
		} else {
			secondary("setup", 175)
		}
		action("read", 162)
	case "importProject":
		action("openSelected", 168)
		l.add("changeIcon", boxAt(x, y+139, 166, 40))
		secondary("cancel", 100)
	case "open":
		secondary("cancel", 100)
		action("browse", 120)
	case "leave":
		secondary("cancel", 100)
		action("quit", 120)
	case "missing":
		secondary("cancel", 100)
		action("locate", 165)
	case "new", "setup", "recover", "copy", "path":
		if h.page == "recover" && h.lesson == 0 {
			count := 6
			if h.tide {
				count = tidewatch.LessonCount
			}
			for i := range count {
				list("lesson", i)
			}
			break
		}
		showIcon := h.page != "path" && !h.resume
		l.field = boxAt(x, y+126, 456, 38)
		if showIcon {
			l.field.Max.X -= 170
		}
		l.add("field", l.field)
		if showIcon {
			l.add("changeIcon", boxAt(x+294, y+126, 162, 38))
		}
		if h.page != "recover" && h.page != "path" {
			l.add("browse", boxAt(x+356, y+192, 100, 36))
		}
		secondary("cancel", 100)
		if h.resume {
			action("resume", 200)
		} else {
			action("create", 200)
		}
	}
	l.add("back", boxAt(l.panel.Max.X-52, y+15, 36, 36))
	return l
}

func (h *projectHub) courseLabel(key string) string {
	if h.tide {
		switch key {
		case "setup":
			return "tideSetup"
		case "tools":
			return "tideTools"
		case "recover":
			return "tideRecover"
		case "lessons":
			return "tideLessons"
		}
	}
	return key
}

func (h *projectHub) lessonPages() []string {
	if h.tide {
		return shell.TideLessonPages[:]
	}
	return shell.LessonPages[:]
}

func (h *projectHub) lessonTitle(i int) string {
	pattern := "lesson%d"
	if h.tide {
		pattern = "tideLesson%d"
	}
	return shell.Projects[fmt.Sprintf(pattern, i+1)].Title
}

func (w *workspace) displayPath(path string) string {
	if home := w.welcome.home; home != "" {
		if rel, err := filepath.Rel(home, path); err == nil && filepath.IsLocal(rel) {
			path = filepath.Join("~", rel)
		}
	}
	return path
}
