package validator

import (
	"fmt"
	"github.com/devsnap-io/devsnap/sdk/manifest"
)

// Validator handles plugin validation.
type Validator struct{}

// New returns a new Validator.
func New() *Validator {
	return &Validator{}
}

// ValidateManifest validates the manifest strictly.
func (v *Validator) ValidateManifest(m *manifest.Manifest) error {
	if err := m.Validate(); err != nil {
		return err
	}
	if len(m.Dependencies) > 0 {
		// Just a mock check
		for _, dep := range m.Dependencies {
			if dep == "" {
				return fmt.Errorf("dependency cannot be empty")
			}
		}
	}
	return nil
}
