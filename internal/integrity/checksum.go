package integrity

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"io"
	"os"

	"gopkg.in/yaml.v3"
)

// ChecksumMap maps file paths (relative to snapshot root) to their SHA-256 hashes.
type ChecksumMap map[string]string

// Generator computes checksums for files and directories.
type Generator struct{}

// NewGenerator creates a new Checksum Generator.
func NewGenerator() *Generator {
	return &Generator{}
}

// ComputeFile computes the SHA-256 hash of a file at the given absolute path.
func (g *Generator) ComputeFile(path string) (string, error) {
	f, err := os.Open(path)
	if err != nil {
		return "", fmt.Errorf("opening file for checksum: %w", err)
	}
	defer f.Close()

	h := sha256.New()
	if _, err := io.Copy(h, f); err != nil {
		return "", fmt.Errorf("computing checksum: %w", err)
	}

	return hex.EncodeToString(h.Sum(nil)), nil
}

// ComputeBytes computes the SHA-256 hash of a byte slice.
func (g *Generator) ComputeBytes(data []byte) string {
	h := sha256.Sum256(data)
	return hex.EncodeToString(h[:])
}

// WriteChecksums writes the checksum map to a file.
func WriteChecksums(path string, checksums ChecksumMap) error {
	data, err := yaml.Marshal(checksums)
	if err != nil {
		return fmt.Errorf("marshaling checksums: %w", err)
	}
	return os.WriteFile(path, data, 0644)
}

// ReadChecksums reads the checksum map from a file.
func ReadChecksums(path string) (ChecksumMap, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("reading checksums: %w", err)
	}
	var checksums ChecksumMap
	if err := yaml.Unmarshal(data, &checksums); err != nil {
		return nil, fmt.Errorf("parsing checksums: %w", err)
	}
	return checksums, nil
}
