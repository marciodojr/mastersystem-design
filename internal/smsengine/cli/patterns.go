package cli

import (
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"os"
	"slices"

	"github.com/marciodojr/mastersystem-design/internal/romkit/rombuild"
	"github.com/spf13/cobra"
)

func patternsCommand() *cobra.Command {
	var allocate, apply string
	var order, cleanup bool
	cmd := &cobra.Command{Use: "patterns <smsengine.json>", Short: "Review sheet layouts, allocation, slot order and unused patterns", Args: cobra.ExactArgs(1)}
	cmd.Long = "Preview a sheet migration and hardware slot plan. Check numeric references in game code before applying. Repeat with the same options and --apply TOKEN to save. Export reuses equivalent patterns automatically."
	cmd.Example = "smsengine.json --order --cleanup"
	f := cmd.Flags()
	f.StringVar(&allocate, "allocate", "", "allocate stored patterns for a named sheet")
	f.BoolVar(&order, "order", false, "order movable slots by first use in sheet order")
	f.BoolVar(&cleanup, "cleanup", false, "remove unused movable slots")
	f.StringVar(&apply, "apply", "", "save a previously reviewed plan")
	cmd.RunE = func(cmd *cobra.Command, args []string) error {
		original, err := os.ReadFile(args[0])
		if err != nil {
			return err
		}
		m, err := rombuild.ParseProject(original)
		if err != nil {
			return err
		}
		plan, err := m.PlanPatterns(allocate, order, cleanup)
		if err != nil {
			return err
		}
		data, err := json.MarshalIndent(plan.Project, "", "  ")
		if err != nil {
			return err
		}
		hash := sha256.New()
		hash.Write(original)
		fmt.Fprintf(hash, "\x00%q %t %t\x00", allocate, order, cleanup)
		hash.Write(data)
		token := fmt.Sprintf("%x", hash.Sum(nil))
		if f.Changed("apply") {
			if token != apply {
				return fmt.Errorf("pattern plan changed or invalid token, review again")
			}
			if plan.AddedSheets > 0 || !slices.Equal(plan.Before, plan.After) {
				if err = replaceReviewed(args[0], original, append(data, '\n'), os.Rename); err != nil {
					return err
				}
			}
		}
		return json.NewEncoder(cmd.OutOrStdout()).Encode(struct {
			rombuild.PatternPlan
			Token   string `json:"token"`
			Applied bool   `json:"applied"`
		}{plan, token, apply != ""})
	}
	return cmd
}
