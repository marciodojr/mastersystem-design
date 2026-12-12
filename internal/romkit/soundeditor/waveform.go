package soundeditor

import (
	"context"
	"encoding/binary"
	"fmt"
	"image"
	"io"
	"slices"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/marciodojr/mastersystem-design/internal/frontend/ui"
	"github.com/marciodojr/mastersystem-design/internal/romkit/sound"
)

type peak struct{ low, high int16 }

type waveEntry struct {
	steps     []sound.Step
	mask      uint8
	peaks     []peak
	amplitude int
}

type waveformCache struct {
	entries                map[int]*waveEntry
	revision               uint64
	selected, first, count int
	mask                   uint8
	job                    *waveEntry
	result                 <-chan []peak
	cancel                 context.CancelFunc
}

func (w *waveformCache) cancelJob() {
	if w.cancel != nil {
		w.cancel()
	}
	w.cancel = nil
	w.result = nil
	w.job = nil
}

func sameSteps(a, b []sound.Step) bool {
	return slices.EqualFunc(a, b, func(x, y sound.Step) bool { return x.Frames == y.Frames && slices.Equal(x.Updates, y.Updates) })
}

// Prioritize the selected effect, then build visible thumbnails one at a time.
// A name or loop edit leaves the immutable sample inputs unchanged.
func (e *editor) updateWaves(l soundLayout) {
	w := &e.waves
	if e.sliderDrag != nil || e.timeline.drag != nil {
		w.cancelJob()
		return
	}
	effects, first, selected := e.browserSource()
	mask := e.displayMask()
	count := min(l.capacity(), len(effects)-first)
	if w.entries == nil || w.revision != e.editRevision || w.first != first || w.count != count || w.selected != selected || w.mask != mask {
		next := make(map[int]*waveEntry, count+1)
		keepJob := false
		for i := -1; i < count; i++ {
			idx := first + i
			if i < 0 {
				idx = selected
			}
			if next[idx] != nil {
				continue
			}
			var steps []sound.Step
			if idx < 0 {
				steps = e.currentCue().Steps
			} else {
				steps = effects[idx].Steps
			}
			muted := uint8(0)
			if idx == selected {
				muted = mask
			}
			entry := w.entries[idx]
			if entry == nil || entry.mask != muted || !sameSteps(entry.steps, steps) {
				entry = &waveEntry{steps: slices.Clone(steps), mask: muted}
				for j := range steps {
					entry.steps[j].Updates = slices.Clone(steps[j].Updates)
				}
			}
			next[idx] = entry
			keepJob = keepJob || entry == w.job
		}
		w.entries = next
		w.revision, w.first, w.count, w.selected, w.mask = e.editRevision, first, count, selected, mask
		needsSelected := next[w.selected] != w.job && next[w.selected].peaks == nil
		if w.job != nil && (!keepJob || needsSelected) {
			w.cancelJob()
		}
	}
	if w.job != nil {
		select {
		case peaks := <-w.result:
			w.job.peaks = peaks
			for _, p := range peaks {
				w.job.amplitude = max(w.job.amplitude, -int(p.low), int(p.high))
			}
			w.cancelJob()
		default:
			return
		}
	}
	for i := -1; i < count; i++ {
		idx := first + i
		if i < 0 {
			idx = w.selected
		}
		entry := w.entries[idx]
		if entry.peaks != nil {
			continue
		}
		ctx, cancel := context.WithCancel(context.Background())
		result := make(chan []peak, 1)
		w.job, w.result, w.cancel = entry, result, cancel
		go func() { result <- renderWave(ctx, entry.steps, entry.mask) }()
		return
	}
}

// Accumulate signed min/max pairs from the actual stereo stream. Storage is
// bounded independently of effect duration, and each job owns its steps.
func renderWave(ctx context.Context, steps []sound.Step, mask uint8) []peak {
	mix := &sound.PreviewMix{}
	mix.SetMuted(mask)
	src, err := mix.Stream(sound.Effect{Steps: steps})
	if err != nil {
		return []peak{}
	}
	var frames uint64
	for _, step := range steps {
		frames += uint64(step.Frames)
	}
	samples := int64(sound.PreviewSamples(frames))
	bins := min(samples, 16384)
	peaks := make([]peak, bins)
	var buf [8192]byte
	var pos int64
	for pos < samples {
		if ctx.Err() != nil {
			return nil
		}
		n, err := io.ReadFull(src, buf[:min(int64(len(buf)), 4*(samples-pos))])
		if err != nil {
			return []peak{}
		}
		for i := 0; i < n; i += 4 {
			sample := int16(binary.LittleEndian.Uint16(buf[i:]))
			b := &peaks[pos*bins/samples]
			b.low = min(b.low, sample)
			b.high = max(b.high, sample)
			pos++
		}
	}
	return peaks
}

func (e *editor) drawWave(screen *ebiten.Image, idx int, r image.Rectangle, offset, extent int) {
	entry := e.waves.entries[idx]
	if entry == nil || len(entry.peaks) == 0 || e.waves.revision != e.editRevision || (idx == e.waves.selected && entry.mask != e.displayMask()) {
		return
	}
	mid := r.Min.Y + r.Dy()/2
	fill(screen, r, buttonTheme.Canvas)
	fill(screen, image.Rect(r.Min.X, mid, r.Max.X, mid+1), buttonTheme.Border)
	n := len(entry.peaks)
	for x := 0; x < r.Dx() && x+offset < extent; x++ {
		start := (x + offset) * n / extent
		end := max(start+1, (x+offset+1)*n/extent)
		var p peak
		for _, v := range entry.peaks[start:end] {
			p.low = min(p.low, v.low)
			p.high = max(p.high, v.high)
		}
		if p.low == 0 && p.high == 0 {
			continue
		}
		top := mid - int(p.high)*(r.Dy()-2)/(2*entry.amplitude)
		bottom := mid - int(p.low)*(r.Dy()-2)/(2*entry.amplitude)
		fill(screen, image.Rect(r.Min.X+x, top, r.Min.X+x+1, bottom+1), buttonTheme.Focus)
	}
}

func (a timeAxis) wave() image.Rectangle {
	r := a.area
	r.Max.Y = r.Min.Y - 64
	r.Min.Y = r.Max.Y - 64
	return r
}

func (a timeAxis) mixButton(ch int, solo bool) image.Rectangle {
	r := a.track(ch)
	x := r.Min.X - 74
	if solo {
		x += 34
	}
	return image.Rect(x, r.Min.Y+r.Dy()/2, x+30, r.Min.Y+r.Dy()/2+24)
}

func (e *editor) drawMonitor(v *ebiten.Image, a timeAxis) {
	r := a.wave()
	_, _, selected := e.browserSource()
	e.drawWave(v, selected, r, a.offset, a.extent)
	label := "Mix"
	if e.monitor.isolated && e.playing() {
		label = trackNames[e.monitor.channel]
	}
	e.label(v, label, r.Min.X-70, r.Min.Y+3, ui.CompactFontSize, buttonTheme.Text)
	e.label(v, "Peak fit", r.Min.X-70, r.Min.Y+23, ui.ButtonFontSize, buttonTheme.SecondaryText)
	if e.player != nil && e.monitor.end > 0 {
		n := e.monitor.position(e.player.Position())
		x := r.Min.X - a.offset + int(float64(n)*float64(a.extent)/float64(sound.PreviewSamples(uint64(a.total))))
		if x >= r.Min.X && x < r.Max.X {
			fill(v, image.Rect(x, r.Min.Y, min(x+2, r.Max.X), a.area.Max.Y), buttonTheme.Caution)
		}
		e.label(v, fmt.Sprintf("%.2f s", float64(n)/sound.SampleRate), r.Min.X-70, r.Min.Y+43, ui.ButtonFontSize, buttonTheme.Caution)
	}
}
