package project

import (
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"github.com/marciodojr/mastersystem-design/romkit/examples/tidewatch"
	"github.com/marciodojr/mastersystem-design/romkit/library"
)

// Desktop remembers shortcuts separately from project files. A shared project
// never tells the editor where to write another project's files.
type Desktop struct {
	Root      string `json:"-"`
	Recent    []string
	Icons     map[string]int `json:"-"`
	Course    string         // Original Red Suns shortcut, including pre-v1.27 installations.
	Tidewatch string         `json:",omitempty"`
	Practice  map[string]string
}

func LoadDesktop(root string) (*Desktop, error) {
	d := &Desktop{Root: root}
	if err := os.MkdirAll(root, 0700); err != nil {
		return nil, err
	}
	data, err := os.ReadFile(filepath.Join(root, "projects.json"))
	if err == nil {
		if err = json.Unmarshal(data, d); err != nil {
			return nil, fmt.Errorf("read project shortcuts: %w", err)
		}
	} else if !errors.Is(err, fs.ErrNotExist) {
		return nil, err
	}
	if d.Practice == nil {
		d.Practice = make(map[string]string)
	}
	// Install a writable catalog once. Never replace a publication on upgrade.
	if err := library.Install(d.Library()); err != nil && !errors.Is(err, fs.ErrExist) {
		return nil, err
	}
	info, err := os.Stat(d.Library())
	if err != nil || !info.IsDir() {
		return nil, fmt.Errorf("unavailable library folder %s", d.Library())
	}
	d.Icons = make(map[string]int)
	for _, dir := range d.Recent {
		d.Icons[dir] = ReadIcon(dir)
	}
	return d, nil
}

func (d *Desktop) Library() string { return filepath.Join(d.Root, "Library") }

func (d *Desktop) Catalog(dir string) string {
	root := filepath.Dir(dir)
	if d.Practice[root] != "" {
		return filepath.Join(root, "Course library")
	}
	return d.Library()
}

// SetRecentIcon changes only the project metadata and its cached picture.
// Recheck the folder at confirmation, since it may have moved or disappeared.
func (d *Desktop) SetRecentIcon(dir string, id int) error {
	if !slices.Contains(d.Recent, dir) {
		return fmt.Errorf("no recent project at %s", dir)
	}
	if _, err := Existing(dir); err != nil {
		return err
	}
	if err := SaveIcon(dir, id); err != nil {
		return err
	}
	d.Icons[dir] = id
	return nil
}

func (d *Desktop) Remember(dir string, practice bool) error {
	if practice {
		d.Practice[filepath.Dir(dir)] = dir
	}
	if root := filepath.Dir(dir); d.Practice[root] != "" {
		if tidewatch.IsCourse(root) {
			d.Tidewatch = root
		} else {
			d.Course = root
		}
	}
	d.Recent = slices.DeleteFunc(d.Recent, func(old string) bool { return old == dir })
	if len(d.Recent) >= 12 {
		delete(d.Icons, d.Recent[11])
	}
	d.Icons[dir] = ReadIcon(dir)
	d.Recent = append([]string{dir}, d.Recent[:min(len(d.Recent), 11)]...)
	data, err := json.MarshalIndent(d, "", "  ")
	if err != nil {
		return err
	}
	return replaceFile(filepath.Join(d.Root, "projects.json"), data, 0600)
}

// Destination validates a single child name before joining it to the chosen
// parent. Creation still uses an exclusive mkdir to handle concurrent writers.
func Destination(parent, name string) (string, error) {
	if !filepath.IsAbs(parent) || !filepath.IsLocal(name) || strings.TrimSpace(name) != name || name == "." || strings.ContainsAny(name, "/\\\x00") {
		return "", errors.New("choose a parent folder and enter a single project name")
	}
	if info, err := os.Stat(parent); err != nil || !info.IsDir() {
		return "", fmt.Errorf("choose an existing folder for %s", name)
	}
	return filepath.Join(parent, name), nil
}

func NewDirectory(dir string) error {
	if err := os.Mkdir(dir, 0755); err != nil {
		return err
	}
	if _, err := Create(dir); err != nil {
		os.RemoveAll(dir)
		return err
	}
	return nil
}

func (p Project) Copy(dest string) (err error) {
	cfg, err := p.ReadConfig()
	if err != nil {
		return err
	}
	if err = os.Mkdir(dest, 0755); err != nil {
		return err
	}
	defer func() {
		if err != nil {
			os.RemoveAll(dest)
		}
	}()
	// Editable assets live in the manifest. Rebuild exports locally and omit
	// private catalogs, drafts, other projects and old ROMs.
	paths := append([]string{ManifestName}, cfg.Sources...)
	for _, name := range []string{"cmd/manifest_assets.go", "LICENSE"} {
		if _, err := os.Lstat(filepath.Join(p.Root, name)); err == nil && !slices.Contains(paths, name) {
			paths = append(paths, name)
		} else if err != nil && !errors.Is(err, os.ErrNotExist) {
			return err
		}
	}
	for _, name := range paths {
		data, err := p.readLocal(name)
		if err != nil {
			return err
		}
		path := filepath.Join(dest, name)
		if err = os.MkdirAll(filepath.Dir(path), 0755); err != nil {
			return err
		}
		if err = writeNew(path, data); err != nil {
			return err
		}
	}
	if icon := ReadIcon(p.Root); icon != 0 {
		return SaveIcon(dest, icon)
	}
	return nil
}

func (p Project) readLocal(name string) ([]byte, error) {
	if !filepath.IsLocal(name) {
		return nil, fmt.Errorf("invalid project path %q", name)
	}
	root, err := os.OpenRoot(p.Root)
	if err != nil {
		return nil, err
	}
	defer root.Close()
	info, err := root.Lstat(name)
	if err != nil {
		return nil, err
	}
	if !info.Mode().IsRegular() {
		return nil, fmt.Errorf("%s must be a regular file", name)
	}
	return fs.ReadFile(root.FS(), filepath.ToSlash(filepath.Clean(name)))
}

func replaceFile(path string, data []byte, mode os.FileMode) error {
	f, err := os.CreateTemp(filepath.Dir(path), ".smsengine-edit-")
	if err != nil {
		return err
	}
	defer os.Remove(f.Name())
	_, err = f.Write(data)
	if err = errors.Join(err, f.Chmod(mode), f.Close()); err != nil {
		return err
	}
	return os.Rename(f.Name(), path)
}
