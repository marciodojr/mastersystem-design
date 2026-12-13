package smsengine

import (
	"fmt"
	"image"
	"strings"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/inpututil"
	"github.com/marciodojr/mastersystem-design/internal/frontend/tilepreview"
	"github.com/marciodojr/mastersystem-design/internal/romkit/projectassets"
	"github.com/marciodojr/mastersystem-design/internal/romkit/tile"
)

func (v palettePass) inspector(r image.Rectangle, a projectassets.Palette) {
	p := &v.palettes
	if p.action != "" {
		v.form(r)
		return
	}
	if p.problem != "" {
		v.label(paletteBox(r.Min.X, r.Min.Y, r.Dx(), 24), p.problem)
		r.Min.Y += 26
	}
	if p.browse && !p.publish && len(p.entries) == 0 {
		return
	}
	heights := [3]int{174, 126, 76}
	if p.browse {
		heights[1] = 38
		heights[2] = 106
	}
	total := 3 * 28
	for i, h := range heights {
		if !p.folded[i] {
			total += h
		}
	}
	if v.s == nil && v.cursor.In(r) {
		_, wheel := ebiten.Wheel()
		p.scroll -= int(wheel * 38)
	}
	p.scroll = max(0, min(p.scroll, total-r.Dy()))
	if total > r.Dy() {
		v.fill(paletteBox(r.Max.X+3, r.Min.Y+p.scroll*r.Dy()/total, 3, r.Dy()*r.Dy()/total), theme.Accent)
	}
	if v.s != nil {
		v.s = v.s.SubImage(r).(*ebiten.Image)
	}
	v.click = v.click && v.cursor.In(r)
	x, y, width := r.Min.X, r.Min.Y-p.scroll, r.Dx()
	for i, title := range []string{"Preview", "Selected color", "Palette information"} {
		head := paletteBox(x, y, width, 26)
		if v.hit(head) {
			p.folded[i] = !p.folded[i]
			return
		}
		prefix := "−  "
		if p.folded[i] {
			prefix = "+  "
		}
		if v.cursor.In(head) {
			v.fill(head, theme.Control)
		}
		v.label(head, prefix+title)
		y += 28
		if p.folded[i] {
			continue
		}
		switch i {
		case 0:
			v.preview(paletteBox(x, y, width, heights[i]), a)
		case 1:
			c := a.Colors[p.index]
			v.fill(paletteBox(x, y, 34, 34), tilepreview.Color(c))
			v.label(paletteBox(x+43, y, width-43, 32), fmt.Sprintf("Index %X   ·   SMS $%02X", p.index, c))
			if !p.browse {
				for channel, name := range []string{"Red", "Green", "Blue"} {
					yy := y + 40 + channel*28
					v.label(paletteBox(x, yy, 55, 25), name)
					shift := channel * 2
					for n := range 4 {
						step := (width - 60) / 4
						if v.button(paletteBox(x+60+n*step, yy, step-4, 24), fmt.Sprint(n), int(c>>shift)&3 == n) {
							v.applyPalette("color", int(c)&^(3<<shift)|n<<shift)
							return
						}
					}
				}
			}
		case 2:
			v.label(paletteBox(x, y, width, 24), a.Name)
			usage := paletteUsage(p.catalog, a.ID)
			if p.browse && !p.publish {
				entry := p.entries[p.libraryIndex]
				g, _ := v.tiles.Snapshot()
				var users []string
				for _, set := range g.Catalog.Sets {
					for slot, id := range set.PreviewPaletteIDs {
						if id == entry.ID {
							users = append(users, fmt.Sprintf("%s (%d)", set.Name, slot))
						}
					}
				}
				usage = "Library palette"
				if len(users) > 0 {
					usage = "Preview: " + strings.Join(users, ", ")
				}
			}
			v.label(paletteBox(x, y+25, width, 24), usage)
			if p.browse {
				action := "Import"
				if p.publish {
					action = "Publish"
				}
				if v.button(paletteBox(x, y+54, width, 32), action, true) {
					p.begin(action)
					if !p.publish {
						p.imported = a.Colors
						p.name = a.Name
						p.field.Focus(a.Name)
					}
				}
			}
		}
		y += heights[i]
	}
}

func (v palettePass) preview(r image.Rectangle, a projectassets.Palette) {
	p := &v.palettes
	g, _ := v.tiles.Snapshot()
	x, y, width := r.Min.X, r.Min.Y, r.Dx()
	for i, label := range []string{"Tile", "Sprite"} {
		if v.button(paletteBox(x+i*width/2, y, width/2-3, 26), label, p.sprite == (i == 1)) {
			p.sprite = i == 1
			p.sample = 0
		}
	}
	count := len(g.Tiles)
	if p.sprite {
		count = len(v.actors.library.Sprites)
	}
	if count == 0 {
		v.label(paletteBox(x, y+38, width, 26), "No sprites")
		return
	}
	p.sample = min(p.sample, count-1)
	if v.button(paletteBox(x, y+137, 34, 28), "<", false) {
		p.sample = (p.sample + count - 1) % count
	}
	if v.button(paletteBox(r.Max.X-34, y+137, 34, 28), ">", false) {
		p.sample = (p.sample + 1) % count
	}
	if v.s == nil {
		return
	}
	area := paletteBox(x, y+31, width, 102)
	v.fill(area, theme.Canvas)
	name := fmt.Sprintf("Tile %d / %d", p.sample+1, count)
	clip := v.s.SubImage(area).(*ebiten.Image)
	if p.sprite {
		sprite := v.actors.library.Sprites[p.sample]
		name = sprite.Name
		bounds := sprite.Bounds()
		scale := max(1, min(area.Dx()/max(1, bounds.Dx()), area.Dy()/max(1, bounds.Dy())))
		origin := area.Min.Add(area.Size().Sub(bounds.Size().Mul(scale)).Div(2)).Sub(bounds.Min.Mul(scale))
		for _, part := range sprite.Parts {
			if part.Tile < 0 || part.Tile >= len(g.Tiles) {
				continue
			}
			at := origin.Add(image.Pt(part.X-sprite.OriginX, part.Y-sprite.OriginY).Mul(scale))
			tilepreview.Draw(clip, at, scale, g.Tiles[part.Tile], a.Colors, true)
		}
	} else {
		scale := min(area.Dx(), area.Dy()) / tile.Side
		tilepreview.Draw(clip, area.Min.Add(area.Size().Sub(image.Pt(8, 8).Mul(scale)).Div(2)), scale, g.Tiles[p.sample], a.Colors, false)
	}
	v.label(paletteBox(x+42, y+137, width-84, 28), name)
}

func (v palettePass) form(r image.Rectangle) {
	p := &v.palettes
	x, y, width := r.Min.X, r.Min.Y, r.Dx()
	a := p.catalog.Assets[p.selected]
	v.label(paletteBox(x, y, width, 28), p.action+" palette")
	if p.action == "Delete" {
		v.label(paletteBox(x, y+34, width, 24), a.Name)
		v.label(paletteBox(x, y+60, width, 24), paletteUsage(p.catalog, a.ID))
		msg := "Remove unused palette?"
		if a.ID == p.catalog.Slots[0] || a.ID == p.catalog.Slots[1] {
			msg = "Pick a replacement below."
			if i := p.catalog.Index(p.replacement); i >= 0 {
				msg = "Replace with " + p.catalog.Assets[i].Name
			}
			if len(p.catalog.Assets) == 1 {
				msg = "Create another palette first."
			}
		}
		v.label(paletteBox(x, y+90, width, 24), msg)
	} else {
		field := paletteBox(x, y+36, width, 34)
		if v.s != nil {
			theme.DrawTextInput(v.s, v.face.Source, field, p.field, p.name, "Palette name", true)
		} else {
			p.name, _ = p.field.Update(field, v.cursor, v.click, p.name, 64, nil)
			if inpututil.IsKeyJustPressed(ebiten.KeyEnter) || inpututil.IsKeyJustPressed(ebiten.KeyNumpadEnter) {
				v.applyPalette(p.action, 0)
				return
			}
		}
		v.label(paletteBox(x, y+80, width, 26), "Enter to confirm · Esc to cancel")
	}
	if v.button(paletteBox(x, y+126, width/2-3, 32), p.action, true) {
		v.applyPalette(p.action, 0)
		return
	}
	if v.button(paletteBox(x+width/2, y+126, width/2-3, 32), "Cancel", false) {
		p.cancel()
		return
	}
	v.label(paletteBox(x, y+168, width, 30), p.problem)
}
