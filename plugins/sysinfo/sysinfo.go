// Package sysinfo implements a DevSnap plugin that captures system information.
//
// This plugin captures:
//   - OS and distribution details
//   - CPU and memory information
//   - Kernel version
//   - Hostname
//   - Installed shells
//   - Default shell
//
// It does NOT capture secrets or identifying information beyond hostname.
// System info is useful for verifying snapshot compatibility during restore.
package sysinfo

import (
	"bufio"
	"context"
	"fmt"
	"os"
	"os/exec"
	"runtime"
	"strings"
	"time"

	"github.com/devsnap-io/devsnap/pkg/types"
)

// Plugin captures system information.
type Plugin struct{}

// New creates a new sysinfo plugin instance.
func New() *Plugin {
	return &Plugin{}
}

func (p *Plugin) Name() string { return "sysinfo" }

func (p *Plugin) Metadata() types.PluginMetadata {
	return types.PluginMetadata{
		DisplayName: "System Information",
		Description: "Captures OS, hardware, and system configuration details",
		Version:     "1.0.0",
		Author:      "DevSnap",
		Platforms:   []string{"linux", "darwin", "windows"},
		Category:    types.CategorySystem,
	}
}

func (p *Plugin) Dependencies() []string { return nil }

// Detect always returns true — every system has system information.
func (p *Plugin) Detect(_ context.Context) (bool, error) {
	return true, nil
}

// Capture collects system information.
func (p *Plugin) Capture(_ context.Context) (*types.CaptureResult, error) {
	data := make(map[string]any)

	// OS information
	data["os"] = runtime.GOOS
	data["arch"] = runtime.GOARCH
	data["num_cpu"] = runtime.NumCPU()

	// Hostname
	hostname, err := os.Hostname()
	if err == nil {
		data["hostname"] = hostname
	}

	// Linux-specific information
	if runtime.GOOS == "linux" {
		if distro := readOSRelease(); distro != nil {
			data["distro"] = distro
		}
	}

	// Kernel version
	if kernel := getKernelVersion(); kernel != "" {
		data["kernel"] = kernel
	}

	// Memory info (Linux)
	if runtime.GOOS == "linux" {
		if memInfo := getMemoryInfo(); memInfo != nil {
			data["memory"] = memInfo
		}
	}

	// Available shells
	if shells := getInstalledShells(); len(shells) > 0 {
		data["available_shells"] = shells
	}

	// Default shell
	if defaultShell := os.Getenv("SHELL"); defaultShell != "" {
		data["default_shell"] = defaultShell
	}

	// Go version (useful since DevSnap is built with Go)
	data["go_version"] = runtime.Version()

	return &types.CaptureResult{
		PluginName: p.Name(),
		CapturedAt: time.Now().UTC(),
		Platform:   runtime.GOOS,
		Data:       data,
	}, nil
}

// Restore is a no-op for sysinfo — system information is read-only.
func (p *Plugin) Restore(_ context.Context, _ *types.CaptureResult) (*types.RestoreResult, error) {
	return &types.RestoreResult{
		PluginName: p.Name(),
		Status:     types.RestoreStatusSkipped,
	}, nil
}

// Validate checks if the snapshot data is compatible with this system.
func (p *Plugin) Validate(_ context.Context, data *types.CaptureResult) (*types.ValidationResult, error) {
	result := &types.ValidationResult{Valid: true}

	// Warn if OS differs
	if snapOS, ok := data.Data["os"].(string); ok && snapOS != runtime.GOOS {
		result.Warnings = append(result.Warnings,
			fmt.Sprintf("snapshot was taken on %s, current system is %s", snapOS, runtime.GOOS))
	}

	// Warn if architecture differs
	if snapArch, ok := data.Data["arch"].(string); ok && snapArch != runtime.GOARCH {
		result.Warnings = append(result.Warnings,
			fmt.Sprintf("snapshot architecture is %s, current system is %s", snapArch, runtime.GOARCH))
	}

	return result, nil
}

// Health checks if system information can be gathered.
func (p *Plugin) Health(_ context.Context) (*types.HealthResult, error) {
	checks := []types.HealthCheck{
		{
			Name:    "os_detection",
			Status:  types.HealthStatusHealthy,
			Message: fmt.Sprintf("OS detected: %s/%s", runtime.GOOS, runtime.GOARCH),
		},
	}

	hostname, err := os.Hostname()
	if err != nil {
		checks = append(checks, types.HealthCheck{
			Name:    "hostname",
			Status:  types.HealthStatusDegraded,
			Message: fmt.Sprintf("Cannot detect hostname: %v", err),
		})
	} else {
		checks = append(checks, types.HealthCheck{
			Name:    "hostname",
			Status:  types.HealthStatusHealthy,
			Message: fmt.Sprintf("Hostname: %s", hostname),
		})
	}

	return &types.HealthResult{
		PluginName: p.Name(),
		Status:     types.HealthStatusHealthy,
		Checks:     checks,
	}, nil
}

// readOSRelease parses /etc/os-release into a map.
func readOSRelease() map[string]string {
	f, err := os.Open("/etc/os-release")
	if err != nil {
		return nil
	}
	defer f.Close()

	result := make(map[string]string)
	scanner := bufio.NewScanner(f)
	for scanner.Scan() {
		line := scanner.Text()
		parts := strings.SplitN(line, "=", 2)
		if len(parts) == 2 {
			key := strings.ToLower(parts[0])
			value := strings.Trim(parts[1], "\"")
			result[key] = value
		}
	}
	return result
}

// getKernelVersion returns the kernel version string.
func getKernelVersion() string {
	out, err := exec.Command("uname", "-r").Output()
	if err != nil {
		return ""
	}
	return strings.TrimSpace(string(out))
}

// getMemoryInfo reads /proc/meminfo for total memory.
func getMemoryInfo() map[string]string {
	f, err := os.Open("/proc/meminfo")
	if err != nil {
		return nil
	}
	defer f.Close()

	result := make(map[string]string)
	scanner := bufio.NewScanner(f)
	for scanner.Scan() {
		line := scanner.Text()
		parts := strings.SplitN(line, ":", 2)
		if len(parts) == 2 {
			key := strings.TrimSpace(parts[0])
			value := strings.TrimSpace(parts[1])
			if key == "MemTotal" || key == "MemAvailable" || key == "SwapTotal" {
				result[strings.ToLower(key)] = value
			}
		}
	}
	return result
}

// getInstalledShells returns a list of installed shells from /etc/shells.
func getInstalledShells() []string {
	f, err := os.Open("/etc/shells")
	if err != nil {
		return nil
	}
	defer f.Close()

	var shells []string
	scanner := bufio.NewScanner(f)
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line != "" && !strings.HasPrefix(line, "#") {
			shells = append(shells, line)
		}
	}
	return shells
}

func (p *Plugin) Initialize(ctx context.Context) error { return nil }
func (p *Plugin) Cleanup(ctx context.Context) error { return nil }
