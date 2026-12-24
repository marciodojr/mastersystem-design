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
		{"sheet", strings.Fields("findGroup zoomGroup returnCanvas previousPose nextPose groupGrid newGroup slice frame whole pose visible renameGroup removeGroup groupName prefix confirmSlice confirmFrame confirmRemove background sprite hint applySize")},
		{"preview", strings.Fields("region repeat compare")},
		{"seed", strings.Fields("random lock")},
		{"counts", strings.Fields("two four eight")},
		{"generator", strings.Fields("create all single strip repeat scene")},
		{"library", strings.Fields("browse publish")},
		{"sets", strings.Fields("artwork new_sheet resize_sheet rename duplicate remove")},
		{"importer", strings.Fields("info settings colors undo redo selectPixels selectTiles line wand fillSelection pencil pick erase crop cropDrag cropArea cropMove cropResize cropReset cropFile uncrop lines origins smaller fit larger useCrop full tool title preview name columns rows ratio native sprite destination none base scenery x y source scene original indexed readOnly reset apply cancel up")},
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
			if b.Hint != "" && !slices.Contains(strings.Fields("browser importer preview sheet generator seed library"), g.name) {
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
	labels := strings.Fields("pick_selection brush_size brush_size_hint brush_smaller brush_minimum brush_larger brush_maximum tile_set_usage selected_slots_mixed selected_slot select_for_slot one_pixel many_pixels fill_outline fill_count fill_select fit_pan panning pencil_status stroke_cancelled stroke_conflict fill_conflict pencil_painted pencil_status_compact visible_column visible_columns no_columns visible_row visible_rows no_rows save_one_tile saved_tiles_with_blanks padding_one padding_many save_all_tiles paste_unchanged copy_select paste_empty paste_select copied_pixel copied_pixels flip_horizontal_sheet flip_horizontal_selection flip_horizontal_gap flip_vertical_sheet flip_vertical_selection flip_vertical_gap rotate_square rotate_left_gap rotate_right_gap rotate_left_sheet rotate_left_selection rotate_right_sheet rotate_right_selection shift_sheet shift_selection shift_gap transform_rectangle removal_warning last_tile_slot resume_import browser_root browser_no_folders browser_no_artwork browser_root_no_folders browser_root_no_artwork library_sets library_source library_colors library_import library_publish library_select library_empty library_clear_search library_none library_original library_changed library_inspect library_name library_publish_name library_required library_copy library_check library_review library_confirm library_artwork library_game project_sets close_tab scroll_tabs resize_browser set_name crop_summary group_rename_cancel group_rename_unchanged group_renamed group_cancel created_with_size resize_cancelled resize_unchanged resize_fits resize_columns_one resize_columns resize_rows_one resize_rows resize_removal resize_limit resize_close_hint resize_apply_hint resize_columns_hint resize_rows_hint rename_cancelled rename_unchanged rename_valid rename_success duplicate_cancelled duplicate_success remove_group_selection zoom_group_selection pose_selection slice_selection slice_padding slice_size slice_hint slice_hint_single slice_count slice_single prefix_cancel prefix_help prefix_required prefix_conflict set_help set_name_full group_name_help swap open_palette select_all gen_tile terrain props pickups hazards material prop pickup hazard piece ground_a ground_b left_edge wall right_edge all_five seed variations count gen_preview ground draft stamp gen_empty gen_recovered gen_picked gen_conflict gen_place gen_fixed gen_strip gen_stack search search_undo search_redo empty_undo empty_redo name import_set original_colors game_zero game_one references review confirm")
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
