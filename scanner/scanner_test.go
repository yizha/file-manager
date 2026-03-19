package scanner

import (
	"os"
	"path/filepath"
	"testing"
)

func TestScanDirectory(t *testing.T) {
	tempDir, err := os.MkdirTemp("", "test-scan")
	if err != nil {
		t.Fatalf("Failed to create temp dir: %v", err)
	}
	defer os.RemoveAll(tempDir)

	testFiles := map[string]string{
		"file1.txt": "content1",
		"file2.txt": "content2",
		"subdir/file3.txt": "content3",
	}

	for path, content := range testFiles {
		fullPath := filepath.Join(tempDir, path)
		if err := os.MkdirAll(filepath.Dir(fullPath), 0755); err != nil {
			t.Fatalf("Failed to create directory: %v", err)
		}
		if err := os.WriteFile(fullPath, []byte(content), 0644); err != nil {
			t.Fatalf("Failed to create test file: %v", err)
		}
	}

	files, err := ScanDirectory(tempDir)
	if err != nil {
		t.Fatalf("ScanDirectory failed: %v", err)
	}

	if len(files) != 3 {
		t.Errorf("Expected 3 files, got %d", len(files))
	}
}

func TestCalculateFileHash(t *testing.T) {
	tempDir, err := os.MkdirTemp("", "test-hash")
	if err != nil {
		t.Fatalf("Failed to create temp dir: %v", err)
	}
	defer os.RemoveAll(tempDir)

	testFile := filepath.Join(tempDir, "test.txt")
	testContent := "test content"
	if err := os.WriteFile(testFile, []byte(testContent), 0644); err != nil {
		t.Fatalf("Failed to create test file: %v", err)
	}

	hash1, err := CalculateFileHash(testFile)
	if err != nil {
		t.Fatalf("CalculateFileHash failed: %v", err)
	}

	hash2, err := CalculateFileHash(testFile)
	if err != nil {
		t.Fatalf("CalculateFileHash failed: %v", err)
	}

	if hash1 != hash2 {
		t.Error("Hashes for same file should be identical")
	}

	testFile2 := filepath.Join(tempDir, "test2.txt")
	testContent2 := "different content"
	if err := os.WriteFile(testFile2, []byte(testContent2), 0644); err != nil {
		t.Fatalf("Failed to create test file: %v", err)
	}

	hash3, err := CalculateFileHash(testFile2)
	if err != nil {
		t.Fatalf("CalculateFileHash failed: %v", err)
	}

	if hash1 == hash3 {
		t.Error("Hashes for different files should be different")
	}
}

func TestFindDuplicateFiles(t *testing.T) {
	tempDir, err := os.MkdirTemp("", "test-duplicates")
	if err != nil {
		t.Fatalf("Failed to create temp dir: %v", err)
	}
	defer os.RemoveAll(tempDir)

	testFiles := map[string]string{
		"unique1.txt": "content1",
		"unique2.txt": "content2",
		"duplicate1.txt": "duplicate",
		"duplicate2.txt": "duplicate",
		"duplicate3.txt": "duplicate",
		"subdir/duplicate4.txt": "duplicate",
	}

	for path, content := range testFiles {
		fullPath := filepath.Join(tempDir, path)
		if err := os.MkdirAll(filepath.Dir(fullPath), 0755); err != nil {
			t.Fatalf("Failed to create directory: %v", err)
		}
		if err := os.WriteFile(fullPath, []byte(content), 0644); err != nil {
			t.Fatalf("Failed to create test file: %v", err)
		}
	}

	files, err := ScanDirectory(tempDir)
	if err != nil {
		t.Fatalf("ScanDirectory failed: %v", err)
	}

	result, err := FindDuplicateFiles(files)
	if err != nil {
		t.Fatalf("FindDuplicateFiles failed: %v", err)
	}

	if result.TotalFiles != 6 {
		t.Errorf("Expected 6 total files, got %d", result.TotalFiles)
	}

	if result.DuplicateCount != 4 {
		t.Errorf("Expected 4 duplicate files, got %d", result.DuplicateCount)
	}

	if len(result.DuplicateFiles) != 4 {
		t.Errorf("Expected 4 duplicate files in list, got %d", len(result.DuplicateFiles))
	}
}

func TestFindDuplicateFilesNoDuplicates(t *testing.T) {
	tempDir, err := os.MkdirTemp("", "test-no-duplicates")
	if err != nil {
		t.Fatalf("Failed to create temp dir: %v", err)
	}
	defer os.RemoveAll(tempDir)

	testFiles := map[string]string{
		"file1.txt": "content1",
		"file2.txt": "content2",
		"file3.txt": "content3",
	}

	for path, content := range testFiles {
		fullPath := filepath.Join(tempDir, path)
		if err := os.WriteFile(fullPath, []byte(content), 0644); err != nil {
			t.Fatalf("Failed to create test file: %v", err)
		}
	}

	files, err := ScanDirectory(tempDir)
	if err != nil {
		t.Fatalf("ScanDirectory failed: %v", err)
	}

	result, err := FindDuplicateFiles(files)
	if err != nil {
		t.Fatalf("FindDuplicateFiles failed: %v", err)
	}

	if result.DuplicateCount != 0 {
		t.Errorf("Expected 0 duplicate files, got %d", result.DuplicateCount)
	}

	if len(result.DuplicateFiles) != 0 {
		t.Errorf("Expected 0 duplicate files in list, got %d", len(result.DuplicateFiles))
	}
}

func TestCalculateFileHashNonExistent(t *testing.T) {
	_, err := CalculateFileHash("/non/existent/file.txt")
	if err == nil {
		t.Error("Expected error for non-existent file")
	}
}

func TestScanDirectoryNonExistent(t *testing.T) {
	_, err := ScanDirectory("/non/existent/directory")
	if err == nil {
		t.Error("Expected error for non-existent directory")
	}
}
