// Package gui handles desktop commands for the bundled application.
package gui

import (
	"github.com/spf13/cobra"

	"github.com/marciodojr/mastersystem-design/internal/smsengine/gui/editor"
)

// OpenCommand starts the integrated editor.
func OpenCommand() *cobra.Command {
	cmd := &cobra.Command{
		Example: "./game --library-dir ./library",
		Use:     "open <folder>",
		Short:   "Open or create a project in the workspace",
		Long:    "Open a folder containing smsengine.json or start a project in a new folder. Use --library-dir to choose the shared asset catalog. This command opens a graphical workspace and runs until the window closes.",
		Args:    cobra.ExactArgs(1),
	}
	libraryDir := cmd.Flags().String("library-dir", "", "shared asset library directory")
	cmd.RunE = func(cmd *cobra.Command, args []string) error { return editor.Run(args[0], *libraryDir) }
	return cmd
}
