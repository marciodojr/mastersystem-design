package assetgen

import (
	"math/rand/v2"

	"github.com/marciodojr/mastersystem-design/internal/romkit/sound"
)

func lightHop(random *rand.Rand) []sound.Step {
	start := 354 + random.IntN(105)
	return []sound.Step{
		toneStep(2, start, 6),
		toneStep(2, start*3/4, 5),
		toneStep(3+random.IntN(3), start*3/5, 9),
		toneStep(1, start*3/5, 15),
	}
}

func springJump(random *rand.Rand) []sound.Step {
	start := 430 + random.IntN(96)
	beat := 2 + random.IntN(2)
	return []sound.Step{
		toneStep(beat, start, 4),
		toneStep(beat, start*2/3, 5),
		toneStep(beat, start*3/4, 6),
		toneStep(beat+2, start/2, 6),
		toneStep(3, start*3/5, 11),
		toneStep(1, start*3/5, 15),
	}
}

func powerJump(random *rand.Rand) []sound.Step {
	start := 500 + random.IntN(90)
	beat := 2 + random.IntN(3)
	return []sound.Step{
		harmonyStep(beat, start, start*3/2, 4, 10),
		harmonyStep(beat, start*4/5, start*5/4, 4, 10),
		harmonyStep(beat, start*2/3, start, 5, 11),
		harmonyStep(beat+3, start/2, start*3/4, 6, 11),
		harmonyStep(4, start/2, start*3/4, 12, 14),
		harmonyStep(1, start/2, start*3/4, 15, 15),
	}
}

func softStep(random *rand.Rand) []sound.Step {
	rate := 5 + random.IntN(2)
	return []sound.Step{
		noiseStep(2+random.IntN(3), rate, 7+random.IntN(3)),
		noiseStep(3+random.IntN(3), rate, 11+random.IntN(3)),
		noiseStep(1, rate, 15),
	}
}

func heavyLanding(random *rand.Rand) []sound.Step {
	period := 720 + random.IntN(120)
	impact := toneStep(2+random.IntN(3), period, 4)
	impact.Updates = append(impact.Updates, sound.Update{Channel: 3, Value: 6, Attenuation: 7})
	settle := toneStep(3+random.IntN(4), period+125, 10)
	settle.Updates = append(settle.Updates, sound.Update{Channel: 3, Value: 6, Attenuation: 15})
	return []sound.Step{impact, settle, toneStep(2, period+125, 15)}
}

func skidLanding(random *rand.Rand) []sound.Step {
	return []sound.Step{
		noiseStep(2+random.IntN(3), 6, 6+random.IntN(3)),
		noiseStep(5+random.IntN(5), 5, 8),
		noiseStep(4+random.IntN(4), 4, 11),
		noiseStep(3, 4, 14),
		noiseStep(1, 4, 15),
	}
}
