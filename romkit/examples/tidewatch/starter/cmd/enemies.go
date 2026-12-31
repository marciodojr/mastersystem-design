//go:build smsrom

package main

// All drills use the same five slots, road, weapon delays and rewards.
// Reserve the last slot for a split before sending the Broodpod's escort.
var split, linked, spent bool
var net uint8

func birth(i uint8) {
	if i == 0 && trial == conductors {
		linked = true
	}
	if trial == brood {
		life[i] = 1
	} else if trial == couriers || trial == leeches {
		life[i] = 4
	} else if trial == menders && i == 0 {
		life[i] = 3
	} else if trial == shellbacks {
		life[i] = 3 // armor, then two hits
	}
}

func march() {
	if trial == menders && gear != saltTip && silence == 0 && spawned == 2 && life[1] != 0 && life[0] != 0 && life[0] < 3 && clock&31 == 0 {
		life[0]++
	}
	if gear == netSupply && !spent && distance[0] == 144 {
		net = 144
		spent = true
	}
	if net != 0 {
		net--
		return
	}
	if clock&1 != 0 {
		return
	}
	for i := uint8(0); i < spawned; i++ {
		if life[i] == 0 {
			continue
		}
		d := distance[i]
		if canMove(i) {
			d++
			if trial == couriers && remaining == 1 {
				d++
			}
		}
		distance[i] = d
		if d >= finish || (trial == rays && d >= shortcut+48) {
			// Resolve every arrival this tick, even on the last heart.
			life[i] = 0
			remaining--
			leakCost(i)
		}
	}
	gap := uint8(spacing)
	if trial == barnacles {
		gap = 12
	}
	if spawned < count && (life[spawned-1] == 0 || distance[spawned-1] >= gap) {
		spawn()
	}
}

// Select by progress first. The earlier slot wins a tie between hatchlings.
func aim() {
	if jammed() {
		return
	}
	best := uint8(limit)
	var far uint8
	var toughest uint8
	for i := uint8(0); i < spawned; i++ {
		d := distance[i]
		// Reject weaker candidates before looking up their path and range.
		hp := life[i]
		if hp == 0 {
			continue
		}
		if strongest {
			if hp < toughest || (hp == toughest && d <= far) {
				continue
			}
		} else if d <= far {
			continue
		}
		if (trial == burrowers && d < 144) || !firingRange(i, d) {
			continue
		}
		toughest = hp
		best = i
		far = d
	}
	if best != limit {
		strike(best)
	}
}

func hatch() {
	// The parent has already paid its reward. Its two children share
	// the same starting distance but have independent lives and payouts.
	split = true
	life[0] = 3
	life[limit-1] = 3
	distance[limit-1] = distance[0]
	spawned = limit
	remaining = remaining + 2
}

func enemyPose(i, d uint8) {
	pose[i] = roster[trial]
	if trial == brood && (split || i != 0) {
		pose[i] = 66
		if i == limit-1 {
			py[i] = py[i] - 8
		}
	} else if trial == inklings && reveal == 0 && (weapon != flare || !firingRange(i, d)) {
		pose[i] = 59
	} else if trial == menders {
		if i == 0 {
			pose[i] = 63
		} else if gear != saltTip && silence == 0 && life[0] != 0 && clock&31 < 8 {
			pose[i] = 76
		}
	} else if trial == jammers && d >= 90 && d < 116 {
		pose[i] = 73
	} else if trial == burrowers && d < 144 {
		pose[i] = 59
	} else if trial == shellbacks && life[i] < 3 {
		pose[i] = 66
	} else if net != 0 && clock&8 != 0 {
		pose[i] = 74
	} else if linked && clock&16 != 0 {
		pose[i] = 75
	}
}
