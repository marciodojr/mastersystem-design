//go:build ignore

// Regenerate the artwork shared by the website and native packages.
// Run with go generate ./internal/brand from the repository root.
package main

import (
	"bytes"
	"encoding/binary"
	"flag"
	"fmt"
	"image"
	"image/color"
	"image/draw"
	"image/png"
	"math/rand"
	"os"
	"path/filepath"

	"github.com/marciodojr/mastersystem-design/internal/brand"
	xdraw "golang.org/x/image/draw"
	"golang.org/x/image/font"
	"golang.org/x/image/font/gofont/goregular"
	"golang.org/x/image/font/opentype"
	"golang.org/x/image/math/fixed"
)

func check(err error) {
	if err != nil {
		panic(err)
	}
}

func encoded(im image.Image) []byte {
	var b bytes.Buffer
	check(png.Encode(&b, im))
	return b.Bytes()
}

func save(path string, im image.Image) {
	check(os.WriteFile(path, encoded(im), 0644))
}

// ICO directories point to a series of complete PNG images. A width of
// zero represents 256 pixels in the one-byte directory field.
func ico(sizes ...int) []byte {
	var header, pixels bytes.Buffer
	check(binary.Write(&header, binary.LittleEndian, []uint16{0, 1, uint16(len(sizes))}))
	for _, n := range sizes {
		data := encoded(brand.Icon(n))
		header.Write([]byte{byte(n), byte(n), 0, 0, 1, 0, 32, 0})
		offset := 6 + 16*len(sizes) + pixels.Len()
		check(binary.Write(&header, binary.LittleEndian, []uint32{uint32(len(data)), uint32(offset)}))
		pixels.Write(data)
	}
	return append(header.Bytes(), pixels.Bytes()...)
}

func asset(name string) image.Image {
	f, err := os.Open("../smsengine/gui/editor/shell/welcome/" + name + ".png")
	check(err)
	defer f.Close()
	im, err := png.Decode(f)
	check(err)
	return im
}

func rgb(v int) color.NRGBA { return color.NRGBA{uint8(v >> 16), uint8(v >> 8), uint8(v), 255} }

func box(im draw.Image, x, y, w, h, ink int) {
	draw.Draw(im, image.Rect(x, y, x+w, y+h), image.NewUniform(rgb(ink)), image.Point{}, draw.Src)
}

func label(im draw.Image, y int) {
	face, err := opentype.Parse(goregular.TTF)
	check(err)
	f, err := opentype.NewFace(face, &opentype.FaceOptions{DPI: 72, Size: 30})
	check(err)
	defer f.Close()
	d := font.Drawer{Dst: im, Src: image.NewUniform(rgb(0xdee7ff)), Face: f}
	const s = "Game development for the Master System"
	d.Dot = fixed.P(600-d.MeasureString(s).Round()/2, y)
	d.DrawString(s)
}

// Keep the icon, wordmark and tagline inside the central square. Reuse
// Welcome's pixel lettering and skyline, including its sunset palette.
func card() *image.RGBA {
	const h = 630
	im := image.NewRGBA(image.Rect(0, 0, 1200, h))
	box(im, 0, 0, 1200, h, 0x0e1323)
	r := rand.New(rand.NewSource(20))
	for i := 0; i < 135; i++ {
		x, y := r.Intn(1200), r.Intn(h)
		sz := 2 + r.Intn(2)
		if x > 300 && x < 900 && y > 40 && y < 370 {
			continue
		}
		box(im, x, y, sz, sz, []int{0x253356, 0x334271, 0x5466a0}[i%3])
	}
	for _, p := range [][2]int{{139, 340}, {975, 176}, {236, 122}, {1114, 312}, {852, 79}, {62, 168}, {401, 182}, {1005, 370}} {
		x, y := p[0], p[1]
		box(im, x-6, y, 15, 3, 0x5269a5)
		box(im, x, y-6, 3, 15, 0x5269a5)
		box(im, x, y, 3, 3, 0xbcdfff)
	}
	sky := asset("sky")
	city := image.NewRGBA(im.Bounds())
	xdraw.NearestNeighbor.Scale(city, image.Rect(-874, h-310, 1206, h+138), sky, sky.Bounds(), draw.Over, nil)
	for y := h - 310; y < h; y++ {
		alpha := uint8(min(255, max(0, y-h+257)*255/68))
		draw.DrawMask(im, image.Rect(0, y, 1200, y+1), city, image.Pt(0, y), image.NewUniform(color.Alpha{A: alpha}), image.Point{}, draw.Over)
	}
	logo := asset("logo")
	stamp := brand.Icon(160)
	draw.Draw(im, stamp.Bounds().Add(image.Pt(520, 48)), stamp, image.Point{}, draw.Over)
	xdraw.NearestNeighbor.Scale(im, image.Rect(344, 242, 857, 317), logo, image.Rect(40, 0, 211, 25), draw.Over, nil)
	label(im, 369)
	return im
}

func main() {
	iconset := flag.String("iconset", "", "write a macOS iconset instead of the shared assets")
	flag.Parse()
	if *iconset != "" {
		check(os.MkdirAll(*iconset, 0755))
		for _, n := range []int{16, 32, 128, 256, 512} {
			base := filepath.Join(*iconset, fmt.Sprintf("icon_%dx%d", n, n))
			save(base+".png", brand.Icon(n))
			save(base+"@2x.png", brand.Icon(2*n))
		}
		return
	}
	const web = "../../docs/site/icons/"
	check(os.MkdirAll(web, 0755))
	for _, n := range []int{16, 32, 48, 192, 512} {
		save(fmt.Sprintf("%sicon-%d.png", web, n), brand.Icon(n))
	}
	apple := image.NewRGBA(image.Rect(0, 0, 180, 180))
	box(apple, 0, 0, 180, 180, 0x141f39)
	draw.Draw(apple, apple.Bounds(), brand.Icon(180), image.Point{}, draw.Over)
	save(web+"apple-touch-icon.png", apple)
	check(os.WriteFile("../../docs/site/favicon.ico", ico(16, 32, 48), 0644))
	check(os.WriteFile("smsengine.ico", ico(16, 32, 48, 64, 128, 256), 0644))
	wide := card()
	save(web+"sms-engine.png", wide)
	save(web+"sms-engine-square.png", wide.SubImage(image.Rect(285, 0, 915, 630)))
	save(web+"sms-engine-wide.png", wide.SubImage(image.Rect(0, 15, 1200, 615)))
}
