package tester

import (
	"context"
	"github.com/devsnap-io/devsnap/pkg/types"
)

// MockContext creates a simple mock context for testing plugins.
func MockContext() context.Context {
	return context.Background()
}

// MockRestoreContext creates a test RestoreContext.
func MockRestoreContext() types.RestoreContext {
	return types.RestoreContext{
		Context:   context.Background(),
		Workspace: "/tmp/mock-workspace",
		DryRun:    true,
	}
}
