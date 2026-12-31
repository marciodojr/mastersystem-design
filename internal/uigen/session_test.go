package main

import (
	"bytes"
	"testing"

	"gopkg.in/yaml.v3"
)

func TestSessionViews(t *testing.T) {
	data, err := compilerInput("session")
	if err != nil {
		t.Fatal(err)
	}
	for name, mutate := range map[string]func(*sessionViews){
		"playback reference":       func(c *sessionViews) { c.Emulator.Content = "unknown" },
		"toolbar":                  func(c *sessionViews) { c.Emulator.Toolbar = "map_toolbar" },
		"default":                  func(c *sessionViews) { c.Log.Filter.Default = "unknown" },
		"duplicate":                func(c *sessionViews) { c.Log.Filter.Options[0] = c.Log.Filter.Options[1] },
		"binding":                  func(c *sessionViews) { c.Log.Filter.Binding = "log.title" },
		"empty all label":          func(c *sessionViews) { c.Log.Filter.AllLabel = " " },
		"missing option":           func(c *sessionViews) { c.Log.Filter.Options = c.Log.Filter.Options[1:] },
		"missing scrollbar":        func(c *sessionViews) { c.Log.ScrollbarWidth = 0 },
		"folder input":             func(c *sessionViews) { c.Dialogs.Folder.Field.Type = "button" },
		"dialog label":             func(c *sessionViews) { c.Dialogs.Replace.Confirm = " " },
		"invalid release":          func(c *sessionViews) { c.Dialogs.Welcome.Version = "latest" },
		"missing summary":          func(c *sessionViews) { c.Dialogs.Welcome.Highlights[0].Message = "" },
		"invalid Tidewatch lesson": func(c *sessionViews) { c.Dialogs.Welcome.TidePages[0] = "../outside" },
		"missing Tidewatch lesson": func(c *sessionViews) { c.Dialogs.Welcome.TidePages = nil },
		"invalid lesson":           func(c *sessionViews) { c.Dialogs.Welcome.Pages[0] = "../outside" },
		"invalid color":            func(c *sessionViews) { c.Dialogs.Welcome.Colors["Base"] = "invalid" },
		"missing icon category":    func(c *sessionViews) { c.Dialogs.Welcome.Icons = c.Dialogs.Welcome.Icons[1:] },
		"short icon row":           func(c *sessionViews) { c.Dialogs.Welcome.Icons[0] = c.Dialogs.Welcome.Icons[0][:8] },
		"duplicate icon":           func(c *sessionViews) { c.Dialogs.Welcome.Icons[0][1] = c.Dialogs.Welcome.Icons[1][2] },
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

func TestSessionLogSelectionModes(t *testing.T) {
	data, err := compilerInput("session")
	if err != nil {
		t.Fatal(err)
	}
	var c sessionViews
	if err := decode(data, &c); err != nil {
		t.Fatal(err)
	}
	c.Log.Filter.Default = c.Log.Filter.Options[1].ID
	for _, mode := range []bool{false, true} {
		c.Log.Filter.MultiSelect = mode
		input, err := yaml.Marshal(c)
		if err != nil {
			t.Fatal(err)
		}
		got, err := generateSession(input)
		if err != nil {
			t.Fatal(err)
		}
		compact := bytes.Join(bytes.Fields(got), nil)
		if bytes.Contains(compact, []byte("LogMultiSelect=true")) != mode || !bytes.Contains(compact, []byte("DefaultLogFilter=[...]bool{false,true,false,false,false}")) {
			t.Fatalf("incorrect generated selection: %s", got)
		}
	}
}
