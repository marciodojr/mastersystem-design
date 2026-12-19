package history

import (
	"errors"
	"testing"

	"github.com/marciodojr/mastersystem-design/internal/edit"
	"github.com/marciodojr/mastersystem-design/internal/romkit/actor"
	"github.com/marciodojr/mastersystem-design/internal/romkit/tile"
)

type memorySource struct {
	current Checkpoint
	commits int
	saved   bool
	reject  error
}

func (m *memorySource) Revision(Kind) uint64 { return m.current.Revision }
func (m *memorySource) Capture(Kind) *Checkpoint {
	c := m.current
	c.Actors = CloneActors(c.Actors)
	c.Tiles = c.Tiles.Clone()
	return &c
}
func (m *memorySource) RoomSnapshots() []RoomState { return m.current.Rooms }
func (m *memorySource) PrepareRestore(_ Kind, target, expected Checkpoint) (func(bool), error) {
	if m.reject != nil {
		return nil, m.reject
	}
	return func(saved bool) { m.current = target; m.commits++; m.saved = saved }, nil
}

func TestGestureAndSavePoint(t *testing.T) {
	src := &memorySource{}
	s := Session{Source: src}
	s.Begin(Sprites)
	s.Finish(Sprites)
	if s.CanRestore(Sprites, false) {
		t.Fatal("unchanged gesture recorded")
	}
	for i := 1; i <= 3; i++ {
		s.Begin(Sprites)
		src.current.Revision++
		src.current.Actors.Sprites = append(src.current.Actors.Sprites, actor.Sprite{ID: "new"})
	}
	s.Finish(Sprites)
	if err := s.Restore(Sprites, false); err != nil {
		t.Fatal(err)
	}
	if !src.saved || len(src.current.Actors.Sprites) != 0 || s.CanRestore(Sprites, false) {
		t.Fatal("gesture did not undo in one step")
	}
	src.reject = errors.New("busy")
	if err := s.Restore(Sprites, true); !errors.Is(err, src.reject) || src.commits != 1 || !s.CanRestore(Sprites, true) {
		t.Fatal("rejected redo moved the cursor")
	}
	src.reject = nil
	if err := s.Restore(Sprites, true); err != nil {
		t.Fatal(err)
	}
	if src.saved || len(src.current.Actors.Sprites) != 3 {
		t.Fatal("redo missed the final gesture state")
	}
}

func TestTileUndoProtectsLaterActorEdits(t *testing.T) {
	src := &memorySource{}
	src.current.Tiles.Project = tile.NewProject()
	src.current.Tiles.Project.EnsureCatalog()
	s := Session{Source: src}
	s.Begin(Tiles)
	src.current.Tiles.Project.Catalog.Slots[0].ID++
	src.current.Revision++
	s.Finish(Tiles)
	s.MarkSaved()
	src.current.Tiles.Project.Catalog.Slots[0].ID++
	if err := s.Restore(Tiles, false); !errors.Is(err, edit.ErrHistoryConflict) {
		t.Fatalf("changed slot undo = %v", err)
	}
	src.current.Tiles.Project.Catalog.Slots[0].ID--
	src.current.Actors.Sprites = []actor.Sprite{{ID: "later"}}
	if err := s.Restore(Tiles, false); !errors.Is(err, edit.ErrHistoryConflict) {
		t.Fatalf("undo conflict = %v", err)
	}
	if src.commits != 0 || !s.CanRestore(Tiles, false) || s.Dirty(Tiles) {
		t.Fatal("conflict changed assets or history")
	}
	src.current.Actors.Sprites = nil
	if err := s.Restore(Tiles, false); err != nil || src.saved {
		t.Fatalf("undo away from save point: %v", err)
	}
	if err := s.Restore(Tiles, true); err != nil || !src.saved {
		t.Fatalf("redo to save point: %v", err)
	}
}

func TestSearchAndTilesShareSavePoint(t *testing.T) {
	src := &memorySource{}
	s := Session{Source: src}
	draw := func() { s.Begin(Tiles); src.current.Revision++; s.Finish(Tiles) }
	query := false
	search := func() { query = true; s.RecordSearch(func(redo bool) { query = redo }) }
	move := func(redo, text, dirty bool) {
		t.Helper()
		if !s.CanRestore(Tiles, redo) || s.NextIsSearch(redo) != text {
			t.Fatal("wrong next step")
		}
		calls := src.commits
		if err := s.Restore(Tiles, redo); err != nil {
			t.Fatal(err)
		}
		if s.Dirty(Tiles) != dirty || (text && calls != src.commits) || (!text && src.saved == dirty) {
			t.Fatal("wrong asset version or unexpected restore")
		}
	}
	draw()
	search()
	s.MarkSaved()
	move(false, true, false)
	if query {
		t.Fatal("query still set")
	}
	move(false, false, true)
	move(true, false, false)
	move(true, true, false)
	if !query {
		t.Fatal("query missing")
	}
	move(false, true, false)
	draw()
	if s.CanRestore(Tiles, true) {
		t.Fatal("stale text redo")
	}
	move(false, false, false)
	search()
	if s.CanRestore(Tiles, true) || s.Dirty(Tiles) {
		t.Fatal("stale project redo or dirty search")
	}
	s.Reset(nil)
	if s.CanRestore(Tiles, false) || s.CanRestore(Tiles, true) {
		t.Fatal("search survived project reset")
	}
}
