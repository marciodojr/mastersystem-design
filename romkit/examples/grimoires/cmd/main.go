//go:build smsrom

package main

import "github.com/marciodojr/mastersystem-design/romkit/sms"

const (
	columns = 32
	rows    = 24
	solid   = 1
	spawn   = 1

	south = 0
	north = 1
	west  = 2
	east  = 3
)

// The first twelve library sprites are grouped by direction, each with
// a standing pose and two strides. Cache their tile references at boot.
var heads [12]uint8
var bodies [12]uint8

func loadTraveler() bool {
	if sms.ActorByte(Actors, 2) < 12 {
		return false
	}
	// Three header bytes precede the eight-byte entity records.
	directory := uint16(3)
	for count := sms.ActorByte(Actors, 0); count > 0; count-- {
		directory = directory + 8
	}
	for i := uint8(0); i < 12; i++ {
		offset := uint16(sms.ActorByte(Actors, directory+1))
		for bit := uint8(0); bit < 8; bit++ {
			offset = offset + offset
		}
		offset = offset + uint16(sms.ActorByte(Actors, directory))
		if sms.ActorByte(Actors, offset) != 2 {
			return false
		}
		heads[i] = sms.ActorByte(Actors, offset+3)
		bodies[i] = sms.ActorByte(Actors, offset+6)
		directory = directory + 2
	}
	return true
}

func pixels(cell uint8) uint8 {
	cell = cell + cell
	cell = cell + cell
	return cell + cell
}

func walk(position uint16) {
	x := pixels(uint8(position) & (columns - 1))
	var row uint8
	for offset := position; offset >= columns; offset = offset - columns {
		row++
	}
	y := pixels(row)
	var facing uint8
	var remaining uint8
	var pose uint8
	var leftFoot bool
	for {
		frame := facing + facing + facing + pose
		sms.WaitVBlank()
		if y >= 8 {
			sms.SetSprite(0, x, y-8, heads[frame])
		} else {
			sms.HideSprite(0)
		}
		sms.SetSprite(1, x, y, bodies[frame])
		sms.SetSpriteCount(2)

		// Commit a whole step before accepting another direction. The lower
		// sprite occupies the collision cell. The head can overlap scenery.
		if remaining == 0 {
			pose = 0
			next := position
			if sms.UpPressed() {
				facing = north
				if position >= columns {
					next = position - columns
				}
			} else if sms.DownPressed() {
				facing = south
				if position < (rows-1)*columns {
					next = position + columns
				}
			} else if sms.LeftPressed() {
				facing = west
				if x > 0 {
					next--
				}
			} else if sms.RightPressed() {
				facing = east
				if x < (columns-1)*8 {
					next++
				}
			}
			if next != position && sms.EnvironmentFlags(Terrain, next)&solid == 0 {
				position = next
				remaining = 8
				leftFoot = !leftFoot
			}
		}
		if remaining > 0 {
			if facing == north {
				y--
			} else if facing == south {
				y++
			} else if facing == west {
				x--
			} else {
				x++
			}
			remaining--
			if remaining == 6 {
				pose = 1
				if leftFoot {
					pose = 2
				}
			} else if remaining == 1 {
				pose = 0
			}
		}
	}
}

func main() {
	sms.FillScreen(0)
	sms.WaitVBlank()
	sms.UploadPalette(VillageColors)
	sms.UploadSpritePalette(TravelerColors)
	count := sms.TileCount(VillageTiles)
	for pattern := uint16(0); pattern < count; pattern++ {
		sms.UploadTile(pattern, VillageTiles, pattern)
	}
	sms.UploadTilemap(Village)
	if !loadTraveler() {
		return
	}
	for entry := uint16(0); entry < sms.EntityCount(Objects); entry++ {
		if sms.EntityType(Objects, entry) == spawn {
			walk(sms.EntityPosition(Objects, entry))
		}
	}
}
