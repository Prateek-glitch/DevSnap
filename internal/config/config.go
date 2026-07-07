// Package config manages DevSnap application configuration.
//
// Configuration is loaded from ~/.devsnap/config.yaml if it exists,
// with sensible defaults for all values. The configuration is intentionally
// simple for Phase 1 — it will grow as features are added.
//
// Design decision: Configuration is passed as a struct, not read from
// globals or singletons. This makes it testable and explicit.
package config

import (
	"fmt"
	"os"
	"path/filepath"

	"gopkg.in/yaml.v3"
)

// Config holds the application configuration.
type Config struct {
	// DataDir is the root directory for DevSnap data.
	// Default: ~/.devsnap
	DataDir string `yaml:"data_dir"`

	// SnapshotDir is where snapshots are stored.
	// Default: ~/.devsnap/snapshots
	SnapshotDir string `yaml:"snapshot_dir"`

	// DatabasePath is the path to the SQLite database.
	// Default: ~/.devsnap/devsnap.db
	DatabasePath string `yaml:"database_path"`

	// Capture holds capture-specific settings.
	Capture CaptureConfig `yaml:"capture"`

	// Restore holds restore-specific settings.
	Restore RestoreConfig `yaml:"restore"`

	// Plugins holds plugin-specific settings.
	Plugins PluginConfig `yaml:"plugins"`
}

// CaptureConfig holds settings for the capture operation.
type CaptureConfig struct {
	// ExcludePlugins lists plugin names to skip during capture.
	ExcludePlugins []string `yaml:"exclude_plugins,omitempty"`

	// MaxConcurrency limits the number of plugins executing concurrently.
	// Default: number of CPU cores.
	MaxConcurrency int `yaml:"max_concurrency"`
}

// RestoreConfig holds settings for the restore operation.
type RestoreConfig struct {
	// BackupExisting controls whether existing files are backed up
	// before being overwritten during restore.
	// Default: true
	BackupExisting bool `yaml:"backup_existing"`

	// DryRunByDefault controls whether restore defaults to dry-run mode.
	// Default: false (we prompt for confirmation instead)
	DryRunByDefault bool `yaml:"dry_run_by_default"`
}

// PluginConfig holds plugin system settings.
type PluginConfig struct {
	// FilteredEnvPrefixes lists environment variable prefixes that should
	// NOT be captured for security reasons.
	FilteredEnvPrefixes []string `yaml:"filtered_env_prefixes"`
}

// Default returns a Config with sensible default values.
func Default(homeDir string) *Config {
	dataDir := filepath.Join(homeDir, ".devsnap")
	return &Config{
		DataDir:      dataDir,
		SnapshotDir:  filepath.Join(dataDir, "snapshots"),
		DatabasePath: filepath.Join(dataDir, "devsnap.db"),
		Capture: CaptureConfig{
			MaxConcurrency: 0, // 0 means use runtime.NumCPU()
		},
		Restore: RestoreConfig{
			BackupExisting: true,
		},
		Plugins: PluginConfig{
			FilteredEnvPrefixes: defaultFilteredPrefixes(),
		},
	}
}

// defaultFilteredPrefixes returns environment variable prefixes that
// should be excluded from capture for security reasons.
func defaultFilteredPrefixes() []string {
	return []string{
		"AWS_",
		"AZURE_",
		"GCP_",
		"GOOGLE_",
		"TOKEN",
		"SECRET",
		"KEY",
		"PASSWORD",
		"CREDENTIAL",
		"AUTH",
		"PRIVATE",
		"API_KEY",
		"ACCESS_KEY",
		"SSH_AUTH_SOCK",
		"GPG_",
	}
}

// Load reads configuration from the default config file, falling back
// to defaults if the file doesn't exist.
func Load(homeDir string) (*Config, error) {
	cfg := Default(homeDir)

	configPath := filepath.Join(homeDir, ".devsnap", "config.yaml")
	data, err := os.ReadFile(configPath)
	if err != nil {
		if os.IsNotExist(err) {
			return cfg, nil // No config file — use defaults
		}
		return nil, fmt.Errorf("reading config file %s: %w", configPath, err)
	}

	if err := yaml.Unmarshal(data, cfg); err != nil {
		return nil, fmt.Errorf("parsing config file %s: %w", configPath, err)
	}

	return cfg, nil
}

// EnsureDirectories creates the data and snapshot directories if they
// don't exist. Called once at startup.
func (c *Config) EnsureDirectories() error {
	dirs := []string{c.DataDir, c.SnapshotDir}
	for _, dir := range dirs {
		if err := os.MkdirAll(dir, 0755); err != nil {
			return fmt.Errorf("creating directory %s: %w", dir, err)
		}
	}
	return nil
}
