package project

import (
	"bytes"
	"os"
	"path/filepath"
	"testing"

	"github.com/marciodojr/mastersystem-design/romkit/examples/redsuns"
)

func TestIndependentDesktopProjects(t *testing.T) {
	root := t.TempDir()
	d, err := LoadDesktop(filepath.Join(root, "preferences"))
	if err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{"", ".", "..", "../data", "one/two", "one\\two", root} {
		if _, err := Destination(root, name); err == nil {
			t.Fatal("accepted", name)
		}
	}
	if _, err := Existing(root); err == nil {
		t.Fatal("silently created project")
	}
	course := filepath.Join(root, "Red Suns")
	if err := redsuns.Setup(course); err != nil {
		t.Fatal(err)
	}
	dir := filepath.Join(course, "Practice")
	if err := d.Remember(dir, true); err != nil {
		t.Fatal(err)
	}
	if err := d.Remember(filepath.Join(course, "Imports"), false); err != nil {
		t.Fatal(err)
	}
	custom := filepath.Join(d.Library(), "my publication")
	if err := os.WriteFile(custom, []byte("keep"), 0644); err != nil {
		t.Fatal(err)
	}
	d, err = LoadDesktop(d.Root)
	if err != nil || d.Practice[d.Course] != dir || d.Recent[1] != dir || d.Catalog(dir) != d.Catalog(d.Recent[0]) || d.Catalog(dir) == d.Library() {
		t.Fatal(d, err)
	}
	if v, _ := os.ReadFile(custom); string(v) != "keep" {
		t.Fatal("lost publication")
	}
	p, err := Existing(dir)
	if err != nil {
		t.Fatal(err)
	}
	dest := filepath.Join(root, "Cópia da estação")
	if err = p.Copy(dest); err != nil {
		t.Fatal(err)
	}
	if err = p.Copy(dest); !os.IsExist(err) {
		t.Fatal("overwrote destination")
	}
	clone, err := Existing(dest)
	if err != nil {
		t.Fatal(err)
	}
	readonly, err := clone.Source("cmd/manifest_assets.go")
	if err != nil || !readonly.ReadOnly || readonly.Save("bad") == nil {
		t.Fatal("declarations editable", err)
	}
	source, err := clone.Source("cmd/main.go")
	if err != nil {
		t.Fatal(err)
	}
	if err = source.Save(source.Text + "\n// saved\n"); err != nil {
		t.Fatal(err)
	}
	if err = source.Save("stale"); err == nil {
		t.Fatal("overwrote a newer edit")
	}
	original, err := p.Source(source.Name)
	if err != nil || original.Text != source.Text {
		t.Fatal("copy changed original", err)
	}
	if err = os.RemoveAll(course); err != nil {
		t.Fatal(err)
	}
	if _, err := clone.Build(); err != nil {
		t.Fatal(err)
	}
	if _, err := clone.Source("../project.go"); err == nil {
		t.Fatal("accepted unknown source")
	}
	if err = os.Remove(source.path); err != nil {
		t.Fatal(err)
	}
	missing := filepath.Join(root, "broken")
	if err = clone.Copy(missing); err == nil {
		t.Fatal("copied incomplete game")
	}
	if _, err = os.Stat(missing); !os.IsNotExist(err) {
		t.Fatal("left partial copy", err)
	}
}

func TestSourceCannotEscape(t *testing.T) {
	p, err := Create(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(p.Root, "cmd/main.go")
	if err = os.Remove(path); err != nil {
		t.Fatal(err)
	}
	outside := filepath.Join(t.TempDir(), "outside")
	if err = os.WriteFile(outside, []byte("keep"), 0600); err != nil {
		t.Fatal(err)
	}
	if err = os.Symlink(outside, path); err != nil {
		t.Skip(err)
	}
	if _, err := p.Source("cmd/main.go"); err == nil {
		t.Fatal("followed link")
	}
	if err = p.Copy(filepath.Join(p.Root, "copy")); err == nil {
		t.Fatal("copied external file")
	}
	if data, _ := os.ReadFile(outside); !bytes.Equal(data, []byte("keep")) {
		t.Fatal("external file modified")
	}
}
