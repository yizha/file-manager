package main

import (
	"crypto/sha256"
	"fmt"
	"io"
	"os"
	"path/filepath"
)

type FileInfo struct {
	path string
	size int64
}

func main() {
	if len(os.Args) != 2 {
		fmt.Fprintf(os.Stderr, "Error: Invalid number of arguments\n")
		fmt.Fprintf(os.Stderr, "Usage: %s <directory>\n", os.Args[0])
		os.Exit(1)
	}

	dirPath := os.Args[1]
	info, err := os.Stat(dirPath)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		os.Exit(1)
	}

	if !info.IsDir() {
		fmt.Fprintf(os.Stderr, "Error: %s is not a directory\n", dirPath)
		os.Exit(1)
	}

	hashMap := make(map[string][]FileInfo)
	var totalFiles int64
	var totalSize int64

	err = filepath.Walk(dirPath, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return err
		}

		if info.IsDir() {
			return nil
		}

		totalFiles++
		totalSize += info.Size()

		hash, err := calculateFileHash(path)
		if err != nil {
			return err
		}

		hashMap[hash] = append(hashMap[hash], FileInfo{path: path, size: info.Size()})

		return nil
	})

	if err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		os.Exit(1)
	}

	var duplicateFiles int64
	var duplicateSize int64

	for _, files := range hashMap {
		if len(files) > 1 {
			for _, file := range files {
				fmt.Printf("%s %d\n", file.path, file.size)
				duplicateFiles++
				duplicateSize += file.size
			}
		}
	}

	fmt.Printf("%d/%d,%d/%d\n", totalFiles, duplicateFiles, totalSize, duplicateSize)
}

func calculateFileHash(filePath string) (string, error) {
	file, err := os.Open(filePath)
	if err != nil {
		return "", err
	}
	defer file.Close()

	hash := sha256.New()
	if _, err := io.Copy(hash, file); err != nil {
		return "", err
	}

	return fmt.Sprintf("%x", hash.Sum(nil)), nil
}
