//go:build smsrom

package main

import "github.com/marciodojr/mastersystem-design/romkit/sms"

// Compare the same sixteen inks as background tiles and as sprites.
// Split the sprites over two lines to stay within eight per scanline.
func main() {
	sms.FillScreen(0)
	sms.WaitVBlank()
	sms.UploadPalette(Sky)
	sms.UploadSpritePalette(Gear)
	for i := uint16(0); i < 17; i++ {
		sms.UploadTile(i, Patterns, i)
	}
	for ink := uint8(0); ink < 16; ink++ {
		sms.WaitVBlank()
		sms.SetBackgroundTile(9, 8+ink, uint16(ink)+1)
		x := ink & 7
		x = x + x
		x = x + x
		y := uint8(104)
		if ink >= 8 {
			y = 120
		}
		sms.SetSprite(ink, 96+x+x, y, ink+1)
	}
	sms.SetSpriteCount(16)
	for {
		sms.WaitVBlank()
	}
}
