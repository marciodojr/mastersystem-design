package projectassets

import (
	"iter"
	"maps"
	"reflect"
	"slices"

	"github.com/marciodojr/mastersystem-design/internal/romkit/tile"
)

// TileChange describes one committed revision. A structural change replaces
// the slot mapping. Ordinary pixel edits retain their project-local identities.
type TileChange struct {
	Revision                 uint64
	Palette, Structure, Sets bool
	patterns                 map[int]tile.TileSlot
}

// Patterns exposes changed slots and their catalog IDs without sharing a writable map.
func (c TileChange) Patterns() iter.Seq2[int, tile.TileSlot] {
	return maps.All(c.patterns)
}

// Changed reports a pixel change at a slot in an unchanged catalog order.
func (c TileChange) Changed(slot int) bool {
	_, ok := c.patterns[slot]
	return ok
}

// TileChanges belongs to one editor session and runs on its update thread.
// The independent baseline excludes in-progress strokes and canceled edits.
type TileChanges struct {
	last               tile.Project
	revision           uint64
	listeners          []func(TileChange)
	delivering, closed bool
}

func NewTileChanges(p tile.Project) *TileChanges {
	p.EnsureCatalog()
	return &TileChanges{last: p.Clone()}
}

// Subscribe binds a preview for the lifetime of this session.
func (s *TileChanges) Subscribe(f func(TileChange)) {
	if !s.closed && !s.delivering && f != nil {
		s.listeners = append(s.listeners, f)
	}
}

func (s *TileChanges) Delivering() bool { return s != nil && s.delivering }

func (s *TileChanges) Close() {
	s.closed = true
	s.listeners = nil
	s.last = tile.Project{}
}

// Commit is called after the editor and any dependent edits have succeeded.
// Advance the watermark even on an identical snapshot to reject late revisions.
func (s *TileChanges) Commit(p tile.Project, revision uint64) {
	if s == nil || s.closed || s.delivering || revision <= s.revision {
		return
	}
	p.EnsureCatalog()
	old := s.last
	change := TileChange{
		Revision:  revision,
		Palette:   p.Palette != old.Palette,
		Structure: !slices.Equal(p.Catalog.Slots, old.Catalog.Slots),
		Sets:      !slices.Equal(p.Catalog.Sets, old.Catalog.Sets) || !reflect.DeepEqual(p.Catalog.Sheets, old.Catalog.Sheets),
	}
	s.revision = revision
	if !change.Structure {
		for slot, pattern := range p.Tiles {
			if old.Tiles[slot] != pattern {
				if change.patterns == nil {
					change.patterns = make(map[int]tile.TileSlot)
				}
				change.patterns[slot] = p.Catalog.Slots[slot]
			}
		}
	}
	if !change.Structure && !change.Sets && !change.Palette && len(change.patterns) == 0 {
		return
	}
	s.last = p.Clone()
	s.delivering = true
	defer func() { s.delivering = false }()
	for _, f := range s.listeners {
		if s.closed {
			return
		}
		f(change)
	}
}
