//go:build smsrom

package main

import "github.com/marciodojr/mastersystem-design/romkit/sms"

func main() {
	sms.FillScreen(0)
	sms.WaitVBlank()
	sms.UploadPalette(StarterColors)
	// FillScreen set every background cell to pattern 0.
	sms.UploadTile(0, StarterTiles, 0)
}
