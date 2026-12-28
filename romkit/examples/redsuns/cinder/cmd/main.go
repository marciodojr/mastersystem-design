//go:build smsrom

// Cinder is a one-room course checkpoint. The map owns the terrain,
// hatch and supply positions. The game owns the patrol and launch rules.
package main

import "github.com/marciodojr/mastersystem-design/romkit/sms"

const (
	tileSize = 8
	columns  = 32
	solid    = 1
	spawn    = 1
	ration   = 1 // Score in Entities
	oxygen   = 2 // Coin in Entities
	patrolX  = 18 * tileSize
	north    = 6 * tileSize
	south    = 15 * tileSize
	interval = 300

	light   = 13
	spent   = 14
	empty   = 15
	exhaust = 69
	padTop  = 196 + 6*16 + 15 // Terrain (15,6), after World and Crew.

	// Each prompt occupies one eight-tile row in World.
	getBoth = 88
	getAir  = 96
	getFood = 104
	launch  = 112
	caught  = 120
	tooLate = 128
	escaped = 136
	retry   = 144
	again   = 152
	takeOff = 160
	toHatch = 168
)

var hatch, foodCell, airCell uint16
var foodTile, airTile uint8
var playerCell uint16
var x, y, dx, dy, steps, stride uint8
var facingLeft bool
var alienY uint8
var headingNorth, food, air bool

func pixel(cell uint8) uint8 {
	cell = cell + cell
	cell = cell + cell
	return cell + cell
}

func worldX(cell uint16) uint8 { return pixel(uint8(cell) & 31) }
func worldY(cell uint16) uint8 {
	var row uint8
	for cell >= columns {
		row++
		cell = cell - columns
	}
	return pixel(row)
}

func message(row uint8, first uint16) {
	for i := uint8(0); i < 8; i++ {
		sms.SetBackgroundTile(row, 22+i, first+uint16(i))
	}
}

func waitForPress() {
	for sms.Button1Pressed() {
		sms.WaitVBlank()
	}
	for !sms.Button1Pressed() {
		sms.WaitVBlank()
	}
}

func land() {
	playerCell = hatch
	x = worldX(hatch)
	y = worldY(hatch)
	steps = 0
	stride = 0
	facingLeft = false
	alienY = north
	headingNorth = false
	food = false
	air = false
	sms.WaitVBlank()
	sms.StageTilemap(Cinder)
	sms.SetSprite(foodSlot, worldX(foodCell), worldY(foodCell), foodTile)
	sms.SetSprite(airSlot, worldX(airCell), worldY(airCell), airTile)
	sms.WaitVBlank()
	drawActors()
	sms.SetSpriteCount(airSlot + 1)
	sms.ShowDisplay()
}

// Commit to one grid step. Unsigned 255 moves a pixel left or up.
func walk() {
	if steps == 0 {
		next := playerCell
		dx = 0
		dy = 0
		if sms.UpPressed() && next >= columns {
			next = next - columns
			dy = 255
		} else if sms.DownPressed() && next < 23*columns {
			next = next + columns
			dy = 1
		} else if sms.LeftPressed() && next&31 != 0 {
			next--
			dx = 255
		} else if sms.RightPressed() && next&31 != 31 {
			next++
			dx = 1
		}
		if next == playerCell || sms.EnvironmentFlags(Rocks, next)&solid != 0 {
			stride = 0
			return
		}
		if dx != 0 {
			facingLeft = dx == 255
		}
		stride = stride ^ 1
		playerCell = next
		steps = tileSize
	}
	x = x + dx
	y = y + dy
	steps--
}

func patrol() {
	if alienY == south {
		headingNorth = true
	}
	if alienY == north {
		headingNorth = false
	}
	if headingNorth {
		alienY--
	} else {
		alienY++
	}
}

func collect() {
	if playerCell == foodCell && !food {
		food = true
		sms.SetSprite(foodSlot, 17*tileSize, 16, foodTile)
	}
	if playerCell == airCell && !air {
		air = true
		sms.SetSprite(airSlot, 19*tileSize, 16, airTile)
	}
}

func objective() uint16 {
	if !food && !air {
		return getBoth
	}
	if !food {
		return getFood
	}
	if !air {
		return getAir
	}
	if playerCell != hatch || steps != 0 {
		return toHatch
	}
	return launch
}

// Six lamps count down. The last lamp blinks for the final interval.
func attempt() uint16 {
	var elapsed uint16
	lamps := uint8(6)
	var blink uint8
	var prompt uint16
	held := true
	for {
		walk()
		elapsed++
		if elapsed&1 == 0 {
			patrol()
		}
		down := sms.Button1Pressed()
		press := down && !held
		held = down
		sms.WaitVBlank()
		drawActors()
		if x > patrolX-8 && x < patrolX+8 && y > alienY-8 && y < alienY+8 {
			return caught
		}

		if elapsed == interval {
			elapsed = 0
			lamps--
			sms.SetBackgroundTile(2, 9+lamps, spent)
			if lamps == 0 {
				return tooLate
			}
		} else if lamps == 1 {
			if elapsed&31 == 16 {
				sms.SetBackgroundTile(2, 9, spent)
			}
			if elapsed&31 == 0 {
				sms.SetBackgroundTile(2, 9, light)
			}
		}
		if steps == 0 {
			collect()
			if press && playerCell == hatch {
				if food && air {
					return escaped
				}
				blink = 48
			}
		}
		if blink > 0 {
			blink--
			ink := uint16(empty)
			if blink&8 != 0 {
				ink = 0
			}
			if !food {
				sms.SetBackgroundTile(2, 17, ink)
			}
			if !air {
				sms.SetBackgroundTile(2, 19, ink)
			}
		}
		next := objective()
		if prompt != next {
			prompt = next
			message(1, prompt)
		}
	}
}

// The saved map includes the rocket. Reveal the pad behind its three
// rows and restore the original shoreline everywhere else.
func clearTrail(row, col uint8) {
	if row == 11 {
		sms.SetBackgroundTile(row, col, padTop)
	} else if row == 12 || row == 13 {
		sms.SetBackgroundTile(row, col, 1) // Ash inside the pad.
	} else {
		sms.RestoreMapTile(row, col, Cinder)
	}
}

func lift() {
	sms.SetSpriteCount(0)
	message(1, takeOff)
	for row := uint8(10); row >= 5; row-- {
		for frame := uint8(0); frame < 6; frame++ {
			sms.WaitVBlank()
		}
		clearTrail(row+4, 4)
		for col := uint8(0); col < 3; col++ {
			sms.SetBackgroundTile(row, 3+col, 48+uint16(col))
			sms.SetBackgroundTile(row+1, 3+col, 56+uint16(col))
			sms.SetBackgroundTile(row+2, 3+col, 64+uint16(col))
			if col == 1 {
				sms.SetBackgroundTile(row+3, 4, exhaust)
			} else {
				clearTrail(row+3, 3+col)
			}
		}
	}
}

func main() {
	sms.FillScreen(0)
	sms.WaitVBlank()
	sms.UploadPalette(Sky)
	sms.UploadSpritePalette(Gear)
	count := sms.TileCount(Patterns)
	for i := uint16(0); i < count && i < 448; i++ {
		sms.UploadTile(i, Patterns, i)
	}
	loadCrew()
	land()
	waitForPress()
	for {
		result := attempt()
		sms.WaitVBlank()
		if result == escaped {
			lift()
			sms.WaitVBlank()
			message(2, again)
		} else {
			message(2, retry)
		}
		sms.WaitVBlank()
		message(1, result)
		waitForPress()
		land()
	}
}
