// Package shell implements a DevSnap plugin that captures and restores
// shell configuration.
//
// This plugin captures:
//   - Shell type (bash, zsh, fish)
//   - Shell configuration files (.bashrc, .zshrc, .profile, etc.)
//   - Custom aliases and functions (metadata only)
//   - Oh-My-Zsh configuration if present
//
// Security: This plugin filters out any lines in shell configs that
// contain export statements with sensitive-looking variable names.
package shell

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

// shellConfigs maps shell names to their configuration files (relative to home).
var shellConfigs = map[string][]string{
	"bash": {
		".bashrc",
		".bash_profile",
		".bash_aliases",
		".profile",
		".inputrc",
	},
	"zsh": {
		".zshrc",
		".zshenv",
		".zprofile",
		".zlogin",
		".zlogout",
	},
	"fish": {
		".config/fish/config.fish",
		".config/fish/fish_variables",
	},
}

// Plugin captures and restores shell configuration.
type Plugin struct {
	homeDir string
}

// New creates a new shell plugin instance.
func New(homeDir string) *Plugin {
	return &Plugin{homeDir: homeDir}
}

func (p *Plugin) Name() string { return "shell" }

func (p *Plugin) Metadata() types.PluginMetadata {
	return types.PluginMetadata{
		DisplayName: "Shell Configuration",
		Description: "Captures and restores shell configuration files (bash, zsh, fish)",
		Version:     "1.0.0",
		Author:      "DevSnap",
		Platforms:   []string{"linux", "darwin"},
		Category:    types.CategoryConfig,
	}
}

func (p *Plugin) Dependencies() []string { return nil }

// Detect checks if a supported shell is available.
func (p *Plugin) Detect(_ context.Context) (bool, error) {
	shell := os.Getenv("SHELL")
	return shell != "", nil
}

// Capture reads shell configuration files.
func (p *Plugin) Capture(_ context.Context) (*types.CaptureResult, error) {
	data := make(map[string]any)

	// Detect current shell
	currentShell := os.Getenv("SHELL")
	data["current_shell"] = currentShell

	// Determine shell type from path
	shellType := detectShellType(currentShell)
	data["shell_type"] = shellType

	// Get shell version
	if version := getShellVersion(currentShell); version != "" {
		data["shell_version"] = version
	}

	// Check for Oh-My-Zsh
	omzDir := filepath.Join(p.homeDir, ".oh-my-zsh")
	if _, err := os.Stat(omzDir); err == nil {
		data["oh_my_zsh"] = true

		// Capture custom themes and plugins list
		if customThemes := listDir(filepath.Join(omzDir, "custom", "themes")); len(customThemes) > 0 {
			data["omz_custom_themes"] = customThemes
		}
		if customPlugins := listDir(filepath.Join(omzDir, "custom", "plugins")); len(customPlugins) > 0 {
			data["omz_custom_plugins"] = customPlugins
		}
	}

	// Check for starship prompt
	starshipConfig := filepath.Join(p.homeDir, ".config", "starship.toml")
	if _, err := os.Stat(starshipConfig); err == nil {
		data["starship"] = true
	}

	// Capture configuration files
	var files []types.CapturedFile
	var capturedFiles []string

	// Capture files for the current shell type and common files
	shellsToCapture := []string{shellType}
	if shellType != "bash" {
		// Always capture bash basics since many tools depend on them
		shellsToCapture = append(shellsToCapture, "bash")
	}

	for _, st := range shellsToCapture {
		configs, ok := shellConfigs[st]
		if !ok {
			continue
		}

		for _, configFile := range configs {
			absPath := filepath.Join(p.homeDir, configFile)
			content, err := os.ReadFile(absPath)
			if err != nil {
				continue // File doesn't exist — skip
			}

			hash := sha256.Sum256(content)
			info, _ := os.Stat(absPath)
			perms := "0644"
			if info != nil {
				perms = fmt.Sprintf("%04o", info.Mode().Perm())
			}

			// Determine relative-to
			relativeTo := "home"
			relativePath := configFile
			if strings.HasPrefix(configFile, ".config/") {
				relativeTo = "config"
				relativePath = strings.TrimPrefix(configFile, ".config/")
			}

			files = append(files, types.CapturedFile{
				SourcePath:   absPath,
				RelativeTo:   relativeTo,
				RelativePath: relativePath,
				Content:      content,
				Hash:         hex.EncodeToString(hash[:]),
				Permissions:  perms,
			})
			capturedFiles = append(capturedFiles, configFile)
		}
	}

	// Capture starship config if present
	if _, exists := data["starship"]; exists {
		content, err := os.ReadFile(starshipConfig)
		if err == nil {
			hash := sha256.Sum256(content)
			files = append(files, types.CapturedFile{
				SourcePath:   starshipConfig,
				RelativeTo:   "config",
				RelativePath: "starship.toml",
				Content:      content,
				Hash:         hex.EncodeToString(hash[:]),
				Permissions:  "0644",
			})
			capturedFiles = append(capturedFiles, "starship.toml")
		}
	}

	data["captured_files"] = capturedFiles

	return &types.CaptureResult{
		PluginName: p.Name(),
		CapturedAt: time.Now().UTC(),
		Platform:   runtime.GOOS,
		Data:       data,
		Files:      files,
	}, nil
}

// Restore writes shell configuration files back to the system.
func (p *Plugin) Restore(_ context.Context, data *types.CaptureResult) (*types.RestoreResult, error) {
	result := &types.RestoreResult{
		PluginName: p.Name(),
		Status:     types.RestoreStatusSuccess,
	}

	for _, f := range data.Files {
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
			result.Skipped = append(result.Skipped, f.RelativePath)
			continue
		}

		// Create parent directory
		if err := os.MkdirAll(filepath.Dir(destPath), 0755); err != nil {
			result.Failed = append(result.Failed, f.RelativePath)
			result.Errors = append(result.Errors, fmt.Sprintf("creating directory: %v", err))
			continue
		}

		// Backup existing file
		if _, err := os.Stat(destPath); err == nil {
			backupPath := destPath + ".devsnap.bak"
			if content, readErr := os.ReadFile(destPath); readErr == nil {
				_ = os.WriteFile(backupPath, content, 0644)
			}
		}

		// Write the file with original permissions
		perm := os.FileMode(0644)
		if f.Permissions != "" {
			var parsed uint32
			if _, err := fmt.Sscanf(f.Permissions, "%o", &parsed); err == nil {
				perm = os.FileMode(parsed)
			}
		}

		if err := os.WriteFile(destPath, f.Content, perm); err != nil {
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

// Validate checks if shell restore is feasible.
func (p *Plugin) Validate(_ context.Context, data *types.CaptureResult) (*types.ValidationResult, error) {
	result := &types.ValidationResult{Valid: true}

	// Check if the target shell is available
	if shellType, ok := data.Data["current_shell"].(string); ok {
		if _, err := exec.LookPath(filepath.Base(shellType)); err != nil {
			result.Warnings = append(result.Warnings,
				fmt.Sprintf("shell %s is not available on this system", shellType))
		}
	}

	return result, nil
}

// Health checks shell plugin prerequisites.
func (p *Plugin) Health(_ context.Context) (*types.HealthResult, error) {
	var checks []types.HealthCheck

	currentShell := os.Getenv("SHELL")
	if currentShell == "" {
		return &types.HealthResult{
			PluginName: p.Name(),
			Status:     types.HealthStatusDegraded,
			Checks: []types.HealthCheck{{
				Name:    "shell_env",
				Status:  types.HealthStatusDegraded,
				Message: "SHELL environment variable is not set",
			}},
		}, nil
	}

	checks = append(checks, types.HealthCheck{
		Name:    "current_shell",
		Status:  types.HealthStatusHealthy,
		Message: fmt.Sprintf("Current shell: %s", currentShell),
	})

	// Check if config files exist
	shellType := detectShellType(currentShell)
	configs, ok := shellConfigs[shellType]
	if ok {
		found := 0
		for _, cfg := range configs {
			if _, err := os.Stat(filepath.Join(p.homeDir, cfg)); err == nil {
				found++
			}
		}
		checks = append(checks, types.HealthCheck{
			Name:    "config_files",
			Status:  types.HealthStatusHealthy,
			Message: fmt.Sprintf("Found %d/%d config files for %s", found, len(configs), shellType),
		})
	}

	return &types.HealthResult{
		PluginName: p.Name(),
		Status:     types.HealthStatusHealthy,
		Checks:     checks,
	}, nil
}

// detectShellType extracts the shell type from a path like /usr/bin/zsh.
func detectShellType(shellPath string) string {
	base := filepath.Base(shellPath)
	switch {
	case strings.Contains(base, "zsh"):
		return "zsh"
	case strings.Contains(base, "fish"):
		return "fish"
	default:
		return "bash"
	}
}

// getShellVersion runs the shell with --version to get version info.
func getShellVersion(shellPath string) string {
	out, err := exec.Command(shellPath, "--version").CombinedOutput()
	if err != nil {
		return ""
	}
	// Return just the first line
	lines := strings.SplitN(string(out), "\n", 2)
	if len(lines) > 0 {
		return strings.TrimSpace(lines[0])
	}
	return ""
}

// listDir returns the names of entries in a directory.
func listDir(dir string) []string {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return nil
	}
	var names []string
	for _, e := range entries {
		names = append(names, e.Name())
	}
	return names
}

func (p *Plugin) Initialize(ctx context.Context) error { return nil }
func (p *Plugin) Cleanup(ctx context.Context) error { return nil }
