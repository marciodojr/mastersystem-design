package main

import (
	"fmt"
	"go/format"
	"slices"
	"strings"
)

type soundControl struct{ Action, Label, Icon string }
type soundInput struct{ Type, Binding, Placeholder string }
type soundSurface struct {
	Title   string
	Toolbar []soundControl
}

func generateSound(data []byte) ([]byte, error) {
	var c struct {
		Library struct {
			Tabs, Actions []soundControl
			Search, Name  soundInput
		}
		Version                                         int
		ID                                              string
		Modes                                           []soundControl
		InspectorWidth                                  int `yaml:"inspector_width"`
		BrowserHeight                                   int `yaml:"browser_height"`
		Editor, Generator                               soundSurface
		History, Standalone, Effects, Steps, Candidates []soundControl
		Labels                                          map[string]string
		Dialogs                                         map[string]dialogPrompt
	}
	if err := decode(data, &c); err != nil {
		return nil, err
	}
	if c.Version != 1 || c.ID != "sound_editor" || strings.TrimSpace(c.Editor.Title) == "" || strings.TrimSpace(c.Generator.Title) == "" {
		return nil, fmt.Errorf("sound_editor requires version 1 and both view titles")
	}
	var out strings.Builder
	fmt.Fprintf(&out, "%spackage soundeditor\n\nimport \"github.com/marciodojr/mastersystem-design/internal/frontend/ui\"\n\nconst editorTitle=%q\nconst generatorTitle=%q\n", header, c.Editor.Title, c.Generator.Title)
	if c.InspectorWidth < 320 || c.InspectorWidth > 400 || c.BrowserHeight < 100 || c.BrowserHeight > 150 {
		return nil, fmt.Errorf("invalid sound panel dimensions")
	}
	fmt.Fprintf(&out, "const soundInspectorWidth=%d\nconst soundBrowserHeight=%d\n", c.InspectorWidth, c.BrowserHeight)
	for _, g := range []struct {
		name, actions string
		controls      []soundControl
		toolbar       bool
	}{
		{"libraryTabs", "browse publish", c.Library.Tabs, false},
		{"libraryActions", "preview import publish", c.Library.Actions, false},
		{"soundModes", "editor generator library", c.Modes, false},
		{"editorTools", "loop preview restart step from channel zoom_out fit zoom_in", c.Editor.Toolbar, true},
		{"generatorTools", "preview zoom_out fit zoom_in back", c.Generator.Toolbar, true},
		{"historyTools", "undo redo", c.History, true},
		{"projectTools", "save reopen export", c.Standalone, true},
		{"effectControls", "add remove left right", c.Effects, false},
		{"stepControls", "add duplicate remove up down", c.Steps, false},
		{"candidateControls", "batch save_batch approve insert", c.Candidates, false},
	} {
		ids := strings.Fields(g.actions)
		if len(ids) != len(g.controls) {
			return nil, fmt.Errorf("%s requires %v", g.name, ids)
		}
		fmt.Fprintf(&out, "var %s=soundControls{\n", g.name)
		for _, b := range g.controls {
			i := slices.Index(ids, b.Action)
			if i < 0 || strings.TrimSpace(b.Label) == "" {
				return nil, fmt.Errorf("invalid or duplicate %s action %q or empty label", g.name, b.Action)
			}
			if g.toolbar && !slices.Contains([]string{"Loop", "Step", "From", "Channel", "Undo", "Redo", "+", "-", "Fit", "Restart", "Preview", "Back", "Save", "Reopen", "Export"}, b.Icon) || !g.toolbar && b.Icon != "" {
				return nil, fmt.Errorf("invalid %s icon %q", g.name, b.Icon)
			}
			ids = slices.Delete(ids, i, i+1)
			fmt.Fprintf(&out, "{action:%q,label:%q,icon:%q},\n", b.Action, b.Label, b.Icon)
		}
		out.WriteString("}\n")
	}
	for _, field := range []struct {
		key, binding string
		input        soundInput
	}{{"search", "sound.search", c.Library.Search}, {"publication", "sound.publication", c.Library.Name}} {
		if field.input.Type != "text_input" || field.input.Binding != field.binding || strings.TrimSpace(field.input.Placeholder) == "" {
			return nil, fmt.Errorf("invalid sound library %s input", field.key)
		}
		fmt.Fprintf(&out, "const %sPlaceholder=%q\n", field.key, field.input.Placeholder)
	}
	labels := strings.Fields("search publication local shared mute solo rename stop preview_loop hold update periodic white frames period attenuation group role style library batches approved candidates seed previous next")
	if len(c.Labels) != len(labels) {
		return nil, fmt.Errorf("unexpected sound labels")
	}
	out.WriteString("var soundLabels=map[string]string{\n")
	for _, key := range labels {
		if strings.TrimSpace(c.Labels[key]) == "" {
			return nil, fmt.Errorf("missing sound label %q", key)
		}
		fmt.Fprintf(&out, "%q:%q,\n", key, c.Labels[key])
	}
	out.WriteString("}\n")
	if err := writeEditorDialogs(&out, c.Dialogs, "{effect}"); err != nil {
		return nil, err
	}
	return format.Source([]byte(out.String()))
}
