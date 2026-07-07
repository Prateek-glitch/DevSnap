package tester

import (
	"testing"
)

func TestMockContexts(t *testing.T) {
	ctx := MockContext()
	if ctx == nil {
		t.Error("expected non-nil MockContext")
	}

	restoreCtx := MockRestoreContext()
	if restoreCtx.Workspace == "" {
		t.Error("expected mock workspace to be set")
	}
	if !restoreCtx.DryRun {
		t.Error("expected DryRun to be true by default in mock context")
	}
}
