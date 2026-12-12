package main

import (
	"os"
	"testing"

	"gopkg.in/yaml.v3"
)

func TestSessionViews(t *testing.T) {
	data, err := os.ReadFile("../smsengine/ui/workspaces/session.yaml")
	if err != nil {
		t.Fatal(err)
	}
	for name, mutate := range map[string]func(*sessionViews){
		"playback reference": func(c *sessionViews) { c.Emulator.Content = "unknown" },
		"toolbar":            func(c *sessionViews) { c.Emulator.Toolbar = "map_toolbar" },
		"default":            func(c *sessionViews) { c.Log.Filter.Default = "unknown" },
		"duplicate":          func(c *sessionViews) { c.Log.Filter.Options[0] = c.Log.Filter.Options[1] },
		"binding":            func(c *sessionViews) { c.Log.Filter.Binding = "log.title" },
		"missing option":     func(c *sessionViews) { c.Log.Filter.Options = c.Log.Filter.Options[1:] },
		"missing scrollbar":  func(c *sessionViews) { c.Log.ScrollbarWidth = 0 },
		"folder input":       func(c *sessionViews) { c.Dialogs.Folder.Field.Type = "button" },
		"dialog label":       func(c *sessionViews) { c.Dialogs.Replace.Confirm = " " },
	} {
		t.Run(name, func(t *testing.T) {
			var bad sessionViews
			if err := decode(data, &bad); err != nil {
				t.Fatal(err)
			}
			mutate(&bad)
			input, err := yaml.Marshal(bad)
			if err != nil {
				t.Fatal(err)
			}
			if _, err := generateSession(input); err == nil {
				t.Fatal("invalid session config accepted")
			}
		})
	}
}
