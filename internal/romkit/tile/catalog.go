package tile

import (
	"errors"
	"fmt"
	"strings"
)

// TileID and SetID identify editable assets within one project.
type TileID uint64
type SetID uint64
type PaletteID uint64

// TileSet names a collection. Its members are ordered by their project slots.
type TileSet struct {
	ID                SetID        `json:"id"`
	Name              string       `json:"name"`
	LibraryID         string       `json:"libraryId,omitempty"`
	PaletteIDs        [2]PaletteID `json:"paletteIds,omitzero"`
	PreviewPaletteIDs [2]string    `json:"previewPaletteIds,omitzero"`
}

// TileSlot links a project pattern slot to its persistent tile and set identities.
type TileSlot struct {
	ID  TileID `json:"id"`
	Set SetID  `json:"set"`
	// SheetOnly permits build-time reuse in the unpinned suffix of the catalog.
	SheetOnly bool `json:"sheetOnly,omitempty"`
}

// Catalog stores editable metadata alongside the existing ROM slot order.
type Catalog struct {
	Sheets    []Sheet    `json:"sheets,omitempty"`
	Sets      []TileSet  `json:"sets"`
	Slots     []TileSlot `json:"slots"`
	NextID    TileID     `json:"nextTileId"`
	LastSetID SetID      `json:"lastSetId,omitempty"`
}

// EnsureCatalog assigns a default set and stable identities to a flat project.
func (project *Project) EnsureCatalog() {
	if project.Catalog != nil {
		return
	}
	catalog := &Catalog{
		Sets:   []TileSet{{ID: 1, Name: "Default Tile Set"}},
		Slots:  make([]TileSlot, len(project.Tiles)),
		NextID: TileID(len(project.Tiles)) + 1,
	}
	for i := range catalog.Slots {
		catalog.Slots[i] = TileSlot{ID: TileID(i) + 1, Set: 1}
	}
	project.Catalog = catalog
}

// SetForSlot returns the local set containing a project slot.
func (project Project) SetForSlot(index int) TileSet {
	if project.Catalog != nil && index >= 0 && index < len(project.Catalog.Slots) {
		id := project.Catalog.Slots[index].Set
		for _, set := range project.Catalog.Sets {
			if set.ID == id {
				return set
			}
		}
	}
	return TileSet{ID: 1, Name: "Default Tile Set"}
}

// AddTiles appends patterns without moving existing hardware slots.
func (project *Project) AddTiles(set SetID, patterns []Tile) error {
	if len(patterns) > 0 && len(patterns) > MaxTiles-len(project.Tiles) {
		return fmt.Errorf("adding these tiles would exceed %d pattern slots", MaxTiles)
	}
	project.EnsureCatalog()
	for _, candidate := range project.Catalog.Sets {
		if candidate.ID != set {
			continue
		}
		if TileID(len(patterns)) > ^TileID(0)-project.Catalog.NextID {
			return fmt.Errorf("tile identity range exhausted")
		}
		for range patterns {
			project.Catalog.Slots = append(project.Catalog.Slots, TileSlot{ID: project.Catalog.NextID, Set: set})
			project.Catalog.NextID++
		}
		project.Tiles = append(project.Tiles, patterns...)
		return nil
	}
	return fmt.Errorf("unknown tile set %d", set)
}

// SwapTiles swaps hardware slots while preserving tile identities. Callers that
// store slot references remap them with the same pair.
func (project *Project) SwapTiles(a, b int) {
	project.EnsureCatalog()
	project.Tiles[a], project.Tiles[b] = project.Tiles[b], project.Tiles[a]
	slots := project.Catalog.Slots
	slots[a], slots[b] = slots[b], slots[a]
}

func (catalog *Catalog) validate(tileCount int) error {
	if catalog == nil {
		return nil
	}
	if len(catalog.Sets) == 0 || len(catalog.Slots) != tileCount || catalog.NextID == 0 {
		return fmt.Errorf("tile catalog must name a set and identify all %d slots", tileCount)
	}
	sets := make(map[SetID]bool, len(catalog.Sets))
	names := make(map[string]bool, len(catalog.Sets))
	for _, set := range catalog.Sets {
		name := strings.ToLower(strings.TrimSpace(set.Name))
		if set.ID == 0 || sets[set.ID] || name == "" || names[name] {
			return fmt.Errorf("invalid or duplicate tile set %d (%q)", set.ID, set.Name)
		}
		sets[set.ID], names[name] = true, true
	}
	ids := make(map[TileID]SetID, len(catalog.Slots))
	for index, slot := range catalog.Slots {
		if slot.ID == 0 || slot.ID >= catalog.NextID || ids[slot.ID] != 0 || !sets[slot.Set] {
			return fmt.Errorf("invalid tile identity or set at slot %d", index)
		}
		ids[slot.ID] = slot.Set
	}
	return catalog.validateSheets(ids)
}

// CreateSet appends a named local set with its first blank tile.
func (project *Project) CreateSet(name string) error {
	return project.appendSet(TileSet{Name: name}, []Tile{{}})
}

// DuplicateSet appends an independent copy while retaining all existing slots.
func (project *Project) DuplicateSet(source SetID, name string) error {
	if source == 0 {
		return fmt.Errorf("select a tile set to duplicate")
	}
	project.EnsureCatalog()
	snapshot := project.CopySetWithSheet(source)
	sheet, _ := snapshot.SheetFor(source)
	if TileID(len(sheet.Stored)+len(snapshot.Tiles)) > ^TileID(0)-project.Catalog.NextID {
		return fmt.Errorf("tile identity range exhausted")
	}
	if len(snapshot.Tiles) == 0 && len(sheet.Stored) == 0 {
		return fmt.Errorf("the selected tile set has no tiles to duplicate")
	}
	duplicate := TileSet{Name: name}
	if snapshot.Catalog != nil {
		duplicate.PaletteIDs = snapshot.Catalog.Sets[0].PaletteIDs
		duplicate.PreviewPaletteIDs = snapshot.Catalog.Sets[0].PreviewPaletteIDs
	}
	if sheet.Set != 0 && (len(project.Tiles)+len(snapshot.Tiles) > MaxTiles || project.HasMovableTail()) {
		return project.copyToStorage(duplicate, snapshot)
	}
	first := len(project.Tiles)
	if err := project.appendSet(duplicate, snapshot.Tiles); err != nil {
		return err
	}
	project.copySheet(snapshot, first)
	return nil
}

// copySheet remaps a single set's pattern references to the newly appended
// slots. Its group IDs and rectangles are already relative to that sheet.
func (project *Project) copySheet(source Project, first int) {
	if source.Catalog == nil || len(source.Catalog.Sheets) == 0 {
		return
	}
	sheet := source.Catalog.Sheets[0].clone()
	ids := make(map[TileID]TileID, len(source.Catalog.Slots))
	for i, slot := range source.Catalog.Slots {
		ids[slot.ID] = project.Catalog.Slots[first+i].ID
	}
	sheet.Set = project.Catalog.Sets[len(project.Catalog.Sets)-1].ID
	for i, item := range sheet.Stored {
		ids[item.ID] = project.Catalog.NextID
		sheet.Stored[i].ID = project.Catalog.NextID
		project.Catalog.NextID++
	}
	for i := range sheet.Cells {
		sheet.Cells[i].TileID = ids[sheet.Cells[i].TileID]
	}
	project.Catalog.Sheets = append(project.Catalog.Sheets, sheet)
}

func (project *Project) appendSet(set TileSet, patterns []Tile) error {
	project.EnsureCatalog()
	name, err := project.Catalog.ValidateSetName(set.Name, 0)
	if err != nil {
		return err
	}
	last := project.Catalog.LastSetID
	for _, set := range project.Catalog.Sets {
		last = max(last, set.ID)
	}
	if last == ^SetID(0) {
		return fmt.Errorf("tile set identity range exhausted")
	}
	set.ID, set.Name = last+1, name
	sets := project.Catalog.Sets
	project.Catalog.Sets = append(sets, set)
	if err := project.AddTiles(set.ID, patterns); err != nil {
		project.Catalog.Sets = sets
		return err
	}
	return nil
}

// RenameSet changes a label without changing tile or set identities.
func (project *Project) RenameSet(id SetID, name string) error {
	project.EnsureCatalog()
	name, err := project.Catalog.ValidateSetName(name, id)
	if err != nil {
		return err
	}
	for index, set := range project.Catalog.Sets {
		if set.ID == id {
			project.Catalog.Sets[index].Name = name
			return nil
		}
	}
	return fmt.Errorf("unknown tile set %d", id)
}

// ValidateSetName trims and checks a proposed name, excluding the set being renamed.
func (catalog *Catalog) ValidateSetName(name string, skip SetID) (string, error) {
	name = strings.TrimSpace(name)
	if name == "" {
		return "", fmt.Errorf("a tile set needs a name")
	}
	for _, set := range catalog.Sets {
		if set.ID != skip && strings.EqualFold(strings.TrimSpace(set.Name), name) {
			return "", fmt.Errorf("a tile set named %q already exists", name)
		}
	}
	return name, nil
}

// AppendSetSlots appends pattern slots in their existing order. A zero set
// includes all slots. The limit lets the map browser exclude sprite-only slots.
func (project Project) AppendSetSlots(dst []int, set SetID, limit int) []int {
	for i := range min(limit, len(project.Tiles)) {
		if set == 0 || project.Catalog == nil && set == 1 ||
			project.Catalog != nil && i < len(project.Catalog.Slots) && project.Catalog.Slots[i].Set == set {
			dst = append(dst, i)
		}
	}
	return dst
}

// SlotRemap translates old pattern slots after removal. A negative entry
// denotes a removed pattern.
type SlotRemap []int

// Slot returns the new slot and whether the old pattern survives. Slots
// outside the editable project retain their numeric values.
func (remap SlotRemap) Slot(old int) (int, bool) {
	if old < 0 || old >= len(remap) {
		return old, true
	}
	return remap[old], remap[old] >= 0
}

// ErrLastTileSlot indicates that removal would leave no allocated tiles.
var ErrLastTileSlot = errors.New("the project must keep at least one tile")

// WithoutSlots prepares a compacted copy without changing the receiver.
// Callers can check or remap references before committing the copy.
func (project Project) WithoutSlots(slots []int) (Project, SlotRemap, error) {
	if len(slots) == 0 {
		return Project{}, nil, fmt.Errorf("select a tile or set to remove")
	}
	if err := project.Catalog.validate(len(project.Tiles)); err != nil {
		return Project{}, nil, err
	}
	project.EnsureCatalog()
	removed := make([]bool, len(project.Tiles))
	for _, slot := range slots {
		if slot < 0 || slot >= len(removed) {
			return Project{}, nil, fmt.Errorf("invalid tile slot %d", slot)
		}
		removed[slot] = true
	}
	original := project.Catalog
	catalog := &Catalog{NextID: original.NextID, LastSetID: original.LastSetID}
	patterns := make([]Tile, 0, len(project.Tiles))
	remap := make(SlotRemap, len(project.Tiles))
	removedSets := make(map[SetID]bool)
	remainingSets := make(map[SetID]bool)
	for index, pattern := range project.Tiles {
		entry := original.Slots[index]
		if removed[index] {
			remap[index] = -1
			removedSets[entry.Set] = true
			continue
		}
		remap[index] = len(patterns)
		patterns = append(patterns, pattern)
		catalog.Slots = append(catalog.Slots, entry)
		remainingSets[entry.Set] = true
	}
	if len(patterns) == 0 {
		return Project{}, nil, ErrLastTileSlot
	}
	for _, set := range original.Sets {
		if removedSets[set.ID] && !remainingSets[set.ID] {
			catalog.LastSetID = max(catalog.LastSetID, set.ID)
			continue
		}
		catalog.Sets = append(catalog.Sets, set)
	}
	for _, sheet := range original.Sheets {
		if remainingSets[sheet.Set] || !removedSets[sheet.Set] {
			catalog.Sheets = append(catalog.Sheets, sheet.clone())
		}
	}
	if err := catalog.validate(len(patterns)); err != nil {
		return Project{}, nil, err
	}
	project.Tiles, project.Catalog = patterns, catalog
	return project, remap, nil
}

// HasMovableTail reports whether appending fixed slots would pin artwork
// currently eligible for reuse by the ROM builder.
func (p Project) HasMovableTail() bool {
	return p.Catalog != nil && len(p.Catalog.Slots) > 0 && p.Catalog.Slots[len(p.Catalog.Slots)-1].SheetOnly
}

// copyToStorage gives the copy private identities without pinning the
// previous sheets or requiring room in the hardware pattern table.
func (p *Project) copyToStorage(set TileSet, source Project) error {
	next := p.Clone()
	if err := next.appendSet(set, nil); err != nil {
		return err
	}
	sheet := source.Catalog.Sheets[0].clone()
	sheet.Set = next.Catalog.Sets[len(next.Catalog.Sets)-1].ID
	sheet.Stored = nil
	patterns := source.patterns(source.Catalog.Sheets[0])
	ids := map[TileID]TileID{}
	for i, c := range sheet.Cells {
		id, found := ids[c.TileID]
		if !found {
			var err error
			id, err = next.storeArtwork(&sheet, *patterns[c.TileID])
			if err != nil {
				return err
			}
			ids[c.TileID] = id
		}
		sheet.Cells[i].TileID = id
	}
	next.replaceSheet(sheet)
	if err := next.Validate(); err != nil {
		return err
	}
	*p = next
	return nil
}
