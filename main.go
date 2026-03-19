package main

import (
	"crypto/sha256"
	"fmt"
	"io"
	"os"
	"path/filepath"
)

func main() {
	if len(os.Args) != 2 {
		fmt.Fprintln(os.Stderr, "error: exactly one directory path argument is required")
		os.Exit(1)
	}

	rootPath := os.Args[1]

	info, err := os.Stat(rootPath)
	if err != nil {
		fmt.Fprintf(os.Stderr, "error: %v\n", err)
		os.Exit(1)
	}

	if !info.IsDir() {
		fmt.Fprintln(os.Stderr, "error: the provided path is not a directory")
		os.Exit(1)
	}

	fileHashMap := make(map[string][]string)
	fileSizes := make(map[string]int64)

	var totalFiles int
	var totalSize int64

	err = filepath.Walk(rootPath, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			fmt.Fprintf(os.Stderr, "error: %v\n", err)
			os.Exit(1)
		}

		if !info.IsDir() {
			totalFiles++
			totalSize += info.Size()

			hash, err := computeFileHash(path)
			if err != nil {
				fmt.Fprintf(os.Stderr, "error: %v\n", err)
				os.Exit(1)
			}

			fileHashMap[hash] = append(fileHashMap[hash], path)
			fileSizes[hash] = info.Size()
		}

		return nil
	})

	if err != nil {
		fmt.Fprintf(os.Stderr, "error: %v\n", err)
		os.Exit(1)
	}

	var duplicateFiles int
	var duplicateSize int64

	for hash, paths := range fileHashMap {
		if len(paths) > 1 {
			fileSize := fileSizes[hash]
			for _, path := range paths {
				fmt.Printf("%s %d\n", path, fileSize)
				duplicateFiles++
				duplicateSize += fileSize
			}
		}
	}

	fmt.Printf("%d/%d,%d/%d\n", totalFiles, duplicateFiles, totalSize, duplicateSize)
}

func computeFileHash(filePath string) (string, error) {
	file, err := os.Open(filePath)
	if err != nil {
		return "", err
	}
	defer file.Close()

	hasher := sha256.New()
	if _, err := io.Copy(hasher, file); err != nil {
		return "", err
	}

	return fmt.Sprintf("%x", hasher.Sum(nil)), nil
}
