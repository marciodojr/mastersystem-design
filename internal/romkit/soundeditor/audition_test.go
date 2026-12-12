package soundeditor

import (
	"bytes"
	"context"
	"encoding/binary"
	"io"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/marciodojr/mastersystem-design/internal/romkit/sound"
)

func TestAuditionRanges(t *testing.T) {
	e := sampleTimeline()
	e.selected = 1
	e.effect().Loop = true
	raw, err := e.effect().Project().Preview()
	if err != nil {
		t.Fatal(err)
	}
	pcm, err := io.ReadAll(raw)
	if err != nil {
		t.Fatal(err)
	}
	for action, end := range map[string]int{"step": 9, "from": 25} {
		e.audition(action)
		select {
		case r := <-e.monitor.pending:
			if r == nil {
				t.Fatal("missing stream")
			}
			got, err := io.ReadAll(r)
			if err != nil || !bytes.Equal(got, pcm[sound.PreviewSamples(3)*4:sound.PreviewSamples(uint64(end))*4]) {
				t.Fatalf("%s lost inherited state or length", action)
			}
		case <-time.After(3 * time.Second):
			t.Fatal("seek timeout")
		}
		e.StopPreview()
	}
	e.audition("from")
	e.StopPreview()
	if e.playing() || !e.effect().Loop || e.dirty {
		t.Fatal("cancel affected project")
	}
}
func TestMonitorAndWaveform(t *testing.T) {
	e := sampleTimeline()
	l := e.layout()
	a := e.axis(l)
	before, err := e.effect().Project().Encode()
	if err != nil {
		t.Fatal(err)
	}
	e.click(a.mixButton(3, true).Min)
	if e.monitor.mask() != 7 || e.timeline.channel != 3 {
		t.Fatal("noise solo")
	}
	e.click(a.mixButton(3, false).Min)
	if e.monitor.mask() != 15 {
		t.Fatal("mute overrides solo")
	}
	quiet := renderWave(context.Background(), e.effect().Steps, e.monitor.mask())
	if len(quiet) == 0 || slices.ContainsFunc(quiet, func(p peak) bool { return p != (peak{}) }) {
		t.Fatal("muted waveform")
	}
	after, err := e.effect().Project().Encode()
	if err != nil || !bytes.Equal(before, after) || e.dirty {
		t.Fatal("monitor edited project")
	}
	steps := e.effect().Steps[:1]
	got := renderWave(context.Background(), steps, 0)
	src, err := (sound.Effect{Steps: steps}).Preview()
	if err != nil {
		t.Fatal(err)
	}
	pcm, err := io.ReadAll(src)
	if err != nil || len(pcm) != len(got)*4 {
		t.Fatal("waveform length")
	}
	for i, p := range got {
		v := int16(binary.LittleEndian.Uint16(pcm[i*4:]))
		if p.low != min(0, v) || p.high != max(0, v) {
			t.Fatalf("sample %d", i)
		}
	}
}
func TestWaveCacheSnapshot(t *testing.T) {
	e := sampleTimeline()
	defer e.StopPreview()
	l := e.layout()
	e.updateWaves(l)
	first := e.waves.job
	e.setNumber(numberControl{periodField, 0}, 88)
	if first.steps[0].Updates[0].Value != 254 {
		t.Fatal("worker sees mutable steps")
	}
	e.updateWaves(l)
	current := e.waves.job
	if current == first {
		t.Fatal("stale job")
	}
	deadline := time.Now().Add(3 * time.Second)
	for e.waves.job != nil && time.Now().Before(deadline) {
		time.Sleep(time.Millisecond)
		e.updateWaves(l)
	}
	if current.amplitude == 0 {
		t.Fatal("missing waveform")
	}
	e.selectStep(1)
	e.zoomTimeline("zoom_in")
	e.runToolbarAction("loop")
	e.updateWaves(l)
	if e.waves.entries[0] != current || e.waves.job != nil {
		t.Fatal("unchanged samples regenerated")
	}
}
func TestPreviewPositionAndPitch(t *testing.T) {
	m := monitorState{start: 100, end: 10100, loop: true}
	if m.position(time.Second) != 4200 {
		t.Fatal("loop position")
	}
	m.loop = false
	if m.position(time.Second) != 10100 || m.position(0) != 100 {
		t.Fatal("range cursor")
	}
	if !strings.Contains(pitch(254), "440.4 Hz ~A4") || sound.ToneHz(1) != 0 {
		t.Fatal("divider conversion")
	}
}
