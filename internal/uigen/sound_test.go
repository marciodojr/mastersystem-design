package main

import (
	"os"
	"strings"
	"testing"
)

func TestSoundConfiguration(t *testing.T) {
	data, err := os.ReadFile("../romkit/soundeditor/ui/sound.yaml")
	if err != nil {
		t.Fatal(err)
	}
	for _, change := range [][2]string{
		{"binding: sound.search", "binding: unknown"},
		{"action: import", "action: publish"},
		{"action: generator", "action: editor"},
		{"browser_height: 110", "browser_height: 20"},
		{"action: loop", "action: preview"},
		{"action: back", "action: save"},
		{"action: up", "action: unknown"},
		{"icon: Save", "icon: missing"},
		{"{effect}", ""},
		{"action: insert", "unknown: insert"},
	} {
		input := strings.Replace(string(data), change[0], change[1], 1)
		if _, err := generateSound([]byte(input)); err == nil {
			t.Errorf("accepted %v", change)
		}
	}
}
