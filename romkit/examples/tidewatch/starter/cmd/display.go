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

// Each shot hits immediately. Only the spark travels, so dropping its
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
		px[i] = enemyX(i, d)
		py[i] = enemyY(i, d)
		if trial > runners {
			enemyPose(i, d)
			continue
		}
		pose[i] = steps[stride]
		if (chilled || cold[i] != 0) && !quiet {
			pose[i] = skitter + 2
			if d&4 != 0 {
				pose[i]++
			}
		}
		if mist {
			pose[i] = 58
			if i == 1 {
				pose[i] = 59
				if weapon == flare && tower != noTower && inRange(d) {
					pose[i] = 60
				}
			}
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
		if refit {
			coordinateAt(1, 11, coins)
		} else {
			sms.SetBackgroundTile(1, 12, 1+uint16(coins))
		}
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

// Six 2x2 tower drawings in Bolt and Towers. Keep the signpost and
// battlefield in the background, leaving the sprites for range corners.
var base = [6]uint16{bolt, 318, 322, 326, 330, 334}

func previewShop() {
	sms.WaitVBlank()
	sms.RestoreMapTile(20, 14, Pier)
	sms.SetBackgroundTile(20, 15, 1+uint16(cost[offer]))
	if selling {
		if refit {
			coordinateAt(20, 15, cost[offer]+extraCost())
		}
		prompt(sell)
		label(20, 20, refundSign)
		return
	}
	x := uint8(36)
	if focus == bend {
		x = 140
	}
	sms.WaitVBlank()
	drawPad(straight, 8)
	drawPad(bend, 21)
	if offer != drum {
		sms.SetSprite(1, x, 52, 49)
		sms.SetSprite(2, x+64, 52, 49)
		sms.SetSprite(3, x, 116, 49)
		sms.SetSprite(4, x+64, 116, 49)
		sms.SetSpriteCount(5)
	} else {
		// A Drum serves the opposite pad, however far away it is.
		if focus == bend {
			x = 68
		} else {
			x = 172
		}
		sms.SetSprite(1, x, 70, pointer)
		sms.SetSpriteCount(2)
	}
	if !available() {
		if coins < cost[offer] {
			label(20, 20, empty)
		} else {
			label(20, 20, occupiedSign)
		}
	} else {
		label(20, 20, chooseSign)
	}
	prompt(names[offer])
}

func drawPad(which, col uint8) {
	t := uint16(pad)
	if buying && focus == which {
		t = base[offer]
	} else if tower == which {
		t = base[weapon]
	} else if support == which {
		t = base[drum]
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
		if refit {
			sms.WaitVBlank()
			sms.SetBackgroundTile(1, 10, 77) // Coin to the left of two digits.
			sms.SetBackgroundTile(20, 16, 0)
			refitBoard()
			if improving {
				return
			}
		} else if trial != 0 {
			preview()
			return
		}
		if buying {
			previewShop()
			return
		}
		if !refit && !occupied() && focus != send && tower == noTower && support == noTower {
			sms.RestoreMapTile(20, 14, Pier)
			sms.RestoreMapTile(20, 15, Pier)
		} else {
			clearCost()
		}
		sms.WaitVBlank()
		drawPad(straight, 8)
		drawPad(bend, 21)
		if refit {
			label(1, 18, briefing[trial])
		} else {
			if quiet {
				sms.SetBackgroundTile(22, 28, 0)
			} else {
				sms.SetBackgroundTile(22, 28, 49)
			}
			if mist {
				label(1, 18, mistSign)
			} else if storm {
				label(1, 18, boss)
			} else {
				label(1, 18, normal)
			}
		}
	}
	if finished {
		if health == 0 {
			label(20, 20, dark)
		} else {
			label(20, 20, lit)
		}
	} else {
		if refit {
			label(20, 20, refitSign)
		} else {
			label(20, 20, ready)
		}
	}
	if health == 0 {
		prompt(lost)
	} else if finished && health == 1 {
		prompt(leak)
	} else if finished {
		prompt(win)
	} else if focus == send {
		prompt(launch)
	} else if occupied() {
		prompt(built)
	} else if refit || tower != noTower || support != noTower {
		prompt(shopSign)
	} else {
		prompt(build)
	}
}

func clearCost() {
	sms.SetBackgroundTile(20, 14, 0)
	sms.SetBackgroundTile(20, 15, 0)
}

func prompt(offset uint16) { label(20, 3, offset) }

func label(row, column uint8, offset uint16) {
	for i := uint8(0); i < 10; i++ {
		if i == 0 || i == 5 {
			sms.WaitVBlank()
		}
		sms.SetBackgroundTile(row, column+i, uint16(signs[offset+uint16(i)]))
	}
}

// Ten tiles per sign in the Pier signs sheet.
const (
	normal       = 0
	boss         = 10
	build        = 20
	confirm      = 30
	launch       = 40
	built        = 50
	empty        = 60
	attack       = 70
	lost         = 80
	win          = 90
	leak         = 100
	ready        = 110
	watch        = 120
	lit          = 130
	dark         = 140
	paintLane    = 150
	eraseLane    = 160
	mortarSign   = 170
	frostSign    = 180
	coilSign     = 190
	flareSign    = 200
	drumSign     = 210
	sell         = 220
	refundSign   = 230
	occupiedSign = 240
	chooseSign   = 250
	mistSign     = 260
	shopSign     = 270
)

var names = [6]uint16{confirm, mortarSign, frostSign, coilSign, flareSign, drumSign}
var signs = [1130]uint8{
	5, 0, 29, 21, 19, 30, 30, 15, 28, 29, // 4 SKITTERS
	13, 28, 11, 12, 0, 11, 24, 14, 0, 5, // CRAB AND 4
	12, 31, 19, 22, 14, 0, 12, 25, 22, 30, // BUILD BOLT
	12, 25, 22, 30, 37, 0, 0, 0, 0, 0, // BOLT?
	29, 30, 11, 28, 30, 0, 0, 0, 0, 0, // START
	29, 15, 22, 22, 0, 30, 25, 33, 15, 28, // SELL TOWER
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
	23, 25, 28, 30, 11, 28, 37, 0, 0, 0, // MORTAR?
	16, 28, 25, 29, 30, 37, 0, 0, 0, 0, // FROST?
	13, 25, 19, 22, 37, 0, 0, 0, 0, 0, // COIL?
	16, 22, 11, 28, 15, 37, 0, 0, 0, 0, // FLARE?
	14, 28, 31, 23, 37, 0, 0, 0, 0, 0, // DRUM?
	29, 15, 22, 22, 37, 0, 0, 0, 0, 0, // SELL?
	28, 15, 16, 31, 24, 14, 0, 0, 0, 0, // REFUND
	25, 24, 15, 0, 25, 24, 22, 35, 0, 0, // ONE ONLY
	22, 28, 0, 13, 18, 25, 25, 29, 15, 0, // LR CHOOSE
	28, 11, 35, 0, 0, 0, 19, 24, 21, 0, // RAY   INK
	26, 19, 13, 21, 0, 30, 25, 33, 15, 28, // PICK TOWER
	5, 0, 29, 21, 19, 30, 30, 15, 28, 29, // 4 SKITTERS
	6, 0, 12, 11, 28, 24, 11, 13, 22, 15, // 5 BARNACLE
	29, 18, 15, 22, 22, 12, 11, 13, 21, 0, // SHELLBACK
	26, 25, 14, 0, 4, 0, 16, 28, 35, 0, // POD 3 FRY
	3, 0, 28, 11, 35, 29, 0, 0, 0, 0, // 2 RAYS
	3, 0, 19, 24, 21, 22, 19, 24, 17, 29, // 2 INKLINGS
	23, 15, 24, 14, 15, 28, 0, 14, 31, 25, // MENDER DUO
	2, 0, 13, 25, 31, 28, 19, 15, 28, 0, // 1 COURIER
	3, 0, 20, 11, 23, 23, 15, 28, 29, 0, // 2 JAMMERS
	12, 31, 28, 28, 25, 33, 15, 28, 0, 0, // BURROWER
	3, 0, 22, 15, 15, 13, 18, 15, 29, 0, // 2 LEECHES
	13, 25, 24, 14, 31, 13, 30, 25, 28, 0, // CONDUCTOR
	12, 15, 24, 14, 0, 12, 25, 22, 30, 0, // BEND BOLT
	23, 25, 28, 30, 11, 28, 0, 0, 0, 0, // MORTAR
	13, 18, 19, 29, 15, 22, 0, 0, 0, 0, // CHISEL
	13, 25, 19, 22, 0, 0, 0, 0, 0, 0, // COIL
	16, 22, 11, 28, 15, 0, 0, 0, 0, 0, // FLARE
	29, 11, 22, 30, 0, 30, 19, 26, 0, 0, // SALT TIP
	16, 28, 25, 29, 30, 0, 0, 0, 0, 0, // FROST
	33, 11, 28, 14, 0, 0, 0, 0, 0, 0, // WARD
	24, 15, 30, 0, 16, 28, 25, 29, 30, 0, // NET FROST
	26, 22, 11, 35, 0, 0, 0, 0, 0, 0, // PLAY
	22, 15, 16, 30, 0, 12, 25, 22, 30, 0, // LEFT BOLT
	22, 28, 0, 29, 13, 25, 31, 30, 0, 0, // LR SCOUT
	0, 34, 0, 29, 33, 19, 30, 13, 18, 0, // X SWITCH
	0, 0, 0, 31, 26, 0, 15, 34, 19, 30, // UP EXIT
	13, 18, 15, 13, 21, 0, 33, 11, 22, 21, // CHECK WALK
	16, 28, 25, 29, 30, 0, 14, 28, 31, 23, // FROST DRUM
	31, 26, 0, 30, 31, 24, 15, 0, 0, 0, // UP TUNE
	14, 24, 0, 29, 13, 25, 31, 30, 0, 0, // DN SCOUT
	22, 28, 0, 23, 25, 32, 15, 0, 0, 0, // LR MOVE
	22, 25, 13, 21, 15, 14, 0, 0, 0, 0, // LOCKED
	11, 30, 0, 23, 11, 34, 0, 0, 0, 0, // AT MAX
	22, 28, 0, 12, 28, 11, 24, 13, 18, 0, // LR BRANCH
	34, 0, 13, 11, 24, 13, 15, 22, 0, 0, // X CANCEL
	28, 15, 16, 19, 30, 0, 0, 0, 0, 0, // REFIT
	26, 19, 15, 28, 13, 15, 0, 0, 0, 0, // PIERCE
	18, 19, 30, 0, 30, 33, 25, 0, 0, 0, // HIT TWO
	29, 21, 15, 33, 15, 28, 0, 0, 0, 0, // SKEWER
	18, 19, 30, 0, 22, 19, 24, 15, 0, 0, // HIT LINE
	13, 18, 19, 29, 15, 22, 0, 0, 0, 0, // CHISEL
	13, 31, 30, 0, 29, 18, 15, 22, 22, 0, // CUT SHELL
	12, 28, 15, 11, 13, 18, 0, 0, 0, 0, // BREACH
	14, 28, 31, 23, 0, 18, 19, 30, 0, 0, // DRUM HIT
	33, 19, 14, 15, 0, 29, 18, 15, 22, 22, // WIDE SHELL
	12, 22, 11, 29, 30, 0, 5, 3, 0, 0, // BLAST 42
	11, 16, 30, 15, 28, 29, 18, 25, 13, 21, // AFTERSHOCK
	12, 22, 11, 29, 30, 0, 34, 3, 0, 0, // BLAST X2
	15, 23, 12, 15, 28, 0, 0, 0, 0, 0, // EMBER
	12, 31, 28, 24, 0, 30, 19, 22, 15, 0, // BURN TILE
	16, 19, 28, 15, 0, 30, 28, 11, 19, 22, // FIRE TRAIL
	12, 31, 28, 24, 0, 22, 19, 24, 15, 0, // BURN LINE
	14, 15, 15, 26, 0, 13, 18, 19, 22, 22, // DEEP CHILL
	29, 22, 25, 33, 0, 23, 25, 28, 15, 0, // SLOW MORE
	16, 28, 15, 15, 36, 15, 0, 0, 0, 0, // FREEZE
	29, 30, 25, 26, 0, 16, 15, 15, 30, 0, // STOP FEET
	23, 19, 29, 30, 0, 0, 0, 0, 0, 0, // MIST
	29, 22, 25, 33, 0, 17, 28, 25, 31, 26, // SLOW GROUP
	13, 25, 22, 14, 0, 16, 28, 25, 24, 30, // COLD FRONT
	13, 25, 22, 14, 0, 26, 11, 30, 13, 18, // COLD PATCH
	28, 15, 22, 11, 35, 0, 0, 0, 0, 0, // RELAY
	20, 31, 23, 26, 0, 30, 25, 0, 4, 0, // JUMP TO 3
	16, 25, 28, 21, 0, 0, 0, 0, 0, 0, // FORK
	20, 31, 23, 26, 0, 30, 25, 0, 5, 0, // JUMP TO 4
	13, 18, 11, 28, 17, 15, 0, 0, 0, 0, // CHARGE
	19, 14, 22, 15, 0, 12, 25, 25, 29, 30, // IDLE BOOST
	29, 31, 28, 17, 15, 0, 0, 0, 0, 0, // SURGE
	29, 30, 25, 26, 0, 18, 15, 11, 22, 0, // STOP HEAL
	29, 15, 11, 28, 13, 18, 22, 19, 30, 15, // SEARCHLITE
	29, 15, 15, 0, 16, 11, 28, 0, 0, 0, // SEE FAR
	23, 11, 28, 21, 0, 0, 0, 0, 0, 0, // MARK
	21, 15, 15, 26, 0, 29, 15, 15, 24, 0, // KEEP SEEN
	29, 21, 35, 0, 29, 18, 25, 30, 0, 0, // SKY SHOT
	11, 19, 28, 0, 12, 22, 11, 29, 30, 0, // AIR BLAST
	17, 28, 25, 31, 24, 14, 19, 24, 17, 0, // GROUNDING
	14, 28, 31, 23, 0, 18, 19, 30, 0, 0, // DRUM HIT
	13, 11, 14, 15, 24, 13, 15, 0, 0, 0, // CADENCE
	16, 11, 29, 30, 0, 12, 15, 11, 30, 0, // FAST BEAT
	14, 12, 22, 0, 30, 19, 23, 15, 0, 0, // DBL TIME
	5, 30, 18, 0, 15, 34, 30, 28, 11, 0, // 4TH EXTRA
	33, 11, 28, 14, 0, 0, 0, 0, 0, 0, // WARD
	12, 22, 25, 13, 21, 0, 20, 11, 23, 0, // BLOCK JAM
	15, 13, 18, 25, 0, 0, 0, 0, 0, 0, // ECHO
	12, 22, 25, 13, 21, 0, 12, 25, 30, 18, // BLOCK BOTH
	36, 0, 12, 31, 35, 0, 0, 0, 0, 0, // Z BUY
}
