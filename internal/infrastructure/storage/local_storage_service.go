package storage

import (
	"context"
	"evaluator/internal/config"
	"fmt"
	"os"
	"path/filepath"
)

type LocalStorageService struct {
	BaseDir string
}

func NewLocalStorageService(cfg *config.StorageConfig) (*LocalStorageService, error) {
	if err := os.MkdirAll(cfg.LocalStorageBaseDir(), 0755); err != nil {
		return nil, fmt.Errorf("failed to create base directory: %w", err)
	}

	return &LocalStorageService{
		BaseDir: cfg.LocalStorageBaseDir(),
	}, nil
}

func (s *LocalStorageService) Upload(ctx context.Context, path string, content []byte) error {
	if err := ctx.Err(); err != nil {
		return fmt.Errorf("context error: %w", err)
	}

	fullPath := filepath.Join(s.BaseDir, path)

	dir := filepath.Dir(fullPath)
	if err := os.MkdirAll(dir, 0755); err != nil {
		return fmt.Errorf("failed to create directories: %w", err)
	}

	if err := os.WriteFile(fullPath, content, 0644); err != nil {
		return fmt.Errorf("failed to write file: %w", err)
	}

	return nil
}

func (s *LocalStorageService) Get(ctx context.Context, path string) ([]byte, error) {
	if err := ctx.Err(); err != nil {
		return nil, fmt.Errorf("context error: %w", err)
	}

	fullPath := filepath.Join(s.BaseDir, path)

	// Read file from disk
	content, err := os.ReadFile(fullPath)
	if err != nil {
		if os.IsNotExist(err) {
			return nil, fmt.Errorf("file not found: %s", path)
		}
		return nil, fmt.Errorf("failed to read file: %w", err)
	}

	return content, nil
}
