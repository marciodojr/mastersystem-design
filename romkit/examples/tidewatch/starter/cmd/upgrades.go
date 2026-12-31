//go:build smsrom

package main

const (
	pierce      = 1
	skewer      = 2
	chiselMod   = 3
	breach      = 4
	wideShell   = 5
	aftershock  = 6
	ember       = 7
	fireTrail   = 8
	deepChill   = 9
	freeze      = 10
	mistMod     = 11
	coldFront   = 12
	relay       = 13
	fork        = 14
	charge      = 15
	surge       = 16
	searchlight = 17
	mark        = 18
	skyShot     = 19
	grounding   = 20
	cadence     = 21
	doubleTime  = 22
	wardMod     = 23
	echo        = 24
)

// A single effect can linger between shots. It belongs to the gun,
// independent of the optional spark drawn above the board.
var linger, origin, beat, idle, silence uint8
var markedTarget [limit]bool

func resetUpgrades() {
	linger = 0
	beat = 0
	idle = 0
	silence = 0
	for i := uint8(0); i < limit; i++ {
		markedTarget[i] = false
	}
}

func pulse() {
	if idle < 70 {
		idle++
	}
	if silence != 0 {
		silence--
	}
	if linger == 0 {
		return
	}
	linger--
	// Only sample a slowing patch every eight ticks. The 28-tick
	// hold outlasts the interval, even on the step leaving the patch.
	if gunMod == aftershock {
		if linger != 0 {
			return
		}
	} else if gunMod == coldFront {
		if linger&7 != 0 {
			return
		}
	} else if linger&15 != 0 {
		return
	}
	for i := uint8(0); i < spawned; i++ {
		if life[i] == 0 {
			continue
		}
		d := distance[i]
		if gunMod == aftershock {
			if near(origin, d, 42) {
				damage(i)
			}
		} else if gunMod == coldFront {
			if near(origin, d, 20) {
				cold[i] = 28
			}
		} else if d&248 == origin&248 || (gunMod == fireTrail && near(origin, d, 24)) {
			damage(i)
		}
	}
}

func near(a, b, r uint8) bool {
	if a > b {
		return a-b <= r
	}
	return b-a <= r
}

func damage(i uint8) {
	hit(i)
	if trial == brood && i == 0 && !split {
		hatch()
	}
}

func jammed() bool {
	if trial != jammers || repaired || gear == ward || beatMod == echo {
		return false
	}
	d := distance[0]
	return d < 202 && (d >= 160 || (d >= 116 && beatMod != wardMod))
}

func firingRange(i, d uint8) bool {
	if gunMod == searchlight || gunMod == mark {
		if markedTarget[i] {
			return true
		}
		if (tower == straight && d >= 4 && d <= 100) || (tower == bend && d >= 108) {
			if gunMod == mark {
				markedTarget[i] = true
			}
			return true
		}
		return false
	}
	return inRange(d)
}

func reload() {
	cooldown = delay[weapon] - speedup
	if support != noTower {
		cooldown = cooldown - 16
		if beatMod == cadence || beatMod == doubleTime {
			cooldown = cooldown - 6
			beat++
			if beatMod == doubleTime && beat == 4 {
				beat = 0
				cooldown = 1
			}
		}
	}
}

// The supporting Drum contributes one extra hit on exposed armor or a
// grounded Ray. A charged Coil stores one hit after 70 idle ticks.
func specialize(i uint8) {
	d := distance[i]
	damage(i)
	if gunMod == aftershock || gunMod == ember || gunMod == fireTrail || gunMod == coldFront {
		origin = d
		linger = 36
		if gunMod == aftershock {
			linger = 18
		}
	}
	if gunMod == charge || gunMod == surge {
		if idle == 70 {
			if life[i] != 0 {
				damage(i)
			}
			if gunMod == surge {
				silence = 120
			}
		}
		idle = 0
	}
	if support != noTower && life[i] != 0 && ((gunMod == breach && trial == shellbacks) || (gunMod == grounding && trial == rays)) {
		damage(i)
	}
	if weapon == frost {
		cold[i] = 28
		if gunMod == deepChill || gunMod == freeze {
			cold[i] = 48
		}
	}
	if gunMod == chiselMod || gunMod == breach || gunMod == ember || gunMod == fireTrail || gunMod == deepChill || gunMod == freeze || gunMod == searchlight || gunMod == mark {
		return
	}
	var jumps uint8
	if weapon == coil {
		jumps = 1
		if gunMod == relay {
			jumps = 2
		} else if gunMod == fork {
			jumps = 3
		}
	}
	for j := uint8(0); j < spawned; j++ {
		if i == j || life[j] == 0 {
			continue
		}
		other := distance[j]
		if weapon == mortar {
			if near(d, other, 42) {
				damage(j)
			}
		} else if weapon == frost {
			if near(d, other, 24) {
				cold[j] = 28
			}
		} else if weapon == flare {
			if trial == rays && near(d, other, 24) {
				damage(j)
			}
		} else if inRange(other) {
			damage(j)
			if gunMod == pierce {
				return
			}
			if weapon == coil {
				jumps--
				if jumps == 0 {
					return
				}
			}
		}
	}
}

func canMove(i uint8) bool {
	if cold[i] == 0 {
		return true
	}
	if gunMod == freeze {
		return false
	}
	if gunMod == deepChill {
		return clock&6 == 0
	}
	return clock&2 == 0
}
