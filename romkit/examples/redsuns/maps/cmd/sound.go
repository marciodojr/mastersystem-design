//go:build smsrom && !probe && !quiet

// Lesson 6. A new event replaces the current one-shot. Keep the PSG
// advancing while the astronaut moves, waits to retry or flies away.
package main

import "github.com/marciodojr/mastersystem-design/romkit/sms"

func nextFrame() {
	sms.WaitVBlank()
	sms.StepEffect()
}

func rationSound()  { sms.StartEffect(Ration) }
func oxygenSound()  { sms.StartEffect(Oxygen) }
func contactSound() { sms.StartEffect(Contact) }
func launchSound()  { sms.StartEffect(Launch) }

// Called once per spent light, never by the blinking animation.
func lightSound(remaining uint8) {
	if remaining == 1 {
		sms.StartEffect(Warning)
	}
}
