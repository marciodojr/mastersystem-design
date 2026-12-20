package tile

// EnsureSheets supplies missing layouts once at project and import boundaries.
// Existing IDs, positions, transforms, groups and slot order stay unchanged.
func (p *Project) EnsureSheets() error {
	p.EnsureCatalog()
	if err := p.Validate(); err != nil {
		return err
	}
	for _, set := range p.Catalog.Sets {
		if _, ok := p.SheetFor(set.ID); ok {
			continue
		}
		slots := p.AppendSetSlots(nil, set.ID, len(p.Tiles))
		if len(slots) == 0 {
			continue
		}
		cols := min(8, len(slots))
		rows := (len(slots) + cols - 1) / cols
		s := Sheet{Set: set.ID, Columns: cols, Rows: rows, Padding: cols*rows - len(slots)}
		for _, slot := range slots {
			s.Cells = append(s.Cells, SheetCell{TileID: p.Catalog.Slots[slot].ID})
		}
		p.Catalog.Sheets = append(p.Catalog.Sheets, s)
	}
	return p.Validate()
}
