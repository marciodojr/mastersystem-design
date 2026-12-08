package main

import (
	"flag"
	"fmt"
	"os"

	"github.com/marciodojr/mastersystem-design/internal/romkit/rombuild"
)

func main() {
	output := flag.String("o", "romkit/build/game.sms", "output ROM path")
	flag.Usage = func() {
		fmt.Fprintln(flag.CommandLine.Output(), "Usage: smsbuild [-o output.sms] project.json")
		flag.PrintDefaults()
	}
	flag.Parse()
	if flag.NArg() != 1 {
		flag.Usage()
		os.Exit(2)
	}
	if err := rombuild.Build(flag.Arg(0), *output); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	fmt.Println(*output)
}
