// Package history coordinates undo and redo for edits that span project assets.
package history

import (
	"maps"

	"github.com/marciodojr/mastersystem-design/internal/edit"
	"github.com/marciodojr/mastersystem-design/internal/romkit/tile"
)

// Kind identifies a document with its own undo stack.
type Kind uint8

const (
	None Kind = iota
	Tiles
	Palettes
	Sprites
	Entities
	Sound
	kindCount
)

// Source supplies owned snapshots. Preparation must leave live assets untouched
// until the returned commit runs with the new cursor's saved status.
type Source interface {
	Revision(Kind) uint64
	Capture(Kind) *Checkpoint
	RoomSnapshots() []RoomState
	PrepareRestore(Kind, Checkpoint, Checkpoint) (func(saved bool), error)
}

type Session struct {
	Source   Source
	Bindings map[string]string
	stacks   [kindCount]edit.History[transaction]
}

type transaction struct {
	before, after Checkpoint
	view          func(redo bool)
	search        bool
}

// RecordSearch puts a reversible query edit on the Tiles timeline. It needs
// neither asset snapshots nor a new document version.
func (s *Session) RecordSearch(restore func(bool)) {
	s.stacks[Tiles].RecordView(transaction{view: restore, search: true})
}

// RecordDraft joins Generator gestures to Tiles history without advancing the save point.
func (s *Session) RecordDraft(restore func(bool)) {
	s.stacks[Tiles].RecordView(transaction{view: restore})
}

func (s *Session) NextIsSearch(redo bool) bool {
	tx, ok := s.stacks[Tiles].Next(redo)
	return ok && tx.search
}

func (s *Session) Reset(bindings map[string]string) {
	s.stacks = [kindCount]edit.History[transaction]{}
	s.Bindings = maps.Clone(bindings)
}

func (s *Session) MarkSaved() {
	for _, k := range []Kind{Tiles, Palettes, Sound} {
		s.stacks[k].MarkSaved()
	}
}

// Slot reassignment invalidates both stacks sharing the actor library.
func (s *Session) ClearActorHistory() {
	s.stacks[Sprites].Clear()
	s.stacks[Entities].Clear()
}

func (s *Session) Checkpoint(k Kind) *Checkpoint {
	if k == None {
		return nil
	}
	c := s.Source.Capture(k)
	if c != nil && k == Sound {
		c.bindings = maps.Clone(s.Bindings)
	}
	return c
}

func (s *Session) Begin(k Kind) {
	h := &s.stacks[k]
	if h.Pending() == nil {
		if before := s.Checkpoint(k); before != nil {
			h.Begin(transaction{before: *before})
		}
	}
}

func (s *Session) Finish(k Kind) {
	h := &s.stacks[k]
	if tx := h.Pending(); tx != nil {
		changed := tx.before.Revision != s.Source.Revision(k)
		if changed {
			tx.after = *s.Checkpoint(k)
		}
		h.Finish(changed)
	}
}

// Cancel drops an unfinished gesture without changing the saved position.
func (s *Session) Cancel(k Kind) { s.stacks[k].Finish(false) }

func (s *Session) Dirty(k Kind) bool { return s.stacks[k].Dirty() }

func (s *Session) Record(k Kind, before Checkpoint) {
	s.stacks[k].Record(transaction{before: before, after: *s.Checkpoint(k)})
}

// RecordImport keeps the set identity specific to this transaction, even
// when an import reuses an existing set without allocating new slots.
func (s *Session) RecordImport(before Checkpoint, set tile.SetID) {
	after := s.Checkpoint(Tiles)
	after.ImportedSet = set
	s.stacks[Tiles].Record(transaction{before: before, after: *after})
}

func (s *Session) CanRestore(k Kind, redo bool) bool {
	return s.stacks[k].Len(redo) > 0
}

func (s *Session) Restore(k Kind, redo bool) error {
	h := &s.stacks[k]
	return h.Move(redo, func(tx transaction) (transaction, func(), error) {
		if tx.view != nil {
			return tx, func() { tx.view(redo) }, nil
		}
		target, expected := tx.before, tx.after
		if redo {
			target, expected = expected, target
		}
		if err := s.checkRestore(k, &target, expected); err != nil {
			return tx, nil, err
		}
		commit, err := s.Source.PrepareRestore(k, target, expected)
		if err != nil {
			return tx, nil, err
		}
		return tx, func() {
			if k == Sound {
				s.Bindings = maps.Clone(target.bindings)
			}
			if k == Tiles && target.StructuralChange(expected) {
				s.ClearActorHistory()
			}
			commit(!h.Dirty())
		}, nil
	})
}
