//go:build smsrom && !probe

package main

import "github.com/marciodojr/mastersystem-design/romkit/sms"

// The first four hardware sprites form the astronaut.
const (
	alienSlot  = 4
	foodSlot   = 5
	airSlot    = 6
	secondSlot = 7
)

var helmetL, helmetR, suitL, suitR [4]uint8
var aliens [2]uint8
var directory uint16

// Eight-byte definitions precede the directory of word offsets.
func graphic(id uint8) uint16 {
	offset := uint16(id - 1)
	offset = directory + offset + offset
	high := uint16(sms.ActorByte(Crew, offset+1))
	for bit := uint8(0); bit < 8; bit++ {
		high = high + high
	}
	return high + uint16(sms.ActorByte(Crew, offset))
}

// Each walk has two frames. Read the four parts of each pose in row
// order so the tiles need not be consecutive in the project.
func loadWalk(animation uint16, first uint8) {
	for i := uint8(0); i < 2; i++ {
		pose := graphic(sms.ActorByte(Crew, animation+5))
		frame := first + i
		helmetL[frame] = sms.ActorByte(Crew, pose+3)
		helmetR[frame] = sms.ActorByte(Crew, pose+6)
		suitL[frame] = sms.ActorByte(Crew, pose+9)
		suitR[frame] = sms.ActorByte(Crew, pose+12)
		animation = animation + 3
	}
}

// A placement holds a cell and a one-based index into the shared table.
// A player has no reward. Each supply has one unit of its own effect.
func place(cell uint16, definition uint8) {
	id := uint16(definition - 1)
	id = id + id
	id = id + id
	record := 3 + id + id
	art := graphic(sms.ActorByte(Crew, record))
	if sms.ActorByte(Crew, record+1) == 0 {
		hatch = cell
		loadWalk(art, 0)
	} else if sms.ActorByte(Crew, record+1) == ration {
		foodCell = cell
		foodTile = sms.ActorByte(Crew, art+3)
	} else if sms.ActorByte(Crew, record+1) == oxygen {
		airCell = cell
		airTile = sms.ActorByte(Crew, art+3)
	}
}

func loadCrew() {
	count := uint16(sms.ActorByte(Crew, 0))
	count = count + count
	count = count + count
	directory = 3 + count + count

	for entry := uint16(0); entry < 3; entry++ {
		if planet == cinder {
			place(sms.EntityPosition(Room1Entities, entry), sms.EntityDefinition(Room1Entities, entry))
		} else if planet == shoal {
			place(sms.EntityPosition(Room2Entities, entry), sms.EntityDefinition(Room2Entities, entry))
		} else {
			place(sms.EntityPosition(Room3Entities, entry), sms.EntityDefinition(Room3Entities, entry))
		}
	}
	// After the static sprites come Walk, Patrol and Walk left.
	sprites := sms.ActorByte(Crew, 2)
	loadWalk(graphic(sprites+3), 2)
	animation := graphic(sprites + 2)
	for i := uint8(0); i < 2; i++ {
		pose := graphic(sms.ActorByte(Crew, animation+5))
		aliens[i] = sms.ActorByte(Crew, pose+3)
		animation = animation + 3
	}
}

func drawActors() {
	frame := stride
	if facingLeft {
		frame = frame + 2
	}
	// Center the suit on the same eight-pixel cell used for contact.
	sms.SetSprite(0, x-4, y-8, helmetL[frame])
	sms.SetSprite(1, x+4, y-8, helmetR[frame])
	sms.SetSprite(2, x-4, y, suitL[frame])
	sms.SetSprite(3, x+4, y, suitR[frame])

	var phase uint8
	if patrolTick&16 != 0 {
		phase = 1
	}
	sms.SetSprite(alienSlot, ax, ay, aliens[phase])
	if planet != cinder {
		sms.SetSprite(secondSlot, bx, by, aliens[phase])
	}
}
