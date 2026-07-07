package scaffold

import (
	"os"
	"path/filepath"
	"testing"
)

func TestGenerator_Generate(t *testing.T) {
	tmpDir := t.TempDir()
	g := New()
	dest := filepath.Join(tmpDir, "myplugin")
	
	if err := g.Generate(dest, "MyPlugin", "com.example.myplugin"); err != nil {
		t.Fatalf("Generate() failed: %v", err)
	}

	if _, err := os.Stat(filepath.Join(dest, "plugin.yaml")); os.IsNotExist(err) {
		t.Errorf("plugin.yaml not generated")
	}
	
	if _, err := os.Stat(filepath.Join(dest, "main.go")); os.IsNotExist(err) {
		t.Errorf("main.go not generated")
	}
}
