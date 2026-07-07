// Package snapshot manages the creation, loading, and listing of snapshots.
//
// A snapshot is a directory containing:
//   - snapshot.yaml — the root manifest
//   - plugins/    — per-plugin capture data (YAML files)
//   - files/      — captured configuration files
//
// Snapshots are stored under ~/.devsnap/snapshots/<snapshot-id>/.
package snapshot

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"

	"github.com/devsnap-io/devsnap/internal/platform"
	"github.com/devsnap-io/devsnap/internal/plugin"
	"github.com/devsnap-io/devsnap/pkg/types"
	"gopkg.in/yaml.v3"
)

// Manager handles snapshot CRUD operations.
//
// It is responsible for:
//   - Generating snapshot IDs
//   - Creating the snapshot directory structure
//   - Writing the manifest and plugin data files
//   - Loading snapshots from disk
//   - Listing available snapshots
type Manager struct {
	snapshotDir string
}

// NewManager creates a snapshot manager for the given directory.
func NewManager(snapshotDir string) *Manager {
	return &Manager{
		snapshotDir: snapshotDir,
	}
}

// Create writes a new snapshot to disk from capture results.
//
// It generates a unique ID, creates the directory structure, writes
// plugin data files, captures referenced files, and writes the manifest.
func (m *Manager) Create(
	ctx context.Context,
	platform *platform.Info,
	execResult *plugin.ExecutorResult,
	tags []string,
	notes string,
) (*types.Snapshot, error) {
	// Generate snapshot ID
	id := generateSnapshotID()
	snapDir := filepath.Join(m.snapshotDir, id)

	// Create temporary staging directory inside .devsnap/.tmp/
	// This ensures atomic rename works across partitions because they are on the same disk.
	tmpDir := filepath.Join(m.snapshotDir, ".tmp", id)
	defer os.RemoveAll(tmpDir)

	pluginsDir := filepath.Join(tmpDir, "plugins")
	filesDir := filepath.Join(tmpDir, "files")
	for _, dir := range []string{tmpDir, pluginsDir, filesDir} {
		if err := os.MkdirAll(dir, 0755); err != nil {
			return nil, fmt.Errorf("creating temporary snapshot directory %s: %w", dir, err)
		}
	}

	checksums := make(map[string]string)

	// Write plugin data files and build manifest entries
	var pluginEntries []types.PluginEntry
	successful, failed, skipped := 0, 0, 0

	// Process successful captures
	for name, result := range execResult.Results {
		relPath := filepath.Join("plugins", name+".yaml")
		absPath := filepath.Join(tmpDir, relPath)

		// Write plugin data
		data, err := yaml.Marshal(result)
		if err != nil {
			return nil, fmt.Errorf("marshaling plugin %s data: %w", name, err)
		}

		if err := os.WriteFile(absPath, data, 0644); err != nil {
			return nil, fmt.Errorf("writing plugin %s data: %w", name, err)
		}
		checksums[relPath] = HashFile(data)

		// Write captured files
		if err := m.writeCapturedFiles(filesDir, result.Files, checksums); err != nil {
			return nil, fmt.Errorf("writing captured files for %s: %w", name, err)
		}

		pluginEntries = append(pluginEntries, types.PluginEntry{
			Name:     name,
			Status:   types.PluginStatusCaptured,
			File:     relPath,
			Duration: "0s", // Will be improved with actual timing
		})
		successful++
	}

	// Process skipped plugins
	for name, reason := range execResult.Skipped {
		pluginEntries = append(pluginEntries, types.PluginEntry{
			Name:     name,
			Status:   types.PluginStatusSkipped,
			Duration: "0s",
			Error:    reason,
		})
		skipped++
	}

	// Process failed plugins
	for name, err := range execResult.Errors {
		pluginEntries = append(pluginEntries, types.PluginEntry{
			Name:     name,
			Status:   types.PluginStatusFailed,
			Duration: "0s",
			Error:    err.Error(),
		})
		failed++
	}

	// Sort plugin entries by name for deterministic output
	sort.Slice(pluginEntries, func(i, j int) bool {
		return pluginEntries[i].Name < pluginEntries[j].Name
	})

	// Build snapshot manifest
	snap := &types.Snapshot{
		Version:          "1",
		SchemaVersion:    "v1",
		GeneratorVersion: "devsnap-1.0.0", // Hardcoded for now
		ID:               id,
		CreatedAt:        time.Now().UTC(),
		CreatedBy:        platform.Username,
		Hostname:         platform.Hostname,
		Platform:         platform.PlatformInfo,
		Plugins:          pluginEntries,
		Metadata: types.SnapshotMetadata{
			TotalPlugins:  successful + failed + skipped,
			Successful:    successful,
			Failed:        failed,
			Skipped:       skipped,
			TotalDuration: execResult.Duration.String(),
			Tags:          tags,
			Notes:         notes,
		},
	}

	// Write manifest
	manifestPath := filepath.Join(tmpDir, "snapshot.yaml")
	manifestData, err := yaml.Marshal(snap)
	if err != nil {
		return nil, fmt.Errorf("marshaling snapshot manifest: %w", err)
	}

	// Prepend a comment header for human readability
	header := fmt.Sprintf("# DevSnap Snapshot\n# ID: %s\n# Created: %s\n# Host: %s\n---\n",
		id, snap.CreatedAt.Format(time.RFC3339), snap.Hostname)

	finalManifestData := []byte(header + string(manifestData))
	if err := os.WriteFile(manifestPath, finalManifestData, 0644); err != nil {
		return nil, fmt.Errorf("writing snapshot manifest: %w", err)
	}
	checksums["snapshot.yaml"] = HashFile(finalManifestData)

	// Write checksums
	checksumPath := filepath.Join(tmpDir, "checksums.yaml")
	checksumData, err := yaml.Marshal(checksums)
	if err != nil {
		return nil, fmt.Errorf("marshaling checksums: %w", err)
	}
	if err := os.WriteFile(checksumPath, checksumData, 0644); err != nil {
		return nil, fmt.Errorf("writing checksums file: %w", err)
	}

	// Atomic Rename
	if err := os.Rename(tmpDir, snapDir); err != nil {
		return nil, fmt.Errorf("atomic rename failed: %w", err)
	}

	return snap, nil
}

type checksumGenerator struct{}

// Load reads a snapshot and its plugin data from disk.
func (m *Manager) Load(ctx context.Context, snapshotID string) (*types.Snapshot, map[string]*types.CaptureResult, error) {
	snapDir := filepath.Join(m.snapshotDir, snapshotID)

	// Read manifest
	manifestPath := filepath.Join(snapDir, "snapshot.yaml")
	data, err := os.ReadFile(manifestPath)
	if err != nil {
		if os.IsNotExist(err) {
			return nil, nil, fmt.Errorf("snapshot %q not found", snapshotID)
		}
		return nil, nil, fmt.Errorf("reading snapshot manifest: %w", err)
	}

	var snap types.Snapshot
	if err := yaml.Unmarshal(data, &snap); err != nil {
		return nil, nil, fmt.Errorf("parsing snapshot manifest: %w", err)
	}

	// Read plugin data files
	captureResults := make(map[string]*types.CaptureResult)
	for _, entry := range snap.Plugins {
		if entry.Status != types.PluginStatusCaptured || entry.File == "" {
			continue
		}

		pluginPath := filepath.Join(snapDir, entry.File)
		pluginData, err := os.ReadFile(pluginPath)
		if err != nil {
			return nil, nil, fmt.Errorf("reading plugin data %s: %w", entry.Name, err)
		}

		var result types.CaptureResult
		if err := yaml.Unmarshal(pluginData, &result); err != nil {
			return nil, nil, fmt.Errorf("parsing plugin data %s: %w", entry.Name, err)
		}

		// Load file contents if any
		if err := m.loadCapturedFiles(filepath.Join(snapDir, "files"), &result); err != nil {
			return nil, nil, fmt.Errorf("loading captured files for %s: %w", entry.Name, err)
		}

		captureResults[entry.Name] = &result
	}

	return &snap, captureResults, nil
}

// List returns all available snapshots, sorted by creation time (newest first).
func (m *Manager) List() ([]types.Snapshot, error) {
	entries, err := os.ReadDir(m.snapshotDir)
	if err != nil {
		if os.IsNotExist(err) {
			return nil, nil
		}
		return nil, fmt.Errorf("listing snapshot directory: %w", err)
	}

	var snapshots []types.Snapshot
	for _, entry := range entries {
		if !entry.IsDir() {
			continue
		}

		manifestPath := filepath.Join(m.snapshotDir, entry.Name(), "snapshot.yaml")
		data, err := os.ReadFile(manifestPath)
		if err != nil {
			continue // Skip invalid snapshot directories
		}

		var snap types.Snapshot
		if err := yaml.Unmarshal(data, &snap); err != nil {
			continue
		}

		snapshots = append(snapshots, snap)
	}

	// Sort by creation time, newest first
	sort.Slice(snapshots, func(i, j int) bool {
		return snapshots[i].CreatedAt.After(snapshots[j].CreatedAt)
	})

	return snapshots, nil
}

// Latest returns the most recent snapshot, or an error if none exist.
func (m *Manager) Latest() (*types.Snapshot, error) {
	snapshots, err := m.List()
	if err != nil {
		return nil, err
	}
	if len(snapshots) == 0 {
		return nil, fmt.Errorf("no snapshots found")
	}
	return &snapshots[0], nil
}

// Delete removes a snapshot from disk.
func (m *Manager) Delete(snapshotID string) error {
	snapDir := filepath.Join(m.snapshotDir, snapshotID)
	if _, err := os.Stat(snapDir); os.IsNotExist(err) {
		return fmt.Errorf("snapshot %q not found", snapshotID)
	}
	return os.RemoveAll(snapDir)
}

// writeCapturedFiles writes captured file contents to the files/ directory.
func (m *Manager) writeCapturedFiles(filesDir string, files []types.CapturedFile, checksums map[string]string) error {
	for _, f := range files {
		if len(f.Content) == 0 {
			continue
		}

		// Create directory structure under files/
		destPath := filepath.Join(filesDir, f.RelativeTo, f.RelativePath)
		destDir := filepath.Dir(destPath)
		if err := os.MkdirAll(destDir, 0755); err != nil {
			return fmt.Errorf("creating directory for %s: %w", f.SourcePath, err)
		}

		if err := os.WriteFile(destPath, f.Content, 0644); err != nil {
			return fmt.Errorf("writing file %s: %w", destPath, err)
		}

		relPath := filepath.Join("files", f.RelativeTo, f.RelativePath)
		checksums[relPath] = HashFile(f.Content)
	}
	return nil
}

// loadCapturedFiles reads file contents from the files/ directory into
// the CaptureResult.
func (m *Manager) loadCapturedFiles(filesDir string, result *types.CaptureResult) error {
	for i := range result.Files {
		f := &result.Files[i]
		srcPath := filepath.Join(filesDir, f.RelativeTo, f.RelativePath)

		content, err := os.ReadFile(srcPath)
		if err != nil {
			if os.IsNotExist(err) {
				continue // File may not have been captured (e.g., too large)
			}
			return fmt.Errorf("reading captured file %s: %w", srcPath, err)
		}

		f.Content = content
	}
	return nil
}

// generateSnapshotID creates a unique snapshot identifier.
// Format: YYYYMMDD-HHMMSS-<random8hex>
func generateSnapshotID() string {
	now := time.Now()
	timestamp := now.Format("20060102-150405")

	// Generate 4 random bytes -> 8 hex chars
	randomBytes := make([]byte, 4)
	if _, err := rand.Read(randomBytes); err != nil {
		// Fallback to timestamp-only if crypto/rand fails (extremely unlikely)
		return timestamp
	}

	return fmt.Sprintf("%s-%s", timestamp, hex.EncodeToString(randomBytes))
}

// HashFile computes the SHA-256 hash of a byte slice.
func HashFile(content []byte) string {
	h := sha256.Sum256(content)
	return hex.EncodeToString(h[:])
}

// SanitizePath removes the home directory prefix for cleaner display.
func SanitizePath(path, homeDir string) string {
	if strings.HasPrefix(path, homeDir) {
		return "~" + strings.TrimPrefix(path, homeDir)
	}
	return path
}

// VerifyChecksums reads the snapshot and checks its integrity checksums.
// Returns a map of file path to expected checksum and actual checksum if mismatched.
func (m *Manager) VerifyChecksums(ctx context.Context, snapshotID string) (map[string]error, error) {
	snapDir := filepath.Join(m.snapshotDir, snapshotID)
	checksumPath := filepath.Join(snapDir, "checksums.yaml")
	
	data, err := os.ReadFile(checksumPath)
	if err != nil {
		if os.IsNotExist(err) {
			return nil, fmt.Errorf("checksums.yaml missing: snapshot is unverified or legacy")
		}
		return nil, fmt.Errorf("reading checksums.yaml: %w", err)
	}

	var checksums map[string]string
	if err := yaml.Unmarshal(data, &checksums); err != nil {
		return nil, fmt.Errorf("parsing checksums.yaml: %w", err)
	}

	errorsMap := make(map[string]error)

	for relPath, expectedHash := range checksums {
		absPath := filepath.Join(snapDir, relPath)
		content, err := os.ReadFile(absPath)
		if err != nil {
			errorsMap[relPath] = fmt.Errorf("file missing or unreadable: %w", err)
			continue
		}

		actualHash := HashFile(content)
		if actualHash != expectedHash {
			errorsMap[relPath] = fmt.Errorf("checksum mismatch: expected %s, got %s", expectedHash, actualHash)
		}
	}

	return errorsMap, nil
}
