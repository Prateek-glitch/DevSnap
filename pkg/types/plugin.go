// Package types defines the public contracts for the DevSnap plugin system.
//
// This package is the single point of truth for all interfaces and domain types
// that plugins must implement and engines must consume. It is intentionally
// placed in pkg/ so that future external plugin authors can import it without
// pulling in internal dependencies.
//
// Design decisions:
//   - Plugin interface is kept minimal (8 methods) to reduce implementation burden.
//   - CaptureResult.Data uses map[string]any for flexibility — plugins define
//     their own schema without requiring core changes.
//   - All methods accept context.Context for cancellation and timeout propagation.
//   - File content is handled separately from YAML serialization to support
//     large files without memory pressure.
package types

import (
	"context"
	"time"
)

// Plugin is the contract that every software integration must implement.
//
// The core engine is completely decoupled from plugin internals. It discovers
// plugins via the Registry, checks applicability via Detect, and orchestrates
// Capture/Restore without knowing what software the plugin manages.
//
// Implementers should ensure:
//   - Name() returns a lowercase, hyphen-separated identifier (e.g., "apt", "vscode", "go-sdk").
//   - Detect() is fast and side-effect free — it only checks presence.
//   - Capture() is read-only — it must not modify system state.
//   - Restore() is idempotent — safe to run multiple times with the same input.
//   - All methods respect context cancellation.
type Plugin interface {
	Name() string
	Metadata() PluginMetadata
	Initialize(ctx context.Context) error
	Cleanup(ctx context.Context) error
	Detect(ctx context.Context) (bool, error)
	Dependencies() []string
}

// PluginMetadata describes a plugin for display, filtering, and documentation.
type PluginMetadata struct {
	// DisplayName is the human-readable name shown in CLI output.
	// Example: "APT Package Manager"
	DisplayName string `yaml:"display_name" json:"display_name"`

	// Description is a short explanation of what this plugin captures/restores.
	Description string `yaml:"description" json:"description"`

	// Version is the plugin version following semver.
	Version string `yaml:"version" json:"version"`

	// Author is the plugin author or maintainer.
	Author string `yaml:"author" json:"author"`

	// Platforms lists the operating systems this plugin supports.
	// Valid values: "linux", "darwin", "windows".
	Platforms []string `yaml:"platforms" json:"platforms"`

	// Category classifies the plugin for grouping and filtering.
	// Valid values: "package_manager", "language", "editor", "config", "system".
	Category PluginCategory `yaml:"category" json:"category"`
}

// PluginCategory classifies plugins for grouping and filtering.
type PluginCategory string

const (
	CategoryPackageManager PluginCategory = "package_manager"
	CategoryLanguage       PluginCategory = "language"
	CategoryEditor         PluginCategory = "editor"
	CategoryConfig         PluginCategory = "config"
	CategorySystem         PluginCategory = "system"
)

// CaptureResult holds the output of a plugin's Capture operation.
type CaptureResult struct {
	// PluginName identifies which plugin produced this result.
	PluginName string `yaml:"plugin" json:"plugin"`

	// CapturedAt records when the capture was performed.
	CapturedAt time.Time `yaml:"captured_at" json:"captured_at"`

	// Platform records the OS where the capture was performed.
	Platform string `yaml:"platform" json:"platform"`

	// Data holds plugin-specific structured data.
	// Each plugin defines its own schema within this map.
	// Examples:
	//   - apt plugin: {"packages": [...], "sources": [...]}
	//   - git plugin: {"user.name": "...", "user.email": "..."}
	Data map[string]any `yaml:"data" json:"data"`

	// Files lists configuration files that were captured.
	// The actual file content is stored separately in the snapshot
	// directory, not serialized into YAML.
	Files []CapturedFile `yaml:"files,omitempty" json:"files,omitempty"`

	// Warnings contains non-fatal issues encountered during capture.
	Warnings []string `yaml:"warnings,omitempty" json:"warnings,omitempty"`
}

// CapturedFile represents a configuration file that was captured.
type CapturedFile struct {
	// SourcePath is the absolute path where this file was found.
	SourcePath string `yaml:"source_path" json:"source_path"`

	// RelativeTo indicates what the path is relative to.
	// Valid values: "home" (~), "config" (~/.config), "system" (/).
	RelativeTo string `yaml:"relative_to" json:"relative_to"`

	// RelativePath is the path relative to RelativeTo.
	// Used for platform-independent file placement during restore.
	RelativePath string `yaml:"relative_path" json:"relative_path"`

	// Content holds the file bytes. This field is NOT serialized to YAML —
	// it is written to the snapshot's files/ directory separately.
	Content []byte `yaml:"-" json:"-"`

	// Hash is the SHA-256 hex digest of the file content.
	// Used for integrity verification during restore.
	Hash string `yaml:"sha256" json:"sha256"`

	// Permissions is the Unix file permission string (e.g., "0644").
	Permissions string `yaml:"permissions" json:"permissions"`
}

// RestoreStatus indicates the outcome of a restore operation.
type RestoreStatus string

const (
	RestoreStatusSuccess RestoreStatus = "success"
	RestoreStatusPartial RestoreStatus = "partial"
	RestoreStatusFailed  RestoreStatus = "failed"
	RestoreStatusSkipped RestoreStatus = "skipped"
	RestoreStatusDryRun  RestoreStatus = "dry_run"
)

// RestoreResult reports the outcome of a plugin's Restore operation.
type RestoreResult struct {
	// PluginName identifies which plugin produced this result.
	PluginName string `yaml:"plugin" json:"plugin"`

	// Status is the overall outcome of the restore.
	Status RestoreStatus `yaml:"status" json:"status"`

	// Installed lists items that were successfully installed/restored.
	Installed []string `yaml:"installed,omitempty" json:"installed,omitempty"`

	// Skipped lists items that were already present (idempotent skip).
	Skipped []string `yaml:"skipped,omitempty" json:"skipped,omitempty"`

	// Failed lists items that could not be installed/restored.
	Failed []string `yaml:"failed,omitempty" json:"failed,omitempty"`

	// Errors contains error messages for failed items.
	Errors []string `yaml:"errors,omitempty" json:"errors,omitempty"`

	// Duration records how long the restore took.
	Duration time.Duration `yaml:"duration" json:"duration"`
}

// HealthStatus indicates the health state of a plugin or check.
type HealthStatus string

const (
	HealthStatusHealthy  HealthStatus = "healthy"
	HealthStatusDegraded HealthStatus = "degraded"
	HealthStatusUnhealthy HealthStatus = "unhealthy"
	HealthStatusUnknown  HealthStatus = "unknown"
)

// HealthResult reports the diagnostic status of a plugin.
type HealthResult struct {
	// PluginName identifies which plugin was checked.
	PluginName string `yaml:"plugin" json:"plugin"`

	// Status is the overall health status.
	Status HealthStatus `yaml:"status" json:"status"`

	// Checks contains individual diagnostic assertions.
	Checks []HealthCheck `yaml:"checks" json:"checks"`
}

// HealthCheck is a single diagnostic assertion within a health report.
type HealthCheck struct {
	// Name describes what was checked (e.g., "binary_exists", "config_readable").
	Name string `yaml:"name" json:"name"`

	// Status is the outcome of this individual check.
	Status HealthStatus `yaml:"status" json:"status"`

	// Message provides human-readable details about the check result.
	Message string `yaml:"message" json:"message"`

	// Fix suggests a remediation action if the check failed.
	Fix string `yaml:"fix,omitempty" json:"fix,omitempty"`
}

// ValidationResult reports whether snapshot data is valid for restore.
type ValidationResult struct {
	// Valid is true if the data can be restored without issues.
	Valid bool `yaml:"valid" json:"valid"`

	// Issues lists problems that would prevent successful restore.
	Issues []string `yaml:"issues,omitempty" json:"issues,omitempty"`

	// Warnings lists potential problems that won't prevent restore
	// but may cause unexpected behavior.
	Warnings []string `yaml:"warnings,omitempty" json:"warnings,omitempty"`
}

// PropertyDiff represents a semantic difference found by a plugin.
type PropertyDiff struct {
	// Name is the key or property that changed.
	Name string `yaml:"name" json:"name"`
	
	// Previous is the value in the source snapshot.
	Previous any `yaml:"previous,omitempty" json:"previous,omitempty"`
	
	// Current is the value in the target machine or snapshot.
	Current any `yaml:"current,omitempty" json:"current,omitempty"`
	
	// ChangeType is the action: "Added", "Removed", "Modified".
	ChangeType string `yaml:"change_type" json:"change_type"`
}

// DiffResult is returned by a plugin's Diff capability.
type DiffResult struct {
	PluginName string `yaml:"plugin" json:"plugin"`
	Differences []PropertyDiff `yaml:"differences" json:"differences"`
}
