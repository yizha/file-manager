package main

import (
	"crypto/sha256"
	"fmt"
	"io"
	"os"
	"path/filepath"
)

func main() {
	// 检查命令行参数
	if len(os.Args) != 2 {
		fmt.Println("Error: Only one directory path is allowed")
		os.Exit(1)
	}

	dirPath := os.Args[1]

	// 检查路径是否为目录且存在
	info, err := os.Stat(dirPath)
	if err != nil {
		fmt.Printf("Error: %v\n", err)
		os.Exit(1)
	}
	if !info.IsDir() {
		fmt.Println("Error: Provided path is not a directory")
		os.Exit(1)
	}

	// 存储文件哈希值和对应的文件信息
	hashMap := make(map[string][]FileInfo)
	totalFiles := 0
	totalSize := int64(0)
	totalDuplicateFiles := 0
	totalDuplicateSize := int64(0)

	// 遍历目录
	err = filepath.Walk(dirPath, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			fmt.Printf("Error: %v\n", err)
			os.Exit(1)
		}

		// 跳过目录
		if info.IsDir() {
			return nil
		}

		totalFiles++
		totalSize += info.Size()

		// 计算文件哈希
		hash, err := calculateSHA256(path)
		if err != nil {
			fmt.Printf("Error: %v\n", err)
			os.Exit(1)
		}

		// 存储文件信息
		hashMap[hash] = append(hashMap[hash], FileInfo{Path: path, Size: info.Size()})
		return nil
	})

	if err != nil {
		fmt.Printf("Error: %v\n", err)
		os.Exit(1)
	}

	// 打印重复文件
	for _, files := range hashMap {
		if len(files) > 1 {
			for _, file := range files {
				fmt.Printf("%s %d\n", file.Path, file.Size)
				totalDuplicateFiles++
				totalDuplicateSize += file.Size
			}
		}
	}

	// 打印总结
	fmt.Printf("%d/%d,%d/%d\n", totalFiles, totalDuplicateFiles, totalSize, totalDuplicateSize)
}

// FileInfo 存储文件信息
type FileInfo struct {
	Path string
	Size int64
}

// calculateSHA256 计算文件的SHA256哈希
func calculateSHA256(filePath string) (string, error) {
	file, err := os.Open(filePath)
	if err != nil {
		return "", err
	}
	defer file.Close()

	hash := sha256.New()
	_, err = io.Copy(hash, file)
	if err != nil {
		return "", err
	}

	return fmt.Sprintf("%x", hash.Sum(nil)), nil
}
