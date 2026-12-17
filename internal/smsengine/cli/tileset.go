package cli

import (
	"bytes"
	"crypto/sha256"
	"encoding/json"
	"errors"
	"fmt"
	"image/png"
	"io"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"github.com/spf13/cobra"
	"github.com/spf13/pflag"

	"github.com/marciodojr/mastersystem-design/internal/romkit/artwork"
	"github.com/marciodojr/mastersystem-design/internal/romkit/assetlibrary"
	"github.com/marciodojr/mastersystem-design/internal/romkit/rombuild"
	"github.com/marciodojr/mastersystem-design/internal/romkit/tileset"
)

type sheetOptions struct {
	source, mask, recipe, set, library, layout, publish, out, apply string
	fresh                                                           artwork.Recipe
	place                                                           tileset.Placement
}

type sheetReport struct {
	tileset.Plan
	Publish     string         `json:"publish,omitempty"`
	Usage       *artwork.Usage `json:"sheetUsage,omitempty"`
	ColorRMSE   *float64       `json:"colorRMSE,omitempty"`
	Ambiguities int            `json:"ambiguousPixels"`
	Token       string         `json:"token"`
	Applied     bool           `json:"applied"`
	Output      string         `json:"output,omitempty"`
}

type sheetAction string

const (
	convert   sheetAction = "convert"
	inspect   sheetAction = "inspect"
	place     sheetAction = "place"
	publish   sheetAction = "publish"
	importSet sheetAction = "import"
)

func sheetCommand(action sheetAction) *cobra.Command {
	var o sheetOptions
	var slot, background int
	cmd := &cobra.Command{Use: string(action) + " <smsengine.json>"}
	f := cmd.Flags()
	switch action {
	case convert:
		cmd.Example = "smsengine.json --source stone.png --name Stone --columns 2 --rows 2 --out review-convert"
		cmd.Short = "Convert PNG or WebP artwork to a Tile Set"
		cmd.Long = "Supply --source with --name, --columns and --rows for a new sheet, or use --source and --recipe to reproduce a conversion. The project supplies the palette. The preview includes recipe.json and layout.json. Add --layer, --x and --y to place the sheet during import."
		f.StringVar(&o.source, "source", "", "PNG or WebP artwork")
		f.StringVar(&o.mask, "mask", "", "optional source-sized grayscale mask")
		f.StringVar(&o.recipe, "recipe", "", "replay a JSON recipe instead of specifying conversion flags")
		f.StringVar(&o.fresh.Name, "name", "", "new Tile Set name")
		f.IntVar(&o.fresh.Columns, "columns", 0, "target width in tiles")
		f.IntVar(&o.fresh.Rows, "rows", 0, "target height in tiles")
		f.IntVar(&slot, "slot", 0, "project palette slot (0 or 1)")
		f.IntVar(&background, "background", -1, "backdrop index for uncovered pixels (0–15)")
		f.BoolVar(&o.fresh.Optimize, "optimize", true, "reuse flipped and rotated patterns")
		f.BoolVar(&o.fresh.ExactGrid, "exact", false, "sample centers of whole pixel blocks")

	case inspect:
		cmd.Example = "smsengine.json --set Stone --out review-inspect"
		cmd.Short = "Inspect a saved Tile Set"
		cmd.Long = "Select a project sheet with --set. Reconstruct its preview and layout from saved patterns without the original artwork. Supply --source and --recipe together to export the saved pixel edits as a replayable recipe. Repeat --mask if used originally. This operation never modifies the project."
		f.StringVar(&o.source, "source", "", "original PNG or WebP artwork")
		f.StringVar(&o.recipe, "recipe", "", "original conversion recipe to compare with the saved sheet")
		f.StringVar(&o.mask, "mask", "", "original grayscale coverage mask")
	case place:
		cmd.Example = "smsengine.json --set Stone --room dungeon --layer base --x 5 --y 10 --out review-place"
		cmd.Short = "Place a saved Tile Set on a map"
		cmd.Long = "Select --set and a destination --layer with zero-based --x and --y. Use --room for a named room. Review the affected cells and remaining pattern budget before applying the map change."
	case publish:
		cmd.Example = "smsengine.json --set Stone --library ./library --out review-publish"
		cmd.Short = "Publish a project Tile Set"
		cmd.Long = "Select --set and a destination --library. Applying publishes the patterns, sheet layout and named groups together and leaves the project unchanged."
		f.StringVar(&o.publish, "library", "", "destination library directory (required)")
	case importSet:
		cmd.Example = "smsengine.json --set Stone --library ./library --out review-import"
		cmd.Short = "Import a library Tile Set into a project"
		cmd.Long = "Select --set from --library. Import reads the published layout and groups. Supply --layout for a snapshot without its own layout. Include --layer, --x and --y to place the artwork on the map in the same operation."
		f.StringVar(&o.library, "library", "", "source library directory (required)")
		f.StringVar(&o.layout, "layout", "", "override sheet geometry with a matching portable layout JSON")
	}
	if action != convert {
		f.StringVar(&o.set, "set", "", "Tile Set name (required)")
	}
	if action == place || action == convert || action == importSet {
		f.StringVar(&o.place.Room, "room", "", "room ID, omit for an unnamed map")
		f.StringVar(&o.place.Layer, "layer", "", "base or scenery, omit for set only")
		f.IntVar(&o.place.X, "x", -1, "zero-based column")
		f.IntVar(&o.place.Y, "y", -1, "zero-based row")
	}
	f.StringVar(&o.out, "out", "", "new preview directory (default: temporary directory)")
	cmd.Long += "\n\nThe preview writes preview.png, layout.json and report.json to a new directory and prints the JSON report to stdout."
	if action != inspect {
		cmd.Long += " Review the report, then repeat the same inputs with --apply TOKEN instead of --out to commit the change."
		f.StringVar(&o.apply, "apply", "", "review token from a dry run, repeat all input flags")
	}
	cmd.Args = func(cmd *cobra.Command, args []string) error {
		if err := cobra.ExactArgs(1)(cmd, args); err != nil {
			return err
		}
		if action == convert {
			if o.source == "" {
				return fmt.Errorf("--source is required")
			}
			if o.recipe == "" && (o.fresh.Name == "" || o.fresh.Columns <= 0 || o.fresh.Rows <= 0) {
				return fmt.Errorf("provide --name, --columns and --rows or --recipe")
			}
		} else if o.set == "" {
			return fmt.Errorf("--set is required")
		}
		if action == inspect && ((o.source == "") != (o.recipe == "") || o.mask != "" && o.source == "") {
			return fmt.Errorf("provide --source and --recipe together to export corrections")
		}
		if action == publish {
			if o.publish == "" {
				return fmt.Errorf("--library is required")
			}
			dir, err := filepath.Abs(o.publish)
			if err != nil {
				return err
			}
			o.publish = dir
		}
		if action == importSet && o.library == "" {
			return fmt.Errorf("--library is required")
		}
		if (action == place || o.place.Layer != "") && (o.place.Layer == "" || !f.Changed("x") || !f.Changed("y")) {
			return fmt.Errorf("placement requires --layer, --x and --y")
		}
		if slot < 0 || slot > 1 {
			return fmt.Errorf("invalid palette slot")
		}
		o.fresh.Slot = byte(slot)
		if f.Changed("background") && background >= 0 && background < 16 {
			v := byte(background)
			o.fresh.Background = &v
		}
		var invalid string
		f.Visit(func(v *pflag.Flag) {
			switch v.Name {
			case "name", "columns", "rows", "slot", "optimize", "exact", "background":
				if o.source == "" || o.recipe != "" || v.Name == "background" && o.fresh.Background == nil {
					invalid = v.Name
				}
			case "room", "x", "y":
				if o.place.Layer == "" {
					invalid = v.Name
				}
			case "apply":
				if o.apply == "" {
					invalid = v.Name
				}
			}
		})
		if invalid != "" {
			return fmt.Errorf("invalid or conflicting option --%s", invalid)
		}
		if o.apply != "" && o.out != "" {
			return fmt.Errorf("use --out only for a dry run")
		}
		return nil
	}
	cmd.RunE = func(cmd *cobra.Command, args []string) error { return o.run(args[0], cmd.OutOrStdout()) }
	return cmd
}

func readSheetJSON(path string, v any) error {
	data, err := os.ReadFile(path)
	if err != nil {
		return err
	}
	dec := json.NewDecoder(bytes.NewReader(data))
	dec.DisallowUnknownFields()
	if err := dec.Decode(v); err != nil {
		return fmt.Errorf("%s: %w", path, err)
	}
	if dec.Decode(new(any)) != io.EOF {
		return fmt.Errorf("extra data in %s", path)
	}
	var fields struct {
		Palette []*int `json:"palette"`
	}
	if err := json.Unmarshal(data, &fields); err != nil || len(fields.Palette) != 16 {
		return fmt.Errorf("%s needs 16 palette entries", path)
	}
	for _, c := range fields.Palette {
		if c == nil || *c < 0 || *c > 63 {
			return fmt.Errorf("invalid palette in %s", path)
		}
	}
	return nil
}

func (o sheetOptions) load(m rombuild.Manifest) (tileset.Set, *artwork.Result, error) {
	p, pair, err := m.Graphics()
	if err != nil {
		return tileset.Set{}, nil, err
	}
	if p.Catalog == nil {
		return tileset.Set{}, nil, fmt.Errorf("project needs editable tiles")
	}
	if o.library != "" {
		lib := assetlibrary.Library{Dir: o.library}
		entries, err := lib.TileSets()
		if err != nil {
			return tileset.Set{}, nil, err
		}
		for _, e := range entries {
			if !strings.EqualFold(e.Name, o.set) {
				continue
			}
			snapshot, err := lib.PreviewTileSet(e, p.Palette)
			if err != nil {
				return tileset.Set{}, nil, err
			}
			saved, err := tileset.LibrarySheet(lib, e, snapshot)
			if err != nil {
				return tileset.Set{}, nil, err
			}
			if o.layout == "" {
				return *saved, nil, nil
			}
			s := tileset.Set{Patterns: snapshot.Tiles, Previews: snapshot.SetForSlot(0).PreviewPaletteIDs, LibraryID: e.ID}
			if err := readSheetJSON(o.layout, &s.Layout); err != nil {
				return tileset.Set{}, nil, err
			}
			if len(saved.Groups) != 0 && !slices.Equal(s.Groups, saved.Groups) {
				return tileset.Set{}, nil, fmt.Errorf("layout groups differ from the publication, omit --layout to use the published sheet")
			}
			s.Name = e.Name
			return s, nil, nil
		}
		return tileset.Set{}, nil, fmt.Errorf("unknown library set %q", o.set)
	}
	var saved tileset.Set
	if o.set != "" {
		for _, set := range p.Catalog.Sets {
			if strings.EqualFold(set.Name, o.set) {
				pair, err = m.Palettes.ArtworkPair(set)
				if err != nil {
					return saved, nil, err
				}
				break
			}
		}
		saved, err = tileset.Inspect(p, pair, o.set)
		if err != nil || o.source == "" {
			return saved, nil, err
		}
	}
	r := o.fresh
	r.Palette = pair[r.Slot]
	if o.recipe != "" {
		r = artwork.Recipe{}
		if err := readSheetJSON(o.recipe, &r); err != nil {
			return tileset.Set{}, nil, err
		}
	}
	source, err := os.ReadFile(o.source)
	if err != nil {
		return tileset.Set{}, nil, err
	}
	var mask []byte
	if o.mask != "" {
		mask, err = os.ReadFile(o.mask)
		if err != nil {
			return tileset.Set{}, nil, err
		}
	}
	if o.set != "" {
		recipe, err := saved.CorrectedRecipe(source, mask, r)
		if err != nil {
			return tileset.Set{}, nil, err
		}
		return saved, &artwork.Result{Recipe: recipe}, nil
	}
	result, err := artwork.Convert(source, mask, r, nil)
	if err != nil {
		return tileset.Set{}, nil, err
	}
	converted := tileset.Converted(result)
	other := artwork.LayoutPalette(pair[1-result.Recipe.Slot])
	converted.OtherPalette = &other
	return converted, &result, nil
}

func (o sheetOptions) run(path string, stdout io.Writer) error {
	path, err := filepath.Abs(path)
	if err != nil {
		return err
	}
	original, err := os.ReadFile(path)
	if err != nil {
		return err
	}
	m, err := rombuild.ParseProject(original)
	if err != nil {
		return err
	}
	s, result, err := o.load(m)
	if err != nil {
		return err
	}
	var where *tileset.Placement
	if o.place.Layer != "" {
		where = &o.place
	}
	plan, err := tileset.PlanImport(m, s, where)
	if err != nil {
		return err
	}
	if o.publish != "" && plan.Stored > 0 {
		return fmt.Errorf("cannot publish a sheet with unallocated patterns")
	}
	report := sheetReport{Plan: plan, Publish: o.publish}
	if o.publish != "" {
		entries, err := (assetlibrary.Library{Dir: o.publish}).TileSets()
		if err != nil {
			return err
		}
		for _, entry := range entries {
			if strings.EqualFold(entry.Name, s.Name) {
				return fmt.Errorf("library already contains %q", s.Name)
			}
		}
	}
	var recipe *artwork.Recipe
	if result != nil {
		recipe = &result.Recipe
		if o.set == "" {
			report.ColorRMSE = &result.ColorRMSE
			report.Usage = &result.Usage
			report.Ambiguities = len(result.Ambiguities)
		}
	}
	h := sha256.New()
	if err = json.NewEncoder(h).Encode([]any{path, sha256.Sum256(original), s, recipe, plan, plan.Manifest, o.publish}); err != nil {
		return err
	}
	report.Token = fmt.Sprintf("%x", h.Sum(nil))
	if o.apply != "" {
		if report.Token != o.apply {
			return fmt.Errorf("review token mismatch: preview the current inputs again")
		}
		if o.publish != "" {
			project, _, err := m.Graphics()
			if err != nil {
				return err
			}
			library := assetlibrary.Library{Dir: o.publish}
			snapshot := project.CopySetWithSheet(plan.SetID)
			pair, _ := s.Palettes()
			if err := library.PublishTileSetWithPalettes(s.Name, snapshot, pair); err != nil {
				return err
			}
		} else if plan.Added != 0 || len(plan.Changes) != 0 {
			data, err := json.MarshalIndent(plan.Manifest, "", "  ")
			if err != nil {
				return err
			}
			if err = replaceReviewed(path, original, append(data, '\n'), os.Rename); err != nil {
				return err
			}
		}
		report.Applied = true
	} else {
		if err := writePreview(o.out, s, recipe, &report); err != nil {
			return err
		}
	}
	return json.NewEncoder(stdout).Encode(report)
}

func writePreview(dir string, s tileset.Set, recipe *artwork.Recipe, report *sheetReport) error {
	img, err := s.Preview()
	if err != nil {
		return err
	}
	if dir == "" {
		dir, err = os.MkdirTemp("", "smsengine-sheet-")
	} else {
		err = os.Mkdir(dir, 0755)
	}
	if err != nil {
		return err
	}
	report.Output = dir
	var b bytes.Buffer
	if err := png.Encode(&b, img); err != nil {
		return err
	}
	if err := os.WriteFile(filepath.Join(dir, "preview.png"), b.Bytes(), 0644); err != nil {
		return err
	}
	files := map[string]any{"layout.json": s.Layout, "report.json": report}
	if recipe != nil {
		files["recipe.json"] = recipe
	}
	for name, value := range files {
		data, err := json.MarshalIndent(value, "", "  ")
		if err != nil {
			return err
		}
		if err = os.WriteFile(filepath.Join(dir, name), append(data, '\n'), 0644); err != nil {
			return err
		}
	}
	return nil
}

func replaceReviewed(path string, original, data []byte, rename func(string, string) error) error {
	info, err := os.Lstat(path)
	if err != nil {
		return err
	}
	if !info.Mode().IsRegular() {
		return fmt.Errorf("expected regular project file")
	}
	f, err := os.CreateTemp(filepath.Dir(path), ".smsengine-tileset-")
	if err != nil {
		return err
	}
	defer os.Remove(f.Name())
	_, err = f.Write(data)
	if err = errors.Join(err, f.Chmod(info.Mode().Perm()), f.Close()); err != nil {
		return err
	}
	current, err := os.ReadFile(path)
	if err != nil {
		return err
	}
	if !bytes.Equal(original, current) {
		return fmt.Errorf("project changed during apply")
	}
	return rename(f.Name(), path)
}
