package ui

// SelectionState gives the current selection priority over pointer hover.
func SelectionState(selected, hovered bool) ButtonState {
	if selected {
		return ButtonSelected
	}
	if hovered {
		return ButtonHovered
	}
	return ButtonDefault
}
