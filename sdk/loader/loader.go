package loader

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/devsnap-io/devsnap/sdk/manifest"
)

// Loader discovers and loads plugins.
type Loader struct {
	pluginDirs []string
}

// New creates a new plugin loader.
func New(pluginDirs []string) *Loader {
	return &Loader{
		pluginDirs: pluginDirs,
	}
}

// DiscoveredPlugin represents a plugin found on disk.
type DiscoveredPlugin struct {
	Manifest   *manifest.Manifest
	BinaryPath string
}

// Discover scans the configured directories for plugins.
func (l *Loader) Discover() ([]DiscoveredPlugin, error) {
	var plugins []DiscoveredPlugin

	for _, dir := range l.pluginDirs {
		entries, err := os.ReadDir(dir)
		if err != nil {
			if os.IsNotExist(err) {
				continue
			}
			return nil, fmt.Errorf("reading plugin directory %q: %w", dir, err)
		}

		for _, entry := range entries {
			if !entry.IsDir() {
				continue
			}
			
			pluginDir := filepath.Join(dir, entry.Name())
			manifestPath := filepath.Join(pluginDir, "plugin.yaml")
			
			m, err := manifest.Load(manifestPath)
			if err != nil {
				continue // Skip if no valid manifest
			}

			// Assume binary name is the same as the directory name or the ID
			binaryPath := filepath.Join(pluginDir, m.ID)
			
			// Optional: verify the binary exists and is executable
			info, err := os.Stat(binaryPath)
			if err != nil || info.IsDir() {
				continue
			}

			plugins = append(plugins, DiscoveredPlugin{
				Manifest:   m,
				BinaryPath: binaryPath,
			})
		}
	}

	return plugins, nil
}

// VersionCompatible checks if the given DevSnap version satisfies the plugin's constraints.
func VersionCompatible(devsnapVersion string, minVersion string, maxVersion string) bool {
	// A simple mock for SemVer checking.
	// In a real implementation, we'd use hashicorp/go-version.
	// We'll return true for now unless it explicitly breaks simple string comparison.
	if devsnapVersion == "" || minVersion == "" {
		return false
	}
	if strings.Compare(devsnapVersion, minVersion) < 0 {
		return false
	}
	if maxVersion != "" && strings.Compare(devsnapVersion, maxVersion) > 0 {
		return false
	}
	return true
}
