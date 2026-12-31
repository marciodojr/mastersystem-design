//go:build smsrom

package main

import "github.com/marciodojr/mastersystem-design/romkit/sms"

// A cell marked Solid in Map carries the route. This game treats it
// as a plank the Skitters can walk on.
const (
	lane   = 1
	startX = 2
	startY = 14
	doorX  = 25
	doorY  = 8
	finish = 8 * (doorX - startX + startY - doorY)
)

// Compile the path once while the display is off. A moving enemy only needs
// its distance. Its position, range check and shot all use these same samples.
var pathX, pathY [finish]uint8

func marked(cell uint16) bool { return sms.EnvironmentFlags(Route, cell)&lane != 0 }

func readRoute() bool {
	x := uint8(startX)
	y := uint8(startY)
	cell := uint16(startY*32 + startX)
	px := uint8(startX * 8)
	py := uint8(startY * 8)
	var d uint8
	if !marked(cell) {
		return routeError(x, y, false)
	}
	for x != doorX || y != doorY {
		east := x < doorX && marked(cell+1)
		north := y > doorY && marked(cell-32)
		if east && north {
			return routeError(x+1, y, true)
		}
		if !east && !north {
			// Prefer filling a gap on a straight segment. At a missing
			// corner either step can reconnect the two sides.
			if x == doorX || (y >= doorY+2 && marked(cell-64)) {
				return routeError(x, y-1, false)
			}
			return routeError(x+1, y, false)
		}
		for i := uint8(0); i < 8; i++ {
			pathX[d] = px
			pathY[d] = py
			d++
			if east {
				px++
			} else {
				py--
			}
		}
		if east {
			x++
			cell++
		} else {
			y--
			cell = cell - 32
		}
	}
	return true
}

func coordinateAt(row, col, n uint8) {
	var tens uint8
	for n >= 10 {
		tens++
		n = n - 10
	}
	sms.SetBackgroundTile(row, col, 1+uint16(tens))
	sms.SetBackgroundTile(row, col+1, 1+uint16(n))
}

func routeError(x, y uint8, fork bool) bool {
	for col := uint8(0); col < 32; col++ {
		sms.SetBackgroundTile(20, col, 0)
	}
	if fork {
		prompt(eraseLane)
	} else {
		prompt(paintLane)
	}
	sms.SetBackgroundTile(20, 16, 34) // X
	coordinateAt(20, 17, x)
	sms.SetBackgroundTile(20, 21, 35) // Y
	coordinateAt(20, 22, y)
	x = x + x
	x = x + x
	y = y + y
	y = y + y
	sms.SetSprite(0, x+x, y+y-8, pointer)
	sms.SetSpriteCount(1)
	return false
}
