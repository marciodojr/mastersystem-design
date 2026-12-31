//go:build smsrom

package main

import "github.com/marciodojr/mastersystem-design/romkit/sms"

// Trial zero is the normal shop. Each other entry loans the player a
// defense. Switching the loan off gives the same opponents a plain Bolt.
const (
	runners    = 1
	barnacles  = 2
	shellbacks = 3
	brood      = 4
	rays       = 5
	inklings   = 6
	menders    = 7
	couriers   = 8
	jammers    = 9
	burrowers  = 10
	leeches    = 11
	conductors = 12
)

// The loan includes a fitting, upgrade or supply on four of the cards.
const (
	noGear    = 0
	chisel    = 1
	saltTip   = 2
	ward      = 3
	netSupply = 4
)

// Tile offsets in the Pier signs table, ten tiles per line.
const (
	bendBoltSign = 400
	playSign     = 490
	leftBoltSign = 500
	scoutSign    = 510
	switchSign   = 520
	leaveSign    = 530
	walkError    = 540
)

var trial, gear uint8
var extras = [13]uint8{0, 0, 0, chisel, 0, 0, 0, saltTip, 0, ward, 0, netSupply, 0}
var equipped bool
var loans = [13]uint8{0, boltGun, mortar, boltGun, coil, flare, flare, boltGun, frost, boltGun, boltGun, frost, frost}
var roster = [13]uint8{0, 40, 63, 64, 65, 58, 60, 67, 68, 69, 70, 71, 72}
var groups = [13]uint8{0, 4, 5, 2, 4, 2, 2, 2, 1, 2, 2, 2, 2}
var briefing = [13]uint16{0, 280, 290, 300, 310, 320, 330, 340, 350, 360, 370, 380, 390}
var counter = [13]uint16{0, 400, 410, 420, 430, 440, 440, 450, 550, 470, 400, 480, 460}

func equip() {
	coins = 3
	tower = straight
	weapon = boltGun
	support = noTower
	gear = noGear
	if equipped {
		weapon = loans[trial]
		gear = extras[trial]
		tower = bend
		if trial == jammers || trial == couriers {
			support = straight
		}
	} else if trial != runners && trial != burrowers {
		tower = bend
	}
}

func browse(k uint8) {
	if k == effects {
		refit = true
		retry()
		return
	}
	if k == accept {
		start()
		return
	}
	if k == left {
		if trial == runners {
			trial = conductors
		} else {
			trial--
		}
	} else if k == right {
		if trial == conductors {
			trial = runners
		} else {
			trial++
		}
	} else if k == back {
		equipped = !equipped
	} else if k == wave {
		trial = 0
		retry()
		for col := uint8(1); col < 31; col++ {
			if col&3 == 1 {
				sms.WaitVBlank()
			}
			sms.RestoreMapTile(22, col, Pier)
		}
		return
	}
	equip()
}

func preview() {
	clearCost()
	sms.WaitVBlank()
	drawPad(straight, 8)
	drawPad(bend, 21)
	label(1, 18, briefing[trial])
	prompt(playSign)
	if equipped {
		label(20, 20, counter[trial])
	} else if tower == straight {
		label(20, 20, leftBoltSign)
	} else {
		label(20, 20, bendBoltSign)
	}
	label(22, 1, scoutSign)
	label(22, 11, switchSign)
	label(22, 21, leaveSign)
	sms.WaitVBlank()
	sms.SetSprite(0, 3, 112, pointer+1)
	for i := uint8(1); i <= 5; i++ {
		if i == 4 {
			sms.WaitVBlank()
		}
		d := markers[i]
		mark := uint8(49)
		if trial == rays && i == 5 {
			d = 180
		}
		if trial == burrowers && i == 4 {
			mark = pointer
		}
		sms.SetSprite(i, enemyX(0, d), enemyY(0, d), mark)
	}
	sms.WaitVBlank()
	icon := roster[trial]
	if trial == runners {
		icon = steps[0]
	}
	sms.SetSprite(6, 16, 112, icon)
	sms.SetSprite(7, 229, 8, icon)
	sms.SetSpriteCount(8)
}

var markers = [6]uint8{0, 40, 80, 120, 144, 208}
