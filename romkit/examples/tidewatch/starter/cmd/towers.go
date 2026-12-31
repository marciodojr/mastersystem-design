//go:build smsrom

package main

const (
	boltGun = 0
	mortar  = 1
	frost   = 2
	coil    = 3
	flare   = 4
	drum    = 5
)

// Six coins can buy one gun, or a light gun and its supporting Drum.
var cost = [6]uint8{6, 6, 4, 5, 4, 2}
var delay = [6]uint8{40, 56, 54, 50, 48, 0}
var weapon, support, offer, lastPad uint8
var selling, mist bool
var cold [limit]uint8

func occupied() bool { return focus == support || focus == tower }

func openShop() {
	buying = true
	selling = occupied()
	offer = boltGun
	if focus == support {
		offer = drum
	} else if focus == tower {
		offer = weapon
	}
}

func refund() {
	if focus == tower {
		coins = coins + refundValue(weapon)
		gunKit = 0
		oldGun = false
		gunMod = 0
		tower = noTower
	} else if focus == support {
		coins = coins + refundValue(drum)
		drumKit = 0
		oldDrum = false
		beatMod = 0
		support = noTower
	}
}

func available() bool {
	if coins < cost[offer] {
		return false
	}
	if offer == drum {
		return support == noTower
	}
	return tower == noTower
}

func shop(k uint8) {
	if k == back {
		buying = false
		return
	}
	if selling {
		if k == accept {
			refund()
			buying = false
		}
		return
	}
	if k == left {
		if offer == boltGun {
			offer = drum
		} else {
			offer--
		}
	} else if k == right {
		if offer == drum {
			offer = boltGun
		} else {
			offer++
		}
	} else if k == accept && available() {
		coins = coins - cost[offer]
		if offer == drum {
			support = focus
		} else {
			tower = focus
			weapon = offer
		}
		buying = false
		lastPad = focus
		focus = send
	}
}

func hit(i uint8) {
	life[i]--
	if life[i] == 0 {
		coins++
		remaining--
	}
}

func shoot(i uint8) {
	reload()
	// The Harbor Crab blocks a head-on shot after lifting its claw.
	if storm && admiral && i == 0 && tower == straight && distance[i] >= 48 && gunMod != chiselMod && gunMod != breach {
		return
	}
	if trial == shellbacks && gear != chisel && gunMod != chiselMod && gunMod != breach {
		return
	}
	if linked {
		if weapon != frost {
			return
		}
		linked = false
	}
	if gunMod != 0 {
		specialize(i)
		return
	}
	hit(i)
	if trial == brood && i == 0 && !split {
		hatch()
		return
	}
	if weapon == coil && trial == brood && i == 0 && life[limit-1] != 0 {
		// The sibling beside this hatchling is closer than any escort.
		hit(limit - 1)
		return
	}
	if weapon == frost {
		cold[i] = 28
	}
	if weapon == coil || weapon == mortar {
		for j := i + 1; j < spawned; j++ {
			if life[j] == 0 {
				continue
			}
			if weapon == coil {
				if inRange(distance[j]) {
					hit(j)
				}
				break
			}
			if distance[i]-distance[j] <= 22 {
				hit(j)
			}
		}
	}
}

// Keep a slowed leader and its followers at least two cells apart. Spawn
// spacing is based on distance, so even a slowed first enemy leaves room.
func moveColumn() {
	var ahead uint8
	for i := uint8(0); i < spawned; i++ {
		if life[i] == 0 {
			continue
		}
		d := distance[i]
		if canMove(i) && (ahead == 0 || d+16 < ahead) {
			d++
			distance[i] = d
		}
		if d == finish || (mist && i == 0 && d == shortcut+48) {
			life[i] = 0
			leakCost(i)
			remaining--
			if health == 0 {
				return
			}
		} else {
			ahead = d
		}
	}
}
