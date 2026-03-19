package main

import (
	"fmt"
	"testing"
)

// TestBencodeDebug 调试bencode解码
func TestBencodeDebug(t *testing.T) {
	// 测试简单的bencode字典
	testCases := []struct {
		name string
		data []byte
	}{
		{
			name: "simple dict",
			data: []byte("d4:testi123ee"),
		},
		{
			name: "dict with list",
			data: []byte("d4:listl4:testi123eee"),
		},
		{
			name: "multi-file torrent",
			data: []byte("d4:infod4:filesld6:lengthi512e4:pathl4:testeee4:name4:testee"),
		},
	}

	for _, tc := range testCases {
		fmt.Printf("Testing %s...\n", tc.name)
		fmt.Printf("Data: %s\n", string(tc.data))
		result, err := DecodeBencode(tc.data)
		if err != nil {
			fmt.Printf("Error: %v\n", err)
		} else {
			fmt.Printf("Result: %v\n", result)
		}
		fmt.Println()
	}
}
