//go:build smsrom

package main

import "github.com/marciodojr/mastersystem-design/romkit/sms"

func main() {
	sms.FillScreen(0)
	sms.WaitVBlank()
	sms.UploadPalette(SummerColors)
	sms.UploadSpritePalette(AutumnColors)
	for i := uint16(0); i < sms.TileCount(Patterns); i++ {
		sms.UploadTile(i, Patterns, i)
	}
	sms.UploadTilemap(Room)
}
