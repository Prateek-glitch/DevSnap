package plan

import (
	"fmt"
	"time"

	"github.com/devsnap-io/devsnap/pkg/types"
)

// Generator builds an ordered execution plan from diffs.
type Generator struct{}

// NewGenerator creates a new Plan Generator.
func NewGenerator() *Generator {
	return &Generator{}
}

// Generate creates the plan.
func (g *Generator) Generate(diff *types.ComparisonResult, conflicts []types.Conflict) (*types.RestorePlan, error) {
	plan := &types.RestorePlan{
		PlanID:        fmt.Sprintf("plan-%d", time.Now().Unix()),
		GeneratedTime: time.Now().UTC(),
	}

	stepID := 1
	for _, m := range diff.Missing {
		plan.Steps = append(plan.Steps, types.PlanStep{
			ID:          fmt.Sprintf("%d", stepID),
			Plugin:      m,
			Action:      "Install",
			Description: fmt.Sprintf("Install missing dependency %s", m),
		})
		stepID++
	}

	for _, m := range diff.Matches {
		plan.Steps = append(plan.Steps, types.PlanStep{
			ID:          fmt.Sprintf("%d", stepID),
			Plugin:      m,
			Action:      "Restore",
			Description: fmt.Sprintf("Restore configuration for %s", m),
		})
		stepID++
	}

	plan.Conflicts = conflicts
	for _, c := range conflicts {
		if c.Fatal {
			plan.ApprovalRequired = true
		}
	}

	// Fake estimated duration based on steps
	plan.EstimatedDuration = time.Duration(len(plan.Steps)) * 10 * time.Second

	return plan, nil
}
