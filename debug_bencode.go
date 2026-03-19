package main

import (
	"fmt"
)

// DebugMultiFileTorrent 调试多文件torrent解析
func DebugMultiFileTorrent() {
	// 测试多文件torrent数据
	testData := []byte("d8:announce4:test13:creation datei123e4:infod4:filesld6:lengthi512e4:pathl4:testeeee4:name4:test13:piece lengthi512e6:pieces16:0123456789abcdefee")
	fmt.Printf("Testing multi-file torrent bencode...\n")
	fmt.Printf("Data length: %d\n", len(testData))
	fmt.Printf("Data: %s\n", testData)

	decoded, err := DecodeBencode(testData)
	if err != nil {
		fmt.Printf("Error: %v\n", err)
		return
	}

	fmt.Printf("Decoded: %v\n", decoded)
}
