package history_test

import (
	"os/exec"
	"strings"
	"testing"
)

func TestNoDesktopDependencies(t *testing.T) {
	// Include test imports and transitive dependencies in history.
	cmd := exec.Command("go", "list", "-deps", "-test", "./...")
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("list history dependencies: %v\n%s", err, out)
	}
	for _, pkg := range strings.Split(string(out), "\n") {
		for _, desktop := range []string{
			"github.com/hajimehoshi/ebiten",
			"github.com/marciodojr/mastersystem-design/internal/frontend",
			"github.com/marciodojr/mastersystem-design/internal/smsengine/gui",
		} {
			if pkg == desktop || strings.HasPrefix(pkg, desktop+"/") {
				t.Fatalf("history depends on desktop package %s", pkg)
			}
		}
	}
}
