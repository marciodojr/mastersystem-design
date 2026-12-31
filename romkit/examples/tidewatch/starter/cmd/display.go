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
var fleetHint bool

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
		if net != 0 && refit && clock&8 != 0 && !quiet {
			pose[i] = 74
			continue
		}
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
	if (storm || admiral) && life[0] != 0 {
		pose[0] = crab
		pose[5] = crab + 1
		if storm && admiral && distance[0] >= 32 && distance[0] < 124 {
			pose[0] = 58
			pose[5] = 59
		}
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
	if clearSlot != 0 {
		icon(clearSlot, 0)
		clearSlot = 0
	}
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
	blank()
	sms.RestoreMapTile(20, 14, Pier)
	sms.SetBackgroundTile(20, 15, 1+uint16(cost[offer]))
	if selling {
		if refit {
			coordinateAt(20, 15, refundValue(offer))
		}
		prompt(sell)
		label(20, 20, refundSign)
		return
	}
	x := uint8(36)
	if focus == bend {
		x = 140
	}
	blank()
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
	blank()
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
	if !refit {
		if !finished && trial == 0 && tower == noTower && support == noTower && focus == straight && !buying {
			fleetHint = true
			label(19, 1, fleetSign)
		} else if fleetHint {
			fleetHint = false
			label(19, 1, blankSign)
		}
	}
	if !finished {
		if refit {
			if shopping {
				drawPack()
				return
			}
			inventory()
			blank()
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
		blank()
		drawPad(straight, 8)
		drawPad(bend, 21)
		if refit {
			if stage != 0 {
				label(1, 18, waveTitle(stage))
			} else {
				label(1, 18, briefing[trial])
			}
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
		if refit {
			inventory()
			label(22, 1, blankSign)
			if stage == 30 && health != 0 {
				homecoming()
				return
			}
			if health != 0 {
				label(22, 21, nextWaveSign)
			}
		}
		if health == 0 {
			label(20, 20, dark)
		} else {
			label(20, 20, lit)
		}
	} else {
		if refit {
			if focus == send {
				label(20, 20, packSign)
			} else {
				label(20, 20, refitSign)
			}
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

// The compiler reserves a word per array entry. Keep two font indices
// in each word and expand a line before the first video write.
func highGlyph(word uint16) uint8 {
	var glyph uint8
	if word&256 != 0 {
		glyph = glyph + 1
	}
	if word&512 != 0 {
		glyph = glyph + 2
	}
	if word&1024 != 0 {
		glyph = glyph + 4
	}
	if word&2048 != 0 {
		glyph = glyph + 8
	}
	if word&4096 != 0 {
		glyph = glyph + 16
	}
	if word&8192 != 0 {
		glyph = glyph + 32
	}
	return glyph
}

func label(row, column uint8, offset uint16) {
	var letters [10]uint8
	var j uint8
	for i := uint16(0); i < 5; i++ {
		pair := signs[offset+i]
		letters[j] = uint8(pair)
		j++
		letters[j] = highGlyph(pair)
		j++
	}
	for i := uint8(0); i < 10; i++ {
		if i == 0 || i == 5 {
			blank()
		}
		sms.SetBackgroundTile(row, column+i, uint16(letters[i]))
	}
}

// Five words per ten-character sign. Low byte first.

const (
	normal       = 0
	boss         = 5
	build        = 10
	confirm      = 15
	launch       = 20
	built        = 25
	empty        = 30
	attack       = 35
	lost         = 40
	win          = 45
	leak         = 50
	ready        = 55
	watch        = 60
	lit          = 65
	dark         = 70
	paintLane    = 75
	eraseLane    = 80
	mortarSign   = 85
	frostSign    = 90
	coilSign     = 95
	flareSign    = 100
	drumSign     = 105
	sell         = 110
	refundSign   = 115
	occupiedSign = 120
	chooseSign   = 125
	mistSign     = 130
	shopSign     = 135
)

var names = [6]uint16{confirm, mortarSign, frostSign, coilSign, flareSign, drumSign}

const (
	fleetSign      = 750
	pierTitle      = 755
	locksTitle     = 760
	stepsTitle     = 765
	crabTitle      = 770
	queenTitle     = 775
	eelTitle       = 780
	flankSign      = 785
	revealSign     = 790
	jamSign        = 795
	thenSign       = 800
	leaveFleetSign = 805
)

var signs = [810]uint16{
	0x0005, 0x151d, 0x1e13, 0x0f1e, 0x1d1c, // 4 SKITTERS
	0x1c0d, 0x0c0b, 0x0b00, 0x0e18, 0x0500, // CRAB AND 4
	0x1f0c, 0x1613, 0x000e, 0x190c, 0x1e16, // BUILD BOLT
	0x190c, 0x1e16, 0x0025, 0x0000, 0x0000, // BOLT?
	0x1e1d, 0x1c0b, 0x001e, 0x0000, 0x0000, // START
	0x0f1d, 0x1616, 0x1e00, 0x2119, 0x1c0f, // SELL TOWER
	0x1918, 0x0d00, 0x1319, 0x1d18, 0x0000, // NO COINS
	0x0f0e, 0x0f10, 0x0e18, 0x1813, 0x0011, // DEFENDING
	0x1f19, 0x001e, 0x1c00, 0x1e0f, 0x231c, // OUT  RETRY
	0x1321, 0x0018, 0x1c00, 0x1e0f, 0x231c, // WIN  RETRY
	0x0f16, 0x150b, 0x1c00, 0x1e0f, 0x231c, // LEAK RETRY
	0x0f1d, 0x0e18, 0x2100, 0x200b, 0x000f, // SEND WAVE
	0x1819, 0x2100, 0x1e0b, 0x120d, 0x0000, // ON WATCH
	0x0f0c, 0x0d0b, 0x1819, 0x1900, 0x0018, // BEACON ON
	0x1316, 0x1211, 0x001e, 0x1f19, 0x001e, // LIGHT OUT
	0x0b1a, 0x1813, 0x001e, 0x0f0d, 0x1616, // PAINT CELL
	0x1c0f, 0x1d0b, 0x000f, 0x0f0d, 0x1616, // ERASE CELL
	0x1917, 0x1e1c, 0x1c0b, 0x0025, 0x0000, // MORTAR?
	0x1c10, 0x1d19, 0x251e, 0x0000, 0x0000, // FROST?
	0x190d, 0x1613, 0x0025, 0x0000, 0x0000, // COIL?
	0x1610, 0x1c0b, 0x250f, 0x0000, 0x0000, // FLARE?
	0x1c0e, 0x171f, 0x0025, 0x0000, 0x0000, // DRUM?
	0x0f1d, 0x1616, 0x0025, 0x0000, 0x0000, // SELL?
	0x0f1c, 0x1f10, 0x0e18, 0x0000, 0x0000, // REFUND
	0x1819, 0x000f, 0x1819, 0x2316, 0x0000, // ONE ONLY
	0x1c16, 0x0d00, 0x1912, 0x1d19, 0x000f, // LR CHOOSE
	0x0b1c, 0x0023, 0x0000, 0x1813, 0x0015, // RAY   INK
	0x131a, 0x150d, 0x1e00, 0x2119, 0x1c0f, // PICK TOWER
	0x0005, 0x151d, 0x1e13, 0x0f1e, 0x1d1c, // 4 SKITTERS
	0x0006, 0x0b0c, 0x181c, 0x0d0b, 0x0f16, // 5 BARNACLE
	0x121d, 0x160f, 0x0c16, 0x0d0b, 0x0015, // SHELLBACK
	0x191a, 0x000e, 0x0004, 0x1c10, 0x0023, // POD 3 FRY
	0x0003, 0x0b1c, 0x1d23, 0x0000, 0x0000, // 2 RAYS
	0x0003, 0x1813, 0x1615, 0x1813, 0x1d11, // 2 INKLINGS
	0x0f17, 0x0e18, 0x1c0f, 0x0e00, 0x191f, // MENDER DUO
	0x0002, 0x190d, 0x1c1f, 0x0f13, 0x001c, // 1 COURIER
	0x0003, 0x0b14, 0x1717, 0x1c0f, 0x001d, // 2 JAMMERS
	0x1f0c, 0x1c1c, 0x2119, 0x1c0f, 0x0000, // BURROWER
	0x0003, 0x0f16, 0x0d0f, 0x0f12, 0x001d, // 2 LEECHES
	0x190d, 0x0e18, 0x0d1f, 0x191e, 0x001c, // CONDUCTOR
	0x0f0c, 0x0e18, 0x0c00, 0x1619, 0x001e, // BEND BOLT
	0x1917, 0x1e1c, 0x1c0b, 0x0000, 0x0000, // MORTAR
	0x120d, 0x1d13, 0x160f, 0x0000, 0x0000, // CHISEL
	0x190d, 0x1613, 0x0000, 0x0000, 0x0000, // COIL
	0x1610, 0x1c0b, 0x000f, 0x0000, 0x0000, // FLARE
	0x0b1d, 0x1e16, 0x1e00, 0x1a13, 0x0000, // SALT TIP
	0x1c10, 0x1d19, 0x001e, 0x0000, 0x0000, // FROST
	0x0b21, 0x0e1c, 0x0000, 0x0000, 0x0000, // WARD
	0x0f18, 0x001e, 0x1c10, 0x1d19, 0x001e, // NET FROST
	0x161a, 0x230b, 0x0000, 0x0000, 0x0000, // PLAY
	0x0f16, 0x1e10, 0x0c00, 0x1619, 0x001e, // LEFT BOLT
	0x1c16, 0x1d00, 0x190d, 0x1e1f, 0x0000, // LR SCOUT
	0x2200, 0x1d00, 0x1321, 0x0d1e, 0x0012, // X SWITCH
	0x0000, 0x1f00, 0x001a, 0x220f, 0x1e13, // UP EXIT
	0x120d, 0x0d0f, 0x0015, 0x0b21, 0x1516, // CHECK WALK
	0x1c10, 0x1d19, 0x001e, 0x1c0e, 0x171f, // FROST DRUM
	0x1a1f, 0x1e00, 0x181f, 0x000f, 0x0000, // UP TUNE
	0x180e, 0x1d00, 0x190d, 0x1e1f, 0x0000, // DN SCOUT
	0x1c16, 0x1700, 0x2019, 0x000f, 0x0000, // LR MOVE
	0x1916, 0x150d, 0x0e0f, 0x0000, 0x0000, // LOCKED
	0x1e0b, 0x1700, 0x220b, 0x0000, 0x0000, // AT MAX
	0x1c16, 0x0c00, 0x0b1c, 0x0d18, 0x0012, // LR BRANCH
	0x0022, 0x0b0d, 0x0d18, 0x160f, 0x0000, // X CANCEL
	0x0f1c, 0x1310, 0x001e, 0x0000, 0x0000, // REFIT
	0x131a, 0x1c0f, 0x0f0d, 0x0000, 0x0000, // PIERCE
	0x1312, 0x001e, 0x211e, 0x0019, 0x0000, // HIT TWO
	0x151d, 0x210f, 0x1c0f, 0x0000, 0x0000, // SKEWER
	0x1312, 0x001e, 0x1316, 0x0f18, 0x0000, // HIT LINE
	0x120d, 0x1d13, 0x160f, 0x0000, 0x0000, // CHISEL
	0x1f0d, 0x001e, 0x121d, 0x160f, 0x0016, // CUT SHELL
	0x1c0c, 0x0b0f, 0x120d, 0x0000, 0x0000, // BREACH
	0x1c0e, 0x171f, 0x1200, 0x1e13, 0x0000, // DRUM HIT
	0x1321, 0x0f0e, 0x1d00, 0x0f12, 0x1616, // WIDE SHELL
	0x160c, 0x1d0b, 0x001e, 0x0305, 0x0000, // BLAST 42
	0x100b, 0x0f1e, 0x1d1c, 0x1912, 0x150d, // AFTERSHOCK
	0x160c, 0x1d0b, 0x001e, 0x0322, 0x0000, // BLAST X2
	0x170f, 0x0f0c, 0x001c, 0x0000, 0x0000, // EMBER
	0x1f0c, 0x181c, 0x1e00, 0x1613, 0x000f, // BURN TILE
	0x1310, 0x0f1c, 0x1e00, 0x0b1c, 0x1613, // FIRE TRAIL
	0x1f0c, 0x181c, 0x1600, 0x1813, 0x000f, // BURN LINE
	0x0f0e, 0x1a0f, 0x0d00, 0x1312, 0x1616, // DEEP CHILL
	0x161d, 0x2119, 0x1700, 0x1c19, 0x000f, // SLOW MORE
	0x1c10, 0x0f0f, 0x0f24, 0x0000, 0x0000, // FREEZE
	0x1e1d, 0x1a19, 0x1000, 0x0f0f, 0x001e, // STOP FEET
	0x1317, 0x1e1d, 0x0000, 0x0000, 0x0000, // MIST
	0x161d, 0x2119, 0x1100, 0x191c, 0x1a1f, // SLOW GROUP
	0x190d, 0x0e16, 0x1000, 0x191c, 0x1e18, // COLD FRONT
	0x190d, 0x0e16, 0x1a00, 0x1e0b, 0x120d, // COLD PATCH
	0x0f1c, 0x0b16, 0x0023, 0x0000, 0x0000, // RELAY
	0x1f14, 0x1a17, 0x1e00, 0x0019, 0x0004, // JUMP TO 3
	0x1910, 0x151c, 0x0000, 0x0000, 0x0000, // FORK
	0x1f14, 0x1a17, 0x1e00, 0x0019, 0x0005, // JUMP TO 4
	0x120d, 0x1c0b, 0x0f11, 0x0000, 0x0000, // CHARGE
	0x0e13, 0x0f16, 0x0c00, 0x1919, 0x1e1d, // IDLE BOOST
	0x1f1d, 0x111c, 0x000f, 0x0000, 0x0000, // SURGE
	0x1e1d, 0x1a19, 0x1200, 0x0b0f, 0x0016, // STOP HEAL
	0x0f1d, 0x1c0b, 0x120d, 0x1316, 0x0f1e, // SEARCHLITE
	0x0f1d, 0x000f, 0x0b10, 0x001c, 0x0000, // SEE FAR
	0x0b17, 0x151c, 0x0000, 0x0000, 0x0000, // MARK
	0x0f15, 0x1a0f, 0x1d00, 0x0f0f, 0x0018, // KEEP SEEN
	0x151d, 0x0023, 0x121d, 0x1e19, 0x0000, // SKY SHOT
	0x130b, 0x001c, 0x160c, 0x1d0b, 0x001e, // AIR BLAST
	0x1c11, 0x1f19, 0x0e18, 0x1813, 0x0011, // GROUNDING
	0x1c0e, 0x171f, 0x1200, 0x1e13, 0x0000, // DRUM HIT
	0x0b0d, 0x0f0e, 0x0d18, 0x000f, 0x0000, // CADENCE
	0x0b10, 0x1e1d, 0x0c00, 0x0b0f, 0x001e, // FAST BEAT
	0x0c0e, 0x0016, 0x131e, 0x0f17, 0x0000, // DBL TIME
	0x1e05, 0x0012, 0x220f, 0x1c1e, 0x000b, // 4TH EXTRA
	0x0b21, 0x0e1c, 0x0000, 0x0000, 0x0000, // WARD
	0x160c, 0x0d19, 0x0015, 0x0b14, 0x0017, // BLOCK JAM
	0x0d0f, 0x1912, 0x0000, 0x0000, 0x0000, // ECHO
	0x160c, 0x0d19, 0x0015, 0x190c, 0x121e, // BLOCK BOTH
	0x0024, 0x1f0c, 0x0023, 0x0000, 0x0000, // Z BUY
	0x0f18, 0x001e, 0x0000, 0x0000, 0x0000, // NET
	0x1319, 0x0016, 0x0000, 0x0000, 0x0000, // OIL
	0x1610, 0x1c0b, 0x000f, 0x191a, 0x001e, // FLARE POT
	0x1317, 0x0f18, 0x0000, 0x0000, 0x0000, // MINE
	0x1912, 0x181c, 0x0000, 0x0000, 0x0000, // HORN
	0x1a1d, 0x1c0b, 0x000f, 0x1f10, 0x0f1d, // SPARE FUSE
	0x0f16, 0x1d18, 0x0000, 0x0000, 0x0000, // LENS
	0x1a1d, 0x131c, 0x1118, 0x0000, 0x0000, // SPRING
	0x190d, 0x1a17, 0x1d0b, 0x001d, 0x0000, // COMPASS
	0x1912, 0x1519, 0x0000, 0x0000, 0x0000, // HOOK
	0x190d, 0x1a1a, 0x1c0f, 0x0000, 0x0000, // COPPER
	0x0b1d, 0x1e16, 0x1e00, 0x1a13, 0x0000, // SALT TIP
	0x1f1a, 0x1d1c, 0x000f, 0x0000, 0x0000, // PURSE
	0x180b, 0x120d, 0x1c19, 0x0000, 0x0000, // ANCHOR
	0x121d, 0x160f, 0x0016, 0x0000, 0x0000, // SHELL
	0x0f17, 0x0b0e, 0x0016, 0x0000, 0x0000, // MEDAL
	0x120d, 0x1c0b, 0x001e, 0x0000, 0x0000, // CHART
	0x0b16, 0x1e18, 0x1c0f, 0x0018, 0x0000, // LANTERN
	0x1f1d, 0x1a1a, 0x2316, 0x0000, 0x0000, // SUPPLY
	0x1310, 0x1e1e, 0x1813, 0x0011, 0x0000, // FITTING
	0x120d, 0x1c0b, 0x0017, 0x0000, 0x0000, // CHARM
	0x0e1f, 0x1e00, 0x1a23, 0x000f, 0x0000, // UD TYPE
	0x0022, 0x0f16, 0x200b, 0x000f, 0x0000, // X LEAVE
	0x0b1e, 0x0f15, 0x0000, 0x0000, 0x0000, // TAKE
	0x0f1c, 0x161a, 0x0d0b, 0x000f, 0x0000, // REPLACE
	0x1918, 0x1e00, 0x2119, 0x1c0f, 0x0000, // NO TOWER
	0x0b1a, 0x150d, 0x1000, 0x161f, 0x0016, // PACK FULL
	0x1819, 0x1100, 0x181f, 0x0000, 0x0000, // ON GUN
	0x1819, 0x0e00, 0x1f1c, 0x0017, 0x0000, // ON DRUM
	0x211d, 0x1a0b, 0x0000, 0x0000, 0x0000, // SWAP
	0x001c, 0x0f18, 0x1e22, 0x0000, 0x0000, // R NEXT
	0x160b, 0x0f1c, 0x0e0b, 0x0023, 0x0000, // ALREADY
	0x001c, 0x0b1a, 0x150d, 0x0000, 0x0000, // R PACK
	0x1a1f, 0x0d00, 0x0b1c, 0x000c, 0x0000, // UP CRAB
	0x0f18, 0x1e22, 0x1e00, 0x1921, 0x0000, // NEXT TWO
	0x0000, 0x0000, 0x0000, 0x0000, 0x0000, // Clear a prompt
	0x0024, 0x0022, 0x1d1f, 0x000f, 0x0000, // Z X USE
	0x0022, 0x0b0d, 0x1a17, 0x130b, 0x1811, // X CAMPAIGN
	0x1a00, 0x0f13, 0x001c, 0x0000, 0x0000, //  PIER
	0x1600, 0x0d19, 0x1d15, 0x0000, 0x0000, //  LOCKS
	0x1d00, 0x0f1e, 0x1d1a, 0x0000, 0x0000, //  STEPS
	0x0b12, 0x0c1c, 0x001c, 0x1c0d, 0x0c0b, // HARBR CRAB
	0x1813, 0x0015, 0x1f1b, 0x0f0f, 0x0018, // INK QUEEN
	0x1e1d, 0x1c19, 0x0017, 0x0f0f, 0x0016, // STORM EEL
	0x160d, 0x210b, 0x0000, 0x0f0c, 0x0e18, // CLAW  BEND
	0x0b0e, 0x151c, 0x1000, 0x0b16, 0x0f1c, // DARK FLARE
	0x0b14, 0x0017, 0x0000, 0x0b21, 0x0e1c, // JAM   WARD
	0x121e, 0x180f, 0x0000, 0x0000, 0x0000, // THEN
	0x180e, 0x0f00, 0x1322, 0x001e, 0x0000, // DN EXIT
}
