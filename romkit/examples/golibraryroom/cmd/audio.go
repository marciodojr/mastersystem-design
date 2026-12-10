//go:build smsrom

package main

import "github.com/marciodojr/mastersystem-design/romkit/sms"

const (
	ambienceTrack = 1
	battleTrack   = 2

	attackCue   = 1
	victoryCue  = 2
	deathCue    = 3
	completeCue = 4
	powerCue    = 5
)

// Counts are NTSC video frames. The integration test checks them against
// the source projects and verifies the transition at each boundary.
func playTrack(track uint8) uint16 {
	if track == battleTrack {
		sms.StartEffect(BossBattle)
		return 208
	}
	sms.StartEffect(Ambience)
	return 264
}

func playCue(cue uint8) uint16 {
	if cue == attackCue {
		sms.StartEffect(Attack)
		return 16
	}
	if cue == victoryCue {
		sms.StartEffect(BossVictory)
		return 51
	}
	if cue == deathCue {
		sms.StartEffect(PlayerDeath)
		return 52
	}
	if cue == completeCue {
		sms.StartEffect(MapComplete)
		return 35
	}
	sms.StartEffect(PowerUp)
	return 22
}
