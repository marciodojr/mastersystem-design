package interaction

import (
	"testing"
	"time"
)

func TestDebounceLatestOnly(t *testing.T) {
	var d Debounce
	at := time.Unix(0, 0)
	const delay = 250 * time.Millisecond
	if d.Due(at) {
		t.Fatal("idle")
	}
	d.Schedule(at, delay)
	d.Schedule(at.Add(delay/2), delay)
	end := at.Add(delay + delay/2)
	if d.Due(at.Add(delay)) || d.Due(end.Add(-1)) || !d.Due(end) || d.Due(end) {
		t.Fatal("expected one update at the last deadline")
	}
	d.Schedule(end, delay)
	d.Cancel()
	if d.Due(end.Add(delay)) {
		t.Fatal("stale work after cancellation")
	}
	d.Schedule(end, 0)
	if !d.Due(end) {
		t.Fatal("zero delay")
	}
}

func TestThrottle(t *testing.T) {
	var p Throttle
	at := time.Unix(0, 0)
	const step = 16 * time.Millisecond
	if !p.Allow(at, step) || p.Allow(at, step) || p.Allow(at.Add(step-1), step) || !p.Allow(at.Add(step), step) {
		t.Fatal("rejected samples must not extend the interval")
	}
}

func TestExecutionGuard(t *testing.T) {
	var g ExecutionGuard
	for range 2 {
		if !g.Begin() || g.Begin() {
			t.Fatal("expected one activation until completion")
		}
		g.Finish()
	}
}
