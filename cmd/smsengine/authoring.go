package main

import (
	"errors"
	"flag"
	"fmt"
	"io"
	"path/filepath"

	"github.com/marciodojr/mastersystem-design/internal/romkit/assetgen"
	"github.com/marciodojr/mastersystem-design/internal/romkit/assetlibrary"
	"github.com/marciodojr/mastersystem-design/internal/romkit/rombuild"
	"github.com/marciodojr/mastersystem-design/internal/romkit/soundeditor"
	"github.com/marciodojr/mastersystem-design/internal/romkit/tileeditor"
	"github.com/marciodojr/mastersystem-design/romkit/library"
)

func runAuthoring(args []string, stdout, stderr io.Writer) int {
	switch args[0] {
	case "build":
		flags := flag.NewFlagSet("build", flag.ContinueOnError)
		output := flags.String("o", "romkit/build/game.sms", "output ROM path")
		return runCommand(flags, args[1:], "[-o output.sms] <project>", 1, 1, stdout, stderr, func() error {
			if err := rombuild.Build(flags.Arg(0), *output); err != nil {
				return err
			}
			_, err := fmt.Fprintln(stdout, *output)
			return err
		})
	case "asset-declarations":
		flags := flag.NewFlagSet("asset-declarations", flag.ContinueOnError)
		return runCommand(flags, args[1:], "<project>", 1, 1, stdout, stderr, func() error {
			source, err := rombuild.GoAssetDeclarations(flags.Arg(0))
			if err != nil {
				return err
			}
			_, err = stdout.Write(source)
			return err
		})
	case "tiles":
		flags := flag.NewFlagSet("tiles", flag.ContinueOnError)
		project := flags.String("project", "romkit/build/tile-project.json", "tile project to open or create")
		export := flags.String("export-dir", "", "directory for export snapshots (default: project directory)")
		preview := flags.String("preview-layout", "", "terrain batch manifest to use for the live room preview")
		catalog := flags.String("library-dir", assetlibrary.DefaultDir, "shared curated asset library")
		return runCommand(flags, args[1:], "[options]", 0, 0, stdout, stderr, func() error {
			return tileeditor.Run(*project, *export, *preview, *catalog)
		})
	case "sound":
		flags := flag.NewFlagSet("sound", flag.ContinueOnError)
		project := flags.String("project", "romkit/build/sound-project.json", "sound project to open or create")
		export := flags.String("export-dir", "", "directory for PSG exports (default: project directory)")
		batch := flags.String("batch-dir", "romkit/build/sound-batches", "shared directory for generated sound batches")
		catalog := flags.String("library-dir", assetlibrary.DefaultDir, "shared curated asset library")
		return runCommand(flags, args[1:], "[options]", 0, 0, stdout, stderr, func() error {
			return soundeditor.Run(*project, *export, *batch, *catalog)
		})
	default:
		return runAssets(args[1:], stdout, stderr)
	}
}

func runAssets(args []string, stdout, stderr io.Writer) int {
	const assetUsage = "Usage: smsengine assets {generate|install-library} [options]"
	if len(args) == 1 && isHelp(args[0]) {
		fmt.Fprintln(stdout, assetUsage)
		return 0
	}
	if len(args) > 0 {
		switch args[0] {
		case "generate":
			flags := flag.NewFlagSet("assets generate", flag.ContinueOnError)
			theme := flags.String("theme", "grass", "candidate theme: grass or error")
			seed := flags.Uint64("seed", 1, "seed for repeatable candidates")
			count := flags.Int("count", 8, "number of candidates (1–32)")
			output := flags.String("out", "romkit/build/assets", "parent directory for new batches")
			return runCommand(flags, args[1:], "[options]", 0, 0, stdout, stderr, func() error {
				dir, err := assetgen.GenerateBatch(*output, *theme, *seed, *count)
				if err != nil {
					return err
				}
				_, err = fmt.Fprintln(stdout, dir)
				return err
			})
		case "install-library":
			flags := flag.NewFlagSet("assets install-library", flag.ContinueOnError)
			return runCommand(flags, args[1:], "<directory>", 1, 1, stdout, stderr, func() error {
				if err := library.Install(flags.Arg(0)); err != nil {
					return err
				}
				_, err := fmt.Fprintln(stdout, filepath.Clean(flags.Arg(0)))
				return err
			})
		}
	}
	fmt.Fprintln(stderr, assetUsage)
	return 2
}

func runCommand(flags *flag.FlagSet, args []string, operands string, minimum, maximum int, stdout, stderr io.Writer, execute func() error) int {
	flags.SetOutput(stderr)
	flags.Usage = func() {}
	printUsage := func(output io.Writer) {
		fmt.Fprintf(output, "Usage: smsengine %s %s\n", flags.Name(), operands)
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
		fmt.Fprintf(stderr, "smsengine %s: %v\n", flags.Name(), err)
		return 1
	}
	return 0
}
