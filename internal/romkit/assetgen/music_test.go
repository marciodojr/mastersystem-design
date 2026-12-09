package assetgen

import (
	"reflect"
	"testing"
)

func TestMusicStylesHaveDistinctPhrasing(t *testing.T) {
	for _, role := range []string{"Ambience", "Boss Victory"} {
		styles := CueStyles(role)
		if len(styles) < 3 {
			t.Fatalf("expected at least three %s styles", role)
		}
		lengths := make(map[int]bool)
		for _, style := range styles {
			first, err := StyledCues(role, style, 42, 8)
			if err != nil {
				t.Fatal(err)
			}
			second, err := StyledCues(role, style, 42, 8)
			if err != nil || !reflect.DeepEqual(first, second) {
				t.Fatalf("%s does not reproduce: %v", style, err)
			}
			for _, piece := range first.Effects {
				if piece.Loop != (role == "Ambience") {
					t.Fatalf("unexpected loop setting for %s", piece.Name)
				}
				end := piece.Steps[len(piece.Steps)-1]
				for _, update := range end.Updates {
					if update.Attenuation != 15 {
						t.Fatalf("%s does not end muted", piece.Name)
					}
				}
			}
			length := len(first.Effects[0].Steps)
			if lengths[length] {
				t.Fatalf("%s reused an existing style's step structure", style)
			}
			lengths[length] = true
		}
	}
}

func TestRequiredMusicAndEventCues(t *testing.T) {
	for _, role := range []string{"Boss Battle", "Player Death", "Map Complete", "Power-up"} {
		style := CueStyles(role)[0]
		library, err := StyledCues(role, style, 42, 8)
		if err != nil {
			t.Fatal(err)
		}
		for _, effect := range library.Effects {
			if effect.Loop != (role == "Boss Battle") {
				t.Fatalf("incorrect loop setting for %s", effect.Name)
			}
			var frames int
			var active [4]bool
			for _, step := range effect.Steps {
				frames += int(step.Frames)
				for _, update := range step.Updates {
					if update.Channel > 1 {
						t.Fatalf("%s uses a channel outside its two-tone budget", effect.Name)
					}
					active[update.Channel] = update.Attenuation != 15
				}
			}
			if active[0] || active[1] {
				t.Fatalf("%s does not end muted", effect.Name)
			}
			if effect.Loop && frames < 120 || !effect.Loop && frames > 60 {
				t.Fatalf("unexpected duration for %s: %d frames", effect.Name, frames)
			}
		}
	}
}
