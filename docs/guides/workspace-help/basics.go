//go:build ignore

package main

import (
	"fmt"
	"image/color"
	"image/gif"
	"strconv"

	"github.com/marciodojr/mastersystem-design/internal/romkit/tile"
)

// Each article starts on a full diagram. Three frames show one change at a
// time, so the links in navigation.yaml start on frames 0, 3 and 6.
type diagram struct {
	title, left, right string
	captions           [3]string
	draw               func(slide, int)
}

func illustrate(workspace, name string, pages [3]diagram) {
	var lesson gif.GIF
	for i, d := range pages {
		for phase, caption := range d.captions {
			s := page(workspace, strconv.Itoa(i+1), d.title, caption)
			s.text(210, 133, label, blue, d.left)
			s.text(590, 133, label, blue, d.right)
			d.draw(s, phase)
			lesson.Image = append(lesson.Image, s.Paletted)
			lesson.Delay = append(lesson.Delay, 300)
		}
	}
	saveLesson(name, &lesson)
}

func (s slide) border(x, y, w, h int, c color.Color) {
	s.box(x, y, w, 3, c)
	s.box(x, y+h-3, w, 3, c)
	s.box(x, y, 3, h, c)
	s.box(x+w-3, y, 3, h, c)
}

func (s slide) notes(left, right string) {
	s.text(210, 411, label, gold, left)
	s.text(590, 411, label, gold, right)
}

func (s slide) list(cx, active int, lines ...string) {
	for i, line := range lines {
		y := 155 + i*220/len(lines)
		h := 220/len(lines) - 6
		s.box(cx-156, y, 312, h, base)
		c := color.Color(white)
		if i == active {
			c = gold
			s.border(cx-156, y, 312, h, c)
		}
		s.text(cx, y+h/2+7, label, c, line)
	}
}

// The coin is shared across lessons. Its transparent corners
// reveal the background when the pattern is used as a sprite.
var (
	fern, ember [tile.Colors]byte
	coin        = []string{
		"00222200", "02166520", "21656542", "26546542",
		"26546542", "26555442", "02544420", "00222200",
	}
	edge = []string{
		"00022000", "00065200", "00065200", "00065200",
		"00065200", "00065200", "00054200", "00022000",
	}
	player = []string{
		"00222200", "02999920", "29999992", "22121222",
		"02666620", "26999962", "00299200", "02200220",
	}
	tree = []string{
		"0000002222000000", "0000226555220000", "0002655555542000", "0026555555544200",
		"0025555455554200", "0265554445544420", "0255445544444320", "2654455554434332",
		"2555555544433332", "2455454444333332", "0234444433333320", "0022333883332200",
		"0000222782220000", "0000002782000000", "0000027887200000", "0000222222220000",
	}
)

func (s slide) art(cx, cy, scale int, rows []string, palette [tile.Colors]byte) {
	for y, row := range rows {
		for x, n := range row {
			if n != '0' {
				s.box(cx-len(row)*scale/2+x*scale, cy-len(rows)*scale/2+y*scale, scale, scale, inks[palette[n-'0']])
			}
		}
	}
}

func (s slide) field(cx int) {
	s.box(cx-152, 158, 304, 216, inks[fern[14]])
	s.box(cx-152, 302, 304, 72, inks[fern[5]])
	s.box(cx-152, 302, 304, 8, inks[fern[4]])
	for _, x := range []int{cx - 122, cx + 66} {
		s.box(x, 196, 58, 10, inks[63])
		s.box(x+16, 186, 24, 10, inks[63])
		s.box(x, 343, 19, 6, inks[fern[4]])
	}
}

func drawBasics(pair tile.PalettePair) {
	fern, ember = pair[0], pair[1]
	illustrate("TILES", "tile", [3]diagram{
		{"From ink numbers to a coin", "8 columns by 8 rows", "Colors from Ember", [3]string{
			"Each square holds one number. The matching ink gives it a color.",
			"Ink 6 gives the coin a bright yellow rim.",
			"Ink 4 shades the lower edge. The full pattern takes 32 bytes.",
		}, func(s slide, i int) {
			x, y := [3]int{1, 3, 5}[i], [3]int{2, 1, 6}[i]
			for r, row := range coin {
				for c, n := range row {
					s.box(102+c*27, 157+r*27, 26, 26, base)
					s.text(115+c*27, 177+r*27, label, white, string(n))
					s.box(482+c*27, 157+r*27, 27, 27, inks[ember[n-'0']])
				}
			}
			s.border(102+x*27, 157+y*27, 27, 27, gold)
			s.border(482+x*27, 157+y*27, 27, 27, blue)
			s.notes("64 pixels", fmt.Sprintf("Selected ink   %c", coin[y][x]))
		}},
		{"Four tiles make one tree", "Tile set", "Named group", [3]string{
			"Find the tree on the sheet. Its crown crosses two columns.",
			"Select both rows to include the trunk as well as the leaves.",
			"Name the selection Tree. The brush keeps all four tiles in place.",
		}, func(s slide, i int) {
			s.box(66, 158, 288, 216, base)
			s.art(210, 230, 9, tree, fern)
			s.art(102, 338, 9, coin, ember)
			s.art(174, 338, 9, edge, ember)
			s.art(246, 338, 9, player, ember)
			for x := 66; x <= 354; x += 72 {
				s.box(x, 158, 2, 216, panel)
			}
			for y := 158; y <= 374; y += 72 {
				s.box(66, y, 288, 2, panel)
			}
			s.border(138, 158, 144, []int{72, 144, 144}[i], gold)
			s.field(590)
			s.art(590, 248, 10, tree, fern)
			if i < 2 {
				s.box(509, 247, 162, 2, white)
				s.box(589, 168, 2, 160, white)
				s.border(510, 168, 160, []int{80, 160}[i], gold)
			}
			s.notes([]string{"Top row", "2 × 2 tiles", "Tree"}[i], "16 × 16 pixels")
		}},
		{"One pattern, many positions", "Stored artwork", "In the scene", [3]string{
			"A single coin pattern needs 32 bytes of artwork.",
			"A second position can refer to the same drawing.",
			"Three coins still use one pattern. Each position has its own data.",
		}, func(s slide, i int) {
			s.art(210, 265, 24, coin, ember)
			s.field(590)
			for j := 0; j <= i; j++ {
				s.art(490+j*100, 258, 10, coin, ember)
			}
			s.notes("1 pattern", []string{"1 position", "2 positions", "3 positions"}[i])
		}},
	})
	drawSprites()
	drawEntities()
	drawMaps()
	drawSounds()
	drawEmulator()
	drawLogs()
}

func drawSprites() {
	illustrate("SPRITES", "sprite", [3]diagram{
		{"A sprite over a background", "Background alone", "With a sprite", [3]string{
			"The background stays in place while the game moves the coin.",
			"Look through the corners of the coin. Ink 0 reveals the scenery.",
			"When the coin moves on, the same tree is still behind it.",
		}, func(s slide, i int) {
			for _, x := range []int{210, 590} {
				s.field(x)
				s.art(x, 248, 10, tree, fern)
			}
			x := 490 + 100*i
			s.art(x, 248, 10, coin, ember)
			s.border(x-42, 206, 84, 84, white)
			s.notes("Fixed scenery", "8 × 8 sprite")
		}},
		{"Positioning parts in a pose", "Offsets in pixels", "One pose", [3]string{
			"The cross marks the origin. The first coin begins there.",
			"A second part starts eight pixels to the right.",
			"Move the origin and both coins travel the same distance.",
		}, func(s slide, i int) {
			x := 470 + i*28
			s.field(590)
			s.art(x+40, 264, 10, coin, ember)
			if i > 0 {
				s.art(x+120, 264, 10, coin, ember)
			}
			s.box(x-14, 222, 29, 4, base)
			s.box(x-2, 210, 4, 29, base)
			s.list(210, i, "First part     (0, 0)", "Second part     (8, 0)", "Move the pose")
			s.notes("Relative to the cross", []string{"1 part", "2 parts", "Same spacing"}[i])
		}},
		{"Two poses make a turn", "Animation timeline", "Preview", [3]string{
			"Start with the round face of the coin.",
			"The edge is narrower. Its bottom stays on the same guide.",
			"Loop back to the face. The origin stays fixed throughout the turn.",
		}, func(s slide, i int) {
			for k, p := range [][]string{coin, edge} {
				s.art(139+142*k, 232, 13, p, ember)
				s.text(139+142*k, 338, label, white, []string{"Face", "Edge"}[k])
			}
			s.border(75+i%2*142, 162, 128, 199, gold)
			s.field(590)
			s.art(590, 256, 20, [][]string{coin, edge}[i%2], ember)
			s.box(455, 336, 270, 3, base)
			s.notes("Loop", []string{"Face", "Edge", "Face again"}[i])
		}},
	})
}

func drawEntities() {
	illustrate("ENTITIES", "entity", [3]diagram{
		{"What does the picture represent?", "Player", "Pickup", [3]string{
			"Both definitions use a graphic. Each has a different role.",
			"Place the player to choose where a run begins.",
			"Place a pickup to give the player something to collect.",
		}, func(s slide, i int) {
			s.field(210)
			s.field(590)
			s.art(210, 262, 16, player, ember)
			s.art(590, 262, 16, coin, ember)
			if i > 0 {
				s.border(58+380*(i-1), 158, 304, 216, gold)
			}
			s.notes("Starting point", "Coin reward")
		}},
		{"Where does contact begin?", "8 × 8 hitbox", "4 × 4 hitbox", [3]string{
			"Both coins have identical artwork. The gold boxes have different sizes.",
			"The player overlaps the larger box first.",
			"One more step brings the player into both boxes.",
		}, func(s slide, i int) {
			for n, x := range []int{210, 590} {
				s.field(x)
				s.art(x+52, 266, 14, coin, ember)
				pos := x - 94 + 48*i
				s.art(pos, 266, 14, player, ember)
				s.border(pos-56, 210, 112, 112, white)
				pad := 28 * n
				s.border(x-4+pad, 210+pad, 112-pad*2, 112-pad*2, gold)
			}
			s.notes([]string{"Apart", "Contact", "Contact"}[i], []string{"Apart", "Apart", "Contact"}[i])
		}},
		{"One definition, three pickups", "Shared definition", "Separate placements", [3]string{
			"The reward belongs to the definition. Each placement has its own position.",
			"Change the value to two and every placement uses the new value.",
			"A game can collect one coin while leaving the other two in place.",
		}, func(s slide, i int) {
			v := min(i+1, 2)
			s.list(210, 2, "Kind     Pickup", "Effect     Coin", fmt.Sprintf("Value     %d", v))
			s.field(590)
			s.box(438, 330, 304, 24, inks[fern[5]])
			for k := 0; k < 3; k++ {
				x := 494 + 96*k
				if i == 2 && k == 0 {
					s.art(x, 262, 10, player, ember)
					continue
				}
				s.art(x, 262, 10, coin, ember)
				s.text(x, 349, label, base, fmt.Sprintf("+%d", v))
			}
			s.notes("One project card", []string{"Three coins", "Three coins", "Two left"}[i])
		}},
	})
}

func drawMaps() {
	illustrate("MAPS", "map", [3]diagram{
		{"Finding a room cell", "32 columns × 24 rows", "Cell address", [3]string{
			"The top left is column 0, row 0.",
			"Count six cells to the right. Only the column changes.",
			"Count four rows down. The cell starts at pixel (48, 32).",
		}, func(s slide, i int) {
			x, y := []int{0, 6, 6}[i], []int{0, 0, 4}[i]
			for r := 0; r < 24; r++ {
				for c := 0; c < 32; c++ {
					var col color.Color = base
					if c == x || r == y {
						col = blue
					}
					s.box(66+c*9, 158+r*9, 8, 8, col)
				}
			}
			s.box(64+x*9, 156+y*9, 13, 13, gold)
			s.list(590, i, fmt.Sprintf("Column     %d", x), fmt.Sprintf("Row     %d", y), fmt.Sprintf("Pixel     (%d, %d)", 8*x, 8*y))
			s.notes("256 × 192 pixels", fmt.Sprintf("Cell     (%d, %d)", x, y))
		}},
		{"Two layers, one background", "Base", "Base with Scenery", [3]string{
			"Base supplies the sky and grass across the whole scene.",
			"Stamp a tree on Scenery. Ink 0 between the leaves reveals Base.",
			"The build combines both layers into a single background.",
		}, func(s slide, i int) {
			s.field(210)
			s.field(590)
			if i > 0 {
				s.art(590, 254, 11, tree, fern)
			}
			if i == 1 {
				s.border(502, 166, 176, 176, gold)
			}
			s.notes("Ground and sky", []string{"Same ground and sky", "Tree group", "Combined picture"}[i])
		}},
		{"A path beside the tree", "Visual", "Environment and entities", [3]string{
			"The tree is visible, but its picture alone supplies no collision rule.",
			"Mark the trunk cells Solid. Keep the path on the right clear.",
			"Put the coin on the clear path. A solid cell cannot hold a pickup.",
		}, func(s slide, i int) {
			for _, x := range []int{210, 590} {
				s.field(x)
				s.art(x-44, 254, 11, tree, fern)
			}
			if i > 0 {
				// The trunk spans both cells in the bottom row of the group.
				s.border(458, 254, 88, 88, inks[3])
				s.border(546, 254, 88, 88, inks[3])
			}
			if i == 2 {
				s.art(678, 298, 11, coin, ember)
			}
			s.notes("The same artwork", []string{"Open ground", "Solid trunk", "Reachable coin"}[i])
		}},
	})
}

// The traces show relative period and level. The GIF contains no audio.
func (s slide) pulse(cx, cy, period, amp int) {
	for x := 0; x < 256; x++ {
		y := cy - amp
		if x/period%2 == 0 {
			y = cy + amp
		}
		if x%period == 0 && x > 0 {
			s.box(cx-128+x, cy-amp, 3, 2*amp, blue)
		}
		s.box(cx-128+x, y, 3, 3, blue)
	}
}

func drawSounds() {
	illustrate("SOUNDS", "sound", [3]diagram{
		{"Four channels in one effect", "Sound chip", "Pickup effect", [3]string{
			"Three channels produce tones. A fourth produces noise.",
			"A short burst of noise can give a pickup a crisp beginning.",
			"The tone carries the ringing sound after the noise falls away.",
		}, func(s slide, i int) {
			s.list(210, []int{-1, 3, 0}[i], "Tone 1", "Tone 2", "Tone 3", "Noise")
			s.pulse(590, 184, 21, 19)
			for _, y := range []int{237, 292, 348} {
				s.box(462, y, 256, 3, white)
			}
			if i < 2 {
				for j, h := range []int{8, 17, 5, 14, 7, 20, 14, 4, 10, 6, 4, 2} {
					s.box(462+j*7, 348-h, 4, h*2, gold)
				}
			}
			s.notes("Three tones and noise", []string{"Two channels in use", "Brief noise", "Tone 1 alone"}[i])
		}},
		{"A shared clock for every channel", "Steps in frames", "Playhead", [3]string{
			"The first step lasts two frames. Tone 1 and Noise begin together.",
			"The second step holds the tone for six frames. Noise is muted.",
			"The final four frames use a quieter tone. Total duration is 12 frames.",
		}, func(s slide, i int) {
			x := 66
			for n, frames := range []int{2, 6, 4} {
				w := 24 * frames
				for r := 0; r < 4; r++ {
					col := color.Color(base)
					if r == 0 {
						col = blue
						if n == 2 {
							col = inks[37]
						}
					}
					if r == 3 && n == 0 {
						col = gold
					}
					s.box(x, 197+r*42, w-4, 36, col)
				}
				s.text(x+w/2, 182, label, white, strconv.Itoa(frames))
				if n == i {
					s.border(x-2, 153, w, 218, white)
				}
				x += w
			}
			s.list(590, i, "1     Tone and noise", "2     Tone alone", "3     Quiet ending")
			s.notes("Tone 1 to Noise", []string{"Frames 1 to 2", "Frames 3 to 8", "Frames 9 to 12"}[i])
		}},
		{"Pitch and loudness", "Original tone", "Edited tone", [3]string{
			"Compare the spacing and height of the two traces.",
			"Halving the period doubles the frequency in this example.",
			"Increasing attenuation lowers the level. The pitch stays high.",
		}, func(s slide, i int) {
			s.pulse(210, 264, 42, 58)
			s.pulse(590, 264, []int{42, 21, 21}[i], []int{58, 58, 15}[i])
			s.notes("Period 240     Attenuation 4", []string{"Period 240     Attenuation 4", "Period 120     Attenuation 4", "Period 120     Attenuation 10"}[i])
		}},
	})
}

func drawEmulator() {
	illustrate("EMULATOR", "emulator", [3]diagram{
		{"From artwork to a running game", "Saved project", "Build & Play", [3]string{
			"Save the artwork and the code that uses it.",
			"The builder combines the program and its assets in a ROM image.",
			"The emulator runs the program. Game code puts the coin on the screen.",
		}, func(s slide, i int) {
			s.art(210, 234, 18, coin, ember)
			s.text(210, 358, label, white, "Game code + assets")
			if i < 2 {
				s.list(590, i, "Read saved files", "Build a ROM", "Run the game")
			} else {
				s.field(590)
				s.art(590, 264, 12, coin, ember)
			}
			s.notes("Coin pattern", []string{"Read", "Build", "Run"}[i])
		}},
		{"What should the first screen show?", "Empty project", "Playable example", [3]string{
			"The starter program fills the screen green. It has no player to move.",
			"In a playable room, pressing Right can move the player toward the coin.",
			"The game checks for contact and removes the collected coin.",
		}, func(s slide, i int) {
			s.box(58, 158, 304, 216, inks[12])
			s.field(590)
			if i < 2 {
				s.art(678, 286, 9, coin, ember)
			}
			s.art(502+88*i, 286, 9, player, ember)
			s.notes("Screen fill", []string{"Start", "Move right", "Collect"}[i])
		}},
		{"Resume, restart or rebuild?", "Emulator action", "Example run", [3]string{
			"Play continues a paused game at its current position.",
			"Restart returns to the beginning of the loaded game.",
			"Save a new coin position and choose Build & Play to test the edit.",
		}, func(s slide, i int) {
			s.list(210, i, "Play", "Restart", "Build & Play")
			s.field(590)
			s.art([]int{588, 500, 500}[i], 286, 9, player, ember)
			s.art(678, []int{286, 286, 221}[i], 9, coin, ember)
			s.notes("Choose one", []string{"Continue here", "Original start", "New coin position"}[i])
		}},
	})
}

func drawLogs() {
	illustrate("LOGS", "log", [3]diagram{
		{"Reading a log entry", "Example entry", "What it tells you", [3]string{
			"The level describes the outcome. ERROR means the operation failed.",
			"The source names the reporting component. BUILD is the builder.",
			"The message identifies the operation. Read the details for a cause.",
		}, func(s slide, i int) {
			s.list(210, i, "ERROR", "[BUILD]", "ROM compilation failed")
			s.list(590, i, "Level     Failure", "Source     Builder", "Message     What failed")
			s.notes("One event", "Three clues")
		}},
		{"A filter changes the view", "Recorded events", "Visible entries", [3]string{
			"All levels includes the start of the build and its result.",
			"Select Error alone to isolate failures. The other entries stay in the log.",
			"Restore All levels to see what happened before the failure.",
		}, func(s slide, i int) {
			lines := []string{"INFO     Project opened", "INFO     Build started", "ERROR     Build failed"}
			s.list(210, -1, lines...)
			if i == 1 {
				s.list(590, 0, lines[2])
			} else {
				s.list(590, -1, lines...)
			}
			s.notes("Three events", []string{"All levels", "Error only", "All levels"}[i])
		}},
		{"Did the next build work?", "First attempt", "After fixing the file", [3]string{
			"The first attempt failed. Check the source path in its details.",
			"A new start marks the next attempt. Wait for its result.",
			"ROM generated belongs to the new attempt. The old error remains.",
		}, func(s slide, i int) {
			s.list(210, 1, "Compilation started", "Compilation failed", "Missing source file")
			lines := []string{"Source restored", "Compilation started", "ROM generated"}
			s.list(590, i, lines[:i+1]...)
			s.notes("Earlier failure", []string{"Ready to retry", "Building", "Success"}[i])
		}},
	})
}
