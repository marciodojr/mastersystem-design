//go:build smsrom

package main

import "github.com/marciodojr/mastersystem-design/romkit/sms"

// Cache the two poses of each loop at landing. The SMS actor library
// stores eight-byte definitions followed by a directory of word offsets.
var helmets, boots, aliens [2]uint8
var directory uint16

func graphic(id uint8) uint16 {
	offset := uint16(id - 1)
	offset = directory + offset + offset
	high := uint16(sms.ActorByte(Crew, offset+1))
	for bit := uint8(0); bit < 8; bit++ {
		high = high + high
	}
	return high + uint16(sms.ActorByte(Crew, offset))
}

func loadCrew() {
	count := uint16(sms.ActorByte(Crew, 0))
	count = count + count
	count = count + count
	directory = 3 + count + count

	for entry := uint16(0); entry < sms.EntityCount(Landings); entry++ {
		cell := sms.EntityPosition(Landings, entry)
		id := uint16(sms.EntityDefinition(Landings, entry) - 1)
		id = id + id
		id = id + id
		record := 3 + id + id
		art := graphic(sms.ActorByte(Crew, record))
		if sms.EntityType(Landings, entry) == spawn {
			hatch = cell
			// Walk has two frames. Each pose lists the helmet first.
			for i := uint8(0); i < 2; i++ {
				pose := graphic(sms.ActorByte(Crew, art+5))
				helmets[i] = sms.ActorByte(Crew, pose+3)
				boots[i] = sms.ActorByte(Crew, pose+6)
				art = art + 3
			}
		} else if sms.ActorByte(Crew, record+1) == ration {
			foodCell = cell
			foodTile = sms.ActorByte(Crew, art+3)
		} else if sms.ActorByte(Crew, record+1) == oxygen {
			airCell = cell
			airTile = sms.ActorByte(Crew, art+3)
		}
	}
	// Patrol is the second animation, after the static sprites.
	animation := graphic(sms.ActorByte(Crew, 2) + 2)
	for i := uint8(0); i < 2; i++ {
		pose := graphic(sms.ActorByte(Crew, animation+5))
		aliens[i] = sms.ActorByte(Crew, pose+3)
		animation = animation + 3
	}
}

func drawActors() {
	var stride uint8
	if steps != 0 && (x^y)&8 != 0 {
		stride = 1
	}
	sms.SetSprite(0, x, y-8, helmets[stride])
	sms.SetSprite(1, x, y, boots[stride])
	var phase uint8
	if alienY&8 != 0 {
		phase = 1
	}
	sms.SetSprite(2, patrolX, alienY, aliens[phase])
}
