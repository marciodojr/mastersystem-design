//go:build ignore

// Run go generate ./docs/guides to redraw the introductory lessons from
// the project's starting colors. The illustrations stay out of new projects.
package main

import (
	"image"
	"image/color"
	"image/gif"
	"os"
	"strings"

	"github.com/marciodojr/mastersystem-design/internal/romkit/tile"
	"github.com/marciodojr/mastersystem-design/internal/smsengine/gui/editor/project"
	"golang.org/x/image/font"
	"golang.org/x/image/font/gofont/gobold"
	"golang.org/x/image/font/gofont/goregular"
	"golang.org/x/image/font/opentype"
	"golang.org/x/image/math/fixed"
)

// One 8 by 6 group of 8-pixel tiles. Each digit is an ink index, including
// the sky and ground. Both columns always read this same indexed drawing.
var dinosaur = [48]string{
	"eeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeee",
	"eeeeeeeeeee22222222eeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeee",
	"eeeeeeeee226666555522eeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeee",
	"eeeeeee22655552225552222eeeeeeeeeeeeeee11eeeeeeeeeeeeeeeeeeeeeee",
	"eeeeee2652255555525552992eeeeeeeeeeee111111eeeeeeeeeeeeeeeeeeeee",
	"eeeeee26555552225555529992eeeeeeeee11111111111eeeeeeeeeeeeeeeeee",
	"eeeee266222521111255552882eeeeeeee11111111111111eeeeeeeeeeeeeeee",
	"eeeee26211112111112555222eeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeee",
	"eeee2652120021120025552eeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeee",
	"eeee255210102110102554222eeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeee",
	"eee26552100221100225542992eeeeeeeeeeeeeeeeeeeeeeeeeeee1111eeeeee",
	"eee265552112211112552429992eeeeeeeeeeeeeeeeeeeeeeeeee1111111eeee",
	"eee25555522552222552542882eeeeeeeeeeeeeeeeeeeeeeee111111111111ee",
	"eee2555555555555552554222eeeeeeeeeeeeeeeeeeeeeeee111111111111111",
	"eee2525255555555225542eeeeeeeeeeeeeeeeeeeeeeeeee1111111111111111",
	"eee255555555552255552222eeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeee",
	"eeee245555222255552242992eeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeee",
	"eeeee2445555555522b4529992eeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeee",
	"eeeeee2222222222b455429882eeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeee",
	"eeeeeeeeeeeeee2ba4554222eeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeee",
	"eeeeeeeeeeeeee2aa455422eeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeee",
	"e111eeeeeeeee2bb45542992eeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeee",
	"111111eeeeeee2bb455429992eeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeee",
	"11111111eeee2aa455542882eee22eeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeee",
	"eeeeeeeeeeee2bb45554222eee2992eee222eeeeeeeeeeeeeeeeeeeeeeeeeeee",
	"eeeeeeeeeeee2bb455542eee2999982e29992eeeeeeeeeeeeeeeeeeeeeeeeeee",
	"eeeeeeeeeee2bb45555542222222222299982ee22eeeeeeeeeeeeeeeeeeeeeee",
	"eeeeeeeeeee2bb4555555445666666622222222992eeeeeeeeeeeeeeeeeeeeee",
	"eeeeeeeeeee2bb4555555555555555666655229992eeeeeeeeeeeeeeeeeeeeee",
	"eeeeeeeeeee2bb45555559995555559995555528882eeeeeeeeee11eeeeeeeee",
	"eeeeeeeeeee2bb4555559999955555999855555222e22eeeeee111111eeeeeee",
	"eeeeeeeeeee2bb45555589999855558885555555522992eeee1111111111eeee",
	"eeeeeffeeee2bb455655588885555555555599955529982eeeeeeeeeefffeeee",
	"eeeffffffee2bb455665555555555555555999995552882eeeeeeeefffffffee",
	"efffffffffee2bb4556655555555555555589999555522e22eeeefffffffffff",
	"ffffffffffff2bb44556555555555455555588855555552992ffffffffffffff",
	"fffffffffffff2bb445555555555255555555555565555529982ffffffffffff",
	"fffffffffffff2bbb44455555555255555555555556555552882ffffffffffff",
	"ffffffffffffff2bbb4455555545525555555545555655555222ffffffffffff",
	"ffffffffffffff242bb4455554254422555555423444455552992fffffffffff",
	"ffffffffffffff232bb425555424444425555542333444455552982fffffffff",
	"bbbb9999bbbbbb2334224555542abbbb25555542233334444455522bbbbbbbbb",
	"bbbbbbbbbbbbb23444255225422222225555542b22333334444455522bbbbbbb",
	"bbbbbbbbbbbbb2344425555542bb23325522542bbb222333334444555222bbbb",
	"bbbbbbbbbb9992b2bb25555542992442555554299999922222333444445552bb",
	"bbbbbbbbbbbbb222222bb2bb42992b42bb2bb429999bbbbbb222222222222bbb",
	"bbbbbb999bbbbbbbbb22222222bb22222222222bbbbbbbbbbbbbbbbbbbbbbbbb",
	"bbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbb",
}

const (
	width  = 800
	height = 520
)

var (
	base    = color.RGBA{16, 21, 33, 255}
	panel   = color.RGBA{26, 35, 51, 255}
	white   = color.RGBA{243, 247, 255, 255}
	blue    = color.RGBA{131, 212, 255, 255}
	gold    = color.RGBA{255, 200, 115, 255}
	inks    color.Palette
	heading = face(gobold.TTF, 29)
	label   = face(gobold.TTF, 19)
	body    = face(goregular.TTF, 20)
)

func face(data []byte, size float64) font.Face {
	f, err := opentype.Parse(data)
	if err != nil {
		panic(err)
	}
	v, err := opentype.NewFace(f, &opentype.FaceOptions{Size: size, DPI: 72})
	if err != nil {
		panic(err)
	}
	return v
}

type slide struct{ *image.Paletted }

func (s slide) box(x, y, w, h int, c color.Color) {
	// Look up the palette entry once for each solid fill.
	v := uint8(s.Palette.Index(c))
	for row := y; row < y+h; row++ {
		start := s.PixOffset(x, row)
		pixels := s.Pix[start : start+w]
		for i := range pixels {
			pixels[i] = v
		}
	}
}

func (s slide) text(x, baseline int, f font.Face, c color.Color, msg string) {
	d := font.Drawer{Dst: s, Src: image.NewUniform(c), Face: f}
	w := d.MeasureString(msg).Round()
	if x-w/2 < 12 || x+(w+1)/2 > width-12 {
		panic("caption too wide: " + msg)
	}
	d.Dot = fixed.P(x-w/2, baseline)
	d.DrawString(msg)
}

func page(workspace, step, title, caption string) slide {
	s := slide{image.NewPaletted(image.Rect(0, 0, width, height), inks)}
	s.box(0, 0, width, height, base)
	s.text(400, 32, label, blue, workspace+"     /     "+step+" OF 3")
	s.text(400, 72, heading, white, title)
	for _, cx := range []int{210, 590} {
		s.box(cx-178, 94, 356, 344, panel)
	}
	s.text(400, 487, body, white, caption)
	return s
}

func (s slide) swatch(x, y, size int, v byte, selected bool) {
	if selected {
		s.box(x-3, y-3, size+6, size+6, white)
		s.box(x-1, y-1, size+2, size+2, base)
	}
	s.box(x, y, size, size, inks[v])
}

func (s slide) scene(cx int, title string, colors [tile.Colors]byte, active int) {
	s.text(cx, 128, label, blue, title)
	for y, row := range dinosaur {
		if len(row) != 64 {
			panic("wrong tile group width")
		}
		for x, ink := range row {
			v := colors[strings.IndexRune("0123456789abcdef", ink)]
			s.box(cx-160+5*x, 145+5*y, 5, 5, inks[v])
		}
	}
	for i, v := range colors {
		s.swatch(cx-158+20*i, 403, 16, v, i == active)
	}
}

func main() {
	for v := 0; v < 64; v++ {
		inks = append(inks, color.RGBA{byte(v&3) * 85, byte(v>>2&3) * 85, byte(v>>4) * 85, 255})
	}
	// Reserve antialiasing shades for the captions outside the tile group.
	for _, bg := range []color.RGBA{base, panel} {
		for _, fg := range []color.RGBA{white, blue, gold} {
			for i := 0; i <= 24; i++ {
				lerp := func(a, b byte) byte { return byte(((24-i)*int(a) + i*int(b)) / 24) }
				inks = append(inks, color.RGBA{lerp(bg.R, fg.R), lerp(bg.G, fg.G), lerp(bg.B, fg.B), 255})
			}
		}
	}
	var lesson gif.GIF
	add := func(s slide, delay int) {
		lesson.Image = append(lesson.Image, s.Paletted)
		lesson.Delay = append(lesson.Delay, delay)
	}
	p := project.StarterPalettes()
	pair, err := p.Resolve()
	if err != nil {
		panic(err)
	}
	name := func(i int) string { return p.Assets[p.Index(p.Slots[i])].Name }
	for i, msg := range []string{
		"A palette tells the console which color to draw for each ink number.",
		"A pixel marked 5 gets its color from entry 5 in the palette.",
	} {
		s := page("PALETTES", "1", "How a palette works", msg)
		s.text(210, 137, label, blue, "64 Master System colors")
		for v := 0; v < 64; v++ {
			s.swatch(86+32*(v%8), 165+32*(v/8), 25, byte(v), i == 1 && byte(v) == pair[0][5])
		}
		s.text(590, 137, label, blue, "16 entries in a palette")
		for j, v := range pair[0] {
			x, y := 466+32*(j%8), 198+70*(j/8)
			s.swatch(x, y, 25, v, i == 1 && j == 5)
			s.text(x+12, y+49, label, white, strings.ToUpper(string("0123456789abcdef"[j])))
		}
		s.text(590, 385, label, gold, []string{"Ink numbers run from 0 to F.", "Ink 5 is green in " + name(0) + "."}[i])
		add(s, 400)
	}
	night := [tile.Colors]byte{0, 63, 0, 16, 37, 57, 62, 17, 34, 54, 59, 43, 5, 21, 32, 16}
	for _, v := range []struct {
		step, title, caption string
		active               int
		swap                 bool
	}{
		{"2", "One dinosaur, two palettes", "A new project starts with both game slots assigned.", -1, false},
		{"2", "Look at ink 5", "The skin turns from green to orange. Every pixel keeps its number.", 5, false},
		{"2", "Look at ink 9", "The spots and plates turn blue. Both pictures use the same 48 tiles.", 9, false},
		{"3", "When do games swap palettes?", "A game can store many palettes. Only two fit in color memory at once.", -1, false},
		{"3", "A new level begins", "The game loads a night palette into slot 1. Slot 0 stays the same.", -1, true},
		{"3", "Who changes color?", "All tiles using slot 1 change together. Sprites also use slot 1.", -1, true},
		{"3", "Why reuse the drawing?", "Developers saved space by recoloring enemies and turning day into night.", -1, true},
	} {
		s := page("PALETTES", v.step, v.title, v.caption)
		s.scene(210, "Slot 0    /    "+name(0), pair[0], v.active)
		if v.swap {
			s.scene(590, "Slot 1    /    Night", night, v.active)
		} else {
			s.scene(590, "Slot 1    /    "+name(1), pair[1], v.active)
		}
		add(s, 400)
	}
	saveLesson("palette", &lesson)
	drawBasics(pair)
}

func saveLesson(name string, lesson *gif.GIF) {
	f, err := os.Create("workspace-help/" + name + "-intro.gif")
	if err != nil {
		panic(err)
	}
	if err = gif.EncodeAll(f, lesson); err != nil {
		panic(err)
	}
	if err = f.Close(); err != nil {
		panic(err)
	}
}
