package scanner

import (
	"crypto/sha256"
	"encoding/hex"
	"io"
	"os"
	"path/filepath"
)

type FileInfo struct {
	Path string
	Size int64
}

type ScanResult struct {
	TotalFiles      int
	TotalSize       int64
	DuplicateFiles  []FileInfo
	DuplicateCount  int
	DuplicateSize   int64
}

func ScanDirectory(dirPath string) ([]FileInfo, error) {
	var files []FileInfo

	err := filepath.Walk(dirPath, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return err
		}

		if !info.IsDir() {
			files = append(files, FileInfo{
				Path: path,
				Size: info.Size(),
			})
		}

		return nil
	})

	if err != nil {
		return nil, err
	}

	return files, nil
}

func CalculateFileHash(filePath string) (string, error) {
	file, err := os.Open(filePath)
	if err != nil {
		return "", err
	}
	defer file.Close()

	hasher := sha256.New()
	if _, err := io.Copy(hasher, file); err != nil {
		return "", err
	}

	return hex.EncodeToString(hasher.Sum(nil)), nil
}

func FindDuplicateFiles(files []FileInfo) (*ScanResult, error) {
	hashToFiles := make(map[string][]FileInfo)
	var totalSize int64

	for _, file := range files {
		hash, err := CalculateFileHash(file.Path)
		if err != nil {
			return nil, err
		}
		hashToFiles[hash] = append(hashToFiles[hash], file)
		totalSize += file.Size
	}

	var duplicateFiles []FileInfo
	var duplicateSize int64
	duplicateCount := 0

	for _, fileGroup := range hashToFiles {
		if len(fileGroup) > 1 {
			for _, file := range fileGroup {
				duplicateFiles = append(duplicateFiles, file)
				duplicateSize += file.Size
				duplicateCount++
			}
		}
	}

	return &ScanResult{
		TotalFiles:     len(files),
		TotalSize:      totalSize,
		DuplicateFiles: duplicateFiles,
		DuplicateCount: duplicateCount,
		DuplicateSize:  duplicateSize,
	}, nil
}
