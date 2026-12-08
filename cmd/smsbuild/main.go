package main

import (
	"flag"
	"fmt"
	"os"

	"github.com/marciodojr/mastersystem-design/internal/romkit/rombuild"
)

func main() {
	output := flag.String("o", "romkit/build/game.sms", "output ROM path")
	declarations := flag.Bool("asset-declarations", false, "print Go asset declarations for IDEs instead of building a ROM")
	flag.Usage = func() {
		fmt.Fprintln(flag.CommandLine.Output(), "Usage: smsbuild [-o output.sms | -asset-declarations] project.json")
		flag.PrintDefaults()
	}
	flag.Parse()
	if flag.NArg() != 1 {
		flag.Usage()
		os.Exit(2)
	}
	if *declarations {
		source, err := rombuild.GoAssetDeclarations(flag.Arg(0))
		if err == nil {
			_, err = os.Stdout.Write(source)
		}
		if err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		return
	}
	if err := rombuild.Build(flag.Arg(0), *output); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	fmt.Println(*output)
}
