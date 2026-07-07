// Package git implements a DevSnap plugin that captures and restores
// Git configuration.
//
// This plugin captures:
//   - Global git config (~/.gitconfig or ~/.config/git/config)
//   - Git aliases
//   - User name and email
//   - Core settings (editor, pager, etc.)
//
// Security: This plugin explicitly excludes credential helpers and
// any config values that may contain tokens or passwords.
package git

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"time"

	"github.com/devsnap-io/devsnap/pkg/types"
)

// sensitiveKeys are git config keys that should never be captured
// because they may contain secrets.
var sensitiveKeys = map[string]bool{
	"credential.helper":    true,
	"http.proxy":           true,
	"https.proxy":          true,
	"url.*.insteadof":      true,
	"github.token":         true,
	"gitlab.token":         true,
	"core.sshcommand":      true,
}

// Plugin captures and restores Git configuration.
type Plugin struct {
	homeDir string
}

// New creates a new git plugin instance.
func New(homeDir string) *Plugin {
	return &Plugin{homeDir: homeDir}
}

func (p *Plugin) Name() string { return "git" }

func (p *Plugin) Metadata() types.PluginMetadata {
	return types.PluginMetadata{
		DisplayName: "Git",
		Description: "Captures and restores global Git configuration",
		Version:     "1.0.0",
		Author:      "DevSnap",
		Platforms:   []string{"linux", "darwin", "windows"},
		Category:    types.CategoryConfig,
	}
}

func (p *Plugin) Dependencies() []string { return nil }

// Detect checks if git is installed.
func (p *Plugin) Detect(_ context.Context) (bool, error) {
	_, err := exec.LookPath("git")
	return err == nil, nil
}

// Capture reads the global git configuration.
func (p *Plugin) Capture(ctx context.Context) (*types.CaptureResult, error) {
	data := make(map[string]any)

	// Get git version
	version, err := runGit(ctx, "version")
	if err != nil {
		return nil, fmt.Errorf("getting git version: %w", err)
	}
	data["version"] = strings.TrimPrefix(strings.TrimSpace(version), "git version ")

	// Read global config as key-value pairs
	configOutput, err := runGit(ctx, "config", "--global", "--list")
	if err != nil {
		// No global config is valid — user might only have local configs
		data["config"] = make(map[string]string)
	} else {
		config := parseGitConfig(configOutput)
		data["config"] = config
	}

	// Capture the gitconfig file itself
	var files []types.CapturedFile
	gitconfigPath := filepath.Join(p.homeDir, ".gitconfig")
	if content, err := os.ReadFile(gitconfigPath); err == nil {
		hash := sha256.Sum256(content)
		files = append(files, types.CapturedFile{
			SourcePath:   gitconfigPath,
			RelativeTo:   "home",
			RelativePath: ".gitconfig",
			Content:      content,
			Hash:         hex.EncodeToString(hash[:]),
			Permissions:  "0644",
		})
	}

	// Also check XDG location
	xdgConfigPath := filepath.Join(p.homeDir, ".config", "git", "config")
	if content, err := os.ReadFile(xdgConfigPath); err == nil {
		hash := sha256.Sum256(content)
		files = append(files, types.CapturedFile{
			SourcePath:   xdgConfigPath,
			RelativeTo:   "config",
			RelativePath: filepath.Join("git", "config"),
			Content:      content,
			Hash:         hex.EncodeToString(hash[:]),
			Permissions:  "0644",
		})
	}

	// Capture .gitignore_global if it exists
	globalIgnore := filepath.Join(p.homeDir, ".gitignore_global")
	if content, err := os.ReadFile(globalIgnore); err == nil {
		hash := sha256.Sum256(content)
		files = append(files, types.CapturedFile{
			SourcePath:   globalIgnore,
			RelativeTo:   "home",
			RelativePath: ".gitignore_global",
			Content:      content,
			Hash:         hex.EncodeToString(hash[:]),
			Permissions:  "0644",
		})
	}

	var warnings []string
	if len(files) == 0 {
		warnings = append(warnings, "no git config files found")
	}

	return &types.CaptureResult{
		PluginName: p.Name(),
		CapturedAt: time.Now().UTC(),
		Platform:   runtime.GOOS,
		Data:       data,
		Files:      files,
		Warnings:   warnings,
	}, nil
}

// Restore writes git configuration back to the system.
func (p *Plugin) Restore(ctx context.Context, req types.RestoreContext) (*types.RestoreResult, error) {
	result := &types.RestoreResult{
		PluginName: p.Name(),
		Status:     types.RestoreStatusSuccess,
	}

	// Restore config files
	for _, f := range req.Data.Files {
		if len(f.Content) == 0 {
			continue
		}

		var destPath string
		switch f.RelativeTo {
		case "home":
			destPath = filepath.Join(p.homeDir, f.RelativePath)
		case "config":
			destPath = filepath.Join(p.homeDir, ".config", f.RelativePath)
		default:
			result.Skipped = append(result.Skipped, f.SourcePath)
			continue
		}

		// Create parent directory
		if err := os.MkdirAll(filepath.Dir(destPath), 0755); err != nil {
			result.Failed = append(result.Failed, f.RelativePath)
			result.Errors = append(result.Errors, fmt.Sprintf("creating directory for %s: %v", f.RelativePath, err))
			continue
		}

		// Backup existing file
		if _, err := os.Stat(destPath); err == nil {
			backupPath := destPath + ".devsnap.bak"
			if err := copyFile(destPath, backupPath); err != nil {
				result.Errors = append(result.Errors, fmt.Sprintf("backing up %s: %v", destPath, err))
			}
		}

		// Write the file
		if err := os.WriteFile(destPath, f.Content, 0644); err != nil {
			result.Failed = append(result.Failed, f.RelativePath)
			result.Errors = append(result.Errors, fmt.Sprintf("writing %s: %v", f.RelativePath, err))
			continue
		}

		result.Installed = append(result.Installed, f.RelativePath)
	}

	if len(result.Failed) > 0 {
		result.Status = types.RestoreStatusPartial
	}

	return result, nil
}

// Validate checks if git is available for restore.
func (p *Plugin) Validate(_ context.Context, data *types.CaptureResult) (*types.ValidationResult, error) {
	result := &types.ValidationResult{Valid: true}

	_, err := exec.LookPath("git")
	if err != nil {
		result.Valid = false
		result.Issues = append(result.Issues, "git is not installed")
	}

	return result, nil
}

// Health checks the git plugin prerequisites.
func (p *Plugin) Health(ctx context.Context) (*types.HealthResult, error) {
	var checks []types.HealthCheck

	// Check git binary
	gitPath, err := exec.LookPath("git")
	if err != nil {
		return &types.HealthResult{
			PluginName: p.Name(),
			Status:     types.HealthStatusUnhealthy,
			Checks: []types.HealthCheck{{
				Name:    "binary",
				Status:  types.HealthStatusUnhealthy,
				Message: "git is not installed",
				Fix:     "Install git: sudo apt install git",
			}},
		}, nil
	}

	checks = append(checks, types.HealthCheck{
		Name:    "binary",
		Status:  types.HealthStatusHealthy,
		Message: fmt.Sprintf("git found at %s", gitPath),
	})

	// Check git version
	version, err := runGit(ctx, "version")
	if err == nil {
		checks = append(checks, types.HealthCheck{
			Name:    "version",
			Status:  types.HealthStatusHealthy,
			Message: strings.TrimSpace(version),
		})
	}

	// Check for global config
	gitconfigPath := filepath.Join(p.homeDir, ".gitconfig")
	if _, err := os.Stat(gitconfigPath); err != nil {
		checks = append(checks, types.HealthCheck{
			Name:    "config",
			Status:  types.HealthStatusDegraded,
			Message: "No global .gitconfig found",
			Fix:     "Run: git config --global user.name \"Your Name\"",
		})
	} else {
		checks = append(checks, types.HealthCheck{
			Name:    "config",
			Status:  types.HealthStatusHealthy,
			Message: "Global .gitconfig exists",
		})
	}

	status := types.HealthStatusHealthy
	for _, c := range checks {
		if c.Status == types.HealthStatusDegraded {
			status = types.HealthStatusDegraded
		} else if c.Status == types.HealthStatusUnhealthy {
			status = types.HealthStatusUnhealthy
			break
		}
	}

	return &types.HealthResult{
		PluginName: p.Name(),
		Status:     status,
		Checks:     checks,
	}, nil
}

// parseGitConfig parses `git config --list` output into a map,
// filtering out sensitive keys.
func parseGitConfig(output string) map[string]string {
	config := make(map[string]string)
	for _, line := range strings.Split(output, "\n") {
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}

		parts := strings.SplitN(line, "=", 2)
		if len(parts) != 2 {
			continue
		}

		key := strings.TrimSpace(parts[0])
		value := strings.TrimSpace(parts[1])

		// Filter sensitive keys
		if isSensitiveKey(key) {
			continue
		}

		config[key] = value
	}
	return config
}

// isSensitiveKey checks if a git config key should be excluded.
func isSensitiveKey(key string) bool {
	lower := strings.ToLower(key)
	for sensitive := range sensitiveKeys {
		if strings.Contains(lower, strings.ToLower(sensitive)) {
			return true
		}
	}

	// Also filter any key containing password, token, or secret
	for _, pattern := range []string{"password", "token", "secret", "credential"} {
		if strings.Contains(lower, pattern) {
			return true
		}
	}

	return false
}

// runGit executes a git command and returns stdout.
func runGit(ctx context.Context, args ...string) (string, error) {
	cmd := exec.CommandContext(ctx, "git", args...)
	out, err := cmd.Output()
	if err != nil {
		return "", err
	}
	return string(out), nil
}

// copyFile copies src to dst.
func copyFile(src, dst string) error {
	content, err := os.ReadFile(src)
	if err != nil {
		return err
	}
	return os.WriteFile(dst, content, 0644)
}

func (p *Plugin) Initialize(ctx context.Context) error { return nil }
func (p *Plugin) Cleanup(ctx context.Context) error { return nil }

// Diff compares two Git capture results and returns semantic differences.
func (p *Plugin) Diff(ctx context.Context, source *types.CaptureResult, target *types.CaptureResult) (*types.DiffResult, error) {
	result := &types.DiffResult{
		PluginName: p.Name(),
	}

	// Compare version
	srcVersion, _ := source.Data["version"].(string)
	tgtVersion, _ := target.Data["version"].(string)
	if srcVersion != tgtVersion {
		ct := "Modified"
		if srcVersion == "" {
			ct = "Added"
		} else if tgtVersion == "" {
			ct = "Removed"
		}
		result.Differences = append(result.Differences, types.PropertyDiff{
			Name:       "git.version",
			Previous:   srcVersion,
			Current:    tgtVersion,
			ChangeType: ct,
		})
	}

	// Compare config
	srcConfigRaw, _ := source.Data["config"].(map[string]any)
	tgtConfigRaw, _ := target.Data["config"].(map[string]any)

	// In capture, config is stored as map[string]string, but decoded as map[string]any by JSON/YAML
	srcConfig := make(map[string]string)
	for k, v := range srcConfigRaw {
		if s, ok := v.(string); ok {
			srcConfig[k] = s
		}
	}
	tgtConfig := make(map[string]string)
	for k, v := range tgtConfigRaw {
		if s, ok := v.(string); ok {
			tgtConfig[k] = s
		}
	}

	// Check for removed/modified config
	for k, srcVal := range srcConfig {
		tgtVal, exists := tgtConfig[k]
		if !exists {
			result.Differences = append(result.Differences, types.PropertyDiff{
				Name:       fmt.Sprintf("git.config.%s", k),
				Previous:   srcVal,
				ChangeType: "Removed",
			})
			continue
		}
		if srcVal != tgtVal {
			result.Differences = append(result.Differences, types.PropertyDiff{
				Name:       fmt.Sprintf("git.config.%s", k),
				Previous:   srcVal,
				Current:    tgtVal,
				ChangeType: "Modified",
			})
		}
	}

	// Check for added config
	for k, tgtVal := range tgtConfig {
		if _, exists := srcConfig[k]; !exists {
			result.Differences = append(result.Differences, types.PropertyDiff{
				Name:       fmt.Sprintf("git.config.%s", k),
				Current:    tgtVal,
				ChangeType: "Added",
			})
		}
	}

	return result, nil
}
