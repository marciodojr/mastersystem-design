package cli

import (
	"bytes"
	"path/filepath"
	"strings"
	"testing"

	"github.com/spf13/cobra"

	"github.com/marciodojr/mastersystem-design/internal/romkit/assetlibrary"
)

func TestRunHelpAndUnknownCommands(t *testing.T) {
	for _, test := range []struct {
		name string
		args []string
		code int
		out  string
	}{
		{"tilesets without command", []string{"tilesets"}, 2, "choose a command"},
		{"legacy generation", []string{"tilesets", "generate", "-seed", "42"}, 2, "unknown shorthand"},
		{"legacy import", []string{"tilesets", "convert", "-source", "art.png", "project.json"}, 2, "unknown shorthand"},
		{"legacy coordinate", []string{"tilesets", "convert", "project.json", "-x", "2"}, 2, "unknown shorthand"},
		{"output flags", []string{"rom", "build", "--help"}, 0, "-o, --output"},
		{"completion", []string{"completion", "bash"}, 0, "smsengine-cli"},
		{"help", []string{"--help"}, 0, "Usage:\n  smsengine-cli"},
		{"no arguments", nil, 2, "Usage:\n  smsengine-cli"},
		{"unknown command", []string{"open"}, 2, "Usage:\n  smsengine-cli"},
		{"build help", []string{"rom", "build", "-h"}, 0, "Usage:\n  smsengine-cli rom build"},
	} {
		t.Run(test.name, func(t *testing.T) {
			var stdout, stderr bytes.Buffer
			got := Run("smsengine-cli", test.args, &stdout, &stderr)
			output := stdout.String()
			if test.code != 0 {
				output = stderr.String()
			}
			if got != test.code || !strings.Contains(output, test.out) {
				t.Fatalf("run(%q) = %d, stdout=%q stderr=%q", test.args, got, &stdout, &stderr)
			}
		})
	}
}

func TestCommandTree(t *testing.T) {
	var check func(*cobra.Command)
	check = func(c *cobra.Command) {
		if !c.HasSubCommands() && !strings.HasPrefix(c.Example, "  "+c.CommandPath()+" ") {
			t.Errorf("missing example for %s", c.CommandPath())
		}
		if len(c.Aliases) != 0 || c.Long == "" || c.Long == c.Short {
			t.Errorf("check descriptions and aliases for %s", c.CommandPath())
		}
		for _, child := range c.Commands() {
			check(child)
		}
	}
	check(newRoot("smsengine-cli"))
}

func TestRemovedPathsAndWrongScope(t *testing.T) {
	for _, line := range []string{"build --help", "assets generate", "assets install-library", "assets tileset", "build", "asset-declarations", "open", "play", "tilesets inspect --apply token", "tilesets place --source file", "tilesets convert --publish dir", "library tilesets publish --layer base", "sounds generate --theme grass", "library palettes publish file"} {
		var out, diagnostic bytes.Buffer
		if code := Run("smsengine-cli", strings.Fields(line), &out, &diagnostic); code != 2 || out.Len() != 0 || diagnostic.Len() == 0 {
			t.Errorf("%s: %d %s %s", line, code, &out, &diagnostic)
		}
	}
}

func TestPalettes(t *testing.T) {
	run := func(args ...string) []byte {
		t.Helper()
		var out, diagnostic bytes.Buffer
		if code := Run("smsengine-cli", args, &out, &diagnostic); code != 0 {
			t.Fatalf("%v: %s", args, &diagnostic)
		}
		return out.Bytes()
	}
	dir := t.TempDir()
	lib := assetlibrary.Library{Dir: dir}
	file := filepath.Join(t.TempDir(), "stone.json")
	saveFile(t, file, run("palettes", "generate", "--material", "stone", "--name", "Dungeon"))
	for range 2 {
		run("library", "palettes", "publish", file, "--library", dir)
	}
	entries, err := lib.Palettes()
	if err != nil || len(entries) != 1 || entries[0].Name != "Dungeon" {
		t.Fatal(entries, err)
	}
	colors, err := lib.LoadPalette(entries[0])
	if err != nil || colors[2] != 0x29 {
		t.Fatal(colors, err)
	}
	path := example(t, "grimoires")
	before := readFile(t, path)
	palette := project(t, path).Palettes.Assets[0]
	run("library", "palettes", "publish", path, "--name", palette.Name, "--library", dir)
	entries, err = lib.Palettes()
	if err != nil || len(entries) != 2 || !bytes.Equal(before, readFile(t, path)) {
		t.Fatal(entries, err)
	}
}
