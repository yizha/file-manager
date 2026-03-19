package main

import (
	"encoding/json"
	"fmt"
	"io/ioutil"
	"os"
)

func main() {
	// 检查命令行参数
	if len(os.Args) != 2 {
		fmt.Fprintf(os.Stderr, "Usage: %s <torrent-file-path>\n", os.Args[0])
		os.Exit(1)
	}

	torrentPath := os.Args[1]

	// 解析torrent文件
	torrent, err := ParseTorrentFile(torrentPath)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error parsing torrent file: %v\n", err)
		os.Exit(1)
	}

	// 生成输出文件路径
	outputPath := torrentPath + ".json"

	// 将解析结果转换为JSON
	jsonData, err := json.MarshalIndent(torrent, "", "  ")
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error marshaling to JSON: %v\n", err)
		os.Exit(1)
	}

	// 写入输出文件
	err = ioutil.WriteFile(outputPath, jsonData, 0644)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error writing output file: %v\n", err)
		os.Exit(1)
	}

	fmt.Printf("Successfully parsed torrent file. Output written to: %s\n", outputPath)
}
