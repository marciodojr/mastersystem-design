//go:build smsrom

package main

import "github.com/marciodojr/mastersystem-design/romkit/sms"

const (
	straight = 0
	bend     = 1
	send     = 2
	noTower  = 3
	budget   = 6
	spacing  = 20 // pixels, including room for the two-part crab
	limit    = 5
)

var coins, health, tower, focus uint8
var storm, quiet, buying, fighting, finished bool
var distance, life [limit]uint8
var count, spawned, remaining, cooldown, clock, flash uint8
var sparkX, sparkY uint8
var chilled bool

// Sockets travel with the gun and Drum, regardless of their pad.
var supplies [2]uint8
var gunKit, drumKit, charm uint8

// The voyage advances only after an explicit confirmation. Stage zero is practice.
var stage, coast, round, reserve uint8
var admiral, lower, rescued bool

func retry() {
	coins = budget
	support = noTower
	weapon = boltGun
	lastPad = straight
	health = 2
	tower = noTower
	focus = straight
	buying = false
	finished = false
	fighting = false
	clock = 0
	cooldown = 0
	flash = 0
	spawned = 0
	remaining = 0
	chilled = false
	split = false
	linked = false
	spent = false
	net = 0
	gear = noGear
	stride = 0
	ticks = 0
	gunMod = 0
	beatMod = 0
	improving = false
	resetUpgrades()
	if refit {
		coins = refitBudget
		focus = bend
	} else if trial != 0 {
		equip()
	}

	resetPack()
	for i := uint8(0); i < limit; i++ {
		distance[i] = 0
		life[i] = 0
		cold[i] = 0
	}
}

func spawn() {
	life[spawned] = 2
	if trial > runners {
		birth(spawned)
	}
	if admiral && spawned == 0 {
		life[0] = 5
	} else if storm && spawned == 0 {
		life[0] = 3
	}
	spawned++
}

func start() {
	readyPack()
	count = 4
	if storm {
		count = limit
	} else if mist {
		count = 2
	}
	if trial != 0 {
		count = groups[trial]
	}
	if stage == 20 {
		count = 3
	}
	if stage == 30 {
		count = 1
	}
	remaining = count
	spawn()
	fighting = true
}

func walk() {
	// The storm slows the whole column together. No escort can catch the
	// crab, even if the leader is killed on a slow step.
	clock++
	animate()
	if refit {
		pulse()
		if reveal != 0 {
			reveal--
		}
		if armed {
			tripMine()
		}
		if net != 0 {
			net--
			return
		}
	}
	if weapon == frost {
		for i := uint8(0); i < spawned; i++ {
			if cold[i] != 0 {
				cold[i]--
			}
		}
	}
	if trial > runners {
		march()
		return
	}
	if storm && spawned == limit {
		chilled = distance[limit-1] >= 10 && distance[limit-1] < 70
	}
	if clock&1 != 0 || (chilled && clock&2 != 0) {
		return
	}
	moveColumn()
	gap := uint8(spacing)
	if stage == 1 {
		gap = openingGap
	}
	// The previous spawn may be dead. Release the next walker as soon
	// as it has gone or cleared the entry.
	if spawned < count && (life[spawned-1] == 0 || distance[spawned-1] >= gap) {
		spawn()
	}
}

// The Ray leaves the planks for a diagonal flight to the beacon.
const shortcut = 136

func enemyX(i, d uint8) uint8 {
	if ((mist && i == 0) || trial == rays) && d >= shortcut {
		return 16 + d
	}
	return pathX[d]
}

func enemyY(i, d uint8) uint8 {
	if ((mist && i == 0) || trial == rays) && d >= shortcut {
		return 112 - (d - shortcut)
	}
	if coast >= 2 {
		return laneY(i, d)
	}
	return pathY[d]
}

func inRange(d uint8) bool {
	// A 32-pixel square radius around each tower, measured center to center.
	// The far pad covers the turn and the vertical run to the door.
	if farther {
		if tower == straight {
			return pathX[d] >= 20 && pathX[d] <= 116
		}
		return pathX[d] >= 124
	}
	if tower == straight {
		return pathX[d] >= 36 && pathX[d] <= 100
	}
	return pathX[d] >= 140
}

func fire() {
	if tower == noTower || ((mist || trial == rays || (trial == inklings && reveal == 0)) && weapon != flare) {
		return
	}
	if cooldown != 0 {
		cooldown--
	}
	if cooldown != 0 {
		return
	}
	if trial > runners || strongest {
		aim()
		return
	}
	// The leader is always the oldest surviving enemy in range.
	for i := uint8(0); i < spawned; i++ {
		d := distance[i]
		if life[i] == 0 || !firingRange(i, d) {
			continue
		}
		strike(i)
		return
	}
}

func strike(i uint8) {
	d := distance[i]
	shoot(i)
	if pull {
		tug(i)
	}
	if jump && trial != shellbacks && !linked {
		chain(i)
	}
	flash = 14
	sparkX = enemyX(i, d) + 8
	sparkY = enemyY(i, d)
	if storm && i == 0 {
		sparkX = sparkX + 8
	}
}

func step() {
	if flash != 0 {
		flash--
	}
	before := health
	walk()
	if health != 0 {
		fire()
	}
	// A cast owns the effect player while the Net holds the column.
	// A lost heart or the last kill takes priority over a simultaneous shot.
	if net == 0 {
		if health < before {
			sms.StartEffect(HeartLost)
		} else if remaining == 0 && reserve == 0 {
			sms.StartEffect(WaveClear)
		} else if flash == 14 {
			sms.StartEffect(TowerShot)
		}
	}
	if health != 0 && remaining == 0 && reserve != 0 {
		reinforcement()
		return
	}
	if health == 0 || remaining == 0 {
		if health != 0 && interest {
			coins++
		}
		fighting = false
		finished = true
	}
}
