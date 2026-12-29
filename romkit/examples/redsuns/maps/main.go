// Command maps makes a playable copy for Lessons 3, 5 and 6.
package main

import (
	"flag"
	"fmt"
	"os"

	"github.com/marciodojr/mastersystem-design/romkit/examples/redsuns"
)

func main() {
	withCrew := flag.Bool("entities", false, "play with the Lesson 5 definitions and placements")
	withSound := flag.Bool("sounds", false, "play with the Lesson 5 crew and Lesson 6 sounds")
	flag.Parse()
	if flag.NArg() != 2 {
		fmt.Fprintln(os.Stderr, "usage: maps [-entities] [-sounds] path/to/smsengine.json new-folder")
		os.Exit(2)
	}
	mode := redsuns.Terrain
	if *withSound {
		mode = redsuns.Sounds
	} else if *withCrew {
		mode = redsuns.Entities
	}
	if err := redsuns.Prepare(flag.Arg(0), flag.Arg(1), mode); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
