package edit

// SavePoint identifies versions independently of stack depth and redraw counts.
// A project transaction can restore a dependent asset's previous position.
type SavePoint struct{ current, saved, next uint64 }

func (s *SavePoint) Position() uint64 { return s.current }
func (s *SavePoint) MarkSaved()       { s.saved = s.current }
func (s *SavePoint) Dirty() bool      { return s.current != s.saved }
func (s *SavePoint) Advance()         { s.next++; s.current = s.next }

// SetPosition restores a position captured from this same SavePoint.
func (s *SavePoint) SetPosition(position uint64) { s.current = position }

type entry[T any] struct {
	value    T
	position uint64
}

// History holds owned snapshots or reversible transactions for one document.
type History[T any] struct {
	SavePoint
	undo, redo []entry[T]
	pending    *T
	moving     bool
}

func (h *History[T]) Len(redo bool) int {
	if redo {
		return len(h.redo)
	}
	return len(h.undo)
}

// Clear discards obsolete references without changing the saved version.
func (h *History[T]) Clear() { h.undo, h.redo, h.pending = nil, nil, nil }

func (h *History[T]) Any(match func(T) bool) bool {
	for _, stack := range [][]entry[T]{h.undo, h.redo} {
		for _, item := range stack {
			if match(item.value) {
				return true
			}
		}
	}
	return false
}

// Begin retains only the first checkpoint of a gesture.
func (h *History[T]) Begin(before T) {
	if h.pending == nil {
		h.pending = &before
	}
}
func (h *History[T]) Pending() *T { return h.pending }
func (h *History[T]) Finish(commit bool) {
	before := h.pending
	h.pending = nil
	if commit && before != nil {
		h.Record(*before)
	}
}

// Next returns the next entry without moving either cursor.
func (h *History[T]) Next(redo bool) (T, bool) {
	stack := h.undo
	if redo {
		stack = h.redo
	}
	if len(stack) == 0 {
		var zero T
		return zero, false
	}
	return stack[len(stack)-1].value, true
}

func (h *History[T]) Record(before T) {
	h.RecordView(before)
	h.Advance()
}

// RecordView participates in ordering, eviction and branching while keeping
// the current document version, including its relationship to the save point.
func (h *History[T]) RecordView(before T) {
	if len(h.undo) == 64 {
		copy(h.undo, h.undo[1:])
		h.undo = h.undo[:63]
	}
	h.undo = append(h.undo, entry[T]{before, h.Position()})
	h.redo = nil
}

// Move prepares the inverse and an infallible commit without modifying live
// data. Rejection leaves both stacks intact. Observers called by commit see
// the new position and cannot recursively move the cursor.
func (h *History[T]) Move(redo bool, prepare func(T) (T, func(), error)) error {
	if h.moving || h.Len(redo) == 0 {
		return nil
	}
	h.moving = true
	defer func() { h.moving = false }()
	from, to := &h.undo, &h.redo
	if redo {
		from, to = to, from
	}
	i := len(*from) - 1
	target := (*from)[i]
	inverse, commit, err := prepare(target.value)
	if err != nil {
		return err
	}
	*to = append(*to, entry[T]{inverse, h.Position()})
	(*from)[i] = entry[T]{}
	*from = (*from)[:i]
	h.pending = nil
	h.SetPosition(target.position)
	commit()
	return nil
}
