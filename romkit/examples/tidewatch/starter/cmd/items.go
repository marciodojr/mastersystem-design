//go:build smsrom

package main

import "github.com/marciodojr/mastersystem-design/romkit/sms"

// Both fittings feed the one firing tower. The shop prevents duplicates.
// Compute the firing bonuses once while planning, outside the hot loop.
var farther, strongest, pull, jump, braced, anchored, interest bool
var armed, repaired bool
var reveal, speedup, clearSlot uint8

func fitted(part uint8) bool { return gunKit == part || drumKit == part }

func readyPack() {
	farther = fitted(lens)
	strongest = fitted(compass)
	pull = fitted(hook)
	jump = fitted(wire)
	if fitted(salt) {
		gear = saltTip
	}
	speedup = 0
	if fitted(spring) {
		speedup = 6
	}
	if charm == lantern && tower == bend {
		speedup = speedup + 5
	}
	braced = charm == shell
	anchored = charm == anchor
	interest = charm == purse && coins >= 3
	armed = false
	repaired = false
	reveal = 0
	clearSlot = 0
}

func supplyKey(k uint8) {
	slot := uint8(0)
	if k == back {
		slot = 1
	}
	id := supplies[slot]
	if id == 0 {
		return
	}
	if id == castNet {
		if net != 0 {
			return
		}
		net = 144
		sms.StartEffect(Cast)
	} else if id == oil {
		if health >= 2 {
			return
		}
		health++
	} else if id == flarePot {
		if trial != inklings || reveal != 0 {
			return
		}
		reveal = 180
	} else if id == mine {
		if armed {
			return
		}
		armed = true
	} else if id == horn {
		if linked {
			linked = false
		} else if trial == menders && life[1] != 0 && life[0] != 0 && silence == 0 && gear != saltTip {
			silence = 144
		} else {
			return
		}
	} else if id == fuse {
		if !jammed() {
			return
		}
		repaired = true
	}
	supplies[slot] = 0
	clearSlot = 2
	if slot == 1 {
		clearSlot = 5
	}
}

func tripMine() {
	for i := uint8(0); i < spawned; i++ {
		if life[i] != 0 && distance[i] >= 100 {
			armed = false
			// Split the pod only once. The second point cannot hit
			// a newly born hatchling in the parent's slot.
			if life[i] > 1 {
				life[i]--
			}
			damage(i)
			return
		}
	}
}

func leakCost(i uint8) {
	if anchored {
		anchored = false
		return
	}
	if health != 0 {
		health--
		if refit && (storm || admiral) && i == 0 && !braced && health != 0 {
			health--
		}
	}
	if trial == leeches && coins != 0 {
		coins--
	}
}

// Pull only once. Clamp near the entrance so a long-range shot cannot
// send a walker to the opposite end of the path by unsigned wraparound.
func tug(i uint8) {
	pull = false
	if distance[i] >= 8 {
		distance[i] = distance[i] - 8
	} else {
		distance[i] = 0
	}
}

func chain(i uint8) {
	for j := uint8(0); j < spawned; j++ {
		if j != i && life[j] != 0 && near(distance[i], distance[j], 24) {
			damage(j)
			return
		}
	}
}
