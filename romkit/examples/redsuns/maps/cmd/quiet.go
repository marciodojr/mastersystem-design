//go:build smsrom && (probe || quiet)

// Lessons 3 and 5 run the same flight without PSG assets.
package main

import "github.com/marciodojr/mastersystem-design/romkit/sms"

func nextFrame()                 { sms.WaitVBlank() }
func rationSound()               {}
func oxygenSound()               {}
func contactSound()              {}
func launchSound()               {}
func lightSound(remaining uint8) {}
