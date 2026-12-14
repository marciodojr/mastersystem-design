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

func tileSetCommand() *cobra.Command {
	var o sheetOptions
	cmd := &cobra.Command{
		Use:   "tileset <smsengine.json>",
		Short: "Preview, import or place a Tile Set",
		Long:  "Preview, import or place a Tile Set. Review the PNG and JSON report before repeating the operation with --apply and the review token.",
	}
	f := cmd.Flags()
	f.StringVar(&o.source, "source", "", "PNG or WebP artwork")
	f.StringVar(&o.mask, "mask", "", "optional source-sized grayscale mask")
	f.StringVar(&o.recipe, "recipe", "", "replay a JSON recipe instead of specifying conversion flags")
	f.StringVar(&o.fresh.Name, "name", "", "new Tile Set name")
	f.IntVar(&o.fresh.Columns, "columns", 0, "target width in tiles")
	f.IntVar(&o.fresh.Rows, "rows", 0, "target height in tiles")
	slot := f.Int("slot", 0, "project palette slot (0 or 1)")
	background := f.Int("background", -1, "backdrop index for uncovered pixels (0–15)")
	f.BoolVar(&o.fresh.Optimize, "optimize", true, "reuse flipped and rotated patterns")
	f.BoolVar(&o.fresh.ExactGrid, "exact", false, "sample centers of whole pixel blocks")
	f.StringVar(&o.set, "set", "", "inspect or place an existing set by name")
	f.StringVar(&o.library, "library", "", "read --set from this asset library with --layout")
	f.StringVar(&o.publish, "publish", "", "publish an existing --set to a local library directory")
	f.StringVar(&o.layout, "layout", "", "portable layout JSON for a library set")
	f.StringVar(&o.place.Room, "room", "", "room ID, omit for an unnamed map")
	f.StringVar(&o.place.Layer, "layer", "", "base or scenery, omit for set only")
	f.IntVar(&o.place.X, "x", -1, "zero-based column")
	f.IntVar(&o.place.Y, "y", -1, "zero-based row")
	f.StringVar(&o.out, "out", "", "new preview directory (default: temporary directory)")
	f.StringVar(&o.apply, "apply", "", "review token from a dry run, repeat all input flags")
	cmd.Args = func(cmd *cobra.Command, args []string) error {
		if err := cobra.ExactArgs(1)(cmd, args); err != nil {
			return err
		}
		if *slot < 0 || *slot > 1 {
			return fmt.Errorf("invalid palette slot")
		}
		o.fresh.Slot = byte(*slot)
		if *background >= 0 && *background < 16 {
			v := byte(*background)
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
		if (o.source == "") == (o.set == "") {
			return fmt.Errorf("choose either --source or --set")
		}
		if o.source == "" && (o.mask != "" || o.recipe != "") {
			return fmt.Errorf("--mask and --recipe require --source")
		}
		if (o.library == "") != (o.layout == "") || o.library != "" && o.set == "" {
			return fmt.Errorf("library imports require --set, --library and --layout")
		}
		if o.publish != "" {
			if o.set == "" || o.library != "" || o.place.Layer != "" {
				return fmt.Errorf("publish an existing project --set separately from placement")
			}
			var err error
			o.publish, err = filepath.Abs(o.publish)
			if err != nil {
				return err
			}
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
			snapshot, err := lib.LoadTileSet(e)
			if err != nil {
				return tileset.Set{}, nil, err
			}
			s := tileset.Set{Patterns: snapshot.Tiles, Previews: snapshot.SetForSlot(0).PreviewPaletteIDs, LibraryID: e.ID}
			if err := readSheetJSON(o.layout, &s.Layout); err != nil {
				return tileset.Set{}, nil, err
			}
			s.Name = e.Name
			return s, nil, nil
		}
		return tileset.Set{}, nil, fmt.Errorf("unknown library set %q", o.set)
	}
	if o.set != "" {
		s, err := tileset.Inspect(p, pair, o.set)
		return s, nil, err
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
	result, err := artwork.Convert(source, mask, r, nil)
	if err != nil {
		return tileset.Set{}, nil, err
	}
	return tileset.Converted(result), &result, nil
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
		report.ColorRMSE = &result.ColorRMSE
		report.Usage = &result.Usage
		report.Ambiguities = len(result.Ambiguities)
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
			if err := library.PublishTileSet(s.Name, project.CopySet(plan.SetID)); err != nil {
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
