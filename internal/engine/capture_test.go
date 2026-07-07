package engine

import (
	"context"
	"io"
	"testing"

	"github.com/devsnap-io/devsnap/internal/config"
	"github.com/devsnap-io/devsnap/internal/platform"
	"github.com/devsnap-io/devsnap/internal/plugin"
	"github.com/devsnap-io/devsnap/internal/snapshot"
	"github.com/devsnap-io/devsnap/internal/ui"
	"github.com/devsnap-io/devsnap/pkg/types"
	"github.com/stretchr/testify/assert"
)

func TestCaptureService_Execute(t *testing.T) {
	reg := plugin.NewRegistry()
	cfg := config.Default("/tmp/devsnap_test")
	plat := &platform.Info{
		PlatformInfo: types.PlatformInfo{OS: "linux"},
	}
	manager := snapshot.NewManager(cfg.SnapshotDir)
	reporter := ui.NewLogger(io.Discard, false) // Ignore output

	service := NewCaptureService(reg, manager, plat, cfg, reporter)
	opts := CaptureOptions{}

	report, err := service.Execute(context.Background(), opts)
	assert.Error(t, err) // Should error because no plugins are registered
	assert.Nil(t, report)
}
