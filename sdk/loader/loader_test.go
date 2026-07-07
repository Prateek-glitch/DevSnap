package loader

import (
	"os"
	"path/filepath"
	"testing"
)

func TestVersionCompatible(t *testing.T) {
	tests := []struct {
		devsnap string
		min     string
		max     string
		want    bool
	}{
		{"1.0.0", "1.0.0", "", true},
		{"1.0.0", "1.1.0", "", false},
		{"1.5.0", "1.0.0", "2.0.0", true},
		{"2.1.0", "1.0.0", "2.0.0", false},
	}

	for _, tt := range tests {
		if got := VersionCompatible(tt.devsnap, tt.min, tt.max); got != tt.want {
			t.Errorf("VersionCompatible(%q, %q, %q) = %v, want %v", tt.devsnap, tt.min, tt.max, got, tt.want)
		}
	}
}

func TestLoader_Discover(t *testing.T) {
	tmpDir := t.TempDir()
	pluginDir := filepath.Join(tmpDir, "my-plugin")
	os.MkdirAll(pluginDir, 0755)

	manifestContent := `name: My Plugin
id: com.example.myplugin
version: 1.0.0
author: Test
platforms: ["linux/amd64"]
capabilities: ["Capture"]
min_devsnap_version: "1.0.0"`
	
	os.WriteFile(filepath.Join(pluginDir, "plugin.yaml"), []byte(manifestContent), 0644)
	os.WriteFile(filepath.Join(pluginDir, "com.example.myplugin"), []byte("binary_mock"), 0755)

	l := New([]string{tmpDir})
	plugins, err := l.Discover()
	if err != nil {
		t.Fatalf("Discover() error = %v", err)
	}

	if len(plugins) != 1 {
		t.Fatalf("expected 1 plugin, got %d", len(plugins))
	}

	if plugins[0].Manifest.Name != "My Plugin" {
		t.Errorf("expected plugin name 'My Plugin', got %q", plugins[0].Manifest.Name)
	}
}
