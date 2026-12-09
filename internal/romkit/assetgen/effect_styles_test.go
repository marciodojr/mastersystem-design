package assetgen

import (
	"bytes"
	"testing"
)

func TestCoreCueStylesGenerateDistinctBatches(t *testing.T) {
	for _, role := range []string{"Error", "Pickup", "Confirm", "Damage", "Attack", "Jump", "Landing"} {
		styles := CueStyles(role)
		if len(styles) != 3 {
			t.Fatalf("expected three styles for %s", role)
		}
		baseline, err := Cues(role, 42, 8)
		if err != nil {
			t.Fatal(err)
		}
		seen := make(map[string]string)
		for index, style := range styles {
			library, err := StyledCues(role, style, 42, 32)
			if err != nil {
				t.Fatal(err)
			}
			for number, effect := range library.Effects {
				event, err := effect.Project().Encode()
				if err != nil || effect.Loop {
					t.Fatalf("invalid one-shot %s: %v", effect.Name, err)
				}
				if previous, found := seen[string(event)]; found {
					t.Fatalf("%s duplicates %s", effect.Name, previous)
				}
				seen[string(event)] = effect.Name
				if index == 0 && number < len(baseline.Effects) {
					original, err := baseline.Effects[number].Project().Encode()
					if err != nil || !bytes.Equal(event, original) {
						t.Fatalf("default style changed the original %s recipe", role)
					}
				}
			}
		}
	}
}
