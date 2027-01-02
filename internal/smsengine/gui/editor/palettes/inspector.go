package palettes

import (
	"fmt"
	"image"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/marciodojr/mastersystem-design/internal/frontend/interaction"
	"github.com/marciodojr/mastersystem-design/internal/frontend/tilepreview"
	"github.com/marciodojr/mastersystem-design/internal/frontend/ui"
	"github.com/marciodojr/mastersystem-design/internal/romkit/projectassets"
)

func (v palettePass) inspector(inspector image.Rectangle, a projectassets.Palette) {
	r := inspector.Inset(10)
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
	heights := [3]int{174, 126, gameSlotsHeight}
	if p.Browse {
		heights[1] = 38
		heights[2] = 106
	}
	order := [3]int{2, 0, 1}
	// Keep the complete preview and its selector visible on short windows.
	// Base the order on expanded heights so folding never moves a header.
	available := r.Dy() - ui.ExpansionHeight(heights[2], false) - ui.PanelButtonGap - ui.ExpansionHeight(0, false)
	compact := available < 150
	if compact {
		order = [3]int{0, 2, 1}
		if !p.Browse {
			// Keep the sprite reminder visible when Preview is folded.
			heights[2] -= ui.PanelPadding
		}
	} else {
		heights[0] = min(heights[0], available)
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
			v.preview(panel.Content, r, a.Colors)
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
				content := panel.Content
				if compact {
					content.Min.Y = panel.Body.Min.Y + 4
				}
				v.slots(content, inspector.Dx())
				break
			}
			v.label(paletteBox(x, y, width, 24), a.Name)
			usage := p.usage(a.ID, v.artwork[a.ID])
			if !p.Publish {
				usage = "Library palette"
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
		v.label(paletteBox(x, y+60, width, 24), p.usage(a.ID, v.artwork[a.ID]))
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
