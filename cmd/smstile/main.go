package main

import (
	"flag"
	"fmt"
	"os"

	"github.com/marciodojr/mastersystem-design/internal/romkit/assetlibrary"
	"github.com/marciodojr/mastersystem-design/internal/romkit/tileeditor"
)

func main() {
	projectPath := flag.String("project", "romkit/build/tile-project.json", "tile project to open or create")
	exportDir := flag.String("export-dir", "", "directory for export snapshots (default: project directory)")
	previewLayout := flag.String("preview-layout", "", "terrain batch manifest to use for the live room preview")
	libraryDir := flag.String("library-dir", assetlibrary.DefaultDir, "shared curated asset library")
	flag.Parse()
	if flag.NArg() != 0 {
		flag.Usage()
		os.Exit(2)
	}
	if err := tileeditor.Run(*projectPath, *exportDir, *previewLayout, *libraryDir); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
