package edit

import (
	"errors"
	"testing"
)

func TestHistoryTransactions(t *testing.T) {
	var h History[int]
	current := 0
	move := func(redo, fail bool) {
		t.Helper()
		rejected := errors.New("invalid target")
		pos, undo, redoCount, value := h.Position(), h.Len(false), h.Len(true), current
		err := h.Move(redo, func(target int) (int, func(), error) {
			if fail {
				return 0, nil, rejected
			}
			return current, func() {
				current = target
				if h.Position() == pos {
					t.Fatal("observer saw old position")
				}
				h.Move(!redo, func(int) (int, func(), error) { t.Fatal("recursive move"); return 0, nil, nil })
			}, nil
		})
		if fail {
			if err != rejected || pos != h.Position() || undo != h.Len(false) || redoCount != h.Len(true) || current != value {
				t.Fatal("rejected move changed history")
			}
		} else if err != nil {
			t.Fatal(err)
		}
	}
	h.Begin(current)
	h.Begin(1)
	current = 2
	h.Finish(true)
	h.MarkSaved()
	move(false, true)
	move(false, false)
	if current != 0 || !h.Dirty() {
		t.Fatal("gesture did not undo to its start")
	}
	h.Begin(current)
	h.Finish(false)
	move(true, true)
	move(true, false)
	if current != 2 || h.Dirty() {
		t.Fatal("redo missed saved version")
	}
	move(false, false)
	h.Record(current)
	if !h.Dirty() || h.Len(true) != 0 {
		t.Fatal("branch reused saved version or kept redo")
	}
	for i := 1; i <= 64; i++ {
		h.Record(i)
	}
	if h.Len(false) != 64 || h.Any(func(v int) bool { return v == 0 }) {
		t.Fatal("oldest entry survived eviction")
	}
	h.Clear()
	if !h.Dirty() || h.Len(false) != 0 {
		t.Fatal("clear changed saved state or kept entries")
	}
}
