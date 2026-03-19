package main

import (
	"fmt"
	"os"

	"file-manager/scanner"
)

func main() {
	if len(os.Args) != 2 {
		fmt.Fprintln(os.Stderr, "Usage: file-scanner <directory>")
		os.Exit(1)
	}

	dirPath := os.Args[1]
	dirInfo, err := os.Stat(dirPath)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		os.Exit(1)
	}

	if !dirInfo.IsDir() {
		fmt.Fprintln(os.Stderr, "Error: provided path is not a directory")
		os.Exit(1)
	}

	files, err := scanner.ScanDirectory(dirPath)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error scanning directory: %v\n", err)
		os.Exit(1)
	}

	result, err := scanner.FindDuplicateFiles(files)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error finding duplicates: %v\n", err)
		os.Exit(1)
	}

	for _, file := range result.DuplicateFiles {
		fmt.Printf("%s %d\n", file.Path, file.Size)
	}

	fmt.Printf("%d/%d,%d/%d\n", result.TotalFiles, result.DuplicateCount, result.TotalSize, result.DuplicateSize)
}
