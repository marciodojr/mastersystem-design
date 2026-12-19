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
	if c.Version != 1 || c.ID != "tile_controls" || t.Gap < 1 || t.Gap > 12 || t.Separator < 2 || t.Separator > 24 {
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
	fmt.Fprintf(&out, "%spackage tiles\n\nimport \"github.com/marciodojr/mastersystem-design/internal/frontend/ui\"\nvar tileToolbar=ui.CompactToolbar{Format:%s,Gap:%d,Separator:%d}\n", header, buttonFormat, t.Gap, t.Separator)
	type group struct {
		name    string
		actions []string
	}
	groups := []group{
		{"history", []string{"undo", "redo"}},
		{"sheet", strings.Fields("findGroup groupGrid newGroup slice frame whole pose visible renameGroup removeGroup groupName prefix confirmSlice confirmFrame confirmRemove background sprite open room hint applySize")},
		{"preview", strings.Fields("region repeat compare")},
		{"seed", strings.Fields("random lock")},
		{"counts", strings.Fields("two four eight")},
		{"batch", strings.Fields("batch open selected all")},
		{"library", strings.Fields("browse publish")},
		{"sets", strings.Fields("artwork new_sheet resize_sheet rename duplicate remove")},
		{"importer", strings.Fields("info settings colors undo redo selectPixels selectTiles line wand fillSelection pencil pick erase crop cropDrag cropArea cropMove cropResize cropReset cropFile uncrop lines origins smaller fit larger useCrop full tool title preview name columns rows ratio native exact sprite destination none base scenery x y source scene original indexed readOnly reset apply cancel up")},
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
			i := slices.Index(ids, b.ID)
			if i < 0 || strings.TrimSpace(b.Label) == "" || g.name == "browser" && strings.TrimSpace(b.Hint) == "" {
				return nil, fmt.Errorf("invalid or duplicate %s control %q", g.name, b.ID)
			}
			if b.Hint != "" && !slices.Contains(strings.Fields("browser importer preview sheet batch seed library"), g.name) {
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
	labels := strings.Fields("pick_selection brush_size brush_size_hint brush_smaller brush_minimum brush_larger brush_maximum tile_set_usage selected_slots_mixed selected_slot select_for_slot one_pixel many_pixels fill_outline fill_count fill_select fit_pan panning pencil_status pencil_status_compact visible_column visible_columns no_columns visible_row visible_rows no_rows save_one_tile save_all_tiles paste_unchanged copy_select paste_empty paste_select copied_pixel copied_pixels flip_horizontal_sheet flip_horizontal_selection flip_horizontal_gap flip_vertical_sheet flip_vertical_selection flip_vertical_gap rotate_square rotate_left_gap rotate_right_gap rotate_left_sheet rotate_left_selection rotate_right_sheet rotate_right_selection shift_sheet shift_selection shift_gap transform_rectangle removal_warning resume_import project_sets close_tab scroll_tabs resize_browser set_name set_help swap open_palette select_all role terrain asset material seed placeholder candidates search search_undo search_redo empty_undo empty_redo name import_set original_colors game_zero game_one references review confirm")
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
