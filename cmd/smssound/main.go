package main

import (
	"flag"
	"fmt"
	"os"

	"github.com/marciodojr/mastersystem-design/internal/romkit/assetlibrary"
	"github.com/marciodojr/mastersystem-design/internal/romkit/soundeditor"
)

func main() {
	projectPath := flag.String("project", "romkit/build/sound-project.json", "sound project to open or create")
	exportDir := flag.String("export-dir", "", "directory for PSG exports (default: project directory)")
	batchDir := flag.String("batch-dir", "romkit/build/sound-batches", "shared directory for generated sound batches")
	libraryDir := flag.String("library-dir", assetlibrary.DefaultDir, "shared curated asset library")
	flag.Parse()
	if flag.NArg() != 0 {
		flag.Usage()
		os.Exit(2)
	}
	if err := soundeditor.Run(*projectPath, *exportDir, *batchDir, *libraryDir); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
