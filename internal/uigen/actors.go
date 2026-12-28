package main

import (
	"fmt"
	"go/format"
	"slices"
	"strings"
)

type actorButton struct {
	Action, Label, Hint, Icon string
	ActiveLabel               string `yaml:"active_label"`
	ActiveIcon                string `yaml:"active_icon"`
}

type actorView struct {
	Eventfields                      []actorButton
	Collection                       []actorButton
	Generator                        []actorButton
	Tools                            []actorButton
	Title, Status, Inspector, Search string
	ModeHint                         string `yaml:"mode_hint"`
	GroupSearch                      string `yaml:"group_search"`
	EmptyLibrary                     string `yaml:"empty_library"`
	NoMatches                        string `yaml:"no_matches"`

	Sections []string
	Canvas   canvasUse
	Controls []actorButton
}

func writeActorButtons(out *strings.Builder, buttons []actorButton, actions ...string) error {
	if len(buttons) != len(actions) {
		return fmt.Errorf("expected actions %v", actions)
	}
	seen := map[string]bool{}
	out.WriteString("[]Control{\n")
	for _, b := range buttons {
		if !slices.Contains(actions, b.Action) || seen[b.Action] || strings.TrimSpace(b.Label) == "" {
			return fmt.Errorf("invalid or duplicate action %q or missing label", b.Action)
		}
		if (b.Action == "play") != (strings.TrimSpace(b.ActiveLabel) != "") {
			return fmt.Errorf("only play requires an active_label")
		}
		if (b.Action == "play") != (strings.TrimSpace(b.ActiveIcon) != "") {
			return fmt.Errorf("only play requires an active_icon")
		}
		switch b.Action {
		case "preview", "hitbox", "center", "save_entity", "snap", "move_pose", "select_parts", "save_sprite",
			"sets", "generate", "onion", "skin", "bounds",
			"restart", "previous", "play", "next", "last", "loop", "speed",
			"earlier", "later", "duplicate", "remove", "farther", "closer", "close_timeline":
			if strings.TrimSpace(b.Icon) == "" || strings.TrimSpace(b.Hint) == "" {
				return fmt.Errorf("action %q requires an icon and hint", b.Action)
			}
		}
		seen[b.Action] = true
		fmt.Fprintf(out, "{Action:%q,Label:%q,ActiveLabel:%q,Hint:%q", b.Action, b.Label, b.ActiveLabel, b.Hint)
		if b.Icon != "" {
			fmt.Fprintf(out, ",Icon:%q", b.Icon)
		}
		if b.ActiveIcon != "" {
			fmt.Fprintf(out, ",ActiveIcon:%q", b.ActiveIcon)
		}
		out.WriteString("},\n")
	}
	out.WriteString("}")
	return nil
}

func generateActors(data []byte) ([]byte, error) {
	var config struct {
		Version                       int
		ID                            string
		Library                       []actorButton
		Sprites, Animations, Entities actorView
	}
	if err := decode(data, &config); err != nil {
		return nil, err
	}
	if config.Version != 1 || config.ID != "actor_workspaces" {
		return nil, fmt.Errorf("expected version 1 and ID actor_workspaces")
	}
	for _, b := range config.Library {
		if strings.TrimSpace(b.Icon) == "" {
			return nil, fmt.Errorf("library: missing icon for %s", b.Action)
		}
	}
	if strings.TrimSpace(config.Sprites.GroupSearch) == "" {
		return nil, fmt.Errorf("sprites requires group_search")
	}
	var out strings.Builder
	out.WriteString(header + "package actorview\n\nimport \"github.com/marciodojr/mastersystem-design/internal/frontend/ui\"\n\nvar ActorLibrary = ")
	if err := writeActorButtons(&out, config.Library, "create", "copy", "rename", "delete"); err != nil {
		return nil, fmt.Errorf("library: %w", err)
	}
	for _, entry := range []struct {
		name, content string
		view          actorView
		actions       []string
	}{
		{"Sprite", "sprite_canvas", config.Sprites, []string{"groups", "tiles", "snap", "move_pose", "select_parts", "fit", "edit", "save_sprite"}},
		{"Animation", "animation_canvas", config.Animations, []string{"generate", "play", "restart", "loop", "remove", "duration", "earlier", "later", "previous", "next", "last", "speed", "duplicate", "farther", "closer", "close_timeline", "anchor", "default", "offset", "reset"}},
		{"Entity", "entity_canvas", config.Entities, []string{"save_entity", "kind", "graphic", "x", "y", "width", "height", "effect", "value"}},
	} {
		v := entry.view
		if strings.TrimSpace(v.Title) == "" || strings.TrimSpace(v.Status) == "" || strings.TrimSpace(v.Inspector) == "" {
			return nil, fmt.Errorf("%s requires title, status and inspector", entry.name)
		}
		canvas, err := v.Canvas.expression(entry.content)
		if err != nil {
			return nil, fmt.Errorf("%s: %w", entry.name, err)
		}
		fmt.Fprintf(&out, "\n\nvar %sView = Definition{Kind:%s,\nTitle:%q,Status:%q,Inspector:%q,\nCanvas:%s,\n", entry.name, entry.name, v.Title, v.Status, v.Inspector, canvas)
		empty, none := strings.TrimSpace(v.EmptyLibrary), strings.TrimSpace(v.NoMatches)
		if empty == "" || none == "" || empty == none {
			return nil, fmt.Errorf("%s requires distinct empty_library and no_matches captions", entry.name)
		}
		fmt.Fprintf(&out, "EmptyLibrary:%q,NoMatches:%q,\n", v.EmptyLibrary, v.NoMatches)
		count := 2
		if entry.name == "Sprite" {
			count = 1
		} else if entry.name == "Entity" {
			count = 3
		}
		if len(v.Sections) != count || slices.ContainsFunc(v.Sections, func(s string) bool { return strings.TrimSpace(s) == "" }) || strings.TrimSpace(v.Search) == "" || strings.TrimSpace(v.ModeHint) == "" {
			return nil, fmt.Errorf("%s requires %d additional section labels, search and mode_hint", entry.name, count)
		}
		fmt.Fprintf(&out, "Sections:%#v, Search:%q,ModeHint:%q,GroupSearch:%q,\n", append([]string{v.Inspector}, v.Sections...), v.Search, v.ModeHint, v.GroupSearch)
		if entry.name == "Entity" {
			if strings.TrimSpace(v.GroupSearch) == "" {
				return nil, fmt.Errorf("entity requires group_search")
			}
			out.WriteString("Tools:")
			if err := writeActorButtons(&out, v.Tools, "preview", "hitbox", "center", "previous", "play", "next"); err != nil {
				return nil, fmt.Errorf("entity tools: %w", err)
			}
			out.WriteString(",\n")
		}
		if entry.name == "Animation" {
			for _, section := range []struct {
				name     string
				controls []actorButton
				actions  []string
			}{
				{"Tools", v.Tools, []string{"onion", "skin", "bounds", "sets"}},
				{"Generator", v.Generator, []string{"name", "ticks", "target", "order", "pattern", "mode", "anchor", "swap", "template", "set", "directions", "save_template"}},
				{"Collection", v.Collection, []string{"make_set", "rename_set", "move", "clone_set", "sync", "drop_set"}},
				{"Eventfields", v.Eventfields, []string{"event_name", "parameter", "binding"}},
			} {
				out.WriteString(section.name + ":")
				if err := writeActorButtons(&out, section.controls, section.actions...); err != nil {
					return nil, fmt.Errorf("animation %s: %w", section.name, err)
				}
				out.WriteString(",\n")
			}
		}
		out.WriteString("Controls:")
		if err := writeActorButtons(&out, v.Controls, entry.actions...); err != nil {
			return nil, fmt.Errorf("%s: %w", entry.name, err)
		}
		out.WriteString(",\n}\n")
	}
	return format.Source([]byte(out.String()))
}
