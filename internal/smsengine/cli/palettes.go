package cli

import (
	"encoding/json"
	"fmt"
	"os"
	"strings"

	"github.com/spf13/cobra"

	"github.com/marciodojr/mastersystem-design/internal/romkit/assetgen"
	"github.com/marciodojr/mastersystem-design/internal/romkit/assetlibrary"
	"github.com/marciodojr/mastersystem-design/internal/romkit/projectassets"
	"github.com/marciodojr/mastersystem-design/internal/romkit/rombuild"
)

func paletteCommand() *cobra.Command {
	cmd := &cobra.Command{
		Use:     "generate",
		Example: "--material stone --name Dungeon > stone.json",
		Short:   "Generate a terrain palette",
		Long:    "Print one terrain recipe's 16 ordered Master System color indices as JSON. Redirect stdout to a file for review and use that file with library palettes publish. Generation leaves projects and libraries unchanged.",
		Args:    cobra.NoArgs,
	}
	material := cmd.Flags().String("material", "grass", "grass, soil, concrete, brick or stone")
	name := cmd.Flags().String("name", "", "palette name (defaults to the material)")
	cmd.RunE = func(cmd *cobra.Command, _ []string) error {
		for _, label := range []string{"Grass", "Soil", "Concrete", "Brick", "Stone"} {
			if !strings.EqualFold(*material, label) {
				continue
			}
			colors, err := assetgen.TerrainPalette(label)
			if err != nil {
				return err
			}
			if *name == "" {
				*name = label
			}
			if strings.TrimSpace(*name) == "" {
				return fmt.Errorf("empty palette name")
			}
			return json.NewEncoder(cmd.OutOrStdout()).Encode(projectassets.Palette{Name: *name, Colors: colors})
		}
		return fmt.Errorf("unknown material %q", *material)
	}
	return cmd
}

func publishPaletteCommand() *cobra.Command {
	cmd := &cobra.Command{
		Use:     "publish <file>",
		Example: "stone.json --library ./library",
		Short:   "Publish one palette to a local library",
		Long:    "Pass a palette JSON file from palettes generate, or pass smsengine.json with --name to select a project palette. This writes to --library immediately and prints the selected palette as JSON. Matching colors in the same order reuse the existing library entry and its original name. The input file stays unchanged.",
	}
	dir := cmd.Flags().String("library", "", "destination library directory (required)")
	name := cmd.Flags().String("name", "", "select this palette from a project manifest")
	cmd.Args = func(cmd *cobra.Command, args []string) error {
		if err := cobra.ExactArgs(1)(cmd, args); err != nil {
			return err
		}
		if *dir == "" {
			return fmt.Errorf("--library is required")
		}
		if cmd.Flags().Changed("name") && strings.TrimSpace(*name) == "" {
			return fmt.Errorf("empty project palette name")
		}
		return nil
	}
	cmd.RunE = func(cmd *cobra.Command, args []string) error {
		p, err := readPalette(args[0], *name)
		if err != nil {
			return err
		}
		if err := (assetlibrary.Library{Dir: *dir}).PublishPalette(p.Name, p.Colors); err != nil {
			return err
		}
		return json.NewEncoder(cmd.OutOrStdout()).Encode(p)
	}
	return cmd
}

func readPalette(path, name string) (projectassets.Palette, error) {
	var p projectassets.Palette
	if name == "" {
		data, err := os.ReadFile(path)
		if err != nil {
			return p, err
		}
		err = json.Unmarshal(data, &p)
		return p, err
	}
	m, err := rombuild.ReadProject(path)
	if err != nil {
		return p, err
	}
	if m.Palettes != nil {
		for _, candidate := range m.Palettes.Assets {
			if strings.EqualFold(candidate.Name, name) {
				if p.Name != "" {
					return p, fmt.Errorf("ambiguous palette %q", name)
				}
				p = candidate
			}
		}
	}
	if p.Name == "" {
		return p, fmt.Errorf("unknown palette %q", name)
	}
	return p, nil
}
