package snapshot

import (
	"context"

	"github.com/devsnap-io/devsnap/pkg/types"
)

// Repository defines the contract for persisting and retrieving snapshots.
// This interface abstracts away the underlying storage mechanism (e.g. file system, S3).
type Repository interface {
	// Save atomically persists a snapshot and its associated files to storage.
	Save(ctx context.Context, snap *types.Snapshot, pluginData map[string][]byte, files map[string][]byte) error

	// Load retrieves a snapshot and its plugin data by ID.
	Load(ctx context.Context, id string) (*types.Snapshot, map[string]*types.CaptureResult, error)

	// List returns all available snapshots.
	List(ctx context.Context) ([]types.Snapshot, error)

	// Delete removes a snapshot by ID.
	Delete(ctx context.Context, id string) error

	// Verify reads the snapshot and checks its integrity checksums.
	// Returns a map of file path to expected checksum and actual checksum if mismatched.
	VerifyChecksums(ctx context.Context, id string) (map[string]error, error)
}
