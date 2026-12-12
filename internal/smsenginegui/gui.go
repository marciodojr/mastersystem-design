// Package smsenginegui implements the workspace, editors, gallery, and playback.
package smsenginegui

import (
	"flag"
	"fmt"
	"io"
	"strings"

	"github.com/marciodojr/mastersystem-design/internal/frontend"
	"github.com/marciodojr/mastersystem-design/internal/frontend/gallery"
	"github.com/marciodojr/mastersystem-design/internal/romkit/assetlibrary"
	"github.com/marciodojr/mastersystem-design/internal/romkit/soundeditor"
	"github.com/marciodojr/mastersystem-design/internal/romkit/tileeditor"
	"github.com/marciodojr/mastersystem-design/internal/smsengine"
	"os/exec"
)

func usage(appName string) string {
	return fmt.Sprintf(`Usage: %s <command> [options]

Commands:
  workspace <folder> Open or create a ROM development workspace
  validate-ui        Validate GUI YAML and generated Go definitions
  gallery            Open the Component Gallery
  play <rom-file>    Play a cartridge
  tiles [options]    Open the tile editor
  sound [options]    Open the sound editor`, appName)
}

// Run executes a GUI command using the supplied public command name.
func Run(appName string, args []string, stdout, stderr io.Writer) int {
	if len(args) == 1 && (args[0] == "-h" || args[0] == "--help") {
		fmt.Fprintln(stdout, usage(appName))
		return 0
	}
	if len(args) > 0 {
		switch args[0] {
		case "validate-ui":
			if len(args) != 1 {
				fmt.Fprintln(stderr, "Usage: smsengine-gui validate-ui")
				return 2
			}
			for _, item := range []struct{ kind, input, output string }{
				{"theme", "internal/frontend/ui/theme.yaml", "internal/frontend/ui/theme_gen.go"},
				{"toolbar", "internal/smsengine/ui/emulator-toolbar.yaml", "internal/smsengine/ui_config_gen.go"},
				{"map-toolbar", "internal/smsengine/ui/toolbars/map.yaml", "internal/smsengine/map_toolbar_config_gen.go"},
				{"shell", "internal/smsengine/ui/shell.yaml", "internal/smsengine/shell_config_gen.go"},
				{"workspace", "internal/smsengine/ui/workspaces/map.yaml", "internal/smsengine/workspace_config_gen.go"},
				{"panel", "internal/smsengine/ui/panels/map-inspector.yaml", "internal/smsengine/panel_config_gen.go"},
				{"layout", "internal/smsengine/ui/layouts/map-body.yaml", "internal/smsengine/layout_config_gen.go"},
				{"tile-modes", "internal/romkit/tileeditor/ui/modes.yaml", "internal/romkit/tileeditor/modes_gen.go"},
			} {
				cmd := exec.Command("go", "run", "./internal/uigen", "-check", item.kind, item.input, item.output)
				cmd.Stdout, cmd.Stderr = stdout, stderr
				if err := cmd.Run(); err != nil {
					return 1
				}
			}
			fmt.Fprintln(stdout, "GUI YAML and generated Go files are current")
			return 0
		case "workspace":
			flags := flag.NewFlagSet("workspace", flag.ContinueOnError)
			libraryDir := flags.String("library-dir", "", "shared asset library directory")
			return runCommand(appName, flags, args[1:], "<folder>", 1, 1, stdout, stderr, func() error { return smsengine.Run(flags.Arg(0), *libraryDir) })
		case "gallery":
			flags := flag.NewFlagSet("gallery", flag.ContinueOnError)
			return runCommand(appName, flags, args[1:], "", 0, 0, stdout, stderr, gallery.Run)
		case "play":
			return runPlay(appName, args[1:], stdout, stderr)
		case "tiles":
			flags := flag.NewFlagSet("tiles", flag.ContinueOnError)
			project := flags.String("project", "romkit/build/tile-project.json", "tile project to open or create")
			export := flags.String("export-dir", "", "directory for export snapshots (default: project directory)")
			preview := flags.String("preview-layout", "", "terrain batch manifest to use for the live room preview")
			catalog := flags.String("library-dir", "", "shared asset library directory")
			return runCommand(appName, flags, args[1:], "[options]", 0, 0, stdout, stderr, func() error { return tileeditor.Run(*project, *export, *preview, *catalog) })
		case "sound":
			flags := flag.NewFlagSet("sound", flag.ContinueOnError)
			project := flags.String("project", "romkit/build/sound-project.json", "sound project to open or create")
			export := flags.String("export-dir", "", "directory for PSG exports (default: project directory)")
			batch := flags.String("batch-dir", "romkit/build/sound-batches", "shared directory for generated sound batches")
			catalog := flags.String("library-dir", assetlibrary.DefaultDir, "shared curated asset library")
			return runCommand(appName, flags, args[1:], "[options]", 0, 0, stdout, stderr, func() error { return soundeditor.Run(*project, *export, *batch, *catalog) })
		}
	}
	fmt.Fprintln(stderr, usage(appName))
	return 2
}

func runPlay(appName string, args []string, stdout, stderr io.Writer) int {
	playUsage := fmt.Sprintf("Usage: %s play <rom-file>", appName)
	if len(args) == 1 && (args[0] == "-h" || args[0] == "--help") {
		fmt.Fprintln(stdout, playUsage)
		return 0
	}
	if len(args) != 1 || strings.HasPrefix(args[0], "-") {
		fmt.Fprintln(stderr, playUsage)
		return 2
	}
	machine, err := frontend.OpenROM(args[0])
	if err != nil {
		fmt.Fprintf(stderr, "%s: %v\n", appName, err)
		return 1
	}
	if err := frontend.Run(machine, "SMS Engine — Play"); err != nil {
		fmt.Fprintf(stderr, "%s: start playback: %v\n", appName, err)
		return 1
	}
	return 0
}

func runCommand(appName string, flags *flag.FlagSet, args []string, operands string, minimum, maximum int, stdout, stderr io.Writer, execute func() error) int {
	flags.SetOutput(stderr)
	flags.Usage = func() {}
	printUsage := func(output io.Writer) {
		usageLine := fmt.Sprintf("Usage: %s %s", appName, flags.Name())
		if operands != "" {
			usageLine += " " + operands
		}
		fmt.Fprintln(output, usageLine)
		flags.SetOutput(output)
		flags.PrintDefaults()
	}
	if err := flags.Parse(args); err != nil {
		if err == flag.ErrHelp {
			printUsage(stdout)
			return 0
		}
		printUsage(stderr)
		return 2
	}
	if flags.NArg() < minimum || flags.NArg() > maximum {
		printUsage(stderr)
		return 2
	}
	if err := execute(); err != nil {
		fmt.Fprintf(stderr, "%s %s: %v\n", appName, flags.Name(), err)
		return 1
	}
	return 0
}
