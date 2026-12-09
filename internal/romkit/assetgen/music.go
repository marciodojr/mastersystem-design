package assetgen

import (
	"math/rand/v2"

	"github.com/marciodojr/mastersystem-design/internal/romkit/sound"
)

// Periods approximate notes in a minor pentatonic phrase at the NTSC PSG clock.
var ambiencePhrases = [][8]int{
	{427, 359, 320, 359, 427, 479, 359, 427},
	{427, 479, 427, 359, 320, 359, 479, 427},
	{359, 427, 479, 427, 320, 359, 427, 427},
}

func ambienceLoop(random *rand.Rand) []sound.Step {
	phrase := ambiencePhrases[random.IntN(len(ambiencePhrases))]
	transpose := 92 + random.IntN(15)
	beat := 32 + random.IntN(13)
	var steps []sound.Step
	for index, base := range phrase {
		period := base * transpose / 100
		bass := (2 * phrase[0]) * transpose / 100
		if index >= 4 && index < 7 {
			bass = 958 * transpose / 100
		}
		full := harmonyStep(beat-12, period, bass, 8+random.IntN(2), 11)
		tail := harmonyStep(10, period, bass, 13, 13)
		steps = append(steps, full, tail, harmonyStep(2, period, bass, 15, 15))
	}
	return steps
}

func bossVictoryCue(random *rand.Rand) []sound.Step {
	root := 300 + random.IntN(79)
	third := root * 4 / 5
	fifth := root * 2 / 3
	octave := root / 2
	beat := 5 + random.IntN(3)
	return []sound.Step{
		harmonyStep(beat, root, root*2, 4, 10),
		harmonyStep(beat, third, root*2, 5, 10),
		harmonyStep(beat, fifth, root*2, 5, 9),
		harmonyStep(beat*2+3, octave, fifth, 4, 8),
		harmonyStep(6+random.IntN(4), octave, fifth, 9, 12),
		harmonyStep(4, octave, fifth, 13, 14),
		harmonyStep(2, octave, fifth, 15, 15),
	}
}

func harmonyStep(frames, melody, bass, melodyLevel, bassLevel int) sound.Step {
	step := toneStep(frames, melody, melodyLevel)
	step.Updates = append(step.Updates, sound.Update{Channel: 1, Value: bass, Attenuation: bassLevel})
	return step
}

func meadowDrift(random *rand.Rand) []sound.Step {
	root := 285 + random.IntN(46)
	beat := 13 + random.IntN(6)
	// Short high notes answer a slower bass figure in a major key.
	melody := []int{root, root * 4 / 5, root * 2 / 3, root / 2, root * 2 / 3, root * 4 / 5, root * 8 / 9, root}
	bass := []int{root * 2, root * 2, root * 2, root * 2, root * 3 / 2, root * 3 / 2, root * 3 / 2, root * 2}
	var steps []sound.Step
	for index, pitch := range melody {
		duration := beat
		if index%4 == 3 {
			duration *= 2
		}
		steps = append(steps,
			harmonyStep(duration-5, pitch, bass[index], 7+random.IntN(2), 11),
			harmonyStep(5, pitch, bass[index], 15, 13),
		)
	}
	return append(steps, harmonyStep(6, root, root*2, 15, 15))
}

func labHum(random *rand.Rand) []sound.Step {
	// A held drone alternates with short, dissonant electronic pulses.
	bass := 810 + random.IntN(121)
	pulse := bass * 3 / 8
	span := 39 + random.IntN(19)
	return []sound.Step{
		harmonyStep(span, pulse, bass, 15, 10),
		harmonyStep(4, pulse, bass, 7, 10),
		harmonyStep(9, pulse, bass, 15, 10),
		harmonyStep(4, pulse*8/9, bass, 8, 10),
		harmonyStep(span, pulse, bass, 15, 11),
		harmonyStep(span, pulse, bass-18, 15, 10),
		harmonyStep(6, pulse*16/15, bass, 8, 12),
		harmonyStep(18, pulse, bass, 15, 14),
		harmonyStep(4, pulse, bass, 15, 15),
	}
}

func quickTriumph(random *rand.Rand) []sound.Step {
	root := 240 + random.IntN(65)
	beat := 3 + random.IntN(4)
	// A single upbeat jumps to a bright final chord.
	return []sound.Step{
		toneStep(beat, root*2/3, 4),
		harmonyStep(beat+2, root/2, root*4/5, 3, 6),
		harmonyStep(5, root/2, root*4/5, 9, 11),
		harmonyStep(2, root/2, root*4/5, 15, 15),
	}
}

func heavyVictory(random *rand.Rand) []sound.Step {
	root := 415 + random.IntN(76)
	beat := 9 + random.IntN(5)
	// Two low, separated strikes resolve to a broad final chord.
	return []sound.Step{
		harmonyStep(beat, root*3/2, root*2, 4, 4),
		harmonyStep(4, root*3/2, root*2, 15, 15),
		harmonyStep(beat, root, root*2, 4, 5),
		harmonyStep(4, root, root*2, 15, 15),
		harmonyStep(beat+9, root*2/3, root*2, 4, 5),
		harmonyStep(9, root*2/3, root*2, 9, 11),
		harmonyStep(5, root*2/3, root*2, 13, 14),
		harmonyStep(2, root*2/3, root*2, 15, 15),
	}
}

func bossEncounter(random *rand.Rand) []sound.Step {
	root := 392 + random.IntN(54)
	pulse := 10 + random.IntN(4)
	// A two-bar minor motif rides over a sixteenth-note bass ostinato.
	bass := [16]int{800, 800, 600, 800, 800, 532, 600, 800, 898, 898, 674, 898, 800, 600, 532, 600}
	lead := [16]int{400, 0, 333, 0, 300, 0, 333, 400, 449, 0, 400, 0, 333, 300, 0, 0}
	var steps []sound.Step
	for index, bassNote := range bass {
		low := bassNote * root / 400
		high := lead[index] * root / 400
		melodyLevel := 7
		if high == 0 {
			high = root
			melodyLevel = 15
		}
		bassLevel := 7 + index%2
		steps = append(steps,
			harmonyStep(pulse-2, high, low, melodyLevel, bassLevel),
			harmonyStep(2, high, low, 15, 15),
		)
	}
	return steps
}

func playerDeath(random *rand.Rand) []sound.Step {
	root := 310 + random.IntN(76)
	beat := 6 + random.IntN(5)
	return []sound.Step{
		harmonyStep(beat, root, root*3/2, 5, 9),
		harmonyStep(beat, root*6/5, root*7/4, 7, 10),
		harmonyStep(beat+4, root*3/2, root*2, 8, 12),
		harmonyStep(beat+4, root*2, root*5/2, 11, 13),
		harmonyStep(4, root*2, root*5/2, 15, 15),
	}
}

func mapComplete(random *rand.Rand) []sound.Step {
	root := 275 + random.IntN(71)
	beat := 4 + random.IntN(4)
	return []sound.Step{
		harmonyStep(beat, root*2/3, root*3/2, 6, 10),
		harmonyStep(2, root*2/3, root*3/2, 15, 15),
		harmonyStep(beat, root*3/5, root*3/2, 6, 10),
		harmonyStep(beat+4, root/2, root, 5, 9),
		harmonyStep(6, root/2, root, 10, 13),
		harmonyStep(2, root/2, root, 15, 15),
	}
}

func extraLife(random *rand.Rand) []sound.Step {
	root := 210 + random.IntN(67)
	beat := 2 + random.IntN(3)
	return []sound.Step{
		toneStep(beat, root*2/3, 6),
		toneStep(beat, root, 7),
		toneStep(beat, root*4/5, 5),
		harmonyStep(beat+2, root/2, root*2/3, 5, 10),
		harmonyStep(3, root/2, root*2/3, 11, 14),
		harmonyStep(1, root/2, root*2/3, 15, 15),
	}
}
