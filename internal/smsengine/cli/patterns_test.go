package cli

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"testing"

	"github.com/marciodojr/mastersystem-design/internal/romkit/rombuild"
)

func TestPatternMigrationReview(t *testing.T) {
	m, err := rombuild.ReadProject("../../../romkit/examples/gotiles/smsengine.json")
	if err != nil {
		t.Fatal(err)
	}
	m.Tiles.Catalog.Sheets = nil
	original, err := json.Marshal(m)
	if err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(t.TempDir(), "smsengine.json")
	if err = os.WriteFile(path, original, 0600); err != nil {
		t.Fatal(err)
	}
	var out bytes.Buffer
	run := func(args ...string) error {
		out.Reset()
		c := patternsCommand()
		c.SetOut(&out)
		c.SetErr(&out)
		c.SetArgs(append([]string{path}, args...))
		return c.Execute()
	}
	if err = run(); err != nil {
		t.Fatal(err)
	}
	var result struct {
		Token       string
		AddedSheets int
	}
	if err = json.Unmarshal(out.Bytes(), &result); err != nil || result.AddedSheets == 0 {
		t.Fatal(err, out.String())
	}
	if run("--order", "--apply", result.Token) == nil {
		t.Fatal("accepted different options")
	}
	if got, _ := os.ReadFile(path); !bytes.Equal(got, original) {
		t.Fatal("preview wrote project")
	}
	if err = run("--apply", result.Token); err != nil {
		t.Fatal(err)
	}
	if run("--apply", result.Token) == nil {
		t.Fatal("accepted stale plan")
	}
	after, err := rombuild.ReadProject(path)
	if err != nil {
		t.Fatal(err)
	}
	plan, err := after.PlanPatterns("", false, false)
	if err != nil || plan.AddedSheets != 0 {
		t.Fatal("not idempotent", err)
	}
}
