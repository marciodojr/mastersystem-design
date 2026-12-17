package palettes

import (
	"fmt"
	"image"
	"strings"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/marciodojr/mastersystem-design/internal/frontend/interaction"
	"github.com/marciodojr/mastersystem-design/internal/frontend/tilepreview"
	"github.com/marciodojr/mastersystem-design/internal/frontend/ui"
	"github.com/marciodojr/mastersystem-design/internal/romkit/projectassets"
	"github.com/marciodojr/mastersystem-design/internal/romkit/tile"
)

func (v palettePass) inspector(r image.Rectangle, a projectassets.Palette) {
	p := v.Editor
	if p.Action != "" {
		v.form(r)
		return
	}
	if p.Problem != "" {
		v.label(paletteBox(r.Min.X, r.Min.Y, r.Dx(), 24), p.Problem)
		r.Min.Y += 26
	}
	if p.Browse && !p.Publish && len(p.Entries) == 0 {
		return
	}
	heights := [3]int{174, 126, 126}
	if p.Browse {
		heights[1] = 38
		heights[2] = 106
	}
	total := 0
	for i, h := range heights {
		total += ui.ExpansionHeight(h, p.Folded[i]) + ui.PanelButtonGap
	}
	if v.s == nil && v.cursor.In(r) {
		wheel := v.Events.WheelY
		p.Scroll -= int(wheel * 38)
	}
	p.Scroll = max(0, min(p.Scroll, total-r.Dy()))
	if total > r.Dy() {
		v.fill(paletteBox(r.Max.X+3, r.Min.Y+p.Scroll*r.Dy()/total, 3, r.Dy()*r.Dy()/total), theme.Accent)
	}
	if v.s != nil {
		v.s = v.s.SubImage(r).(*ebiten.Image)
	}
	v.click = v.click && v.cursor.In(r)
	top := r.Min.Y - p.Scroll
	order := [3]int{2, 0, 1}
	titles := [3]string{"Preview", "Selected color", "Game palettes"}
	if p.Browse {
		titles[2] = "Palette information"
	}
	for _, i := range order {
		title := titles[i]
		bounds := paletteBox(r.Min.X, top, r.Dx(), ui.ExpansionHeight(heights[i], p.Folded[i]))
		panel := ui.LayoutExpansion(bounds)
		if v.hit(panel.Header) {
			p.Folded[i] = !p.Folded[i]
			return
		}
		if v.s != nil {
			theme.DrawExpansion(v.s, v.Face.Source, panel, title)
		}
		top = bounds.Max.Y + ui.PanelButtonGap
		if panel.Body.Empty() {
			continue
		}
		x, y, width := panel.Content.Min.X, panel.Content.Min.Y, panel.Content.Dx()
		switch i {
		case 0:
			v.preview(paletteBox(x, y, width, heights[i]), a)
		case 1:
			c := a.Colors[p.Index]
			v.fill(paletteBox(x, y, 34, 34), tilepreview.Color(c))
			v.label(paletteBox(x+43, y, width-43, 32), fmt.Sprintf("Index %X   ·   SMS $%02X", p.Index, c))
			if !p.Browse {
				for channel, name := range []string{"Red", "Green", "Blue"} {
					yy := y + 40 + channel*28
					v.label(paletteBox(x, yy, 55, 25), name)
					shift := channel * 2
					for n := range 4 {
						step := (width - 60) / 4
						b := paletteBox(x+60+n*step, yy, step-4, 24)
						if v.button(b, fmt.Sprint(n), int(c>>shift)&3 == n) {
							v.Apply("color", int(c)&^(3<<shift)|n<<shift)
							return
						}
						if ui.Hovered(v.s, b) {
							ui.Hint(v.s, b, fmt.Sprintf("Set %s intensity to %d", name, n))
						}
					}
				}
			}
		case 2:
			if !p.Browse {
				v.slots(paletteBox(x, y, width, heights[i]))
				break
			}
			v.label(paletteBox(x, y, width, 24), a.Name)
			usage := paletteUsage(p.Catalog, a.ID)
			if p.Browse && !p.Publish {
				entry := p.Entries[p.LibraryIndex]
				g, _ := v.Graphics()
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
			action := "Copy to project"
			if p.Publish {
				action = "Publish"
			}
			if v.button(paletteBox(x, y+54, width, 32), action, true) {
				if p.Publish {
					p.Begin("Publish")
				} else {
					p.BeginImport(a.Name, a.Colors)
				}
			}
		}
	}
}

func (v palettePass) preview(r image.Rectangle, a projectassets.Palette) {
	p := v.Editor
	g, _ := v.Graphics()
	x, y, width := r.Min.X, r.Min.Y, r.Dx()
	for i, label := range []string{"Tile", "Sprite"} {
		if v.button(paletteBox(x+i*width/2, y, width/2-3, 26), label, p.Sprite == (i == 1)) {
			p.Sprite = i == 1
			p.Sample = 0
		}
	}
	count := len(g.Tiles)
	if p.Sprite {
		count = len(v.Sprites())
	}
	if count == 0 {
		v.label(paletteBox(x, y+38, width, 26), "No sprites")
		return
	}
	p.Sample = min(p.Sample, count-1)
	if v.button(paletteBox(x, y+137, 34, 28), "<", false) {
		p.Sample = (p.Sample + count - 1) % count
	}
	if v.button(paletteBox(r.Max.X-34, y+137, 34, 28), ">", false) {
		p.Sample = (p.Sample + 1) % count
	}
	if v.s == nil {
		return
	}
	area := paletteBox(x, y+31, width, 102)
	v.fill(area, theme.Canvas)
	name := fmt.Sprintf("Tile %d / %d", p.Sample+1, count)
	clip := v.s.SubImage(area).(*ebiten.Image)
	if p.Sprite {
		sprite := v.Sprites()[p.Sample]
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
		tilepreview.Draw(clip, area.Min.Add(area.Size().Sub(image.Pt(8, 8).Mul(scale)).Div(2)), scale, g.Tiles[p.Sample], a.Colors, false)
	}
	v.label(paletteBox(x+42, y+137, width-84, 28), name)
}

func (v palettePass) form(r image.Rectangle) {
	p := v.Editor
	x, y, width := r.Min.X, r.Min.Y, r.Dx()
	a := p.Catalog.Assets[p.Selected]
	if p.Action == "New" || p.Action == "Duplicate" {
		for i, label := range []string{"Blank", "Copy", "Library"} {
			b := paletteBox(x+i*width/3, y, width/3-3, 28)
			if v.button(b, label, i == 0 && p.Action == "New" || i == 1 && p.Action == "Duplicate") {
				if i == 2 {
					p.Cancel()
					p.Browse = true
					p.Scroll = 0
					p.Folded[2] = false
					p.Publish = false
					p.Query = ""
					p.Refresh()
				} else {
					p.Begin([]string{"New", "Duplicate"}[i])
				}
				return
			}
			ui.Hint(v.s, b, []string{"Start with sixteen black inks", "Copy the selected project palette", "Choose a library palette to copy"}[i])
		}
		v.label(paletteBox(x, y+106, width, 20), "New palettes start unassigned")
	} else {
		v.label(paletteBox(x, y, width, 28), p.Action+" palette")
	}
	if p.Action == "Delete" {
		v.label(paletteBox(x, y+34, width, 24), a.Name)
		v.label(paletteBox(x, y+60, width, 24), paletteUsage(p.Catalog, a.ID))
		msg := "Remove unused palette?"
		if a.ID == p.Catalog.Slots[0] || a.ID == p.Catalog.Slots[1] {
			msg = "Pick a replacement below."
			if i := p.Catalog.Index(p.Replacement); i >= 0 {
				msg = "Replace with " + p.Catalog.Assets[i].Name
			}
			if len(p.Catalog.Assets) == 1 {
				msg = "Create another palette first."
			}
		}
		v.label(paletteBox(x, y+90, width, 24), msg)
	} else {
		field := paletteBox(x, y+36, width, 34)
		if v.s != nil {
			theme.DrawTextInput(v.s, v.Face.Source, field, p.Field, p.Name, "Palette name", true)
		} else {
			p.Name, _ = ui.EditTextInput(v.Face.Source, &p.Field, v.Events, field, v.cursor, v.click, p.Name, 64, nil)
			if v.Events.Pressed("confirm") {
				v.Apply(p.Action, 0)
				return
			}
		}
		v.label(paletteBox(x, y+80, width, 26), interaction.ConfirmationHelp("{confirm} to confirm · {cancel} to cancel"))
	}
	action := p.Action
	if action == "Duplicate" || action == "New" {
		action = "Create"
	} else if action == "Import" {
		action = "Copy to project"
	}
	if v.button(paletteBox(x, y+130, width/2-3, 32), action, true) {
		v.Apply(p.Action, 0)
		return
	}
	if v.button(paletteBox(x+width/2, y+130, width/2-3, 32), "Cancel", false) {
		p.Cancel()
		return
	}
	v.label(paletteBox(x, y+168, width, 30), p.Problem)
}
