package main

import (
	"fmt"
	"go/format"
	"slices"
	"strings"
)

type actorButton struct {
	Action, Label string
	ActiveLabel   string `yaml:"active_label"`
}

type actorView struct {
	Title, Status, Inspector string
	Canvas                   canvasUse
	Controls                 []actorButton
}

func writeActorButtons(out *strings.Builder, buttons []actorButton, actions ...string) error {
	if len(buttons) != len(actions) {
		return fmt.Errorf("expected actions %v", actions)
	}
	seen := map[string]bool{}
	out.WriteString("[]actorview.Control{\n")
	for _, b := range buttons {
		if !slices.Contains(actions, b.Action) || seen[b.Action] || strings.TrimSpace(b.Label) == "" {
			return fmt.Errorf("invalid or duplicate action %q or missing label", b.Action)
		}
		if (b.Action == "play") != (strings.TrimSpace(b.ActiveLabel) != "") {
			return fmt.Errorf("only play requires an active_label")
		}
		seen[b.Action] = true
		fmt.Fprintf(out, "{Action:%q,Label:%q,ActiveLabel:%q},\n", b.Action, b.Label, b.ActiveLabel)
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
	var out strings.Builder
	out.WriteString(header + "package editor\n\nimport (\"github.com/marciodojr/mastersystem-design/internal/frontend/ui\"; \"github.com/marciodojr/mastersystem-design/internal/smsengine/gui/editor/actorview\")\n\nvar generatedActorLibrary = ")
	if err := writeActorButtons(&out, config.Library, "create", "copy", "rename", "delete"); err != nil {
		return nil, fmt.Errorf("library: %w", err)
	}
	for _, entry := range []struct {
		name, content string
		view          actorView
		actions       []string
	}{
		{"Sprite", "sprite_canvas", config.Sprites, []string{"snap", "set_origin", "previous", "next", "offset", "origin"}},
		{"Animation", "animation_canvas", config.Animations, []string{"play", "restart", "loop", "add", "remove", "duration", "earlier", "later", "cycle_sprite"}},
		{"Entity", "entity_canvas", config.Entities, []string{"kind", "hitbox", "effect", "value"}},
	} {
		v := entry.view
		if strings.TrimSpace(v.Title) == "" || strings.TrimSpace(v.Status) == "" || strings.TrimSpace(v.Inspector) == "" {
			return nil, fmt.Errorf("%s requires title, status and inspector", entry.name)
		}
		canvas, err := v.Canvas.expression(entry.content)
		if err != nil {
			return nil, fmt.Errorf("%s: %w", entry.name, err)
		}
		fmt.Fprintf(&out, "\n\nvar generated%sView = actorview.Definition{Kind:actorview.%s,\nTitle:%q,Status:%q,Inspector:%q,\nCanvas:%s,\nControls:", entry.name, entry.name, v.Title, v.Status, v.Inspector, canvas)
		if err := writeActorButtons(&out, v.Controls, entry.actions...); err != nil {
			return nil, fmt.Errorf("%s: %w", entry.name, err)
		}
		out.WriteString(",\n}\n")
	}
	return format.Source([]byte(out.String()))
}
