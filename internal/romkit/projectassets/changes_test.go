package projectassets

import (
	"maps"
	"testing"

	"github.com/marciodojr/mastersystem-design/internal/romkit/tile"
)

func TestTileChangesRejectLateNestedAndClosedDelivery(t *testing.T) {
	p := tile.NewProject()
	if err := p.CreateSet("Second"); err != nil {
		t.Fatal(err)
	}
	p.SwapTiles(0, 1)
	s := NewTileChanges(p)
	var events []TileChange
	s.Subscribe(func(c TileChange) {
		events = append(events, c)
		if !s.Delivering() {
			t.Fatal("unguarded callback")
		}
		s.Commit(tile.NewProject(), 99)
	})
	p.Tiles[0][0] = 1
	p.Tiles[1][0] = 2
	s.Commit(p, 2)
	if len(events) != 1 || events[0].Revision != 2 || !events[0].Changed(0) || !events[0].Changed(1) || s.Delivering() {
		t.Fatalf("delivery: %+v", events)
	}
	got := maps.Collect(events[0].Patterns())
	if len(got) != 2 || got[0] != p.Catalog.Slots[0] || got[1] != p.Catalog.Slots[1] {
		t.Fatalf("lost catalog identities: %v", got)
	}
	s.Commit(p, 4) // No change, but revision 3 is now obsolete.
	p.Palette[1] ^= 1
	for _, rev := range []uint64{1, 2, 3, 4} {
		s.Commit(p, rev)
	}
	if len(events) != 1 {
		t.Fatal("late or unchanged data reached subscribers")
	}
	s.Commit(p, 5)
	p.SwapTiles(0, 1)
	s.Commit(p, 6)
	if len(events) != 3 || !events[1].Palette || !events[2].Structure {
		t.Fatalf("palette or structure: %+v", events)
	}
	s.Close()
	p.Tiles[0][1] = 4
	s.Commit(p, 7)
	if len(events) != 3 {
		t.Fatal("closed session delivered an edit")
	}
}

func TestCloseStopsCurrentDelivery(t *testing.T) {
	p := tile.NewProject()
	s := NewTileChanges(p)
	s.Subscribe(func(TileChange) { s.Close() })
	s.Subscribe(func(TileChange) { t.Fatal("callback after close") })
	p.Tiles[0][0] = 1
	s.Commit(p, 1)
}
