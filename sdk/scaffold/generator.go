package scaffold

import (
	"fmt"
	"os"
	"path/filepath"
)

// Generator handles generating new plugin projects.
type Generator struct{}

// New returns a new Generator.
func New() *Generator {
	return &Generator{}
}

// Generate creates a new plugin project.
func (g *Generator) Generate(destDir, name, id string) error {
	if err := os.MkdirAll(destDir, 0755); err != nil {
		return err
	}

	manifestContent := fmt.Sprintf(`name: %s
id: %s
version: 0.1.0
author: Developer
description: A custom DevSnap plugin
homepage: https://github.com/example/%s
license: MIT
platforms:
  - linux/amd64
  - darwin/amd64
capabilities:
  - Capture
  - Restore
min_devsnap_version: 1.0.0
`, name, id, id)

	mainContent := `package main

import "fmt"

func main() {
	fmt.Println("Plugin running...")
}
`

	if err := os.WriteFile(filepath.Join(destDir, "plugin.yaml"), []byte(manifestContent), 0644); err != nil {
		return err
	}
	if err := os.WriteFile(filepath.Join(destDir, "main.go"), []byte(mainContent), 0644); err != nil {
		return err
	}

	return nil
}
