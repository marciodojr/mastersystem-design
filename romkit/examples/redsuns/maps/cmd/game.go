//go:build smsrom && !probe

// Lesson 5. The map owns solid ground and the three anchor cells.
// The game owns moving hazards, cargo, the clock and the next planet.
package main

import "github.com/marciodojr/mastersystem-design/romkit/sms"

const (
	tileSize = 8
	columns  = 32
	ration   = 1 // Score in Entities
	oxygen   = 2 // Coin in Entities
	interval = 300

	light   = world + 13
	spent   = world + 14
	empty   = world + 15
	getBoth = world + 88
	getAir  = world + 96
	getFood = world + 104
	launch  = world + 112
	caught  = world + 120
	tooLate = world + 128
	escaped = world + 136
	retry   = world + 144
	toHatch = world + 168
)

var planet, hatch, foodCell, airCell, playerCell uint16
var foodTile, airTile uint8
var x, y, dx, dy, steps, stride uint8
var facingLeft, food, air bool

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

func land() {
	loadCrew()
	playerCell = hatch
	x = worldX(hatch)
	y = worldY(hatch)
	steps = 0
	stride = 0
	facingLeft = false
	food = false
	air = false
	startPatrols()
	nextFrame()
	if planet == cinder {
		sms.StageTilemap(Room1Tilemap)
	} else if planet == shoal {
		sms.StageTilemap(Room2Tilemap)
	} else {
		sms.StageTilemap(Room3Tilemap)
	}
	nextFrame()
	sms.UploadPalette(Sky)
	sms.UploadSpritePalette(Gear)
	sms.SetSprite(foodSlot, worldX(foodCell), worldY(foodCell), foodTile)
	sms.SetSprite(airSlot, worldX(airCell), worldY(airCell), airTile)
	nextFrame()
	drawActors()
	if planet == cinder {
		sms.SetSpriteCount(7)
	} else {
		sms.SetSpriteCount(8)
	}
	message(1, getBoth)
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
		if next == playerCell || blocked(planet, next) {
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

// A follows a vertical path on Cinder and Shard. B always moves
// horizontally. Every second frame each alien takes one pixel step.
var ax, ay, bx, by, aMin, aMax, bMin, bMax, da, db uint8
var patrolTick uint8

func startPatrols() {
	patrolTick = 0
	da = 1
	db = 1
	if planet == cinder {
		ax = 18 * 8
		aMin = 6 * 8
		aMax = 15 * 8
		ay = aMin
	} else if planet == shoal {
		ay = 11 * 8
		aMin = 5 * 8
		aMax = 12 * 8
		ax = aMin
		by = 15 * 8
		bMin = 21 * 8
		bMax = 28 * 8
	} else {
		ax = 19 * 8
		aMin = 7 * 8
		aMax = 21 * 8
		ay = aMin
		by = 12 * 8
		bMin = 22 * 8
		bMax = 29 * 8
	}
	bx = bMin
}

func patrol() {
	pos := ay
	if planet == shoal {
		pos = ax
	}
	if pos == aMax {
		da = 255
	}
	if pos == aMin {
		da = 1
	}
	if planet == shoal {
		ax = ax + da
	} else {
		ay = ay + da
	}
	if planet != cinder {
		if bx == bMax {
			db = 255
		}
		if bx == bMin {
			db = 1
		}
		bx = bx + db
	}
}

// Test the moving 8 × 8 boot square every frame, including passing
// head-on between two cells. All patrols stay inside the outer rim.
func contact(left, top uint8) bool {
	return x > left-8 && x < left+8 && y > top-8 && y < top+8
}

func collect() {
	if playerCell == foodCell && !food {
		food = true
		rationSound()
		sms.SetSprite(foodSlot, 17*tileSize, 16, foodTile)
	}
	if playerCell == airCell && !air {
		air = true
		oxygenSound()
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
	prompt := uint16(getBoth)
	held := true
	for {
		walk()
		elapsed++
		patrolTick++
		if elapsed&1 == 0 {
			patrol()
		}
		down := sms.Button1Pressed()
		press := down && !held
		held = down
		nextFrame()
		drawActors()
		if contact(ax, ay) || planet != cinder && contact(bx, by) {
			contactSound()
			return caught
		}

		if elapsed == interval {
			elapsed = 0
			lamps--
			lightSound(lamps)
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

func visit(destination uint16) {
	planet = destination
	for {
		land()
		result := attempt()
		nextFrame()
		if result == escaped {
			escape(planet)
			return
		}
		message(1, result)
		nextFrame()
		message(2, retry)
		press()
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
		visit(cinder)
		visit(shoal)
		visit(shard)
		returnHome()
	}
}
