package main

import (
	"flag"
	"fmt"
	"os"

	"github.com/marciodojr/mastersystem-design/internal/romkit/tileeditor"
)

func main() {
	projectPath := flag.String("project", "romkit/build/tile-project.json", "tile project to open or create")
	exportDir := flag.String("export-dir", "", "directory for export snapshots (default: project directory)")
	flag.Parse()
	if flag.NArg() != 0 {
		flag.Usage()
		os.Exit(2)
	}
	if err := tileeditor.Run(*projectPath, *exportDir); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
