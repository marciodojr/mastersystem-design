package main

import (
	"fmt"
	"go/format"
	"slices"
	"strings"

	"github.com/marciodojr/mastersystem-design/internal/romkit/tileui"
)

func generateTileControls(data []byte) ([]byte, error) {
	type control struct{ ID, Label, Hint string }
	var c struct {
		Version int
		ID      string
		Toolbar struct {
			Format         string
			Gap, Separator int
			MenuWidth      int `yaml:"menu_width"`
		}
		Groups  map[string][]control
		Browser []control
		Labels  map[string]string
		Dialogs map[string]dialogPrompt
	}
	if err := decode(data, &c); err != nil {
		return nil, err
	}
	t := c.Toolbar
	if c.Version != 1 || c.ID != "tile_controls" || t.Gap < 1 || t.Gap > 12 || t.Separator < 2 || t.Separator > 24 || t.MenuWidth < 150 || t.MenuWidth > 220 {
		return nil, fmt.Errorf("invalid tile_controls header or toolbar dimensions")
	}
	buttonFormat := "ui.IconName"
	switch t.Format {
	case "", "icon_name":
	case "icon_only":
		buttonFormat = "ui.IconOnly"
	default:
		return nil, fmt.Errorf("unknown toolbar format %q", t.Format)
	}
	var out strings.Builder
	fmt.Fprintf(&out, "%spackage tiles\n\nimport \"github.com/marciodojr/mastersystem-design/internal/frontend/ui\"\nvar tileToolbar=ui.CompactToolbar{Format:%s,Gap:%d,Separator:%d,MenuWidth:%d}\n", header, buttonFormat, t.Gap, t.Separator, t.MenuWidth)
	type group struct {
		name    string
		actions []string
	}
	groups := []group{
		{"history", []string{"undo", "redo"}},
		{"sheet", strings.Fields("open patterns inPlace detach confirm apply hint place applySize create")},
		{"views", strings.Fields("pixels room")},
		{"preview", strings.Fields("region repeat compare")},
		{"palettes", strings.Fields("primary alternate")},
		{"channels", strings.Fields("red green blue")},
		{"seed", strings.Fields("random lock")},
		{"counts", strings.Fields("two four eight")},
		{"batch", strings.Fields("batch open selected all")},
		{"library", strings.Fields("browse publish")},
		{"sets", strings.Fields("artwork new_sheet resize_sheet arrange_sheet new rename duplicate remove")},
		{"importer", strings.Fields("info settings colors undo redo selectPixels selectTiles fillSelection pencil pick erase crop cropDrag cropArea cropMove cropResize cropReset cropFile uncrop lines origins smaller fit larger useCrop full tool title preview name columns rows ratio native optimize exact background destination none base scenery x y source scene original indexed readOnly reset apply cancel up")},
		{"tiles", strings.Fields("add duplicate remove left right copy paste")},
		{"arrange", strings.Fields("one wide tall square large")},
		{"browser", tileui.Browser.Commands()},
	}
	for name := range c.Groups {
		if name == "browser" || !slices.ContainsFunc(groups, func(g group) bool { return g.name == name }) {
			return nil, fmt.Errorf("unknown Tile control group %q", name)
		}
	}
	for _, g := range groups {
		items := c.Groups[g.name]
		if g.name == "browser" {
			items = c.Browser
		}
		ids := g.actions
		fmt.Fprintf(&out, "var %sOps=tileControls{\n", g.name)
		for _, b := range items {
			if g.name == "tiles" {
				if _, err := tileui.Browser.ResolveCommand(b.ID); err != nil {
					return nil, err
				}
			}
			i := slices.Index(ids, b.ID)
			if i < 0 || strings.TrimSpace(b.Label) == "" || g.name == "browser" && strings.TrimSpace(b.Hint) == "" {
				return nil, fmt.Errorf("invalid or duplicate %s control %q", g.name, b.ID)
			}
			if b.Hint != "" && !slices.Contains(strings.Fields("browser importer preview sheet views batch seed library"), g.name) {
				return nil, fmt.Errorf("unsupported hint for %s", g.name)
			}
			ids = slices.Delete(ids, i, i+1)
			fmt.Fprintf(&out, "{id:%q,label:%q,hint:%q},\n", b.ID, b.Label, b.Hint)
		}
		if len(ids) > 0 {
			return nil, fmt.Errorf("%s missing controls %v", g.name, ids)
		}
		out.WriteString("}\n")
	}
	labels := strings.Fields("set_name set_help more more_name swap mirror find role terrain asset material seed placeholder candidates search name import_set review confirm")
	if len(c.Labels) != len(labels) {
		return nil, fmt.Errorf("unexpected tile labels")
	}
	out.WriteString("var tileLabels=map[string]string{\n")
	for _, key := range labels {
		if strings.TrimSpace(c.Labels[key]) == "" {
			return nil, fmt.Errorf("missing tile label %s", key)
		}
		fmt.Fprintf(&out, "%q:%q,\n", key, c.Labels[key])
	}
	out.WriteString("}\n")
	replace := c.Dialogs["replace_import"]
	if strings.TrimSpace(replace.Title) == "" || strings.TrimSpace(replace.Message) == "" || strings.TrimSpace(replace.Confirm) == "" {
		return nil, fmt.Errorf("replace_import dialog requires a title, message and confirmation")
	}
	fmt.Fprintf(&out, "var replaceImportPrompt=ui.DialogPrompt{Title:%q,Message:%q,Confirm:%q}\n", replace.Title, replace.Message, replace.Confirm)
	delete(c.Dialogs, "replace_import")
	if err := writeEditorDialogs(&out, c.Dialogs, "{selection}"); err != nil {
		return nil, err
	}
	return format.Source([]byte(out.String()))
}
