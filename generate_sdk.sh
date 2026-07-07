#!/bin/bash
set -e

# Validator
cat << 'INNER' > sdk/validator/validator.go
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
INNER

# Pkg
cat << 'INNER' > sdk/pkg/packager.go
package pkg

import (
	"archive/tar"
	"compress/gzip"
	"fmt"
	"io"
	"os"
	"path/filepath"
)

// Packager handles bundling plugins.
type Packager struct{}

// New returns a new Packager.
func New() *Packager {
	return &Packager{}
}

// Package bundles a plugin directory into a .tar.gz archive.
func (p *Packager) Package(sourceDir, destFile string) error {
	out, err := os.Create(destFile)
	if err != nil {
		return fmt.Errorf("creating output file: %w", err)
	}
	defer out.Close()

	gw := gzip.NewWriter(out)
	defer gw.Close()

	tw := tar.NewWriter(gw)
	defer tw.Close()

	return filepath.Walk(sourceDir, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return err
		}
		
		relPath, err := filepath.Rel(sourceDir, path)
		if err != nil {
			return err
		}
		if relPath == "." {
			return nil
		}

		header, err := tar.FileInfoHeader(info, info.Name())
		if err != nil {
			return err
		}
		header.Name = relPath

		if err := tw.WriteHeader(header); err != nil {
			return err
		}

		if info.IsDir() {
			return nil
		}

		f, err := os.Open(path)
		if err != nil {
			return err
		}
		defer f.Close()

		_, err = io.Copy(tw, f)
		return err
	})
}
INNER

# Scaffold
cat << 'INNER' > sdk/scaffold/generator.go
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
INNER

# Tester
cat << 'INNER' > sdk/tester/helpers.go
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
INNER

