//go:build smsrom

package main

import "github.com/marciodojr/mastersystem-design/romkit/sms"

const (
	top          = 6
	bottom       = 17
	left         = 6
	right        = 25
	startRow     = 11
	startColumn  = 8
	gemRow       = 11
	gemColumn    = 12
	hazardRow    = 13
	hazardColumn = 15
	bossRow      = 11
	bossColumn   = 20
	exitRow      = 11
	exitColumn   = 24

	gemTile    = 6
	playerTile = 7
	hazardTile = 8
	bossTile   = 9
	lockedTile = 10
	exitTile   = 11
)

func drawRoom() {
	sms.FillScreen(0)
	sms.WaitVBlank()
	sms.UploadPalette(RoomColors)
	for slot := uint16(1); slot <= exitTile; slot++ {
		sms.UploadTile(slot, RoomTiles, slot-1)
	}
	for row := uint8(top); row <= bottom; row++ {
		sms.WaitVBlank()
		for column := uint8(left); column <= right; column++ {
			drawCell(row, column, true, true, false)
		}
	}
}

func drawCell(row, column uint8, gem, boss, player bool) {
	pattern := 1 + uint16((row+column)&1)
	if player {
		pattern = playerTile
	} else if row == top || row == bottom {
		pattern = 3
		if column == left {
			pattern = 4
		} else if column == right {
			pattern = 5
		}
	} else if row == gemRow && column == gemColumn && gem {
		pattern = gemTile
	} else if row == hazardRow && column == hazardColumn {
		pattern = hazardTile
	} else if row == bossRow && column == bossColumn && boss {
		pattern = bossTile
	} else if row == exitRow && column == exitColumn {
		pattern = lockedTile
		if !gem && !boss {
			pattern = exitTile
		}
	}
	sms.SetBackgroundTile(row, column, pattern)
}
