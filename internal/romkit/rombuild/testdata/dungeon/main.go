package main

import "github.com/marciodojr/mastersystem-design/romkit/sms"

// Stand at the forest roots. Right enters the chamber at its broken edge, X changes
// the adjacent floor, and Left from the landing returns to the forest.
func probeDungeon() {
	const floor = 16*columns + 14
	var inside bool
	var opened bool
	var held bool
	var show bool
	var tick uint8
	var flame uint8
	x := uint8(88)
	sms.UploadTilemap(Woods)
	for {
		sms.WaitVBlank()
		right := sms.RightPressed()
		left := sms.LeftPressed()
		cast := sms.Button2Pressed()
		if !held {
			if !inside && right {
				inside = true
				x = 13 * 8
				sms.StageTilemap(DungeonMap)
				show = true
			} else if inside && left && x == 13*8 {
				inside = false
				x = 88
				sms.StageTilemap(Woods)
				show = true
			} else if inside {
				if cast {
					opened = true
					sms.SetBackgroundTile(16, 14, 3)
				} else if right && (opened || sms.EnvironmentFlags(DungeonTerrain, floor)&solid == 0) {
					x = 14 * 8
				} else if left {
					x = 13 * 8
				}
			}
		}
		held = right || left || cast
		if show {
			sms.WaitVBlank()
			if inside && opened {
				sms.SetBackgroundTile(16, 14, 3)
			}
		}
		tick++
		if tick&7 == 0 {
			flame = (flame + 1) & 3
			animateTorches(flame)
		}
		sms.SetSprite(0, x, 120, heads[0])
		sms.SetSprite(1, x, 128, bodies[0])
		sms.SetSpriteCount(2)
		if show {
			sms.ShowDisplay()
			show = false
		}
	}
}
