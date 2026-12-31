//go:build smsrom

package main

const (
	straight = 0
	bend     = 1
	send     = 2
	noTower  = 3
	price    = 6
	reload   = 40
	spacing  = 20 // pixels, including room for the two-part crab
	limit    = 5
	turn     = 184
	finish   = turn + 48
)

var coins, health, tower, focus uint8
var storm, quiet, buying, fighting, finished bool
var distance, life [limit]uint8
var count, spawned, remaining, cooldown, clock, flash uint8
var sparkX, sparkY uint8
var chilled bool

func retry() {
	coins = price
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
	for i := uint8(0); i < limit; i++ {
		distance[i] = 0
		life[i] = 0
	}
}

func spawn() {
	life[spawned] = 2
	if storm && spawned == 0 {
		life[0] = 3
	}
	spawned++
}

func start() {
	count = 4
	if storm {
		count = limit
	}
	remaining = count
	spawn()
	fighting = true
}

func walk() {
	// The storm slows the whole column together. No escort can catch the
	// crab, even if the leader is killed on a slow step.
	clock++
	if storm && spawned == limit {
		chilled = distance[limit-1] >= 10 && distance[limit-1] < 70
	}
	if clock&1 != 0 || (chilled && clock&2 != 0) {
		return
	}
	for i := uint8(0); i < spawned; i++ {
		if distance[i] < finish {
			distance[i]++
		}
		if distance[i] == finish && life[i] != 0 {
			life[i] = 0
			health--
			remaining--
			if health == 0 {
				return
			}
		}
	}
	if spawned < count && distance[spawned-1] == spacing {
		spawn()
	}
}

func inRange(d uint8) bool {
	// A 32-pixel square radius around each tower, measured center to center.
	// The far pad covers the turn and the vertical run to the door.
	if tower == straight {
		return d >= 16 && d <= 80
	}
	return d >= 124
}

func fire() {
	if tower == noTower {
		return
	}
	if cooldown != 0 {
		cooldown--
	}
	if cooldown != 0 {
		return
	}
	// The leader is always the oldest surviving enemy in range.
	for i := uint8(0); i < spawned; i++ {
		d := distance[i]
		if life[i] == 0 || !inRange(d) {
			continue
		}
		cooldown = reload
		life[i]--
		if life[i] == 0 {
			coins++
			remaining--
		}
		flash = 14
		sparkX = 24 + d
		sparkY = 112
		if storm && i == 0 {
			sparkX = sparkX + 8
		}
		if d > turn {
			sparkX = 208
			if storm && i == 0 {
				sparkX = 216
			}
			sparkY = 112 - (d - turn)
		}
		return
	}
}

func step() {
	if flash != 0 {
		flash--
	}
	walk()
	if health != 0 {
		fire()
	}
	if health == 0 || remaining == 0 {
		fighting = false
		finished = true
	}
}
