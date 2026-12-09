package smsengine

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"

	"github.com/marciodojr/mastersystem-design/internal/romkit/rombuild"
)

type project struct {
	manifest string
	root     string
	output   string
}

func openProject(path string) (project, error) {
	path, err := filepath.Abs(path)
	if err != nil {
		return project{}, err
	}
	path, err = filepath.EvalSymlinks(path)
	if err != nil {
		return project{}, err
	}
	if _, err := rombuild.ReadProject(path); err != nil {
		return project{}, err
	}
	root := filepath.Dir(path)
	return project{manifest: path, root: root, output: filepath.Join(root, "build", "game.sms")}, nil
}

func createProject(dir string) (project, error) {
	if dir == "" {
		return project{}, errors.New("enter a project directory")
	}
	if err := os.MkdirAll(dir, 0755); err != nil {
		return project{}, err
	}
	source := filepath.Join(dir, "main.go")
	manifest := filepath.Join(dir, "project.json")
	if _, err := os.Lstat(manifest); !errors.Is(err, os.ErrNotExist) {
		if err != nil {
			return project{}, err
		}
		return project{}, fmt.Errorf("%s already exists", manifest)
	}
	if err := writeNew(source, []byte(`package main

import "github.com/marciodojr/mastersystem-design/romkit/sms"

func main() {
	sms.FillScreen(0x0c)
}
`)); err != nil {
		return project{}, err
	}
	if err := writeNew(manifest, []byte("{\n  \"version\": 2,\n  \"sources\": [\"main.go\"]\n}\n")); err != nil {
		return project{}, errors.Join(err, os.Remove(source))
	}
	return openProject(manifest)
}

func writeNew(path string, data []byte) error {
	file, err := os.OpenFile(path, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0644)
	if err != nil {
		return err
	}
	_, err = file.Write(data)
	if err := errors.Join(err, file.Close()); err != nil {
		return errors.Join(err, os.Remove(path))
	}
	return nil
}

type publication struct {
	asset rombuild.Asset
	data  []byte
}

type stagedFile struct {
	target, replacement, backup string
}

func (p project) publish(entries ...publication) error {
	staged := make([]stagedFile, 0, len(entries))
	defer func() {
		for _, file := range staged {
			if file.replacement != "" {
				_ = os.Remove(file.replacement)
			}
			if file.backup != "" {
				_ = os.Remove(file.backup)
			}
		}
	}()
	seen := make(map[string]bool)
	for _, entry := range entries {
		target, err := p.assetTarget(entry.asset.Path)
		if err != nil {
			return err
		}
		if seen[target] {
			return fmt.Errorf("multiple assets use %q", target)
		}
		seen[target] = true
		file := stagedFile{target: target}
		mode := os.FileMode(0644)
		info, err := os.Lstat(target)
		switch {
		case err == nil:
			if !info.Mode().IsRegular() {
				return fmt.Errorf("%q must be a regular file", target)
			}
			mode = info.Mode().Perm()
			previous, err := os.ReadFile(target)
			if err != nil {
				return err
			}
			file.backup, err = stageFile(target, previous, mode)
			if err != nil {
				return err
			}
		case !errors.Is(err, os.ErrNotExist):
			return err
		}
		staged = append(staged, file)
		replacement, err := stageFile(target, entry.data, mode)
		if err != nil {
			return err
		}
		staged[len(staged)-1].replacement = replacement
	}
	for i, file := range staged {
		if err := os.Rename(file.replacement, file.target); err != nil {
			for j := i - 1; j >= 0; j-- {
				prior := &staged[j]
				if prior.backup == "" {
					err = errors.Join(err, os.Remove(prior.target))
					continue
				}
				if restore := os.Rename(prior.backup, prior.target); restore != nil {
					err = errors.Join(err, fmt.Errorf("restore %q from %q: %w", prior.target, prior.backup, restore))
					prior.backup = "" // Keep the recovery copy.
				}
			}
			return err
		}
	}
	return nil
}

func (p project) assetTarget(path string) (string, error) {
	if !filepath.IsLocal(path) || filepath.Clean(path) == "." {
		return "", fmt.Errorf("expected a project-relative asset path, got %q", path)
	}
	target := filepath.Join(p.root, path)
	parent := filepath.Dir(target)
	for dir := parent; dir != p.root; dir = filepath.Dir(dir) {
		info, err := os.Lstat(dir)
		if errors.Is(err, os.ErrNotExist) {
			continue
		}
		if err != nil {
			return "", err
		}
		if !info.IsDir() {
			return "", fmt.Errorf("asset directory %q must be a real directory", dir)
		}
	}
	if err := os.MkdirAll(parent, 0755); err != nil {
		return "", err
	}
	if target == p.manifest || filepath.Ext(target) == ".go" || target == p.output {
		return "", fmt.Errorf("asset path %q overlaps a project input or ROM output", path)
	}
	return target, nil
}

func stageFile(path string, data []byte, mode os.FileMode) (string, error) {
	file, err := os.CreateTemp(filepath.Dir(path), ".smsengine-asset-")
	if err != nil {
		return "", err
	}
	name := file.Name()
	_, err = file.Write(data)
	err = errors.Join(err, file.Chmod(mode), file.Close())
	if err != nil {
		return "", errors.Join(err, os.Remove(name))
	}
	return name, nil
}
