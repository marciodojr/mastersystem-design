package main

import "github.com/marciodojr/mastersystem-design/romkit/sms"

const road = 16 * 32

func main() {
	sms.FillScreen(0)
	sms.UploadPalette(VillageColors)
	sms.UploadSpritePalette(TravelerColors)
	count := sms.TileCount(VillageTiles)
	for i := uint16(0); i < count; i++ {
		sms.UploadTile(i, VillageTiles, i)
	}
	sms.UploadTilemap(Village)
	var forest bool
	var held bool
	x := uint8(31)
	for {
		sms.WaitVBlank()
		right := sms.RightPressed()
		left := sms.LeftPressed()
		if !held {
			if right && !forest && x == 31 {
				forest = true
				x = 0
				sms.UploadTilemap(Woods)
			} else if left && forest && x == 0 {
				forest = false
				x = 31
				sms.UploadTilemap(Village)
			} else {
				next := x
				if right && x < 31 {
					next++
				} else if left && x > 0 {
					next--
				}
				cell := road + uint16(next)
				if forest {
					if sms.EnvironmentFlags(Trees, cell)&1 == 0 {
						x = next
					}
				} else if sms.EnvironmentFlags(Terrain, cell)&1 == 0 {
					x = next
				}
			}
		}
		held = left || right
		px := x + x
		px = px + px
		sms.SetSprite(0, px+px, 120, 46)
		sms.SetSprite(1, px+px, 128, 50)
		sms.SetSpriteCount(2)
	}
}
