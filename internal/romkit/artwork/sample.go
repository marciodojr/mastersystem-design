package artwork

import (
	"bytes"
	"fmt"
	"image"
	"image/color"
	"image/draw"
	"image/png"
	"io"

	"golang.org/x/image/webp"

	"github.com/marciodojr/mastersystem-design/internal/romkit/tile"
)

type sampler struct {
	src           image.Image
	mask          *image.Gray
	crop          image.Rectangle
	width, height int
	exact, native bool
	background    *[3]int
}

func decoder(data []byte) (image.Config, func(io.Reader) (image.Image, error), error) {
	if bytes.HasPrefix(data, []byte("RIFF")) {
		cfg, err := webp.DecodeConfig(bytes.NewReader(data))
		return cfg, webp.Decode, err
	}
	cfg, err := png.DecodeConfig(bytes.NewReader(data))
	return cfg, png.Decode, err
}

func load(source, mask []byte, r Recipe, w, h int) (sampler, error) {
	cfg, decode, err := decoder(source)
	if err != nil {
		return sampler{}, fmt.Errorf("source: %w", err)
	}
	if cfg.Width <= 0 || cfg.Height <= 0 || cfg.Width > (16<<20)/cfg.Height {
		return sampler{}, fmt.Errorf("invalid or oversized source dimensions")
	}
	bounds := image.Rect(0, 0, cfg.Width, cfg.Height)
	crop := r.Crop
	if crop == (image.Rectangle{}) {
		crop = bounds
	}
	if crop.Empty() || !crop.In(bounds) {
		return sampler{}, fmt.Errorf("crop %v outside %v", crop, bounds)
	}
	if r.Native && ((crop.Dx()+7)/8 != r.Columns || (crop.Dy()+7)/8 != r.Rows) {
		return sampler{}, fmt.Errorf("original size requires %d columns and %d rows", (crop.Dx()+7)/8, (crop.Dy()+7)/8)
	}
	if !r.Native && r.ExactGrid && (crop.Dx()%w != 0 || crop.Dy()%h != 0) {
		return sampler{}, fmt.Errorf("exact grid needs whole source blocks")
	}
	in := sampler{crop: crop, width: w, height: h, exact: r.ExactGrid, native: r.Native}
	if r.Background != nil {
		bg := channels(r.Palette[*r.Background])
		in.background = &bg
	}
	if mask != nil {
		m, readMask, err := decoder(mask)
		if err != nil {
			return sampler{}, fmt.Errorf("mask: %w", err)
		}
		if m.Width != cfg.Width || m.Height != cfg.Height {
			return sampler{}, fmt.Errorf("mask must match source dimensions")
		}
		decoded, err := readMask(bytes.NewReader(mask))
		if err != nil {
			return sampler{}, fmt.Errorf("mask: %w", err)
		}
		in.mask = image.NewGray(crop)
		for y := crop.Min.Y; y < crop.Max.Y; y++ {
			for x := crop.Min.X; x < crop.Max.X; x++ {
				m := color.NRGBAModel.Convert(decoded.At(x, y)).(color.NRGBA)
				if m.R != m.G || m.R != m.B {
					return sampler{}, fmt.Errorf("mask must be grayscale at (%d,%d)", x, y)
				}
				in.mask.SetGray(x, y, color.Gray{Y: byte(uint16(m.R) * uint16(m.A) / 255)})
			}
		}
	}
	in.src, err = decode(bytes.NewReader(source))
	if err != nil {
		return sampler{}, fmt.Errorf("source: %w", err)
	}
	return in, nil
}

// smsSource rounds each straight RGB channel to its nearest two-bit level.
// Alpha and grayscale masks are coverage data, independent of SMS color depth.
func smsSource(decoded image.Image, preserve bool) *image.NRGBA {
	src, ok := decoded.(*image.NRGBA)
	if !ok || preserve {
		src = image.NewNRGBA(decoded.Bounds())
		draw.Draw(src, src.Bounds(), decoded, decoded.Bounds().Min, draw.Src)
	}
	level := func(v byte) byte { return byte((int(v) + 42) / 85 * 85) }
	for i := 0; i < len(src.Pix); i += 4 {
		src.Pix[i] = level(src.Pix[i])
		src.Pix[i+1] = level(src.Pix[i+1])
		src.Pix[i+2] = level(src.Pix[i+2])
	}
	return src
}

func channels(c byte) [3]int { return [3]int{int(c&3) * 85, int(c>>2&3) * 85, int(c>>4&3) * 85} }

func nearest(rgb [3]int, palette [tile.Colors]byte, reserveZero bool) []byte {
	best := 3*255*255 + 1
	var matches []byte
	for i, c := range palette {
		if reserveZero && i == 0 {
			continue
		}
		d := 0
		for j, v := range channels(c) {
			delta := rgb[j] - v
			d += delta * delta
		}
		if d < best {
			best = d
			matches = matches[:0]
		}
		if d == best {
			matches = append(matches, byte(i))
		}
	}
	return matches
}

// Use integer overlap areas in a common coordinate system so fractional
// source pixels contribute proportionally even for non-integral reductions.
func interval(pos, size int, exact bool) (int64, int64) {
	start := int64(pos) * int64(size)
	if exact {
		center := start + int64(size)/2
		return center, center + 1
	}
	return start, start + int64(size)
}

func (s sampler) sample(x, y int) ([3]int, PixelOrigin, error) {
	w, h := int64(s.width), int64(s.height)
	left, right := interval(x, s.crop.Dx(), s.exact)
	top, bottom := interval(y, s.crop.Dy(), s.exact)
	if s.native {
		w, h = 1, 1
		left, right = int64(x), int64(x+1)
		top, bottom = int64(y), int64(y+1)
	}
	var sum [3]int64
	var covered int64
	for sy := top / h; sy*h < bottom; sy++ {
		wy := min(bottom, (sy+1)*h) - max(top, sy*h)
		for sx := left / w; sx*w < right; sx++ {
			wx := min(right, (sx+1)*w) - max(left, sx*w)
			px, py := s.crop.Min.X+int(sx), s.crop.Min.Y+int(sy)
			c := color.NRGBAModel.Convert(s.src.At(px, py)).(color.NRGBA)
			coverage := int64(c.A) * 255
			if s.mask != nil {
				coverage = int64(c.A) * int64(s.mask.GrayAt(px, py).Y)
			}
			covered += coverage * wx * wy
			const full = 255 * 255
			if coverage < full && s.background == nil {
				return [3]int{}, Transparent, fmt.Errorf("pixel (%d,%d) needs a background index", x, y)
			}
			for i, v := range [3]byte{c.R, c.G, c.B} {
				value := int64(v) * coverage
				if coverage < full {
					value += int64(s.background[i]) * (full - coverage)
				}
				sum[i] += value * wx * wy
			}
		}
	}
	total := (right - left) * (bottom - top) * 255 * 255
	var result [3]int
	for i, v := range sum {
		result[i] = int((v + total/2) / total)
	}
	origin := Opaque
	if covered == 0 {
		origin = Transparent
	} else if covered < total {
		origin = PartialAlpha
	}
	return result, origin, nil
}
