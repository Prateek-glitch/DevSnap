package storage

import (
	"os"
	"path/filepath"
)

// Filesystem provides an abstraction over local filesystem operations.
type Filesystem struct {
	baseDir string
}

func NewFilesystem(baseDir string) *Filesystem {
	return &Filesystem{baseDir: baseDir}
}

func (fs *Filesystem) EnsureDir(path string) error {
	return os.MkdirAll(filepath.Join(fs.baseDir, path), 0755)
}
