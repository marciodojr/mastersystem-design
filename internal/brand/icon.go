// Package brand supplies SMS Engine's desktop and web icons.
package brand

import (
	"bytes"
	_ "embed"
	"image"
	"image/draw"
	"image/png"

	xdraw "golang.org/x/image/draw"
)

//go:generate go run generate.go

// The small mark has wider gaps and omits the shading at favicon size.
//
//go:embed icon-16.png
var small []byte

//go:embed icon-32.png
var standard []byte

// Icon scales the pixel artwork without blending neighboring colors.
func Icon(size int) image.Image {
	data := standard
	if size < 32 {
		data = small
	}
	source, err := png.Decode(bytes.NewReader(data))
	if err != nil {
		panic(err) // The PNGs are compiled into the executable.
	}
	if source.Bounds().Dx() == size {
		return source
	}
	dst := image.NewNRGBA(image.Rect(0, 0, size, size))
	xdraw.NearestNeighbor.Scale(dst, dst.Bounds(), source, source.Bounds(), draw.Src, nil)
	return dst
}
