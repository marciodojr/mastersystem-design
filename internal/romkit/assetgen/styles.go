package assetgen

import (
	"math/rand/v2"

	"github.com/marciodojr/mastersystem-design/internal/romkit/sound"
)

type cueStyle struct {
	name   string
	recipe func(*rand.Rand) []sound.Step
}

var cueStyles = map[string][]cueStyle{
	"Error": {
		{"Falling Beep", errorCue},
		{"Double Reject", doubleReject},
		{"Low Buzz", lowBuzz},
	},
	"Pickup": {
		{"Rising Chime", pickupCue},
		{"Coin Ping", coinPing},
		{"Power Sparkle", powerSparkle},
	},
	"Confirm": {
		{"Soft Tick", confirmCue},
		{"Double Tap", doubleTap},
		{"Bright Chord", brightChord},
	},
	"Damage": {
		{"Noise Hit", damageCue},
		{"Heavy Thud", heavyThud},
		{"Shield Crack", shieldCrack},
	},
	"Attack": {
		{"Melee Swing", meleeSwing},
		{"Projectile Launch", projectileLaunch},
		{"Charged Release", chargedRelease},
	},
	"Jump": {
		{"Light Hop", lightHop},
		{"Spring Jump", springJump},
		{"Power Jump", powerJump},
	},
	"Landing": {
		{"Soft Step", softStep},
		{"Heavy Landing", heavyLanding},
		{"Skid Landing", skidLanding},
	},
	"Ambience": {
		{"Ruins Echo", ambienceLoop},
		{"Meadow Drift", meadowDrift},
		{"Lab Hum", labHum},
	},
	"Boss Battle": {{"Boss Encounter", bossEncounter}},
	"Boss Victory": {
		{"Heroic Fanfare", bossVictoryCue},
		{"Quick Triumph", quickTriumph},
		{"Heavy Victory", heavyVictory},
	},
	"Player Death": {{"Fading Fall", playerDeath}},
	"Map Complete": {{"Clear Cadence", mapComplete}},
	"Power-up":     {{"Extra Life", extraLife}},
}

// CueStyles returns the styles available for the specified audio role.
func CueStyles(role string) []string {
	styles := cueStyles[role]
	names := make([]string, len(styles))
	for index, style := range styles {
		names[index] = style.name
	}
	return names
}

func doubleReject(random *rand.Rand) []sound.Step {
	period := 275 + random.IntN(121)
	first := 3 + random.IntN(3)
	return []sound.Step{
		toneStep(first, period, 4),
		toneStep(3, period, 15),
		toneStep(first+2, period+45, 6),
		toneStep(3, period+45, 13),
		toneStep(1, period+45, 15),
	}
}

func lowBuzz(random *rand.Rand) []sound.Step {
	period := 560 + random.IntN(166)
	return []sound.Step{
		toneStep(4, period, 4),
		toneStep(7+random.IntN(5), period+9, 8),
		toneStep(1, period+9, 15),
	}
}

func coinPing(random *rand.Rand) []sound.Step {
	period := 128 + random.IntN(49)
	return []sound.Step{
		harmonyStep(2, period, period*2/3, 3, 7),
		harmonyStep(3+random.IntN(4), period, period*2/3, 8, 12),
		harmonyStep(4, period, period*2/3, 12, 15),
		harmonyStep(1, period, period*2/3, 15, 15),
	}
}

func powerSparkle(random *rand.Rand) []sound.Step {
	period := 220 + random.IntN(63)
	return []sound.Step{
		toneStep(2, period, 6),
		toneStep(3, period*2/3, 5),
		toneStep(2, period*4/5, 8),
		toneStep(4+random.IntN(3), period/2, 4),
		toneStep(4, period/2, 11),
		toneStep(1, period/2, 15),
	}
}

func doubleTap(random *rand.Rand) []sound.Step {
	period := 146 + random.IntN(81)
	return []sound.Step{
		toneStep(2, period, 7),
		toneStep(2+random.IntN(3), period, 15),
		toneStep(3, period, 5),
		toneStep(1, period, 15),
	}
}

func brightChord(random *rand.Rand) []sound.Step {
	root := 190 + random.IntN(66)
	return []sound.Step{
		harmonyStep(4+random.IntN(5), root, root*4/5, 5, 7),
		harmonyStep(4, root, root*4/5, 11, 12),
		harmonyStep(2, root, root*4/5, 14, 14),
		harmonyStep(1, root, root*4/5, 15, 15),
	}
}

func heavyThud(random *rand.Rand) []sound.Step {
	period := 580 + random.IntN(142)
	attack := toneStep(3, period, 3)
	attack.Updates = append(attack.Updates, sound.Update{Channel: 3, Value: 6, Attenuation: 6})
	decay := toneStep(6+random.IntN(5), period+110, 9)
	decay.Updates = append(decay.Updates, sound.Update{Channel: 3, Value: 6, Attenuation: 15})
	return []sound.Step{attack, decay, toneStep(1, period+110, 15)}
}

func shieldCrack(random *rand.Rand) []sound.Step {
	return []sound.Step{
		noiseStep(2+random.IntN(3), 4, 3+random.IntN(3)),
		noiseStep(2, 4, 15),
		noiseStep(3+random.IntN(4), 5, 6+random.IntN(3)),
		noiseStep(4, 5, 12),
		noiseStep(1, 5, 15),
	}
}

func noiseStep(frames, value, attenuation int) sound.Step {
	return sound.Step{Frames: uint16(frames), Updates: []sound.Update{
		{Channel: 3, Value: value, Attenuation: attenuation},
	}}
}

func meleeSwing(random *rand.Rand) []sound.Step {
	rate := 4 + random.IntN(2)
	return []sound.Step{
		noiseStep(2+random.IntN(3), rate, 8+random.IntN(3)),
		noiseStep(2+random.IntN(3), rate+1, 3+random.IntN(3)),
		noiseStep(4+random.IntN(4), rate+1, 10+random.IntN(3)),
		noiseStep(1, rate+1, 15),
	}
}

func projectileLaunch(random *rand.Rand) []sound.Step {
	period := 117 + random.IntN(84)
	return []sound.Step{
		toneStep(2, period, 3),
		toneStep(2+random.IntN(3), period*3/2, 5),
		toneStep(3+random.IntN(3), period*2, 9),
		toneStep(2, period*2, 13),
		toneStep(1, period*2, 15),
	}
}

func chargedRelease(random *rand.Rand) []sound.Step {
	period := 430 + random.IntN(97)
	burst := toneStep(4+random.IntN(5), period*2/3, 4)
	burst.Updates = append(burst.Updates, sound.Update{Channel: 3, Value: 5, Attenuation: 7 + random.IntN(3)})
	decay := toneStep(5+random.IntN(4), period*3/4, 8)
	decay.Updates = append(decay.Updates, sound.Update{Channel: 3, Value: 5, Attenuation: 15})
	return []sound.Step{
		toneStep(4, period, 11),
		toneStep(4+random.IntN(5), period*7/8, 7),
		burst,
		decay,
		toneStep(4, period, 13),
		toneStep(1, period, 15),
	}
}
