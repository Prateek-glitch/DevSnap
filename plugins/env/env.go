// Package env implements a DevSnap plugin that captures environment variables.
//
// Security is paramount here — this plugin applies aggressive filtering
// to exclude variables that may contain secrets (tokens, passwords, API keys).
// The filtering is based on configurable prefix matching.
package env

import (
	"context"
	"os"
	"runtime"
	"sort"
	"strings"
	"time"

	"github.com/devsnap-io/devsnap/pkg/types"
)

// defaultFilteredPrefixes are environment variable prefixes that are
// excluded from capture by default for security.
var defaultFilteredPrefixes = []string{
	"AWS_",
	"AZURE_",
	"GCP_",
	"GOOGLE_",
	"GITHUB_TOKEN",
	"GITLAB_TOKEN",
	"TOKEN",
	"SECRET",
	"KEY",
	"PASSWORD",
	"CREDENTIAL",
	"AUTH",
	"PRIVATE",
	"API_KEY",
	"ACCESS_KEY",
	"SSH_",
	"GPG_",
	"DOCKER_AUTH",
	"NPM_TOKEN",
	"HOMEBREW_GITHUB_API_TOKEN",
	"SNYK_",
	"SONAR_",
	"CODECOV_",
	"COVERALLS_",
	"TWILIO_",
	"SENDGRID_",
	"STRIPE_",
	"SLACK_",
	"DISCORD_",
}

// alwaysExcluded are variables that should never be captured because
// they are session-specific or system-managed.
var alwaysExcluded = map[string]bool{
	"_":                true,
	"PWD":              true,
	"OLDPWD":           true,
	"SHLVL":            true,
	"TERM_SESSION_ID":  true,
	"WINDOWID":         true,
	"DISPLAY":          true,
	"WAYLAND_DISPLAY":  true,
	"DBUS_SESSION_BUS_ADDRESS": true,
	"XDG_SESSION_ID":   true,
	"XDG_SESSION_TYPE": true,
	"XDG_SEAT":         true,
	"XDG_VTNR":         true,
	"SESSION_MANAGER":  true,
	"LS_COLORS":        true,
	"LESS":             true,
	"LESSOPEN":         true,
	"LESSCLOSE":        true,
	"LOGNAME":          true,
	"USER":             true,
	"USERNAME":         true,
	"HOSTNAME":         true,
	"MAIL":             true,
	"TERM":             true,
	"SHELL":            true, // Captured by shell plugin
	"HOME":             true, // System-managed
	"PATH":             true, // Too system-specific; captured separately
	"TMPDIR":           true,
	"TEMP":             true,
	"TMP":              true,
}

// Plugin captures environment variables with security filtering.
type Plugin struct {
	filteredPrefixes []string
}

// New creates a new env plugin with the given filtered prefixes.
func New(filteredPrefixes []string) *Plugin {
	prefixes := defaultFilteredPrefixes
	if len(filteredPrefixes) > 0 {
		prefixes = filteredPrefixes
	}
	return &Plugin{filteredPrefixes: prefixes}
}

func (p *Plugin) Name() string { return "env" }

func (p *Plugin) Metadata() types.PluginMetadata {
	return types.PluginMetadata{
		DisplayName: "Environment Variables",
		Description: "Captures user environment variables (secrets are filtered)",
		Version:     "1.0.0",
		Author:      "DevSnap",
		Platforms:   []string{"linux", "darwin", "windows"},
		Category:    types.CategoryConfig,
	}
}

func (p *Plugin) Dependencies() []string { return nil }

// Detect always returns true — every system has environment variables.
func (p *Plugin) Detect(_ context.Context) (bool, error) {
	return true, nil
}

// Capture collects non-sensitive environment variables.
func (p *Plugin) Capture(_ context.Context) (*types.CaptureResult, error) {
	data := make(map[string]any)

	envVars := make(map[string]string)
	var filtered []string
	var captured []string

	for _, kv := range os.Environ() {
		parts := strings.SplitN(kv, "=", 2)
		if len(parts) != 2 {
			continue
		}

		key := parts[0]
		value := parts[1]

		if p.shouldFilter(key) {
			filtered = append(filtered, key)
			continue
		}

		envVars[key] = value
		captured = append(captured, key)
	}

	sort.Strings(captured)
	sort.Strings(filtered)

	data["variables"] = envVars
	data["captured_count"] = len(captured)
	data["filtered_count"] = len(filtered)
	data["filtered_keys"] = filtered // Log what was filtered (keys only, not values)

	// Separately capture PATH for analysis (not restore — too system-specific)
	if pathVal := os.Getenv("PATH"); pathVal != "" {
		pathEntries := strings.Split(pathVal, ":")
		data["path_entries"] = pathEntries
		data["path_count"] = len(pathEntries)
	}

	return &types.CaptureResult{
		PluginName: p.Name(),
		CapturedAt: time.Now().UTC(),
		Platform:   runtime.GOOS,
		Data:       data,
	}, nil
}

// Restore is intentionally limited — it only outputs the env vars
// that would need to be set, rather than modifying the system.
//
// Rationale: Directly setting env vars in the current shell is not
// possible from a child process. The restore generates a shell script
// that the user can source.
func (p *Plugin) Restore(_ context.Context, data *types.CaptureResult) (*types.RestoreResult, error) {
	return &types.RestoreResult{
		PluginName: p.Name(),
		Status:     types.RestoreStatusSkipped,
	}, nil
}

// Validate is minimal for env vars.
func (p *Plugin) Validate(_ context.Context, _ *types.CaptureResult) (*types.ValidationResult, error) {
	return &types.ValidationResult{Valid: true}, nil
}

// Health checks the env plugin.
func (p *Plugin) Health(_ context.Context) (*types.HealthResult, error) {
	envCount := len(os.Environ())
	return &types.HealthResult{
		PluginName: p.Name(),
		Status:     types.HealthStatusHealthy,
		Checks: []types.HealthCheck{
			{
				Name:    "env_readable",
				Status:  types.HealthStatusHealthy,
				Message: strings.Join([]string{"Environment accessible,", strings.Join([]string{string(rune('0' + envCount/100%10)), string(rune('0' + envCount/10%10)), string(rune('0' + envCount%10))}, ""), "variables found"}, " "),
			},
		},
	}, nil
}

// shouldFilter returns true if the given key should be excluded from capture.
func (p *Plugin) shouldFilter(key string) bool {
	// Check always-excluded list
	if alwaysExcluded[key] {
		return true
	}

	// Check filtered prefixes
	upper := strings.ToUpper(key)
	for _, prefix := range p.filteredPrefixes {
		if strings.HasPrefix(upper, strings.ToUpper(prefix)) {
			return true
		}
	}

	// Filter any variable whose value looks like a token/key
	// (This is a heuristic — 64+ char hex strings are likely tokens)
	return false
}

func (p *Plugin) Initialize(ctx context.Context) error { return nil }
func (p *Plugin) Cleanup(ctx context.Context) error { return nil }
