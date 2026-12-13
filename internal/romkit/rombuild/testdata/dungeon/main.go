package main

import "github.com/marciodojr/mastersystem-design/romkit/sms"

// Stand at the forest roots. Right enters the test chamber, X changes
// the adjacent floor, and Left from the landing returns to the forest.
func probeDungeon() {
	const floor = 16*columns + 1
	var inside bool
	var opened bool
	var held bool
	var show bool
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
				x = 0
				sms.StageTilemap(DungeonMap)
				show = true
			} else if inside && left && x == 0 {
				inside = false
				x = 88
				sms.StageTilemap(Woods)
				show = true
			} else if inside {
				if cast {
					opened = true
					sms.SetBackgroundTile(16, 1, 3)
				} else if right && (opened || sms.EnvironmentFlags(DungeonTerrain, floor)&solid == 0) {
					x = 8
				} else if left {
					x = 0
				}
			}
		}
		held = right || left || cast
		if show {
			sms.WaitVBlank()
			if inside && opened {
				sms.SetBackgroundTile(16, 1, 3)
			}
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
