package plugin

import (
	"context"
	"testing"

	"github.com/devsnap-io/devsnap/pkg/types"
	"github.com/stretchr/testify/assert"
)

type mockPlugin struct {
	name string
	deps []string
}

func (m *mockPlugin) Name() string                               { return m.name }
func (m *mockPlugin) Metadata() types.PluginMetadata             { return types.PluginMetadata{Platforms: []string{"linux", "darwin", "windows"}} }
func (m *mockPlugin) Initialize(ctx context.Context) error       { return nil }
func (m *mockPlugin) Cleanup(ctx context.Context) error          { return nil }
func (m *mockPlugin) Dependencies() []string                     { return m.deps }
func (m *mockPlugin) Detect(ctx context.Context) (bool, error)   { return true, nil }
// mockPlugin implements the base Plugin interface
func TestRegistry_Register(t *testing.T) {
	reg := NewRegistry()
	p1 := &mockPlugin{name: "a"}
	
	err := reg.Register(p1)
	assert.NoError(t, err)

	err = reg.Register(p1)
	assert.ErrorContains(t, err, "already registered")
}

func TestRegistry_FilterByPlatform(t *testing.T) {
	reg := NewRegistry()
	p1 := &mockPlugin{name: "a"}
	reg.Register(p1)

	plugins := reg.FilterByPlatform("linux")
	assert.Len(t, plugins, 1)

	plugins = reg.FilterByPlatform("unknown")
	assert.Len(t, plugins, 0)
}

type basicPlugin struct{ mockPlugin }

type capturePlugin struct{ mockPlugin }
func (c *capturePlugin) Capture(ctx context.Context) (*types.CaptureResult, error) { return nil, nil }

type fullPlugin struct{ mockPlugin }
func (f *fullPlugin) Capture(ctx context.Context) (*types.CaptureResult, error) { return nil, nil }
func (f *fullPlugin) Restore(ctx context.Context, req types.RestoreContext) (*types.RestoreResult, error) { return nil, nil }
func (f *fullPlugin) Validate(ctx context.Context, data *types.CaptureResult) (*types.ValidationResult, error) { return nil, nil }
func (f *fullPlugin) Health(ctx context.Context) (*types.HealthResult, error) { return nil, nil }
func (f *fullPlugin) Verify(ctx context.Context, data *types.CaptureResult) (*types.ValidationResult, error) { return nil, nil }
func (f *fullPlugin) Diff(ctx context.Context, source *types.CaptureResult, target *types.CaptureResult) (*types.DiffResult, error) { return nil, nil }

func TestRegistry_Capabilities(t *testing.T) {
	reg := NewRegistry()
	reg.Register(&basicPlugin{mockPlugin{name: "basic"}})
	reg.Register(&capturePlugin{mockPlugin{name: "capture"}})
	reg.Register(&fullPlugin{mockPlugin{name: "full"}})

	// Capture capability
	capturers := reg.FilterByCapability(types.CapabilityCapture)
	assert.Len(t, capturers, 2)

	// Restore capability
	restorers := reg.FilterByCapability(types.CapabilityRestore)
	assert.Len(t, restorers, 1)
	assert.Equal(t, "full", restorers[0].Name())

	// Doctor capability
	doctors := reg.FilterByCapability(types.CapabilityDoctor)
	assert.Len(t, doctors, 1)

	// Verify capability
	verifiers := reg.FilterByCapability(types.CapabilityVerify)
	assert.Len(t, verifiers, 1)

	// Diff capability
	differs := reg.FilterByCapability(types.CapabilityDiff)
	assert.Len(t, differs, 1)
}

func TestSupportsCapability(t *testing.T) {
	basic := &basicPlugin{mockPlugin{name: "basic"}}
	full := &fullPlugin{mockPlugin{name: "full"}}

	assert.False(t, SupportsCapability(basic, types.CapabilityCapture))
	assert.True(t, SupportsCapability(full, types.CapabilityCapture))
	assert.True(t, SupportsCapability(full, types.CapabilityRestore))
	assert.True(t, SupportsCapability(full, types.CapabilityDoctor))
	assert.True(t, SupportsCapability(full, types.CapabilityVerify))
	assert.True(t, SupportsCapability(full, types.CapabilityDiff))
	assert.False(t, SupportsCapability(full, types.Capability("Unknown")))
}
