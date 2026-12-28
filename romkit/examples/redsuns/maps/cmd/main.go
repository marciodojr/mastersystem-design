//go:build smsrom

// Lesson 3 lets you test the terrain before the astronaut has a sprite.
package main

import "github.com/marciodojr/mastersystem-design/romkit/sms"

// World follows Ink samples and Crew. Each sheet row is eight tiles wide.
const (
	world    = 17 + 20
	suns     = world + 2*8
	rocket   = world + 6*8
	exhaust  = world + 8*8 + 5
	start    = world + 10*8
	again    = world + 19*8
	blast    = world + 22*8 + 5
	earth    = world + 27*8
	wormhole = earth + 4
	cinder   = world + 31*8
	shoal    = cinder + 2
	shard    = cinder + 4
	flare    = cinder + 6
	home     = world + 33*8
)

func pixel(cell uint8) uint8 {
	cell = cell + cell
	cell = cell + cell
	return cell + cell
}

func index(col, row uint8) uint16 {
	i := uint16(pixel(row))
	i = i + i
	return i + i + uint16(col)
}

func wait(frames uint8) {
	for frames != 0 {
		sms.WaitVBlank()
		frames--
	}
}

func press() {
	for sms.Button1Pressed() {
		sms.WaitVBlank()
	}
	for !sms.Button1Pressed() {
		sms.WaitVBlank()
	}
}

func stamp(first uint16, x, y, width, height uint8) {
	for row := uint8(0); row < height; row++ {
		sms.WaitVBlank()
		for col := uint8(0); col < width; col++ {
			sms.SetBackgroundTile(y+row, x+col, first+uint16(col))
		}
		first = first + 8
	}
}

// Use the same nine tiles as the map stamp. In orbit the ship can move
// independently of the landscape and leave the planet behind.
func ship(y uint8) {
	sms.WaitVBlank()
	for col := uint8(0); col < 3; col++ {
		x := 116 + pixel(col)
		sms.SetSprite(col, x, y, rocket+col)
		sms.SetSprite(3+col, x, y+8, rocket+8+col)
		sms.SetSprite(6+col, x, y+16, rocket+16+col)
	}
	sms.SetSprite(9, 124, y+24, exhaust)
	sms.SetSpriteCount(10)
}

func space() {
	sms.FillScreen(0)
	sms.WaitVBlank()
	sms.UploadPalette(Sky)
	sms.UploadSpritePalette(Sky)
	// Match the dark blue around the rocket, then use flecks of Dust as stars.
	sms.SetBackgroundColor(0, 16)
	x := uint8(3)
	for row := uint8(0); row < 24; row++ {
		sms.SetBackgroundTile(row, x, world+2)
		sms.SetBackgroundTile(row, (x+13)&31, world+5)
		sms.SetBackgroundTile(row, (x+21)&31, world+6)
		x = (x + row + 11) & 31
	}
}

func departure() {
	space()
	stamp(earth, 14, 17, 4, 4)
	stamp(start, 12, 22, 8, 1)
	ship(96)
	press()
	sms.WaitVBlank()
	for x := uint8(12); x < 20; x++ {
		sms.SetBackgroundTile(22, x, 0)
	}
	stamp(wormhole, 14, 3, 4, 4)
	for y := uint8(96); y > 24; y-- {
		ship(y)
	}
	sms.WaitVBlank()
	sms.SetSpriteCount(0)
	wait(24)
}

func escape(planet uint16) {
	space()
	stamp(suns, 12, 1, 8, 4)
	stamp(planet, 15, 17, 2, 2)
	for y := uint8(100); y > 52; y-- {
		ship(y)
	}
	stamp(flare, 15, 17, 2, 2)
	wait(10)
	stamp(blast, 15, 16, 3, 3)
	wait(32)
	if planet == shard {
		stamp(blast, 13, 1, 3, 3)
		stamp(blast, 16, 1, 3, 3)
		wait(24)
	}
}

func returnHome() {
	space()
	stamp(earth, 14, 17, 4, 4)
	stamp(wormhole, 14, 3, 4, 4)
	for y := uint8(24); y <= 96; y++ {
		ship(y)
	}
	stamp(home, 12, 21, 8, 1)
	stamp(again, 12, 22, 8, 1)
	press()
}

// Probe one eight-pixel cell at a time. Each planet owns its own flags.
func blocked(planet, cell uint16) bool {
	if planet == cinder {
		return sms.EnvironmentFlags(Room1Environment, cell)&1 != 0
	}
	if planet == shoal {
		return sms.EnvironmentFlags(Room2Environment, cell)&1 != 0
	}
	return sms.EnvironmentFlags(Room3Environment, cell)&1 != 0
}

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
