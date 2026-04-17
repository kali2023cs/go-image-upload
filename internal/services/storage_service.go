package services

import (
	"fmt"
	"io"
	"os"
	"path/filepath"

	"github.com/username/go-image-upload/internal/config"
)

type StorageService struct {
	uploadDir string
}

func NewStorageService(cfg *config.Config) (*StorageService, error) {
	// Create upload directory if it doesn't exist
	if _, err := os.Stat(cfg.UploadDir); os.IsNotExist(err) {
		err := os.MkdirAll(cfg.UploadDir, 0755)
		if err != nil {
			return nil, fmt.Errorf("failed to create upload directory: %v", err)
		}
	}

	return &StorageService{
		uploadDir: cfg.UploadDir,
	}, nil
}

// SaveFile saves a file from an io.Reader to the local filesystem
func (s *StorageService) SaveFile(filename string, data io.Reader) (string, error) {
	// 1. Create target file
	targetPath := filepath.Join(s.uploadDir, filename)
	out, err := os.Create(targetPath)
	if err != nil {
		return "", fmt.Errorf("failed to create file on disk: %v", err)
	}
	defer out.Close()

	// 2. Copy data to file
	_, err = io.Copy(out, data)
	if err != nil {
		return "", fmt.Errorf("failed to write data to file: %v", err)
	}

	return targetPath, nil
}

// GetFileURL returns the URL to access the file
func (s *StorageService) GetFileURL(host, filename string) string {
	return fmt.Sprintf("http://%s/uploads/%s", host, filename)
}
