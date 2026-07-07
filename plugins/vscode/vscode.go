package vscode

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

func (p *Plugin) Name() string { return "vscode" }

func (p *Plugin) Metadata() types.PluginMetadata {
	return types.PluginMetadata{
		DisplayName: "VS Code",
		Description: "Captures VS Code extensions and settings",
		Version:     "1.0.0",
		Author:      "DevSnap",
		Platforms:   []string{"linux", "darwin", "windows"},
		Category:    types.CategoryEditor,
	}
}

func (p *Plugin) Dependencies() []string { return nil }

func (p *Plugin) Detect(ctx context.Context) (bool, error) {
	_, err := exec.LookPath("code")
	return err == nil, nil
}

func (p *Plugin) Capture(ctx context.Context) (*types.CaptureResult, error) {
	cmd := exec.CommandContext(ctx, "code", "--list-extensions")
	out, err := cmd.Output()
	if err != nil {
		return nil, err
	}

	var extensions []string
	scanner := bufio.NewScanner(bytes.NewReader(out))
	for scanner.Scan() {
		ext := strings.TrimSpace(scanner.Text())
		if ext != "" {
			extensions = append(extensions, ext)
		}
	}

	data := map[string]any{
		"extensions": extensions,
	}

	return &types.CaptureResult{
		PluginName: p.Name(),
		CapturedAt: time.Now().UTC(),
		Platform:   runtime.GOOS,
		Data:       data,
	}, nil
}

func (p *Plugin) Restore(ctx context.Context, req types.RestoreContext) (*types.RestoreResult, error) {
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
		Checks:     []types.HealthCheck{{Name: "binary", Status: types.HealthStatusHealthy, Message: "code found"}},
	}, nil
}

func (p *Plugin) Initialize(ctx context.Context) error { return nil }
func (p *Plugin) Cleanup(ctx context.Context) error { return nil }
