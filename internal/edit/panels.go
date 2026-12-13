package edit

import "fmt"

// PanelFactory binds a panel to one host without prescribing its layout or callbacks.
type PanelFactory[ID ~string, Host, Panel any] struct {
	ID     ID
	Create func(Host) Panel
}

func ValidatePanels[ID ~string, Host, Panel any](factories []PanelFactory[ID, Host, Panel], required []ID) error {
	seen := make(map[ID]bool, len(factories))
	for _, f := range factories {
		if f.ID == "" || f.Create == nil || seen[f.ID] {
			return fmt.Errorf("invalid or duplicate panel %q", f.ID)
		}
		seen[f.ID] = true
	}
	for _, id := range required {
		if !seen[id] {
			return fmt.Errorf("missing panel %q", id)
		}
	}
	return nil
}
