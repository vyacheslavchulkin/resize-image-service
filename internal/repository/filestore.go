package repository

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
)

type FileStore struct {
	baseDir string
}

type FileStoreInterface interface {
	GetFullPath() string
	FileExists(relativePath string) bool
}

func NewFileStore(baseDir string) (*FileStore, error) {
	if baseDir == "" {
		return nil, errors.New("base directory path is empty")
	}

	abs, err := filepath.Abs(baseDir)
	if err != nil {
		return nil, fmt.Errorf("invalid base path: %w", err)
	}

	info, err := os.Stat(abs)
	if err != nil {
		if os.IsNotExist(err) {
			return nil, fmt.Errorf("%q is not exist", abs)
		} else {
			return nil, fmt.Errorf("cannot access %q: %w", abs, err)
		}
	} else if !info.IsDir() {
		return nil, fmt.Errorf("%q is not a directory", abs)
	}

	return &FileStore{baseDir: abs}, nil
}

func (f *FileStore) GetFullPath() string {
	return f.baseDir
}

func (f *FileStore) FileExists(relativePath string) bool {
	fullPath := filepath.Join(f.baseDir, relativePath)
	_, err := os.Stat(fullPath)
	return !errors.Is(err, os.ErrNotExist)
}

func (f *FileStore) IsHealthy() bool {
	// Check if we can access the storage directory
	_, err := os.Stat(f.baseDir)
	return err == nil
}
