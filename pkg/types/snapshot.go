package types

import "time"

// Snapshot represents a complete point-in-time capture of a developer's
// workstation configuration. It is the root object serialized as snapshot.yaml.
type Snapshot struct {
	// Version is the snapshot format version. Used for forward compatibility.
	// Current version: "1".
	Version string `yaml:"version" json:"version"`

	// SchemaVersion defines the validation schema version.
	SchemaVersion string `yaml:"schema_version" json:"schema_version"`

	// GeneratorVersion is the version of DevSnap that created the snapshot.
	GeneratorVersion string `yaml:"generator_version" json:"generator_version"`

	// ID is a unique identifier for this snapshot.
	// Format: "YYYYMMDD-HHMMSS-<random8>".
	ID string `yaml:"id" json:"id"`

	// CreatedAt records when the snapshot was taken.
	CreatedAt time.Time `yaml:"created_at" json:"created_at"`

	// CreatedBy is the username of the developer who created the snapshot.
	CreatedBy string `yaml:"created_by" json:"created_by"`

	// Hostname is the machine name where the snapshot was taken.
	Hostname string `yaml:"hostname" json:"hostname"`

	// Platform contains operating system and hardware information.
	Platform PlatformInfo `yaml:"platform" json:"platform"`

	// Plugins lists the capture status of each plugin.
	Plugins []PluginEntry `yaml:"plugins" json:"plugins"`

	// Metadata contains aggregate statistics about the capture.
	Metadata SnapshotMetadata `yaml:"metadata" json:"metadata"`
}

// PlatformInfo describes the operating system and hardware.
type PlatformInfo struct {
	// OS is the operating system: "linux", "darwin", "windows".
	OS string `yaml:"os" json:"os"`

	// Arch is the CPU architecture: "amd64", "arm64".
	Arch string `yaml:"arch" json:"arch"`

	// Distro is the Linux distribution name and version (empty on non-Linux).
	// Example: "Ubuntu 24.04 LTS"
	Distro string `yaml:"distro,omitempty" json:"distro,omitempty"`

	// Kernel is the kernel version string.
	Kernel string `yaml:"kernel,omitempty" json:"kernel,omitempty"`
}

// PluginEntry records the capture result for a single plugin in the manifest.
type PluginEntry struct {
	// Name is the plugin identifier (matches Plugin.Name()).
	Name string `yaml:"name" json:"name"`

	// Status is the capture outcome: "captured", "skipped", "failed".
	Status PluginStatus `yaml:"status" json:"status"`

	// File is the relative path to the plugin's data file within the snapshot.
	// Example: "plugins/apt.yaml"
	File string `yaml:"file,omitempty" json:"file,omitempty"`

	// Duration records how long the plugin took to execute.
	Duration string `yaml:"duration" json:"duration"`

	// Error contains the error message if the plugin failed.
	Error string `yaml:"error,omitempty" json:"error,omitempty"`
}

// PluginStatus indicates the outcome of a plugin capture.
type PluginStatus string

const (
	PluginStatusCaptured PluginStatus = "captured"
	PluginStatusSkipped  PluginStatus = "skipped"
	PluginStatusFailed   PluginStatus = "failed"
)

// SnapshotMetadata contains aggregate statistics about a capture.
type SnapshotMetadata struct {
	// TotalPlugins is the number of registered plugins.
	TotalPlugins int `yaml:"total_plugins" json:"total_plugins"`

	// Successful is the number of plugins that captured successfully.
	Successful int `yaml:"successful" json:"successful"`

	// Failed is the number of plugins that encountered errors.
	Failed int `yaml:"failed" json:"failed"`

	// Skipped is the number of plugins that were not applicable.
	Skipped int `yaml:"skipped" json:"skipped"`

	// TotalDuration is the wall-clock time for the entire capture.
	TotalDuration string `yaml:"total_duration" json:"total_duration"`

	// Tags are user-provided labels for organizing snapshots.
	Tags []string `yaml:"tags,omitempty" json:"tags,omitempty"`

	// Notes is an optional user-provided description.
	Notes string `yaml:"notes,omitempty" json:"notes,omitempty"`
}
