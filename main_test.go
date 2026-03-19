package main

import (
	"os"
	"testing"
)

func TestCalculateFileHash(t *testing.T) {
	// Create a test file
	testFile, err := os.CreateTemp("", "test")
	if err != nil {
		t.Fatal(err)
	}
	defer os.Remove(testFile.Name())

	content := "test content"
	if _, err := testFile.WriteString(content); err != nil {
		t.Fatal(err)
	}
	if err := testFile.Close(); err != nil {
		t.Fatal(err)
	}

	hash, err := calculateFileHash(testFile.Name())
	if err != nil {
		t.Fatal(err)
	}

	// Expected hash for "test content" is "6ae8a75555209fd6c44157c0aed8016e763ff435a19cf186f76863140143ff72"
	expectedHash := "6ae8a75555209fd6c44157c0aed8016e763ff435a19cf186f76863140143ff72"
	if hash != expectedHash {
		t.Errorf("Expected hash %s, got %s", expectedHash, hash)
	}
}

func TestMainFunction(t *testing.T) {
	// Test with invalid number of arguments
	os.Args = []string{"file-scanner"}
	defer func() {
		if r := recover(); r == nil {
			t.Error("Expected main to exit with error code 1")
		}
	}()
	main() // This should exit with error code 1
}
