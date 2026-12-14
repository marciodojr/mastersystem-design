// Package romkit_test checks the boundary between authoring and desktop code.
package romkit_test

import (
	"os/exec"
	"strings"
	"testing"
)

func TestNoDesktopDependencies(t *testing.T) {
	// Include test imports and transitive dependencies in both kit trees.
	cmd := exec.Command("go", "list", "-deps", "-test", "./...", "../../romkit/...")
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("list ROM kit dependencies: %v\n%s", err, out)
	}
	for _, pkg := range strings.Split(string(out), "\n") {
		for _, desktop := range []string{
			"github.com/hajimehoshi/ebiten",
			"github.com/marciodojr/mastersystem-design/internal/frontend",
			"github.com/marciodojr/mastersystem-design/internal/smsengine/gui",
		} {
			if pkg == desktop || strings.HasPrefix(pkg, desktop+"/") {
				t.Fatalf("ROM kit depends on desktop package %s", pkg)
			}
		}
	}
}
