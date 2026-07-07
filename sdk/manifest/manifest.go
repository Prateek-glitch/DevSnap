package manifest

import (
	"fmt"
	"io"
	"os"

	"gopkg.in/yaml.v3"
)

// Manifest represents a parsed plugin.yaml file.
type Manifest struct {
	Name                string   `yaml:"name"`
	ID                  string   `yaml:"id"`
	Version             string   `yaml:"version"`
	Author              string   `yaml:"author"`
	Description         string   `yaml:"description"`
	Homepage            string   `yaml:"homepage"`
	License             string   `yaml:"license"`
	Platforms           []string `yaml:"platforms"`
	Capabilities        []string `yaml:"capabilities"`
	Dependencies        []string `yaml:"dependencies"`
	MinDevSnapVersion   string   `yaml:"min_devsnap_version"`
	MaxDevSnapVersion   string   `yaml:"max_devsnap_version,omitempty"`
}

// Load reads and parses a manifest file.
func Load(path string) (*Manifest, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, fmt.Errorf("opening manifest %q: %w", path, err)
	}
	defer f.Close()

	return Parse(f)
}

// Parse reads a manifest from an io.Reader.
func Parse(r io.Reader) (*Manifest, error) {
	var m Manifest
	dec := yaml.NewDecoder(r)
	if err := dec.Decode(&m); err != nil {
		return nil, fmt.Errorf("parsing manifest: %w", err)
	}

	if err := m.Validate(); err != nil {
		return nil, err
	}

	return &m, nil
}

// Validate checks if the manifest meets minimum requirements.
func (m *Manifest) Validate() error {
	if m.Name == "" {
		return fmt.Errorf("manifest missing required field: name")
	}
	if m.Version == "" {
		return fmt.Errorf("manifest missing required field: version")
	}
	if m.MinDevSnapVersion == "" {
		return fmt.Errorf("manifest missing required field: min_devsnap_version")
	}
	if len(m.Platforms) == 0 {
		return fmt.Errorf("manifest missing required field: platforms")
	}
	if len(m.Capabilities) == 0 {
		return fmt.Errorf("manifest missing required field: capabilities")
	}
	return nil
}
