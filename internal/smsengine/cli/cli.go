// Package cli implements the display-free ROM build and asset commands.
package cli

import (
	"fmt"
	"io"
	"path/filepath"

	"github.com/spf13/cobra"

	"github.com/marciodojr/mastersystem-design/internal/romkit/assetgen"
	"github.com/marciodojr/mastersystem-design/internal/romkit/rombuild"
	"github.com/marciodojr/mastersystem-design/romkit/library"
)

// Desktop supplies the graphical commands without importing the frontend.
type Desktop struct {
	Open, Play *cobra.Command
}

// Run constructs a fresh tree for every invocation. The desktop executable
// supplies open and play without making this package depend on the GUI.
func Run(appName string, args []string, stdout, stderr io.Writer, desktop ...Desktop) int {
	root := newRoot(appName, desktop...)
	root.SilenceErrors = true
	root.SilenceUsage = true
	root.SetOut(stdout)
	root.SetErr(stderr)
	root.SetArgs(append([]string{}, args...))

	// Cobra validates flags and positional arguments before calling pre-run.
	// Keep invocation errors (2) distinct from operational failures (1).
	code := 2
	root.PersistentPreRun = func(cmd *cobra.Command, _ []string) {
		if !cmd.HasSubCommands() {
			code = 1
		}
	}
	cmd, err := root.ExecuteC()
	if err == nil {
		return 0
	}
	fmt.Fprintf(stderr, "%s: %v\n", cmd.CommandPath(), err)
	if code == 2 {
		fmt.Fprint(stderr, cmd.UsageString())
	}
	return code
}

func newRoot(name string, desktop ...Desktop) *cobra.Command {
	root := group(name, "Build Master System ROMs and manage game assets",
		"Choose a resource, then an action. Use --help at any level for inputs and outputs. Commands print results to stdout and diagnostics to stderr. Exit codes are 0 for success, 2 for invalid usage and 1 for execution failures.")
	// Let Cobra reject unknown root commands before processing --help.
	root.Args = nil
	rom := group("rom", "Work with cartridges", "Build a cartridge from a project manifest. The desktop executable also plays existing .sms files.")
	project := group("project", "Work with SMS Engine projects", "Generate Go declarations from smsengine.json. The desktop executable also opens project folders in the workspace.")
	rom.AddCommand(buildCommand())
	project.AddCommand(declarationsCommand())
	for _, d := range desktop {
		project.AddCommand(d.Open)
		rom.AddCommand(d.Play)
	}
	sets := group("tilesets", "Create and use project Tile Sets", "Generate terrain candidates, convert artwork, inspect a saved sheet or place it on a map. Use library tilesets to exchange sheets between projects.")
	sets.AddCommand(patternsCommand(), generateCommand("grass", "Grass terrain", "editable tile projects and PNG previews"), sheetCommand(convert), sheetCommand(inspect), sheetCommand(place))
	sounds := group("sounds", "Create PSG sound effects", "Generate reproducible batches of candidate effects for review in the Sound editor.")
	sounds.AddCommand(generateCommand("error", "Error sound", "editable PSG effect projects"))
	palettes := group("palettes", "Create Master System palettes", "Generate a 16-color terrain palette as JSON. Use library palettes publish to share a reviewed palette.")
	palettes.AddCommand(paletteCommand())
	lib := group("library", "Manage a local asset library", "Install the bundled catalog or exchange assets with a library directory shared by multiple projects.")
	libSets := group("tilesets", "Exchange Tile Sets", "Publish project patterns or import a snapshot together with its matching layout. Review the preview before applying either operation.")
	libSets.AddCommand(sheetCommand(publish), sheetCommand(importSet))
	libPalettes := group("palettes", "Share palettes", "Publish an ordered sequence of 16 colors to the local library for reuse in the workspace.")
	libPalettes.AddCommand(publishPaletteCommand())
	lib.AddCommand(installCommand(), libSets, libPalettes)
	root.AddCommand(rom, project, sets, sounds, palettes, lib)
	qualifyExamples(root)
	return root
}

// Qualify example arguments after registration so help uses the actual executable and scope.
func qualifyExamples(cmd *cobra.Command) {
	if cmd.Example != "" {
		cmd.Example = "  " + cmd.CommandPath() + " " + cmd.Example
	}
	for _, child := range cmd.Commands() {
		qualifyExamples(child)
	}
}

func group(name, short, long string) *cobra.Command {
	return &cobra.Command{
		Use:   name,
		Short: short,
		Long:  long,
		Args:  cobra.NoArgs,
		RunE: func(*cobra.Command, []string) error {
			return fmt.Errorf("choose a command")
		},
	}
}

func buildCommand() *cobra.Command {
	var output string
	cmd := &cobra.Command{
		Example: "smsengine.json --output game.sms",
		Use:     "build <smsengine.json>",
		Short:   "Build a Go ROM project",
		Long:    "Compile the Go sources and assets referenced by smsengine.json into a .sms cartridge. The build writes the ROM to --output and prints its path. Use rom play in the desktop executable to run it.",
		Args:    cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			if err := rombuild.Build(args[0], output); err != nil {
				return err
			}
			_, err := fmt.Fprintln(cmd.OutOrStdout(), output)
			return err
		},
	}
	cmd.Flags().StringVarP(&output, "output", "o", "romkit/build/game.sms", "ROM output path")
	return cmd
}

func declarationsCommand() *cobra.Command {
	return &cobra.Command{
		Example: "smsengine.json > cmd/manifest_assets.go",
		Use:     "declarations <smsengine.json>",
		Short:   "Write Go asset declarations",
		Long:    "Read the project manifest and print Go source for its asset references to stdout. Redirect the result to cmd/manifest_assets.go in the project when regenerating declarations.",
		Args:    cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			source, err := rombuild.GoAssetDeclarations(args[0])
			if err != nil {
				return err
			}
			_, err = cmd.OutOrStdout().Write(source)
			return err
		},
	}
}

func generateCommand(theme, label, contents string) *cobra.Command {
	cmd := &cobra.Command{
		Example: "--seed 42 --count 8",
		Use:     "generate",
		Short:   "Generate a batch of " + label + " candidates",
		Long:    "Generate " + contents + " using the " + label + " recipe. Repeat the seed and count to reproduce the candidates. Each run creates a fresh directory under --out with a batch manifest and prints its path. The project stays unchanged.",
		Args:    cobra.NoArgs,
	}
	flags := cmd.Flags()
	seed := flags.Uint64("seed", 1, "seed for repeatable candidates")
	count := flags.Int("count", 8, "number of candidates (1–32)")
	output := flags.String("out", "romkit/build/assets", "parent directory for new batches")
	cmd.RunE = func(cmd *cobra.Command, args []string) error {
		dir, err := assetgen.GenerateBatch(*output, theme, *seed, *count)
		if err != nil {
			return err
		}
		_, err = fmt.Fprintln(cmd.OutOrStdout(), dir)
		return err
	}
	return cmd
}

func installCommand() *cobra.Command {
	return &cobra.Command{
		Example: "./asset-library",
		Use:     "install <directory>",
		Short:   "Install the curated library",
		Long:    "Copy the bundled catalog to a new directory and print its path. Existing destinations are preserved. Pass this directory to project open --library-dir in the desktop executable.",
		Args:    cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			if err := library.Install(args[0]); err != nil {
				return err
			}
			_, err := fmt.Fprintln(cmd.OutOrStdout(), filepath.Clean(args[0]))
			return err
		},
	}
}
