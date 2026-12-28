//go:build smsrom && probe

// Lesson 3 lets you test the terrain before the astronaut has a sprite.
package main

import "github.com/marciodojr/mastersystem-design/romkit/sms"

func surface(planet uint16) {
	x := uint8(4)
	y := uint8(14)
	sms.WaitVBlank()
	if planet == cinder {
		sms.StageTilemap(Room1Tilemap)
	} else if planet == shoal {
		y = 20
		sms.StageTilemap(Room2Tilemap)
	} else {
		sms.StageTilemap(Room3Tilemap)
	}
	sms.WaitVBlank()
	sms.UploadPalette(Sky)
	sms.UploadSpritePalette(Gear)
	// Replace the orbit sprites before the first visible frame on land.
	sms.SetSprite(0, pixel(x), pixel(y), 7) // White swatch from Ink samples.
	sms.SetSpriteCount(1)
	sms.ShowDisplay()
	held := true
	var delay uint8
	for {
		sms.WaitVBlank()
		sms.SetSprite(0, pixel(x), pixel(y), 7)
		down := sms.Button1Pressed()
		if down && !held {
			return
		}
		held = down
		if delay != 0 {
			delay--
			continue
		}
		col := x
		row := y
		if sms.UpPressed() && row > 0 {
			row--
		} else if sms.DownPressed() && row < 23 {
			row++
		} else if sms.LeftPressed() && col > 0 {
			col--
		} else if sms.RightPressed() && col < 31 {
			col++
		}
		if (col != x || row != y) && !blocked(planet, index(col, row)) {
			x = col
			y = row
			delay = 7
		}
	}
}

func main() {
	sms.FillScreen(0)
	count := sms.TileCount(Patterns)
	for i := uint16(0); i < count && i < 448; i++ {
		sms.UploadTile(i, Patterns, i)
	}
	for {
		departure()
		surface(cinder)
		escape(cinder)
		surface(shoal)
		escape(shoal)
		surface(shard)
		escape(shard)
		returnHome()
	}
}
