package diff

import (
	"context"
	"testing"

	"github.com/devsnap-io/devsnap/internal/plugin"
	"github.com/devsnap-io/devsnap/pkg/types"
	"github.com/stretchr/testify/assert"
)

type mockDifferPlugin struct {
	types.Plugin
}

func (m *mockDifferPlugin) Name() string { return "mock" }
func (m *mockDifferPlugin) Metadata() types.PluginMetadata { return types.PluginMetadata{} }
func (m *mockDifferPlugin) Initialize(ctx context.Context) error { return nil }
func (m *mockDifferPlugin) Cleanup(ctx context.Context) error { return nil }
func (m *mockDifferPlugin) Detect(ctx context.Context) (bool, error) { return true, nil }
func (m *mockDifferPlugin) Dependencies() []string { return nil }

func (m *mockDifferPlugin) Diff(ctx context.Context, source, target *types.CaptureResult) (*types.DiffResult, error) {
	return &types.DiffResult{
		PluginName: "mock",
		Differences: []types.PropertyDiff{
			{
				Name:       "version",
				Previous:   "1.0",
				Current:    "2.0",
				ChangeType: "Modified",
			},
		},
	}, nil
}

func TestCompareSnapshots(t *testing.T) {
	reg := plugin.NewRegistry()
	_ = reg.Register(&mockDifferPlugin{})
	
	engine := NewEngine(reg, nil)

	source := &types.Snapshot{
		Plugins: []types.PluginEntry{
			{Name: "git"},
			{Name: "mock"},
		},
	}

	target := &types.Snapshot{
		Plugins: []types.PluginEntry{
			{Name: "git"},
			{Name: "mock"},
			{Name: "curl"}, // Added
		},
	}

	// Wait, if target has curl, and source doesn't, that's an add.
	// We removed 'git' from target? No, target has git.

	report, err := engine.CompareSnapshots(context.Background(), source, target)
	assert.NoError(t, err)

	assert.Equal(t, 1, report.Summary.TotalAdded)
	assert.Equal(t, 0, report.Summary.TotalRemoved)
	// mock modifies 'version'
	assert.Equal(t, 1, report.Summary.TotalModified)
	// git is unchanged
	assert.Equal(t, 1, report.Summary.TotalUnchanged)
}
