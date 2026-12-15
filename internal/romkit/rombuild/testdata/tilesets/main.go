//go:build smsrom

package main

import "github.com/marciodojr/mastersystem-design/romkit/sms"

func main() {
	sms.FillScreen(0)
	sms.WaitVBlank()
	sms.UploadPalette(Colors)
	sms.UploadTile(0, Patterns, 0)
	// Slots 0–443 are reserved blank patterns in this capacity fixture.
	for i := uint16(444); i < sms.TileCount(Patterns) && i < 448; i++ {
		sms.UploadTile(i, Patterns, i)
	}
	sms.UploadTilemap(Room)
	for {
		sms.WaitVBlank()
		if sms.Button1Pressed() {
			sms.SetBackgroundColor(1, 63)
		} else {
			sms.SetBackgroundColor(1, 3)
		}
	}
}
