package main

import (
	"fmt"
	"go/format"
	"slices"
	"strings"
)

func generateTileControls(data []byte) ([]byte, error) {
	var c struct {
		Version int
		ID      string
		Toolbar struct {
			Format         string
			Gap, Separator int
			MenuWidth      int `yaml:"menu_width"`
		}
		Groups  map[string][]struct{ ID, Label, Hint, Icon string }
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
	fmt.Fprintf(&out, "%spackage tileeditor\n\nimport \"github.com/marciodojr/mastersystem-design/internal/frontend/ui\"\nvar tileToolbar=ui.CompactToolbar{Format:%s,Gap:%d,Separator:%d,MenuWidth:%d}\n", header, buttonFormat, t.Gap, t.Separator, t.MenuWidth)
	groups := []struct{ name, actions string }{
		{"history", "undo redo"},
		{"project", "save reopen export"},
		{"views", "pixels room"},
		{"preview", "region repeat compare"},
		{"palettes", "primary alternate"},
		{"channels", "red green blue"},
		{"seed", "random lock"},
		{"counts", "two four eight"},
		{"batch", "batch open selected all"},
		{"library", "browse publish"},
		{"sets", "new rename duplicate remove"},
		{"tiles", "add duplicate remove left right copy paste"},
		{"arrange", "one wide tall square large"},
		{"browser", "sets add duplicate remove left right copy paste out in ids grid expand arrange"},
	}
	if len(c.Groups) != len(groups) {
		return nil, fmt.Errorf("unexpected tile control groups")
	}
	for _, g := range groups {
		items := c.Groups[g.name]
		ids := strings.Fields(g.actions)
		if len(items) != len(ids) {
			return nil, fmt.Errorf("%s requires %v", g.name, ids)
		}
		fmt.Fprintf(&out, "var %sOps=tileControls{\n", g.name)
		for _, b := range items {
			i := slices.Index(ids, b.ID)
			if i < 0 || strings.TrimSpace(b.Label) == "" || g.name == "browser" && strings.TrimSpace(b.Hint) == "" {
				return nil, fmt.Errorf("invalid or duplicate %s control %q", g.name, b.ID)
			}
			if g.name == "project" {
				if !slices.Contains([]string{"Save", "Reopen", "Export"}, b.Icon) || strings.TrimSpace(b.Hint) == "" {
					return nil, fmt.Errorf("project action %q requires a registered icon and hint", b.ID)
				}
			} else if b.Icon != "" || g.name != "browser" && b.Hint != "" {
				return nil, fmt.Errorf("unsupported icon or hint for %s", g.name)
			}
			ids = slices.Delete(ids, i, i+1)
			fmt.Fprintf(&out, "{id:%q,label:%q,hint:%q,icon:%q},\n", b.ID, b.Label, b.Hint, b.Icon)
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
	if err := writeEditorDialogs(&out, c.Dialogs, "{selection}"); err != nil {
		return nil, err
	}
	return format.Source([]byte(out.String()))
}
