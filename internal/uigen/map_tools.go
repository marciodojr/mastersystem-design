package main

import (
	"bytes"
	"fmt"
	"slices"
	"strings"
)

type toolSection struct {
	ID, Label string
	Height    int
	Collapsed bool
	Controls  []struct{ ID, Label, Icon string }
}

type sectionSpec struct {
	id, controls string
	minimum      int
}

var mapTools = []struct {
	name     string
	sections []sectionSpec
}{
	{"environment", []sectionSpec{
		{"environment_brush", "paint erase", 96},
		{"properties", "solid", 48},
		{"brush_settings", "cell rectangle line fill", 38},
		{"cell_inspector", "clear", 90},
		{"overlay", "low medium high", 32},
	}},
	{"entities", []sectionSpec{
		{"entity_brush", "place move remove", 110},
		{"definitions", "all player pickup", 114},
		{"instance", "move duplicate remove", 120},
		{"placement", "preview names hitboxes", 60},
		{"budget", "", 80},
	}},
	{"select", []sectionSpec{
		{"region", "cell rectangle all clear", 120},
		{"layers", "visual environment entities", 64},
		{"clipboard", "cut copy paste duplicate delete clear", 40},
		{"tile_transforms", "tiles geometry", 72},
		{"attributes", "keep apply", 104},
	}},
	{"inspect", []sectionSpec{{"inspection", "", 172}}},
}

func writeMapTools(out *bytes.Buffer, tools map[string][]toolSection) error {
	if len(tools) != len(mapTools) {
		return fmt.Errorf("tool_inspectors requires %d Map tools", len(mapTools))
	}
	fmt.Fprintln(out, "var mapInspectors = [...][]toolSection{")
	for i, tool := range mapTools {
		sections := tools[tool.name]
		specs := map[string]sectionSpec{}
		for _, s := range tool.sections {
			specs[s.id] = s
		}
		if len(sections) != len(specs) {
			return fmt.Errorf("incomplete %s inspector", tool.name)
		}
		fmt.Fprintf(out, "%d:{\n", i+1)
		for _, s := range sections {
			spec, ok := specs[s.ID]
			if !ok || strings.TrimSpace(s.Label) == "" || s.Height < spec.minimum || s.Height > 400 {
				return fmt.Errorf("invalid or duplicate %s section %q (height %d, minimum %d)", tool.name, s.ID, s.Height, spec.minimum)
			}
			delete(specs, s.ID)
			fmt.Fprintf(out, "{ID:%q,Label:%q,Height:%d,Collapsed:%t,Controls:[]toolControl{", s.ID, s.Label, s.Height, s.Collapsed)
			controls := strings.Fields(spec.controls)
			if len(controls) != len(s.Controls) {
				return fmt.Errorf("%s requires %v", s.ID, controls)
			}
			for _, c := range s.Controls {
				j := slices.Index(controls, c.ID)
				iconRow := s.ID == "clipboard" || s.ID == "entity_brush" || s.ID == "environment_brush"
				if (c.Icon != "") != iconRow || j < 0 || strings.TrimSpace(c.Label) == "" || c.Icon != "" && !slices.Contains(strings.Fields("paint erase inspect place move remove copy cut paste duplicate"), c.Icon) {
					return fmt.Errorf("invalid or duplicate control %q or icon %q in %s", c.ID, c.Icon, s.ID)
				}
				controls = slices.Delete(controls, j, j+1)
				fmt.Fprintf(out, "{ID:%q,Label:%q,Icon:%q},", c.ID, c.Label, c.Icon)
			}
			fmt.Fprintln(out, "}},")
		}
		fmt.Fprintln(out, "},")
	}
	fmt.Fprintln(out, "}")
	return nil
}

func validateMapInputs(children []panelYAMLChild, bindings map[string]panelYAMLBinding) error {
	required := map[string]string{"tile_search": "room.tiles.search", "entity_search": "room.entities.search", "column_input": "room.position.x", "row_input": "room.position.y"}
	for _, child := range children {
		path, ok := required[child.ID]
		if !ok {
			continue
		}
		if child.Type != "text_input" || bindings[child.Binding].Path != path || strings.HasPrefix(path, "room.position.") && child.MaxLength != 2 {
			return fmt.Errorf("invalid Map input %q for %s", child.ID, path)
		}
		delete(required, child.ID)
	}
	if len(required) > 0 {
		return fmt.Errorf("missing Map inputs %v", required)
	}
	return nil
}
