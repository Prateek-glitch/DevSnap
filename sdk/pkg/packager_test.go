package pkg

import (
	"os"
	"path/filepath"
	"testing"
)

func TestPackager_Package(t *testing.T) {
	tmpDir := t.TempDir()
	sourceDir := filepath.Join(tmpDir, "source")
	os.MkdirAll(sourceDir, 0755)
	os.WriteFile(filepath.Join(sourceDir, "plugin.yaml"), []byte("dummy"), 0644)
	
	destFile := filepath.Join(tmpDir, "plugin.tar.gz")

	p := New()
	if err := p.Package(sourceDir, destFile); err != nil {
		t.Fatalf("Package() failed: %v", err)
	}

	if _, err := os.Stat(destFile); os.IsNotExist(err) {
		t.Errorf("expected output archive to be created")
	}
}
