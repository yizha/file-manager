package main

import (
	"fmt"
	"testing"
)

// 调试bencode解码
func TestDebugBencode(t *testing.T) {
	// 测试简单的bencode数据
	testCases := []struct {
		name string
		data []byte
		expected interface{}
	}{
		{
			name:     "integer",
			data:     []byte("i123e"),
			expected: int64(123),
		},
		{
			name:     "string",
			data:     []byte("4:test"),
			expected: "test",
		},
		{
			name:     "list",
			data:     []byte("l4:testi123ee"),
			expected: []interface{}{"test", int64(123)},
		},
		{
			name:     "dict",
			data:     []byte("d4:testi123ee"),
			expected: map[string]interface{}{"test": int64(123)},
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			result, err := DecodeBencode(tc.data)
			if err != nil {
				t.Errorf("Failed to decode %s: %v", tc.name, err)
				return
			}
			fmt.Printf("%s: %v\n", tc.name, result)
		})
	}
}
