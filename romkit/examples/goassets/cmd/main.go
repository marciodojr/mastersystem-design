//go:build smsrom

package main

import "github.com/marciodojr/mastersystem-design/romkit/sms"

func main() {
	sms.FillScreen(0)
	sms.WaitVBlank()
	sms.UploadPalette(GemColors)
	sms.UploadTile(1, GemTiles, 0)

	var shown bool
	for {
		sms.WaitVBlank()
		if !shown && sms.Button1Pressed() {
			sms.SetBackgroundTile(11, 15, 1)
			sms.StartEffect(Chime)
			shown = true
		}
		sms.StepEffect()
	}
}
