package main

import (
	"fmt"
)

// DebugBencode 调试bencode解码
func DebugBencode(data []byte) {
	fmt.Println("Testing multi-file torrent bencode...")
	fmt.Printf("Data length: %d\n", len(data))
	fmt.Printf("Data: %s\n", string(data))

	result, err := DecodeBencode(data)
	if err != nil {
		fmt.Printf("Error: %v\n", err)
		return
	}

	fmt.Printf("Result: %v\n", result)
}
