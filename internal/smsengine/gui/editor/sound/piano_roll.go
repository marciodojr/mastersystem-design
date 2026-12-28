package sound

import (
	"fmt"
	"image"
	"math"
	"math/bits"
	"slices"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/marciodojr/mastersystem-design/internal/frontend/ui"
	"github.com/marciodojr/mastersystem-design/internal/romkit/sound"
)

const constantPitch = -1

type rollNote struct {
	start, end, channel, midi, period, attenuation int
}

// The pitch label is approximate; the original PSG period is never changed.
// Period 1 is DC, not an audible pitched tone.
func rollPitch(period int) int {
	hz := sound.ToneHz(period)
	if hz == 0 {
		return constantPitch
	}
	return int(math.Round(69 + 12*math.Log2(hz/440)))
}

func rollLabel(midi int) string {
	if midi == constantPitch {
		return "Constant"
	}
	return fmt.Sprintf("%s%d", [12]string{"C", "C#", "D", "D#", "E", "F", "F#", "G", "G#", "A", "A#", "B"}[midi%12], midi/12-1)
}

// Resolve the already inherited PSG state into intervals. Hold extends the
// previous interval; explicit updates remain visible even at the same pitch
// (in particular, a noise update can restart the shifter).
func rollNotes(segments []segment) []rollNote {
	var notes []rollNote
	last := [4]int{-1, -1, -1, -1}
	for _, s := range segments {
		for channel, c := range s.channels {
			if c.silent() {
				last[channel] = -1
				continue
			}
			if !c.written && last[channel] >= 0 {
				notes[last[channel]].end = s.end
				continue
			}
			midi := constantPitch
			if channel < 3 {
				midi = rollPitch(c.Value)
			}
			notes = append(notes, rollNote{s.start, s.end, channel, midi, c.Value, c.Attenuation})
			last[channel] = len(notes)-1
		}
	}
	return notes
}

func rollRows(notes []rollNote, capacity int) (rows []int, compact bool) {
	maxPitch, minPitch := -1, 256
	for _, n := range notes {
		if n.channel == 3 || n.midi == constantPitch {
			continue
		}
		maxPitch = max(maxPitch, n.midi)
		minPitch = min(minPitch, n.midi)
		if !slices.Contains(rows, n.midi) {
			rows = append(rows, n.midi)
		}
	}
	if len(rows) == 0 {
		return []int{72, 71, 70, 69, 68, 67, 66, 65}, false
	}
	if maxPitch-minPitch+1 > capacity {
		slices.Sort(rows)
		slices.Reverse(rows)
		return rows, true
	}
	rows = nil
	for p := maxPitch; p >= minPitch; p-- {
		rows = append(rows, p)
	}
	return rows, false
}

// Only divide a note's row when it actually shares the same pitch at the
// same time with a different tone channel.
func rollCollisions(notes []rollNote) []uint {
	masks := make([]uint, len(notes))
	active := map[int][3]int{}
	for i, n := range notes {
		if n.channel == 3 {
			continue
		}
		indices, ok := active[n.midi]
		if !ok {
			indices = [3]int{-1, -1, -1}
		}
		for c, j := range indices {
			if c != n.channel && j >= 0 && notes[j].end > n.start {
				masks[i] = 7
				masks[j] = 7
			}
		}
		indices[n.channel] = i
		active[n.midi] = indices
	}
	return masks
}

func (l soundLayout) rollToggle() image.Rectangle {
	r := l.page(0)
	return image.Rect(r.Min.X-108, r.Min.Y, r.Min.X-6, r.Max.Y)
}

func (e *editor) clickRollToggle(p image.Point) bool {
	if !p.In(e.layout().rollToggle()) {
		return false
	}
	e.pianoRoll = !e.pianoRoll
	return true
}

func (e *editor) drawRollToggle(screen *ebiten.Image, l soundLayout) {
	r := l.rollToggle()
	label := soundLabels["piano_roll"]
	if e.pianoRoll {
		label = soundLabels["psg_timeline"]
	}
	e.button(screen, r, label, e.pianoRoll)
	ui.Hint(screen, r, "Switch between the PSG timeline and read-only pitch view")
}

func (e *editor) drawPianoRoll(screen *ebiten.Image, l soundLayout) {
	a := e.axis(l)
	p := l.panel
	p.Header.Max.X -= 191
	title := fmt.Sprintf("%s / %d fr · %.1f ms", e.displayEffect().Name, a.total, sound.PreviewMilliseconds(a.total))
	v := buttonTheme.DrawCanvas(screen, e.face, p, title, "")
	e.drawRollToggle(screen, l)
	e.moveButton(screen, l.page(0), soundLabels["previous"], e.stepIndex() > 0)
	e.moveButton(screen, l.page(1), soundLabels["next"], e.stepIndex()+1 < len(e.sequence()))
	notes := rollNotes(e.sequence())
	left, top := a.area.Min.X, a.area.Min.Y
	// Same frame transform and monitor as the PSG Timeline.
	stride := 1
	for a.x(stride)-a.x(0) < 48 {
		stride *= 2
	}
	body := v.SubImage(image.Rect(left, top-34, a.area.Max.X, a.area.Max.Y)).(*ebiten.Image)
	for f := int(float64(a.offset)*float64(a.total)/float64(a.extent))/stride*stride; f <= a.total; f += stride {
		x := a.x(f)
		if x < left {
			continue
		}
		if x >= a.area.Max.X {
			break
		}
		e.label(body, fmt.Sprint(f), x+2, top-28, ui.ButtonFontSize, buttonTheme.SecondaryText)
		fill(body, image.Rect(x, top-7, x+1, a.area.Max.Y), buttonTheme.Border)
	}
	// Reserve two diagnostic lanes: raw constant output and noise.
	grid := a.area
	grid.Max.Y -= 44
	rows, compact := rollRows(notes, max(1, grid.Dy()/16))
	channels := rollCollisions(notes)
	yFor := func(i int) int { return grid.Min.Y+grid.Dy()*i/len(rows) }
	for i, midi := range rows {
		y, bottom := yFor(i), yFor(i+1)
		if bottom <= y {
			continue
		}
		if bottom-y >= 13 {
			e.label(v, rollLabel(midi), left-68, y, ui.ButtonFontSize, buttonTheme.Text)
		}
		fill(body, image.Rect(left, y, a.area.Max.X, y+1), buttonTheme.Border)
	}
	for i, label := range []string{"Constant", "Noise"} {
		y := grid.Max.Y+i*22
		e.label(v, label, left-74, y+2, ui.ButtonFontSize, buttonTheme.SecondaryText)
		fill(body, image.Rect(left, y, a.area.Max.X, y+1), buttonTheme.Border)
	}
	for noteIndex, n := range notes {
		x0, x1 := a.x(n.start), a.x(n.end)
		if x0 >= a.area.Max.X || x1 <= left {
			continue
		}
		if x1 <= x0 {
			x1 = x0+1
		}
		y, bottom := grid.Max.Y, grid.Max.Y+22
		label := rollLabel(n.midi)
		if n.channel == 3 {
			y += 22
			bottom += 22
			c := channelState{Update: sound.Update{Channel: 3, Value: n.period, Attenuation: n.attenuation}, known: true}
			label = c.value()
		} else if n.midi != constantPitch {
			i := slices.Index(rows, n.midi)
			y, bottom = yFor(i), yFor(i+1)
		}
		r := image.Rect(x0, y+1, x1, max(y+2, bottom-1)).Intersect(a.area)
		if r.Empty() {
			continue
		}
		tint := trackColors[n.channel]
		// Separate simultaneous notes on the same pitch within its row.
		if n.channel < 3 && channels[noteIndex] != 0 {
			mask := channels[noteIndex]
			count := bits.OnesCount(mask)
			index := bits.OnesCount(mask&((1<<n.channel)-1))
			height := r.Dy()
			r.Max.Y = r.Min.Y+max(1, height*(index+1)/count)
			r.Min.Y += height*index/count
		}
		if e.displayMask()&(1<<n.channel) != 0 {
			tint = buttonTheme.Control
		}
		fill(body, r, tint)
		if r.Dx() >= 44 && r.Dy() >= 13 {
			e.label(body, label, r.Min.X+4, r.Min.Y, ui.ButtonFontSize, buttonTheme.Canvas)
		}
		if e.cursor.In(r) {
			ui.Hint(v, r, fmt.Sprintf("%s · %s · period/mode %d · attenuation %d · frames %d–%d", trackNames[n.channel], label, n.period, n.attenuation, n.start, n.end))
		}
	}
	selected := e.sequence()[e.stepIndex()]
	x := a.x(selected.start)
	if x >= a.area.Min.X && x < a.area.Max.X {
		fill(body, image.Rect(x, top-6, x+2, top), buttonTheme.Focus)
	}
	e.drawMonitor(v, a)
	buttonTheme.DrawScrollbar(v, a.bar)
	for i, name := range trackNames {
		e.label(v, name, p.Viewport.Min.X+5+75*i, p.Viewport.Max.Y-18, ui.ButtonFontSize, trackColors[i])
	}
	hint := "Read-only"
	if compact {
		hint += " · used pitches only"
	}
	e.label(v, hint, p.Viewport.Min.X+310, p.Viewport.Max.Y-18, ui.ButtonFontSize, buttonTheme.SecondaryText)
}

func (e *editor) drawRollInspector(screen *ebiten.Image, l soundLayout) {
	x, y := l.inspector.Min.X+12, l.inspector.Min.Y+44
	s := e.sequence()[e.selected]
	e.label(screen, fmt.Sprintf("Read only · %d frames", s.end-s.start), x, y, ui.BodyFontSize, buttonTheme.SecondaryText)
	for i, name := range trackNames {
		y = l.channelY(i)
		e.label(screen, name, x, y, ui.BodyFontSize, trackColors[i])
		c := s.channels[i]
		e.label(screen, c.description(), x, y+26, ui.CompactFontSize, buttonTheme.Text)
		if c.known && i < 3 && !c.silent() {
			e.label(screen, pitch(c.Value), x, y+48, ui.CompactFontSize, buttonTheme.SecondaryText)
		}
	}
}
