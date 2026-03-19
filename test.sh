#!/bin/bash

echo "Building the file scanner..."
go build -o file-scanner main.go

echo ""
echo "Test 1: Scanning testdata directory"
echo "===================================="
./file-scanner testdata

echo ""
echo "Test 2: Testing with no arguments (should show usage)"
echo "======================================================"
./file-scanner 2>&1 || true

echo ""
echo "Test 3: Testing with too many arguments (should show usage)"
echo "============================================================"
./file-scanner testdata testdata2 2>&1 || true

echo ""
echo "Test 4: Testing with non-existent directory (should error)"
echo "=========================================================="
./file-scanner /non/existent/path 2>&1 || true

echo ""
echo "Test 5: Testing with a file instead of directory (should error)"
echo "=============================================================="
./file-scanner testdata/unique1.txt 2>&1 || true

echo ""
echo "Test 6: Running unit tests"
echo "=========================="
go test -v ./scanner/...

echo ""
echo "All tests completed!"
