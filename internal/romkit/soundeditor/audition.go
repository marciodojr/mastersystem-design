package soundeditor

import (
	"context"
	"fmt"
	"io"
	"math"
	"time"

	"github.com/marciodojr/mastersystem-design/internal/romkit/sound"
)

type monitorState struct {
	muted, solo    uint8
	mix            *sound.PreviewMix
	start, end     int64
	loop, isolated bool
	channel        int
	pending        <-chan io.Reader
	cancel         context.CancelFunc
}

func (m *monitorState) mask() uint8 {
	if m.solo != 0 {
		return m.muted | (^m.solo & 15)
	}
	return m.muted
}
func (m *monitorState) waveMask() uint8 {
	if m.isolated && m.mix != nil {
		return 15 &^ (1 << m.channel)
	}
	return m.mask()
}

func (m *monitorState) toggle(ch int, solo bool) {
	if solo {
		m.solo ^= 1 << ch
	} else {
		m.muted ^= 1 << ch
	}
	if m.mix != nil {
		m.isolated = false
		m.mix.SetMuted(m.mask())
	}
}

func (m *monitorState) cancelPreview() {
	if m.cancel != nil {
		m.cancel()
	}
	m.pending = nil
	m.cancel = nil
	m.mix = nil
	m.isolated = false
}

func (e *editor) playing() bool { return e.player != nil || e.monitor.pending != nil }

func (e *editor) togglePreview() {
	if e.playing() {
		e.stop()
		e.report("Preview stopped", false)
		return
	}
	e.audition("restart")
}

// Generator auditions are independent of the editor's monitoring settings.
func (e *editor) preview(effect sound.Effect) {
	if e.playing() {
		e.stop()
		e.report("Preview stopped", false)
		return
	}
	frames := 0
	for _, s := range effect.Steps {
		frames += int(s.Frames)
	}
	e.monitor.start, e.monitor.end, e.monitor.loop = 0, int64(sound.PreviewSamples(uint64(frames))), effect.Loop
	src, err := effect.Preview()
	if err != nil {
		e.monitor.cancelPreview()
		e.report("Preview failed: "+err.Error(), true)
		return
	}
	e.startPlayer(src)
}

func (e *editor) audition(action string) {
	e.stop()
	m := &e.monitor
	ss := e.sequence()
	first, last := 0, ss[len(ss)-1].end
	effect := *e.effect()
	mask := m.mask()
	m.isolated = action == "channel"
	if m.isolated {
		m.channel = e.timeline.channel
		mask = 15 &^ (1 << m.channel)
	}
	if action == "step" || action == "from" {
		effect.Loop = false
		first = ss[e.selected].start
		if action == "step" {
			last = ss[e.selected].end
		}
	}
	m.loop = effect.Loop
	m.start = int64(sound.PreviewSamples(uint64(first)))
	m.end = int64(sound.PreviewSamples(uint64(last)))
	m.mix = &sound.PreviewMix{}
	m.mix.SetMuted(mask)
	src, err := m.mix.Stream(effect)
	if err != nil {
		e.monitor.cancelPreview()
		e.report("Preview failed: "+err.Error(), true)
		return
	}
	if !m.loop {
		src = io.LimitReader(src, m.end*4)
	}
	if m.start == 0 {
		e.startPlayer(src)
		return
	}
	// Advance through preceding writes and samples, including the noise LFSR.
	ctx, cancel := context.WithCancel(context.Background())
	ready := make(chan io.Reader, 1)
	m.pending, m.cancel = ready, cancel
	go func(skip int64) {
		defer close(ready)
		if skipPCM(ctx, src, skip) {
			ready <- src
		}
	}(m.start * 4)
}

func skipPCM(ctx context.Context, r io.Reader, remaining int64) bool {
	var buf [8192]byte
	for remaining > 0 {
		if ctx.Err() != nil {
			return false
		}
		n, err := io.ReadFull(r, buf[:min(int64(len(buf)), remaining)])
		if err != nil {
			return false
		}
		remaining -= int64(n)
	}
	return true
}

func (e *editor) pollPreview() {
	m := &e.monitor
	select {
	case src := <-m.pending:
		m.cancel()
		m.pending = nil
		m.cancel = nil
		if src == nil {
			e.report("Could not seek to step", true)
			return
		}
		e.startPlayer(src)
	default:
	}
}

func (m monitorState) position(elapsed time.Duration) int64 {
	n := int64(elapsed/time.Second)*sound.SampleRate + int64(elapsed%time.Second)*sound.SampleRate/int64(time.Second)
	if m.loop && m.end > m.start {
		n %= m.end - m.start
	}
	return min(m.end, m.start+n)
}

func pitch(period int) string {
	hz := sound.ToneHz(period)
	if hz == 0 {
		return "Constant"
	}
	midi := int(math.Round(69 + 12*math.Log2(hz/440)))
	note := [12]string{"C", "C#", "D", "D#", "E", "F", "F#", "G", "G#", "A", "A#", "B"}[midi%12]
	return fmt.Sprintf("%.1f Hz ~%s%d", hz, note, midi/12-1)
}
