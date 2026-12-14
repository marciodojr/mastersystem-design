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

// Run constructs a fresh tree for every invocation. The desktop executable
// supplies open and play without making this package depend on the GUI.
func Run(appName string, args []string, stdout, stderr io.Writer, extra ...*cobra.Command) int {
	root := group(appName, "Build Master System ROMs and manage game assets")
	root.SilenceErrors = true
	root.SilenceUsage = true
	root.SetOut(stdout)
	root.SetErr(stderr)
	root.SetArgs(append([]string{}, args...))
	assets := group("assets", "Generate, import and share game assets")
	assets.AddCommand(generateCommand(), tileSetCommand(), installCommand())
	root.AddCommand(buildCommand(), declarationsCommand(), assets)
	root.AddCommand(extra...)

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

func group(name, short string) *cobra.Command {
	return &cobra.Command{
		Use:   name,
		Short: short,
		Args:  cobra.NoArgs,
		RunE: func(*cobra.Command, []string) error {
			return fmt.Errorf("choose a command")
		},
	}
}

func buildCommand() *cobra.Command {
	var output string
	cmd := &cobra.Command{
		Use:   "build <smsengine.json>",
		Short: "Build a Go ROM project",
		Args:  cobra.ExactArgs(1),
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
		Use:   "asset-declarations <smsengine.json>",
		Short: "Write Go asset declarations",
		Args:  cobra.ExactArgs(1),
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

func generateCommand() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "generate",
		Short: "Generate an asset batch",
		Args:  cobra.NoArgs,
	}
	flags := cmd.Flags()
	theme := flags.String("theme", "grass", "candidate theme: grass or error")
	seed := flags.Uint64("seed", 1, "seed for repeatable candidates")
	count := flags.Int("count", 8, "number of candidates (1–32)")
	output := flags.String("out", "romkit/build/assets", "parent directory for new batches")
	cmd.RunE = func(cmd *cobra.Command, args []string) error {
		dir, err := assetgen.GenerateBatch(*output, *theme, *seed, *count)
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
		Use:   "install-library <directory>",
		Short: "Install the curated library",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			if err := library.Install(args[0]); err != nil {
				return err
			}
			_, err := fmt.Fprintln(cmd.OutOrStdout(), filepath.Clean(args[0]))
			return err
		},
	}
}
