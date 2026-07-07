package validator

import (
	"testing"
	"github.com/devsnap-io/devsnap/sdk/manifest"
)

func TestValidator_ValidateManifest(t *testing.T) {
	v := New()
	m := &manifest.Manifest{
		Name: "Valid Plugin",
		ID: "com.example.valid",
		Version: "1.0.0",
		MinDevSnapVersion: "1.0.0",
		Platforms: []string{"linux/amd64"},
		Capabilities: []string{"Capture"},
	}

	if err := v.ValidateManifest(m); err != nil {
		t.Errorf("expected no error, got %v", err)
	}

	m.Name = ""
	if err := v.ValidateManifest(m); err == nil {
		t.Errorf("expected error for missing name, got none")
	}
}
