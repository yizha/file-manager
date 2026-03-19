# File Scanner - Duplicate File Detection Tool

A command-line tool written in Go that scans directories recursively to find duplicate files based on SHA256 hash comparison.

## Features

- Recursively scans directories and subdirectories
- Uses SHA256 hash algorithm to identify duplicate files
- Streams file content (doesn't load entire files into memory)
- Reports duplicate files with their full paths and sizes
- Provides summary statistics
- Comprehensive error handling

## Usage

```bash
./file-scanner <directory>
```

### Arguments

- `<directory>`: Path to the directory to scan (required)

### Output Format

For each duplicate file found:
```
<file_path> <file_size_in_bytes>
```

Summary line at the end:
```
<total_files>/<duplicate_files>,<total_size>/<duplicate_size>
```

## Examples

### Scan a directory
```bash
./file-scanner testdata
```

Output example:
```
testdata/duplicate1.txt 26
testdata/duplicate2.txt 26
testdata/subdir1/duplicate3.txt 26
testdata/subdir2/duplicate4.txt 23
testdata/subdir2/duplicate5.txt 23
7/5,198/124
```

### Error handling
```bash
# No arguments
./file-scanner
# Output: Usage: file-scanner <directory>

# Too many arguments
./file-scanner dir1 dir2
# Output: Usage: file-scanner <directory>

# Non-existent directory
./file-scanner /non/existent
# Output: Error: stat /non/existent: no such file or directory

# File instead of directory
./file-scanner testdata/unique1.txt
# Output: Error: provided path is not a directory
```

## Building

```bash
go build -o file-scanner main.go
```

## Testing

Run the test script:
```bash
./test.sh
```

Or run tests manually:
```bash
# Run unit tests
go test -v ./scanner/...

# Build and test
go build -o file-scanner main.go
./file-scanner testdata
```

## Project Structure

```
file-manager/
├── main.go                 # CLI entry point
├── scanner/
│   ├── scanner.go         # Core scanning logic
│   └── scanner_test.go    # Unit tests
├── testdata/              # Test data directory
│   ├── unique1.txt
│   ├── unique2.txt
│   ├── duplicate1.txt
│   ├── duplicate2.txt
│   ├── subdir1/
│   │   └── duplicate3.txt
│   └── subdir2/
│       ├── duplicate4.txt
│       └── duplicate5.txt
├── test.sh                # Test script
└── go.mod                 # Go module file
```

## Implementation Details

### Core Components

1. **ScanDirectory**: Recursively walks through directories and collects file information
2. **CalculateFileHash**: Computes SHA256 hash using streaming I/O
3. **FindDuplicateFiles**: Groups files by hash and identifies duplicates

### Key Features

- **Memory Efficient**: Uses `io.Copy` to stream file content, avoiding loading entire files into memory
- **Error Handling**: Immediate exit on I/O errors with descriptive messages
- **Comprehensive Testing**: Unit tests cover all major functionality and edge cases

## Requirements

- Go 1.16 or higher

## License

This is a demonstration project for educational purposes.
