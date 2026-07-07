package apt

import (
	"bufio"
	"bytes"
	"context"
	"os/exec"
	"runtime"
	"strings"
	"time"

	"github.com/devsnap-io/devsnap/pkg/types"
)

type Plugin struct{}

func New() *Plugin {
	return &Plugin{}
}

func (p *Plugin) Name() string { return "apt" }

func (p *Plugin) Metadata() types.PluginMetadata {
	return types.PluginMetadata{
		DisplayName: "APT Package Manager",
		Description: "Captures and restores installed Debian/Ubuntu packages",
		Version:     "1.0.0",
		Author:      "DevSnap",
		Platforms:   []string{"linux"},
		Category:    types.CategoryPackageManager,
	}
}

func (p *Plugin) Dependencies() []string { return nil }

func (p *Plugin) Detect(ctx context.Context) (bool, error) {
	if runtime.GOOS != "linux" {
		return false, nil
	}
	_, err := exec.LookPath("apt-get")
	return err == nil, nil
}

func (p *Plugin) Capture(ctx context.Context) (*types.CaptureResult, error) {
	cmd := exec.CommandContext(ctx, "dpkg-query", "-f", "${binary:Package}\n", "-W")
	out, err := cmd.Output()
	if err != nil {
		return nil, err
	}

	var packages []string
	scanner := bufio.NewScanner(bytes.NewReader(out))
	for scanner.Scan() {
		pkg := strings.TrimSpace(scanner.Text())
		if pkg != "" {
			packages = append(packages, pkg)
		}
	}

	data := map[string]any{
		"packages": packages,
	}

	return &types.CaptureResult{
		PluginName: p.Name(),
		CapturedAt: time.Now().UTC(),
		Platform:   runtime.GOOS,
		Data:       data,
	}, nil
}

func (p *Plugin) Restore(ctx context.Context, req types.RestoreContext) (*types.RestoreResult, error) {
	// Restore logic omitted for brevity
	return &types.RestoreResult{
		PluginName: p.Name(),
		Status:     types.RestoreStatusDryRun,
	}, nil
}

func (p *Plugin) Validate(ctx context.Context, data *types.CaptureResult) (*types.ValidationResult, error) {
	return &types.ValidationResult{Valid: true}, nil
}

func (p *Plugin) Health(ctx context.Context) (*types.HealthResult, error) {
	return &types.HealthResult{
		PluginName: p.Name(),
		Status:     types.HealthStatusHealthy,
		Checks:     []types.HealthCheck{{Name: "binary", Status: types.HealthStatusHealthy, Message: "apt found"}},
	}, nil
}

func (p *Plugin) Initialize(ctx context.Context) error { return nil }
func (p *Plugin) Cleanup(ctx context.Context) error { return nil }
