//go:build smsrom

package main

import "github.com/marciodojr/mastersystem-design/romkit/sms"

func main() {
	for {
		playRoom()
	}
}

func playRoom() {
	boss := true
	gem := true
	row := uint8(startRow)
	column := uint8(startColumn)
	drawRoom()
	drawCell(row, column, gem, boss, true)

	var delay uint8
	var wasAttack bool
	var complete bool
	var music uint8
	var remaining uint16
	for {
		sms.WaitVBlank()
		if sms.Button2Pressed() {
			sms.StartEffect(Ambience)
			for sms.Button2Pressed() {
				sms.WaitVBlank()
			}
			return
		}

		var cue uint8
		attack := sms.Button1Pressed()
		if !complete {
			nextRow := row
			nextColumn := column
			if delay > 0 {
				delay--
			} else if sms.UpPressed() && row > top+1 {
				nextRow--
			} else if sms.DownPressed() && row < bottom-1 {
				nextRow++
			} else if sms.LeftPressed() && column > left {
				nextColumn--
			} else if sms.RightPressed() && column < right {
				nextColumn++
			}
			if boss && nextRow == bossRow && nextColumn == bossColumn {
				nextRow = row
				nextColumn = column
			}
			if nextRow != row || nextColumn != column {
				drawCell(row, column, gem, boss, false)
				row = nextRow
				column = nextColumn
				delay = 5
				if row == hazardRow && column == hazardColumn {
					row = startRow
					column = startColumn
					cue = deathCue
				} else if gem && row == gemRow && column == gemColumn {
					gem = false
					cue = powerCue
				} else if !gem && !boss && row == exitRow && column == exitColumn {
					complete = true
					cue = completeCue
				}
				drawCell(row, column, gem, boss, true)
			}
			if cue == 0 && attack && !wasAttack {
				cue = attackCue
				if !gem && boss && row == bossRow && (column == bossColumn-1 || column == bossColumn+1) {
					boss = false
					drawCell(bossRow, bossColumn, gem, boss, false)
					drawCell(exitRow, exitColumn, gem, boss, false)
					cue = victoryCue
				}
			}
		}
		wasAttack = attack

		track := uint8(ambienceTrack)
		if boss && column >= 17 {
			track = battleTrack
		}
		if cue != 0 {
			remaining = playCue(cue)
			music = 0
		} else if !complete && (remaining == 0 || music != 0 && music != track) {
			remaining = playTrack(track)
			music = track
		}
		sms.StepEffect()
		if remaining > 0 {
			remaining--
		}
	}
}
