package doctor

import (
	"context"
	"testing"

	"github.com/devsnap-io/devsnap/internal/diff"
	"github.com/devsnap-io/devsnap/internal/inspector"
	"github.com/devsnap-io/devsnap/internal/plugin"
	"github.com/devsnap-io/devsnap/pkg/types"
	"github.com/stretchr/testify/assert"
)

func TestDriftDetection(t *testing.T) {
	reg := plugin.NewRegistry()
	insp := inspector.New(reg, 1)
	differ := diff.NewEngine(reg, insp)
	driftEngine := NewDriftDetectionEngine(differ)

	snapshot := &types.Snapshot{
		ID: "trusted",
		Plugins: []types.PluginEntry{
			{Name: "git", Status: types.PluginStatusCaptured},
		},
	}

	_, err := driftEngine.Detect(context.Background(), snapshot)
	assert.NoError(t, err)
}

func TestRecommendationEngine(t *testing.T) {
	recEngine := NewRecommendationEngine()

	findings := []Finding{
		{
			Severity: SeverityWarning,
			Message:  "PATH issue",
			Recommendation: &Recommendation{
				Action: "Fix PATH",
			},
		},
	}

	drift := &DriftSummary{
		Items: []DriftItem{
			{Type: DriftRemoved, Category: "Software", Name: "jq"},
		},
	}

	recs := recEngine.Generate(findings, drift)
	assert.Len(t, recs, 2)
	assert.Equal(t, "Fix PATH", recs[0].Action)
	assert.Contains(t, recs[1].Action, "Restore missing Software jq")
}
