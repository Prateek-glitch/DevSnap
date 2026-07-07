package compare

import (
	"fmt"

	"github.com/devsnap-io/devsnap/pkg/types"
)

// Engine compares the desired snapshot against the current machine.
type Engine struct{}

// NewEngine creates a Comparison Engine.
func NewEngine() *Engine {
	return &Engine{}
}

// Diff performs a structural comparison between the snapshot and current state.
func (e *Engine) Diff(desired *types.Snapshot, current map[string]*types.CaptureResult) (*types.ComparisonResult, error) {
	result := &types.ComparisonResult{}

	// Simple check: if it's in desired but not current -> missing
	// If it's in both -> check version/diff (stubbed for now)
	for _, p := range desired.Plugins {
		if p.Status != types.PluginStatusCaptured {
			continue
		}

		if _, exists := current[p.Name]; !exists {
			result.Missing = append(result.Missing, p.Name)
		} else {
			// For this sprint, we assume they match structurally if they both exist.
			result.Matches = append(result.Matches, p.Name)
		}
	}

	return result, nil
}

// ConflictDetector identifies unsafe operations.
type ConflictDetector struct{}

// NewConflictDetector creates a Conflict Detector.
func NewConflictDetector() *ConflictDetector {
	return &ConflictDetector{}
}

// Detect flags OS mismatches, architecture differences, or structural blockers.
func (c *ConflictDetector) Detect(diff *types.ComparisonResult, snapOS, currentOS string) []types.Conflict {
	var conflicts []types.Conflict

	if snapOS != currentOS {
		conflicts = append(conflicts, types.Conflict{
			Type:        "OSMismatch",
			Description: fmt.Sprintf("Snapshot OS (%s) differs from Current OS (%s)", snapOS, currentOS),
			Fatal:       true,
		})
	}

	for _, m := range diff.Unsupported {
		conflicts = append(conflicts, types.Conflict{
			Type:        "UnsupportedPlugin",
			Description: fmt.Sprintf("Plugin %s is not supported on this architecture", m),
			Fatal:       false,
		})
	}

	return conflicts
}
