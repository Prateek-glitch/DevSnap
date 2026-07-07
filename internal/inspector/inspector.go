package inspector

import (
	"context"
	"time"

	"github.com/devsnap-io/devsnap/internal/plugin"
	"github.com/devsnap-io/devsnap/pkg/types"
)

// MachineInspector captures the current state of the workstation without persisting it.
type MachineInspector struct {
	registry *plugin.Registry
	executor *plugin.Executor
}

// New creates a MachineInspector.
func New(registry *plugin.Registry, maxConcurrency int) *MachineInspector {
	return &MachineInspector{
		registry: registry,
		executor: plugin.NewExecutor(registry, nil, maxConcurrency),
	}
}

// Inspect runs Detect and Capture on the current machine and returns the state in memory.
func (i *MachineInspector) Inspect(ctx context.Context, platformOS string, plugins []types.Plugin) (map[string]*types.CaptureResult, error) {
	// Execute plugins concurrently
	execResult := i.executor.CaptureAll(ctx, plugins, platformOS, func(name string, result *types.CaptureResult, duration time.Duration, err error) {
		// Callback can be ignored for pure inspection, or logged if needed
	})

	return execResult.Results, nil
}
