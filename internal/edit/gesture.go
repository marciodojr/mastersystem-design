// Package edit provides editor contracts independent of desktop input and rendering.
package edit

import "image"

// Gesture captures one pointer stroke. Editors supply snapped coordinates and
// decide how to commit or roll back their own edits.
type Gesture struct {
	drag   func(image.Point)
	finish func(bool)
}

func (g *Gesture) Active() bool { return g.drag != nil }

func (g *Gesture) Begin(at image.Point, drag func(image.Point), finish func(committed bool)) {
	g.Cancel()
	g.drag, g.finish = drag, finish
	drag(at)
}

// Route consumes input until release, even when the pointer leaves the canvas.
// Losing focus cancels the edit before any more samples can reach the tool.
func (g *Gesture) Route(focused, held bool, at image.Point, inside bool) {
	if !g.Active() {
		return
	}
	switch {
	case !focused:
		g.Cancel()
	case !held:
		g.Release()
	case inside:
		g.drag(at)
	}
}

func (g *Gesture) Release() { g.end(true) }
func (g *Gesture) Cancel()  { g.end(false) }
func (g *Gesture) end(commit bool) {
	finish := g.finish
	*g = Gesture{}
	if finish != nil {
		finish(commit)
	}
}
