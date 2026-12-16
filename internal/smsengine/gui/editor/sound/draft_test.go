package sound

import "testing"

func TestDraftDoesNotEnableSave(t *testing.T) {
	for _, e := range []*editor{{nameEdit: new(string)}, {numberEdit: &numberEdit{}}} {
		if e.HasProjectEdits() || !e.HasUnsavedChanges() {
			t.Fatal("draft must only affect discard protection")
		}
		e.dirty = true
		if !e.HasProjectEdits() {
			t.Fatal("draft hid existing edits")
		}
	}
}
