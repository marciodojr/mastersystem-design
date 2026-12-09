//go:build smsrom

package main

import "github.com/marciodojr/mastersystem-design/romkit/sms"

func main() {
	sms.FillScreen(0)
	sms.WaitVBlank()
	sms.UploadPalette(Colors)

	// Pattern zero is the base floor. Fill a small room with alternating
	// floor patterns and a connected wall, then place the pickup on the floor.
	sms.UploadTile(0, Patterns, 0)
	sms.UploadTile(1, Patterns, 1)
	sms.UploadTile(2, Patterns, 2)
	sms.UploadTile(3, Patterns, 3)
	sms.UploadTile(4, Patterns, 4)
	for row := uint8(7); row < 17; row++ {
		for column := uint8(7); column < 25; column++ {
			pattern := uint16((row + column) & 1)
			if row == 7 || row == 16 {
				pattern = 2
				if column == 7 || column == 24 {
					pattern = 3
				}
			} else if column == 7 || column == 24 {
				pattern = 3
			}
			sms.SetBackgroundTile(row, column, pattern)
		}
	}
	sms.SetBackgroundTile(11, 15, 4)

	var previous uint8
	for {
		sms.WaitVBlank()
		var pressed uint8
		if sms.UpPressed() {
			pressed = 1
		} else if sms.RightPressed() {
			pressed = 2
		} else if sms.DownPressed() {
			pressed = 3
		} else if sms.LeftPressed() {
			pressed = 4
		}
		if pressed != previous {
			if pressed == 1 {
				sms.StartEffect(Pickup)
			} else if pressed == 2 {
				sms.StartEffect(Confirm)
			} else if pressed == 3 {
				sms.StartEffect(Error)
			} else if pressed == 4 {
				sms.StartEffect(Damage)
			}
		}
		previous = pressed
		sms.StepEffect()
	}
}
