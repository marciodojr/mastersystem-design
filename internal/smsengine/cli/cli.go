// Package cli implements the headless ROM build and asset commands.
package cli

import (
	"errors"
	"flag"
	"fmt"
	"io"
	"path/filepath"

	"github.com/marciodojr/mastersystem-design/internal/romkit/assetgen"
	"github.com/marciodojr/mastersystem-design/internal/romkit/rombuild"
	"github.com/marciodojr/mastersystem-design/romkit/library"
)

func usage(appName string) string {
	return fmt.Sprintf(`Usage: %s <command> [options]

Commands:
  build [-o output.sms] <project> Build a Go ROM project
  asset-declarations <project>    Write Go asset declarations
  assets generate [options]       Generate an asset batch
  assets tileset [options]        Preview, import or place a Tile Set
  assets install-library <dir>    Install the curated library`, appName)
}

// Run executes a CLI command using the supplied public command name.
func Run(appName string, args []string, stdout, stderr io.Writer) int {
	if len(args) == 1 && isHelp(args[0]) {
		fmt.Fprintln(stdout, usage(appName))
		return 0
	}
	if len(args) == 0 {
		fmt.Fprintln(stderr, usage(appName))
		return 2
	}
	switch args[0] {
	case "build":
		flags := flag.NewFlagSet("build", flag.ContinueOnError)
		output := flags.String("o", "romkit/build/game.sms", "output ROM path")
		return runCommand(appName, flags, args[1:], "[-o output.sms] <project>", 1, 1, stdout, stderr, func() error {
			if err := rombuild.Build(flags.Arg(0), *output); err != nil {
				return err
			}
			_, err := fmt.Fprintln(stdout, *output)
			return err
		})
	case "asset-declarations":
		flags := flag.NewFlagSet("asset-declarations", flag.ContinueOnError)
		return runCommand(appName, flags, args[1:], "<project>", 1, 1, stdout, stderr, func() error {
			source, err := rombuild.GoAssetDeclarations(flags.Arg(0))
			if err != nil {
				return err
			}
			_, err = stdout.Write(source)
			return err
		})
	case "assets":
		return runAssets(appName, args[1:], stdout, stderr)
	default:
		fmt.Fprintln(stderr, usage(appName))
		return 2
	}
}

func runAssets(appName string, args []string, stdout, stderr io.Writer) int {
	assetUsage := fmt.Sprintf("Usage: %s assets {generate|tileset|install-library} [options]", appName)
	if len(args) == 1 && isHelp(args[0]) {
		fmt.Fprintln(stdout, assetUsage)
		return 0
	}
	if len(args) == 0 {
		fmt.Fprintln(stderr, assetUsage)
		return 2
	}
	switch args[0] {
	case "tileset":
		return runTileSet(appName, args[1:], stdout, stderr)
	case "generate":
		flags := flag.NewFlagSet("assets generate", flag.ContinueOnError)
		theme := flags.String("theme", "grass", "candidate theme: grass or error")
		seed := flags.Uint64("seed", 1, "seed for repeatable candidates")
		count := flags.Int("count", 8, "number of candidates (1–32)")
		output := flags.String("out", "romkit/build/assets", "parent directory for new batches")
		return runCommand(appName, flags, args[1:], "[options]", 0, 0, stdout, stderr, func() error {
			dir, err := assetgen.GenerateBatch(*output, *theme, *seed, *count)
			if err != nil {
				return err
			}
			_, err = fmt.Fprintln(stdout, dir)
			return err
		})
	case "install-library":
		flags := flag.NewFlagSet("assets install-library", flag.ContinueOnError)
		return runCommand(appName, flags, args[1:], "<directory>", 1, 1, stdout, stderr, func() error {
			if err := library.Install(flags.Arg(0)); err != nil {
				return err
			}
			_, err := fmt.Fprintln(stdout, filepath.Clean(flags.Arg(0)))
			return err
		})
	default:
		fmt.Fprintln(stderr, assetUsage)
		return 2
	}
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
	if err := flags.Parse(args); errors.Is(err, flag.ErrHelp) {
		printUsage(stdout)
		return 0
	} else if err != nil || flags.NArg() < minimum || flags.NArg() > maximum {
		printUsage(stderr)
		return 2
	}
	if err := execute(); err != nil {
		fmt.Fprintf(stderr, "%s %s: %v\n", appName, flags.Name(), err)
		return 1
	}
	return 0
}

func isHelp(option string) bool { return option == "-h" || option == "--help" }
