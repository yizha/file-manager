package main

import (
	"encoding/json"
	"io/ioutil"
	"os"
	"testing"
)

// 测试bencode解码功能
func TestDecodeBencode(t *testing.T) {
	// 测试整数解码
	data := []byte("i123e")
	result, err := DecodeBencode(data)
	if err != nil {
		t.Errorf("Failed to decode integer: %v", err)
	}
	if result != int64(123) {
		t.Errorf("Expected 123, got %v", result)
	}

	// 测试字符串解码
	data = []byte("4:test")
	result, err = DecodeBencode(data)
	if err != nil {
		t.Errorf("Failed to decode string: %v", err)
	}
	if string(result.([]byte)) != "test" {
		t.Errorf("Expected \"test\", got %v", result)
	}

	// 测试列表解码
	data = []byte("l4:testi123ee")
	result, err = DecodeBencode(data)
	if err != nil {
		t.Errorf("Failed to decode list: %v", err)
	}
	list, ok := result.([]interface{})
	if !ok {
		t.Errorf("Expected list, got %v", result)
	}
	if len(list) != 2 {
		t.Errorf("Expected list length 2, got %d", len(list))
	}

	// 测试字典解码
	data = []byte("d4:testi123ee")
	result, err = DecodeBencode(data)
	if err != nil {
		t.Errorf("Failed to decode dict: %v", err)
	}
	dict, ok := result.(map[string]interface{})
	if !ok {
		t.Errorf("Expected dict, got %v", result)
	}
	if dict["test"] != int64(123) {
		t.Errorf("Expected dict['test'] = 123, got %v", dict["test"])
	}
}

// 创建测试用的单文件torrent数据
func createTestSingleFileTorrent() []byte {
	// 简单的单文件torrent数据
	return []byte("d8:announce4:test13:creation datei123e4:infod6:lengthi1024e4:name4:test12:piece lengthi512e6:pieces20:0123456789abcdef0123ee")
}

// 创建测试用的多文件torrent数据
func createTestMultiFileTorrent() []byte {
	// 简单的多文件torrent数据
	return []byte("d8:announce4:test13:creation datei123e4:infod4:filesld6:lengthi512e4:pathl4:testeee4:name4:test13:piece lengthi512e6:pieces20:0123456789abcdef0123456789abcdefee")
}

// 测试单文件Torrent解析
func TestParseSingleFileTorrent(t *testing.T) {
	// 创建测试文件
	testFile := "test_single.torrent"
	err := ioutil.WriteFile(testFile, createTestSingleFileTorrent(), 0644)
	if err != nil {
		t.Fatalf("Failed to create test file: %v", err)
	}
	defer os.Remove(testFile)

	// 解析torrent文件
	torrent, err := ParseTorrentFile(testFile)
	if err != nil {
		t.Fatalf("Failed to parse torrent file: %v", err)
	}

	// 验证解析结果
	if torrent.Announce != "test" {
		t.Errorf("Expected announce URL to be test, got %s", torrent.Announce)
	}

	if torrent.Info.Name != "test" {
		t.Errorf("Expected info.name to be test, got %s", torrent.Info.Name)
	}

	if torrent.Info.Length != 1024 {
		t.Errorf("Expected info.length to be 1024, got %d", torrent.Info.Length)
	}

	if torrent.Info.PieceLength != 512 {
		t.Errorf("Expected info.piece length to be 512, got %d", torrent.Info.PieceLength)
	}

	if len(torrent.Info.Pieces) != 1 {
		t.Errorf("Expected 1 piece, got %d", len(torrent.Info.Pieces))
	}

	if torrent.Info.PieceCount != 1 {
		t.Errorf("Expected piece count to be 1, got %d", torrent.Info.PieceCount)
	}
}

// 测试多文件Torrent解析
func TestParseMultiFileTorrent(t *testing.T) {
	// 创建测试文件
	testFile := "test_multi.torrent"
	testData := createTestMultiFileTorrent()

	// 调试bencode解码
	DebugBencode(testData)

	err := ioutil.WriteFile(testFile, testData, 0644)
	if err != nil {
		t.Fatalf("Failed to create test file: %v", err)
	}
	defer os.Remove(testFile)

	// 解析torrent文件
	torrent, err := ParseTorrentFile(testFile)
	if err != nil {
		t.Fatalf("Failed to parse torrent file: %v", err)
	}

	// 验证解析结果
	if torrent.Announce != "test" {
		t.Errorf("Expected announce URL to be test, got %s", torrent.Announce)
	}

	if torrent.Info.Name != "test" {
		t.Errorf("Expected info.name to be test, got %s", torrent.Info.Name)
	}

	if len(torrent.Info.Files) != 1 {
		t.Errorf("Expected 1 file, got %d", len(torrent.Info.Files))
	}

	if torrent.Info.Files[0].Length != 512 {
		t.Errorf("Expected first file length to be 512, got %d", torrent.Info.Files[0].Length)
	}

	if torrent.Info.Files[0].Path[0] != "test" {
		t.Errorf("Expected first file path to be test, got %s", torrent.Info.Files[0].Path[0])
	}

	if len(torrent.Info.Pieces) != 1 {
		t.Errorf("Expected 1 piece, got %d", len(torrent.Info.Pieces))
	}

	if torrent.Info.PieceCount != 1 {
		t.Errorf("Expected piece count to be 1, got %d", torrent.Info.PieceCount)
	}
}

// 测试JSON输出功能
func TestJSONOutput(t *testing.T) {
	// 创建测试文件
	testFile := "test_json.torrent"
	err := ioutil.WriteFile(testFile, createTestSingleFileTorrent(), 0644)
	if err != nil {
		t.Fatalf("Failed to create test file: %v", err)
	}
	defer os.Remove(testFile)

	// 解析torrent文件
	torrent, err := ParseTorrentFile(testFile)
	if err != nil {
		t.Fatalf("Failed to parse torrent file: %v", err)
	}

	// 转换为JSON
	jsonData, err := json.MarshalIndent(torrent, "", "  ")
	if err != nil {
		t.Fatalf("Failed to marshal to JSON: %v", err)
	}

	// 验证JSON包含必要字段
	jsonStr := string(jsonData)
	if !contains(jsonStr, "announce") {
		t.Errorf("JSON should contain 'announce' field")
	}
	if !contains(jsonStr, "info") {
		t.Errorf("JSON should contain 'info' field")
	}
	if !contains(jsonStr, "pieces") {
		t.Errorf("JSON should contain 'pieces' field")
	}
	if !contains(jsonStr, "piece count") {
		t.Errorf("JSON should contain 'piece count' field")
	}
}

// 测试错误处理
func TestErrorHandling(t *testing.T) {
	// 测试不存在的文件
	_, err := ParseTorrentFile("non_existent.torrent")
	if err == nil {
		t.Errorf("Expected error for non-existent file, got nil")
	}

	// 测试无效的bencode数据
	testFile := "test_invalid.torrent"
	err = ioutil.WriteFile(testFile, []byte("invalid bencode"), 0644)
	if err != nil {
		t.Fatalf("Failed to create test file: %v", err)
	}
	defer os.Remove(testFile)

	_, err = ParseTorrentFile(testFile)
	if err == nil {
		t.Errorf("Expected error for invalid bencode data, got nil")
	}
}

// 辅助函数：检查字符串是否包含子字符串
func contains(s, substr string) bool {
	for i := 0; i <= len(s)-len(substr); i++ {
		if s[i:i+len(substr)] == substr {
			return true
		}
	}
	return false
}
