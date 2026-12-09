package assetgen

import (
	"fmt"
	"math/rand/v2"

	"github.com/marciodojr/mastersystem-design/internal/romkit/sound"
)

// ErrorCues preserves the M27 entry point and seed sequence.
func ErrorCues(seed uint64, count int) (sound.Library, error) {
	return Cues("Error", seed, count)
}

// Cues builds ordered candidates using the default recipe for a role.
func Cues(role string, seed uint64, count int) (sound.Library, error) {
	return StyledCues(role, "", seed, count)
}

// StyledCues generates candidates for a named style within an audio role.
func StyledCues(role, style string, seed uint64, count int) (sound.Library, error) {
	if err := checkCount(count); err != nil {
		return sound.Library{}, err
	}
	options := cueStyles[role]
	if len(options) == 0 {
		return sound.Library{}, fmt.Errorf("unknown cue role %q", role)
	}
	recipe := options[0].recipe
	name := role
	if style != "" {
		recipe = nil
		for _, option := range options {
			if option.name == style {
				recipe = option.recipe
				break
			}
		}
		if recipe == nil {
			return sound.Library{}, fmt.Errorf("unknown %s style %q", role, style)
		}
		name = style
	}
	random := rand.New(rand.NewPCG(seed, 2))
	library := sound.Library{Version: 2}
	seen := make(map[string]bool)
	for attempts := 0; len(library.Effects) < count && attempts < count*32; attempts++ {
		effect := sound.Effect{
			Name:  fmt.Sprintf("%s %02d", name, len(library.Effects)+1),
			Steps: recipe(random),
			Loop:  role == "Ambience" || role == "Boss Battle",
		}
		encoded, err := effect.Project().Encode()
		if err != nil {
			return sound.Library{}, err
		}
		if seen[string(encoded)] {
			continue
		}
		seen[string(encoded)] = true
		library.Effects = append(library.Effects, effect)
	}
	if len(library.Effects) != count {
		return sound.Library{}, fmt.Errorf("could not generate %d distinct %s candidates", count, role)
	}
	return library, nil
}

func errorCue(random *rand.Rand) []sound.Step {
	period := 220 + random.IntN(101)
	lower := period + 65 + random.IntN(91)
	return []sound.Step{
		toneStep(3+random.IntN(3), period, 4+random.IntN(3)),
		toneStep(4+random.IntN(4), lower, 6+random.IntN(2)),
		toneStep(2+random.IntN(4), lower, 10+random.IntN(3)),
		toneStep(1, lower, 15),
	}
}

func pickupCue(random *rand.Rand) []sound.Step {
	period := 250 + random.IntN(101)
	middle := period * 4 / 5
	high := period * 2 / 3
	return []sound.Step{
		toneStep(2+random.IntN(3), period, 5),
		toneStep(2+random.IntN(3), middle, 4+random.IntN(3)),
		toneStep(3+random.IntN(3), high, 5),
		toneStep(3+random.IntN(4), high, 11),
		toneStep(1, high, 15),
	}
}

func confirmCue(random *rand.Rand) []sound.Step {
	period := 165 + random.IntN(96)
	return []sound.Step{
		toneStep(2+random.IntN(3), period, 5+random.IntN(3)),
		toneStep(3+random.IntN(3), period, 10),
		toneStep(1, period, 15),
	}
}

func damageCue(random *rand.Rand) []sound.Step {
	period := 425 + random.IntN(201)
	noise := 4 + random.IntN(3)
	tail := toneStep(4+random.IntN(4), period, 8+random.IntN(3))
	tail.Updates = append(tail.Updates, sound.Update{Channel: 3, Value: noise, Attenuation: 15})
	return []sound.Step{
		{Frames: uint16(2 + random.IntN(5)), Updates: []sound.Update{
			{Channel: 3, Value: noise, Attenuation: 3 + random.IntN(3)},
		}},
		tail,
		toneStep(3+random.IntN(4), period+60, 12),
		toneStep(1, period+60, 15),
	}
}

func toneStep(frames, period, attenuation int) sound.Step {
	return sound.Step{Frames: uint16(frames), Updates: []sound.Update{
		{Channel: 0, Value: period, Attenuation: attenuation},
	}}
}
