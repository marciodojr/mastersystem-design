//go:build smsrom

package main

import "github.com/marciodojr/mastersystem-design/romkit/sms"

const (
	roomRows        = 24
	roomColumns     = 32
	solidFlag       = 1
	spawnEntity     = 1
	pickupEntity    = 2
	scoreEffect     = 1
	coinEffect      = 2
	counterSprite   = 4
	clearTextSprite = 6
	moveInterval    = 6
	spriteLimit     = 64
)

var pickupAt [roomRows * roomColumns]uint16
var cellHitboxes bool
var slots [769]uint8
var playerDefinition uint16
var score uint16
var coins uint16
var remaining uint16

// Only actors that received hardware slots need a playback cursor.
// Each actor is indexed by its first slot, including the player at zero.
var animated [spriteLimit]uint8
var animatedCount uint8
var actorRow, actorColumn, frameIndex [spriteLimit]uint8
var sequence, ticksLeft [spriteLimit]uint16
var playerPose uint16
var playerSlots uint8

func cellIndex(row, column uint8) uint16 {
	index := uint16(row)
	for bit := uint8(0); bit < 5; bit++ {
		index = index + index
	}
	return index + uint16(column)
}

func cellRow(index uint16) uint8 {
	var row uint8
	for index >= roomColumns {
		row++
		index = index - roomColumns
	}
	return row
}

func tilePixel(cell uint8) uint8 {
	cell = cell + cell
	cell = cell + cell
	return cell + cell
}

func assetWord(offset uint16) uint16 {
	high := uint16(sms.ActorByte(ActorLibrary, offset+1))
	for bit := uint8(0); bit < 8; bit++ {
		high = high + high
	}
	return high + uint16(sms.ActorByte(ActorLibrary, offset))
}

func definition(entry uint16) uint16 {
	index := uint16(sms.EntityDefinition(Objects, entry)) - 1
	index = index + index
	index = index + index
	return 3 + index + index
}

func spriteOffset(id uint8) uint16 {
	count := uint16(sms.ActorByte(ActorLibrary, 0))
	count = count + count
	count = count + count
	index := uint16(id - 1)
	return assetWord(3 + count + count + index + index)
}

func partCount(definition uint16) uint8 {
	graphic := sms.ActorByte(ActorLibrary, definition)
	if graphic == 0 {
		return 0
	}
	offset := spriteOffset(graphic)
	count := sms.ActorByte(ActorLibrary, offset)
	if count >= 128 {
		return sms.ActorByte(ActorLibrary, offset+1)
	}
	return count
}

func startActor(slot, row, column uint8, record uint16, capacity uint8) {
	graphic := sms.ActorByte(ActorLibrary, record)
	if graphic == 0 {
		return
	}
	offset := spriteOffset(graphic)
	if sms.ActorByte(ActorLibrary, offset) >= 128 {
		animated[animatedCount] = slot
		animatedCount++
		actorRow[slot] = row
		actorColumn[slot] = column
		sequence[slot] = offset
		offset = framePose(slot)
	}
	drawActor(slot, row, column, offset, capacity)
}

// Each frame record contains a sprite ID followed by a two-byte hold.
func framePose(slot uint8) uint16 {
	index := uint16(frameIndex[slot])
	frame := sequence[slot] + 5 + index + index + index
	ticksLeft[slot] = assetWord(frame + 1)
	return spriteOffset(sms.ActorByte(ActorLibrary, frame))
}

func drawActor(slot, row, column uint8, offset uint16, capacity uint8) {
	if slot == 0 {
		playerPose = offset
	}
	count := sms.ActorByte(ActorLibrary, offset)
	offset++
	for part := uint8(0); part < count; part++ {
		x := uint16(tilePixel(column)) + uint16(sms.ActorByte(ActorLibrary, offset)^128) - 128
		y := uint16(tilePixel(row)) + uint16(sms.ActorByte(ActorLibrary, offset+1)^128) - 128
		if x < 256 && y < 192 {
			sms.SetSprite(slot+part, uint8(x), uint8(y), sms.ActorByte(ActorLibrary, offset+2))
		} else {
			sms.HideSprite(slot + part)
		}
		offset = offset + 3
	}
	for part := count; part < capacity; part++ {
		sms.HideSprite(slot + part)
	}
}

func advanceAnimations(row, column uint8) {
	for i := uint8(0); i < animatedCount; i++ {
		slot := animated[i]
		if ticksLeft[slot] == 0 {
			continue
		}
		ticksLeft[slot]--
		if ticksLeft[slot] != 0 {
			continue
		}
		offset := sequence[slot]
		frameIndex[slot]++
		if frameIndex[slot] == sms.ActorByte(ActorLibrary, offset)&127 {
			if sms.ActorByte(ActorLibrary, offset+2) == 0 {
				continue
			}
			frameIndex[slot] = 0
		}
		if slot == 0 {
			drawActor(0, row, column, framePose(slot), playerSlots)
		} else {
			drawActor(slot, actorRow[slot], actorColumn[slot], framePose(slot), sms.ActorByte(ActorLibrary, offset+1))
		}
	}
}

func placePickups(nextSlot uint8) {
	for entry := uint16(0); entry < sms.EntityCount(Objects); entry++ {
		if sms.EntityType(Objects, entry) != pickupEntity {
			continue
		}
		index := sms.EntityPosition(Objects, entry)
		record := definition(entry)
		count := partCount(record)
		pickupAt[index] = entry + 1
		remaining++
		if !cellSized(record) {
			cellHitboxes = false
		}
		slots[entry] = spriteLimit
		if count != 0 && uint16(nextSlot)+uint16(count) <= spriteLimit {
			sms.WaitVBlank()
			startActor(nextSlot, cellRow(index), uint8(index)&31, record, count)
			slots[entry] = nextSlot
			nextSlot = nextSlot + count
			sms.SetSpriteCount(nextSlot)
		}
	}
}

func overlaps(playerCell, pickupCell uint8, playerOffset, pickupOffset uint16) bool {
	playerStart := uint16(tilePixel(playerCell)) + uint16(sms.ActorByte(ActorLibrary, playerOffset)^128)
	pickupStart := uint16(tilePixel(pickupCell)) + uint16(sms.ActorByte(ActorLibrary, pickupOffset)^128)
	playerSize := uint16(sms.ActorByte(ActorLibrary, playerOffset+2))
	pickupSize := uint16(sms.ActorByte(ActorLibrary, pickupOffset+2))
	return playerStart < pickupStart+pickupSize && pickupStart < playerStart+playerSize
}

func updateCounters() {
	drawCounter(1, score)
	drawCounter(26, coins)
}

func drawCounter(column uint8, value uint16) {
	place := uint16(10000)
	for digit := uint8(0); digit < 5; digit++ {
		var number uint16
		for value >= place {
			value = value - place
			number++
		}
		offset := spriteOffset(counterSprite) + 1 + number + number + number
		sms.SetBackgroundTile(23, column+digit, uint16(sms.ActorByte(ActorLibrary, offset+2)))
		if place == 10000 {
			place = 1000
		} else if place == 1000 {
			place = 100
		} else if place == 100 {
			place = 10
		} else {
			place = 1
		}
	}
}

func cellSized(record uint16) bool {
	return sms.ActorByte(ActorLibrary, record+4) == 0 && sms.ActorByte(ActorLibrary, record+5) == 0 &&
		sms.ActorByte(ActorLibrary, record+6) == 8 && sms.ActorByte(ActorLibrary, record+7) == 8
}

func collectOne(entry, position uint16) {
	slot := slots[entry]
	record := definition(entry)
	if slot < spriteLimit {
		ticksLeft[slot] = 0
		count := partCount(record)
		for part := uint8(0); part < count; part++ {
			sms.HideSprite(slot + part)
		}
	}
	slots[entry] = 0
	pickupAt[position] = 0
	remaining--
	effect := sms.ActorByte(ActorLibrary, record+1)
	value := assetWord(record + 2)
	sms.StartEffect(Chime)
	sms.StepEffect()
	if effect == scoreEffect {
		score = score + value
		drawCounter(1, score)
	} else if effect == coinEffect {
		coins = coins + value
		drawCounter(26, coins)
	}
}

func collect(row, column uint8) {
	if cellHitboxes {
		position := cellIndex(row, column)
		entry := pickupAt[position]
		if entry != 0 {
			collectOne(entry-1, position)
		}
		return
	}
	for entry := uint16(0); entry < sms.EntityCount(Objects); entry++ {
		if slots[entry] == 0 {
			continue
		}
		position := sms.EntityPosition(Objects, entry)
		record := definition(entry)
		if overlaps(column, uint8(position)&31, playerDefinition+4, record+4) &&
			overlaps(row, cellRow(position), playerDefinition+5, record+5) {
			collectOne(entry, position)
		}
	}
}

func finishRoom() {
	sms.WaitVBlank()
	table := spriteOffset(clearTextSprite)
	length := sms.ActorByte(ActorLibrary, table)
	offset := table + 3
	for i := uint8(0); i < length; i++ {
		sms.SetBackgroundTile(23, 11+i, uint16(sms.ActorByte(ActorLibrary, offset)))
		offset = offset + 3
	}
	for {
		sms.WaitVBlank()
		sms.StepEffect()
	}
}

func main() {
	sms.FillScreen(0)
	sms.WaitVBlank()
	sms.UploadPalette(GemColors)
	sms.UploadSpritePalette(SpriteColors)
	count := sms.TileCount(GemTiles)
	for pattern := uint16(0); pattern < count && pattern < 448; pattern++ {
		sms.UploadTile(pattern, GemTiles, pattern)
	}
	sms.UploadTilemap(Room)

	spawn := uint16(roomRows * roomColumns)
	for entry := uint16(0); entry < sms.EntityCount(Objects); entry++ {
		if sms.EntityType(Objects, entry) == spawnEntity {
			spawn = sms.EntityPosition(Objects, entry)
			playerDefinition = definition(entry)
			break
		}
	}
	if spawn == roomRows*roomColumns {
		return
	}
	row := cellRow(spawn)
	column := uint8(spawn) & 31
	sms.WaitVBlank()
	playerSlots = partCount(playerDefinition)
	startActor(0, row, column, playerDefinition, playerSlots)
	if playerSlots == 0 {
		sms.HideSprite(0)
		playerSlots = 1
	}
	sms.SetSpriteCount(playerSlots)
	cellHitboxes = cellSized(playerDefinition)
	placePickups(playerSlots)
	sms.WaitVBlank()
	updateCounters()
	collect(row, column)
	if remaining == 0 {
		finishRoom()
	}

	var delay uint8
	for {
		sms.WaitVBlank()
		if delay > 0 {
			delay--
		} else {
			nextRow := row
			nextColumn := column
			if sms.UpPressed() && row > 0 {
				nextRow--
			} else if sms.DownPressed() && row < roomRows-1 {
				nextRow++
			} else if sms.LeftPressed() && column > 0 {
				nextColumn--
			} else if sms.RightPressed() && column < roomColumns-1 {
				nextColumn++
			}
			index := cellIndex(nextRow, nextColumn)
			if (nextRow != row || nextColumn != column) && sms.EnvironmentFlags(Terrain, index)&solidFlag == 0 {
				row = nextRow
				column = nextColumn
				if playerPose != 0 {
					drawActor(0, row, column, playerPose, playerSlots)
				}
				collect(row, column)
				if remaining == 0 {
					finishRoom()
				}
				delay = moveInterval - 1
			}
		}
		advanceAnimations(row, column)
		sms.StepEffect()
	}
}
