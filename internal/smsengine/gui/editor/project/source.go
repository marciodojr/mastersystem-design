package project

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"unicode/utf8"
)

type Source struct {
	Name, Text string
	ReadOnly   bool
	path       string
	original   string
}

func (p Project) SourceNames() ([]string, error) {
	cfg, err := p.ReadConfig()
	if err != nil {
		return nil, err
	}
	var names []string
	for _, name := range cfg.Sources {
		if filepath.Ext(name) == ".go" {
			names = append(names, name)
		}
	}
	if i := slices.Index(names, "cmd/game.go"); i > 0 {
		names[i], names[0] = names[0], names[i]
	}
	const generated = "cmd/manifest_assets.go"
	if _, err := os.Stat(filepath.Join(p.Root, generated)); err == nil && !slices.Contains(names, generated) {
		names = append(names, generated)
	}
	if len(names) == 0 {
		return nil, errors.New("no Go source files in this project")
	}
	return names, nil
}

func (p Project) Source(name string) (Source, error) {
	names, err := p.SourceNames()
	if err != nil {
		return Source{}, err
	}
	if !slices.Contains(names, name) {
		return Source{}, fmt.Errorf("unknown source %s", name)
	}
	data, err := p.readLocal(name)
	if err != nil {
		return Source{}, err
	}
	if !utf8.Valid(data) {
		return Source{}, errors.New("source must be UTF-8")
	}
	path := filepath.Join(p.Root, name)
	// Saving by atomic rename must not follow a redirected parent.
	real, err := filepath.EvalSymlinks(filepath.Dir(path))
	if err != nil {
		return Source{}, err
	}
	root, err := filepath.EvalSymlinks(p.Root)
	if err != nil || real != filepath.Dir(filepath.Join(root, name)) {
		return Source{}, errors.New("choose a source inside this project without symbolic links")
	}
	return Source{Name: name, Text: strings.ReplaceAll(string(data), "\r\n", "\n"), ReadOnly: filepath.Base(name) == "manifest_assets.go", path: path, original: string(data)}, nil
}

func (s Source) Save(value string) error {
	if s.ReadOnly {
		return errors.New("generated declarations are read-only")
	}
	info, err := os.Lstat(s.path)
	if err != nil {
		return err
	}
	if !info.Mode().IsRegular() {
		return errors.New("source is no longer a regular file")
	}
	data, err := os.ReadFile(s.path)
	if err != nil {
		return err
	}
	if string(data) != s.original {
		return errors.New("file changed outside SMS Engine. Copy your edits and reopen the file before saving")
	}
	if strings.Contains(s.original, "\r\n") {
		value = strings.ReplaceAll(value, "\n", "\r\n")
	}
	return replaceFile(s.path, []byte(value), info.Mode().Perm())
}
