//go:build smsrom

package main

import "github.com/marciodojr/mastersystem-design/romkit/sms"

const (
	accept  = 1
	back    = 2
	right   = 3
	left    = 4
	wave    = 5
	effects = 6
)

func key() uint8 {
	if sms.Button2Pressed() {
		return back
	}
	if sms.Button1Pressed() {
		return accept
	}
	if sms.RightPressed() {
		return right
	}
	if sms.LeftPressed() {
		return left
	}
	if sms.UpPressed() {
		return wave
	}
	if sms.DownPressed() {
		return effects
	}
	return 0
}

func choose(k uint8) {
	if finished {
		if k == accept {
			retry()
		}
		return
	}
	if buying {
		if k != accept && k != back {
			return
		}
		if k == accept {
			coins = coins - price
			tower = focus
			focus = send
		}
		buying = false
		return
	}
	if k == accept {
		if focus == send {
			start()
		} else if coins >= price {
			buying = true
		}
	} else if k == back {
		if tower != noTower {
			focus = tower
			tower = noTower
			coins = price
		} else {
			focus = straight
		}
	} else if k == right && focus < send {
		focus++
	} else if k == left && focus > straight {
		focus--
	} else if k == wave {
		storm = !storm
	} else if k == effects {
		quiet = !quiet
	}
}

func main() {
	sms.FillScreen(0)
	sms.WaitVBlank()
	sms.StageTilemap(Pier)
	sms.UploadPalette(Coast)
	sms.UploadSpritePalette(Crew)
	n := sms.TileCount(Patterns)
	for i := uint16(0); i < n; i++ {
		sms.UploadTile(i, Patterns, i)
	}
	if !readRoute() {
		sms.WaitVBlank()
		sms.ShowDisplay()
		return
	}
	retry()
	plan()
	sms.WaitVBlank()
	sms.ShowDisplay()
	var held uint8
	for {
		sms.WaitVBlank()
		if fighting {
			drawFight()
		}
		k := key()
		if fighting {
			step()
			if finished {
				plan()
			}
		} else if k != 0 && held == 0 {
			choose(k)
			if fighting {
				sms.WaitVBlank()
				clearCost()
				sms.HideSprite(0)
				sms.SetBackgroundTile(20, 1, 0)
				label(20, 20, watch)
				prompt(attack)
				prepare()
				sms.WaitVBlank()
				sms.SetSpriteCount(8)
				drawFight()
				held = k
				continue
			} else {
				plan()
			}
		}
		held = k
		if fighting {
			prepare()
		}
	}
}
