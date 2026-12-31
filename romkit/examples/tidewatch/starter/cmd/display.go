//go:build smsrom

package main

import "github.com/marciodojr/mastersystem-design/romkit/sms"

const (
	skitter = 40
	crab    = 44
	impact  = 46
	pointer = 47
	bolt    = 50
	pad     = 54
)

var px, py, pose [8]uint8
var shownCoins, shownHealth uint8

// The Bolt hits immediately. Only the spark travels, so dropping its
// sprite cannot delay the next shot or change which enemy takes damage.
func approach(from, to uint8) uint8 {
	if from+6 < to {
		return from + 6
	}
	if to+6 < from {
		return from - 6
	}
	return to
}

func prepare() {
	for i := uint8(0); i < limit; i++ {
		pose[i] = 0
		if life[i] == 0 {
			continue
		}
		d := distance[i]
		px[i] = pathX[d]
		py[i] = pathY[d]
		pose[i] = skitter
		if chilled && !quiet {
			pose[i] = skitter + 2
		}
		if d&4 != 0 {
			pose[i]++
		}
	}
	pose[5] = 0
	if storm && life[0] != 0 {
		pose[0] = crab
		pose[5] = crab + 1
		px[5] = px[0] + 8
		py[5] = py[0]
	}
	pose[7] = 0
	if flash > 0 && !quiet {
		pose[7] = impact
		if flash == 14 {
			px[7] = 68
			if tower == bend {
				px[7] = 172
			}
			py[7] = 84
		} else {
			px[7] = approach(px[7], sparkX)
			py[7] = approach(py[7], sparkY)
		}
	}
}

func counters() {
	if shownCoins != coins {
		sms.SetBackgroundTile(1, 12, 1+uint16(coins))
		shownCoins = coins
	}
	if shownHealth != health {
		sms.SetBackgroundTile(1, 15, 1+uint16(health))
		shownHealth = health
	}
}

func drawFight() {
	for i := uint8(0); i < 8; i++ {
		if i == 6 {
			sms.SetSprite(6, 3, 112, pointer+1)
		} else if pose[i] == 0 {
			sms.HideSprite(i)
		} else {
			sms.SetSprite(i, px[i], py[i], pose[i])
		}
	}
	counters()
}

func drawPad(which, col uint8) {
	t := uint16(pad)
	if tower == which {
		t = bolt
	}
	sms.SetBackgroundTile(10, col, t)
	sms.SetBackgroundTile(10, col+1, t+1)
	sms.SetBackgroundTile(11, col, t+2)
	sms.SetBackgroundTile(11, col+1, t+3)
}

func plan() {
	sms.WaitVBlank()
	sms.SetSpriteCount(1)
	sms.RestoreMapTile(20, 1, Pier)
	if finished {
		sms.HideSprite(0)
	} else if focus == send {
		sms.SetSprite(0, 147, 160, pointer+1)
	} else if focus == straight {
		sms.SetSprite(0, 68, 70, pointer)
	} else {
		sms.SetSprite(0, 172, 70, pointer)
	}
	counters()
	if !finished {
		if tower == noTower && focus != send {
			sms.RestoreMapTile(20, 14, Pier)
			sms.RestoreMapTile(20, 15, Pier)
		} else {
			clearCost()
		}
		sms.WaitVBlank()
		drawPad(straight, 8)
		drawPad(bend, 21)
		if quiet {
			sms.SetBackgroundTile(22, 28, 0)
		} else {
			sms.SetBackgroundTile(22, 28, 49)
		}
		if storm {
			label(1, 18, boss)
		} else {
			label(1, 18, normal)
		}
	}
	if finished {
		if health == 0 {
			label(20, 20, dark)
		} else {
			label(20, 20, lit)
		}
	} else {
		label(20, 20, ready)
	}
	if health == 0 {
		prompt(lost)
	} else if finished && health == 1 {
		prompt(leak)
	} else if finished {
		prompt(win)
	} else if buying {
		prompt(confirm)
	} else if focus == send {
		prompt(launch)
	} else if tower == focus {
		prompt(built)
	} else if coins < price {
		prompt(empty)
	} else {
		prompt(build)
	}
}

func clearCost() {
	sms.SetBackgroundTile(20, 14, 0)
	sms.SetBackgroundTile(20, 15, 0)
}

func prompt(offset uint8) { label(20, 3, offset) }

func label(row, column, offset uint8) {
	for i := uint8(0); i < 10; i++ {
		if i == 0 || i == 5 {
			sms.WaitVBlank()
		}
		sms.SetBackgroundTile(row, column+i, uint16(signs[offset+i]))
	}
}

// Ten tiles per sign, in the order of the Pier signs sheet.
const (
	normal    = 0
	boss      = 10
	build     = 20
	confirm   = 30
	launch    = 40
	built     = 50
	empty     = 60
	attack    = 70
	lost      = 80
	win       = 90
	leak      = 100
	ready     = 110
	watch     = 120
	lit       = 130
	dark      = 140
	paintLane = 150
	eraseLane = 160
)

var signs = [170]uint8{
	5, 0, 29, 21, 19, 30, 30, 15, 28, 29, // 4 SKITTERS
	13, 28, 11, 12, 0, 11, 24, 14, 0, 5, // CRAB AND 4
	12, 31, 19, 22, 14, 0, 12, 25, 22, 30, // BUILD BOLT
	13, 25, 24, 16, 19, 28, 23, 37, 0, 0, // CONFIRM?
	29, 30, 11, 28, 30, 0, 0, 0, 0, 0, // START
	12, 25, 22, 30, 0, 28, 15, 11, 14, 35, // BOLT READY
	24, 25, 0, 13, 25, 19, 24, 29, 0, 0, // NO COINS
	14, 15, 16, 15, 24, 14, 19, 24, 17, 0, // DEFENDING
	25, 31, 30, 0, 0, 28, 15, 30, 28, 35, // OUT  RETRY
	33, 19, 24, 0, 0, 28, 15, 30, 28, 35, // WIN  RETRY
	22, 15, 11, 21, 0, 28, 15, 30, 28, 35, // LEAK RETRY
	29, 15, 24, 14, 0, 33, 11, 32, 15, 0, // SEND WAVE
	25, 24, 0, 33, 11, 30, 13, 18, 0, 0, // ON WATCH
	12, 15, 11, 13, 25, 24, 0, 25, 24, 0, // BEACON ON
	22, 19, 17, 18, 30, 0, 25, 31, 30, 0, // LIGHT OUT
	26, 11, 19, 24, 30, 0, 13, 15, 22, 22, // PAINT CELL
	15, 28, 11, 29, 15, 0, 13, 15, 22, 22, // ERASE CELL
}
