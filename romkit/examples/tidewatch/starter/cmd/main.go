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
	if rescued {
		if k == accept {
			newFleet()
		} else if k == back {
			leaveFleet()
		}
		return
	}
	if finished {
		if refit && health != 0 && k == right {
			sail()
			return
		}
		if k == accept {
			if stage != 0 {
				brief()
				return
			}
			retry()
		}
		return
	}
	if trial != 0 && !refit {
		browse(k)
		return
	}
	if shopping {
		shopPack(k)
		return
	}
	if improving {
		upgrade(k)
		return
	}
	if buying {
		shop(k)
		return
	}
	if refit {
		if k == right && focus == send {
			openPack()
			return
		}
		if k == effects {
			if stage != 0 {
				leaveFleet()
				return
			}
			continuing = false
			storm = false
			trial = returnTrial
			refit = false
			retry()
			inventory()
			blank()
			stamp(straight, 6)
			stamp(bend, 19)
			sms.RestoreMapTile(1, 10, Pier)
			sms.RestoreMapTile(1, 11, Pier)
			return
		}
		if k == wave {
			if focus == send && !continuing && stage == 0 {
				storm = !storm
				trial = returnTrial
				if storm {
					trial = 0
				}
			} else if occupied() {
				openBranch()
			}
			return
		}
	}
	if k == accept {
		if focus == send {
			start()
		} else {
			openShop()
		}
	} else if k == back {
		if !refit && focus == straight && tower == noTower && support == noTower {
			newFleet()
			return
		}
		if focus == send {
			focus = lastPad
		}
		if occupied() {
			refund()
		} else {
			focus = straight
		}
	} else if k == right && focus < send {
		focus++
	} else if k == left && focus > straight {
		focus--
	} else if !refit && k == left && focus == straight && tower == noTower && support == noTower {
		trial = runners
		equipped = true
		storm = false
		mist = false
		equip()
	} else if k == wave {
		if storm {
			storm = false
			mist = true
		} else if mist {
			mist = false
		} else {
			storm = true
		}
	} else if k == effects {
		quiet = !quiet
	}
}

// Keep one audio tick per refresh, including multi-frame menu redraws
// when the last enemy falls just after a cast.
func blank() {
	sms.WaitVBlank()
	sms.StepEffect()
}

func main() {
	sms.FillScreen(0)
	blank()
	sms.StageTilemap(Pier)
	sms.UploadPalette(Coast)
	sms.UploadSpritePalette(Crew)
	n := sms.TileCount(Patterns)
	for i := uint16(0); i < n; i++ {
		sms.UploadTile(i, Patterns, i)
	}
	if !readWalk() {
		prompt(walkError)
		blank()
		sms.ShowDisplay()
		return
	}
	if !readRoute() {
		blank()
		sms.ShowDisplay()
		return
	}
	retry()
	plan()
	blank()
	sms.ShowDisplay()
	sms.StartEffect(BeaconBell)
	var held uint8
	for {
		blank()
		if fighting {
			drawFight()
		}
		k := key()
		if fighting {
			if refit && held == 0 && (k == accept || k == back) {
				supplyKey(k)
			}
			step()
			if finished {
				plan()
			}
		} else if k != 0 && held == 0 {
			before := coins
			choose(k)
			if fighting {
				sms.StartEffect(WaveHorn)
				blank()
				clearCost()
				sms.HideSprite(0)
				sms.SetBackgroundTile(20, 1, 0)
				label(20, 20, watch)
				prompt(attack)
				if refit {
					hint := uint16(blankSign)
					if supplies[0] != 0 || supplies[1] != 0 {
						hint = useSign
					}
					label(22, 1, hint)
					label(22, 11, blankSign)
					label(22, 21, blankSign)
				}
				prepare()
				blank()
				sms.SetSpriteCount(8)
				drawFight()
				held = k
				continue
			} else {
				// The boss briefing has its own warning on the same PSG.
				if !admiral {
					if coins < before {
						sms.StartEffect(TowerBuilt)
					} else {
						sms.StartEffect(PadClick)
					}
				}
				plan()
				// A redraw spans multiple blanks. Notice a release even
				// if the next press follows on the very next update.
				if key() == 0 {
					k = 0
				}
			}
		}
		held = k
		if fighting {
			prepare()
		}
	}
}
