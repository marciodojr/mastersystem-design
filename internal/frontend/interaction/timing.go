package interaction

import "time"

// Debounce schedules one trailing update after the most recent request.
// The UI loop owns the latest value and polls Due, even on idle frames.
type Debounce struct {
	deadline time.Time
	pending  bool
}

func (d *Debounce) Schedule(now time.Time, delay time.Duration) {
	d.deadline, d.pending = now.Add(delay), true
}

func (d *Debounce) Due(now time.Time) bool {
	if !d.pending || now.Before(d.deadline) {
		return false
	}
	d.Cancel()
	return true
}

func (d *Debounce) Cancel() { *d = Debounce{} }

// Throttle admits the first sample immediately. The owner applies the
// final value on release even if the last preview sample was skipped.
type Throttle struct{ next time.Time }

func (t *Throttle) Allow(now time.Time, interval time.Duration) bool {
	if now.Before(t.next) {
		return false
	}
	t.next = now.Add(interval)
	return true
}

// ExecutionGuard belongs to one operation on the UI loop. Return worker
// completions to that loop before calling Finish.
type ExecutionGuard struct{ busy bool }

func (g *ExecutionGuard) Begin() bool {
	if g.busy {
		return false
	}
	g.busy = true
	return true
}

func (g *ExecutionGuard) Finish() { g.busy = false }
