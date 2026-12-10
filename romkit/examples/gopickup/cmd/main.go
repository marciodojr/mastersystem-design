//go:build smsrom

package main

import "github.com/marciodojr/mastersystem-design/romkit/sms"

const (
	startRow     = 11
	startColumn  = 12
	lastRow      = 23
	lastColumn   = 31
	gemTile      = 1
	blankTile    = 0
	moveInterval = 6
)

func main() {
	sms.FillScreen(0)
	sms.WaitVBlank()
	sms.UploadPalette(GemColors)
	sms.UploadTile(gemTile, GemTiles, 0)

	row := uint8(startRow)
	column := uint8(startColumn)
	sms.SetBackgroundTile(row, column, gemTile)

	var green bool
	var wasButton1 bool
	var wasButton2 bool
	var moveDelay uint8
	for {
		sms.WaitVBlank()

		up := sms.UpPressed()
		down := sms.DownPressed()
		left := sms.LeftPressed()
		right := sms.RightPressed()
		if up == down && left == right {
			moveDelay = 0
		} else if moveDelay > 0 {
			moveDelay--
		} else {
			nextRow := row
			nextColumn := column
			if up && !down && row > 0 {
				nextRow--
			} else if down && !up && row < lastRow {
				nextRow++
			}
			if left && !right && column > 0 {
				nextColumn--
			} else if right && !left && column < lastColumn {
				nextColumn++
			}
			if nextRow != row || nextColumn != column {
				sms.SetBackgroundTile(row, column, blankTile)
				row = nextRow
				column = nextColumn
				sms.SetBackgroundTile(row, column, gemTile)
				moveDelay = moveInterval - 1
			}
		}

		button1 := sms.Button1Pressed()
		button2 := sms.Button2Pressed()
		if button1 && !wasButton1 && !green {
			// Recolor the gem's outline and body. The highlight stays white.
			sms.SetBackgroundColor(4, 0x04)
			sms.SetBackgroundColor(7, 0x1d)
			sms.StartEffect(Chime)
			green = true
		} else if button2 && !wasButton2 && green {
			sms.UploadPalette(GemColors)
			sms.StartEffect(Restore)
			green = false
		}
		wasButton1 = button1
		wasButton2 = button2
		sms.StepEffect()
	}
}
