//go:build smsrom

package main

import "github.com/marciodojr/mastersystem-design/romkit/sms"

func main() {
	sms.FillScreen(0)
	sms.WaitVBlank()
	sms.UploadPalette(ForestColors)
	sms.UploadTile(1, Patterns, 0)
	sms.SetBackgroundTile(11, 15, 1)
}
