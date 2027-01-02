package editor

import (
	"fmt"
	"image"
	"image/draw"
	"image/gif"
	"time"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/marciodojr/mastersystem-design/docs/guides"
)

// Only the requested recording is decoded. GIFs can contain partial updates,
// so keep one composited frame and a restore buffer for DisposalPrevious.
type helpGIF struct {
	data             *gif.GIF
	canvas, previous *image.RGBA
	texture          *ebiten.Image
	index            int
	next             time.Time
	paused, changed  bool
}

func openHelpGIF(path string, start int) (*helpGIF, error) {
	file, err := guides.WorkspaceGIFs.Open(path)
	if err != nil {
		return nil, err
	}
	defer file.Close()
	data, err := gif.DecodeAll(file)
	if err != nil {
		return nil, err
	}
	if start < 0 || start >= len(data.Image) {
		return nil, fmt.Errorf("frame %d outside tutorial %q", start, path)
	}
	c := &helpGIF{data: data, canvas: image.NewRGBA(image.Rect(0, 0, data.Config.Width, data.Config.Height))}
	c.seek(start)
	return c, nil
}

func (c *helpGIF) seek(start int) {
	// A step can start on a partial frame. Composite earlier updates without
	// waiting for their delays or uploading intermediate textures.
	if start <= c.index || c.next.IsZero() {
		clear(c.canvas.Pix)
		c.frame(0)
	}
	for c.index < start {
		c.nextFrame()
	}
	// Decoding can take longer than the first frame's display time.
	c.next = time.Now().Add(c.delay())
}

func (c *helpGIF) restart(now time.Time) {
	clear(c.canvas.Pix)
	c.paused = false
	c.frame(0)
	c.next = now.Add(c.delay())
}

func (c *helpGIF) frame(i int) {
	frame := c.data.Image[i]
	if c.data.Disposal[i] == gif.DisposalPrevious {
		if c.previous == nil {
			c.previous = image.NewRGBA(c.canvas.Bounds())
		}
		draw.Draw(c.previous, frame.Rect, c.canvas, frame.Rect.Min, draw.Src)
	}
	draw.Draw(c.canvas, frame.Rect, frame, frame.Rect.Min, draw.Over)
	c.index, c.changed = i, true
}

func (c *helpGIF) delay() time.Duration {
	return time.Duration(max(1, c.data.Delay[c.index])) * 10 * time.Millisecond
}

func (c *helpGIF) advance(now time.Time) {
	if c.paused || now.Before(c.next) {
		return
	}
	if c.index+1 == len(c.data.Image) {
		c.restart(now)
		return
	}
	c.nextFrame()
	c.next = now.Add(c.delay())
}

func (c *helpGIF) nextFrame() {
	r := c.data.Image[c.index].Rect
	switch c.data.Disposal[c.index] {
	case gif.DisposalPrevious:
		draw.Draw(c.canvas, r, c.previous, r.Min, draw.Src)
	case gif.DisposalBackground:
		draw.Draw(c.canvas, r, image.Transparent, image.Point{}, draw.Src)
	}
	c.frame(c.index + 1)
}

func (c *helpGIF) toggle(now time.Time) {
	c.paused = !c.paused
	c.next = now.Add(c.delay())
}

func (c *helpGIF) draw(dst *ebiten.Image, r image.Rectangle) {
	size := c.canvas.Bounds().Size()
	if c.texture == nil {
		c.texture = ebiten.NewImage(size.X, size.Y)
	}
	if c.changed {
		c.texture.WritePixels(c.canvas.Pix)
		c.changed = false
	}
	scale := min(1, float64(r.Dx())/float64(size.X), float64(r.Dy())/float64(size.Y))
	op := ebiten.DrawImageOptions{Filter: ebiten.FilterLinear}
	op.GeoM.Scale(scale, scale)
	op.GeoM.Translate(float64(r.Min.X)+(float64(r.Dx())-float64(size.X)*scale)/2, float64(r.Min.Y)+(float64(r.Dy())-float64(size.Y)*scale)/2)
	dst.DrawImage(c.texture, &op)
}

func (c *helpGIF) dispose() {
	if c != nil && c.texture != nil {
		c.texture.Dispose()
	}
}
