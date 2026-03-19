package main

import (
	"fmt"
	"testing"
)

func TestParseInt(t *testing.T) {
	tests := []struct {
		name     string
		input    string
		expected int64
		hasError bool
	}{
		{"positive integer", "i42e", 42, false},
		{"zero", "i0e", 0, false},
		{"negative integer", "i-42e", -42, false},
		{"large integer", "i9223372036854775807e", 9223372036854775807, false},
		{"missing end", "i42", 0, true},
		{"invalid integer", "ixxe", 0, true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			parser := NewBencodeParser([]byte(tt.input))
			result, err := parser.parseInt()
			if tt.hasError {
				if err == nil {
					t.Errorf("expected error but got none")
				}
			} else {
				if err != nil {
					t.Errorf("unexpected error: %v", err)
				}
				if result != tt.expected {
					t.Errorf("expected %d, got %d", tt.expected, result)
				}
			}
		})
	}
}

func TestParseString(t *testing.T) {
	tests := []struct {
		name     string
		input    string
		expected string
		hasError bool
	}{
		{"simple string", "5:hello", "hello", false},
		{"empty string", "0:", "", false},
		{"string with spaces", "6:hello ", "hello ", false},
		{"string with special chars", "11:hello\nworld", "hello\nworld", false},
		{"missing colon", "5hello", "", true},
		{"invalid length", "x:hello", "", true},
		{"length mismatch", "10:hello", "", true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			parser := NewBencodeParser([]byte(tt.input))
			result, err := parser.parseString()
			if tt.hasError {
				if err == nil {
					t.Errorf("expected error but got none")
				}
			} else {
				if err != nil {
					t.Errorf("unexpected error: %v", err)
				}
				if result != tt.expected {
					t.Errorf("expected %q, got %q", tt.expected, result)
				}
			}
		})
	}
}

func TestParseList(t *testing.T) {
	tests := []struct {
		name     string
		input    string
		expected []BencodeValue
		hasError bool
	}{
		{"empty list", "le", []BencodeValue{}, false},
		{"list of integers", "li42ei-5ei0ee", []BencodeValue{int64(42), int64(-5), int64(0)}, false},
		{"list of strings", "l5:hello5:worlde", []BencodeValue{"hello", "world"}, false},
		{"nested list", "lli42eeli-5eei0ee", []BencodeValue{[]BencodeValue{int64(42)}, []BencodeValue{int64(-5)}, int64(0)}, false},
		{"missing end", "li42e", nil, true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			parser := NewBencodeParser([]byte(tt.input))
			result, err := parser.parseList()
			if tt.hasError {
				if err == nil {
					t.Errorf("expected error but got none")
				}
			} else {
				if err != nil {
					t.Errorf("unexpected error: %v", err)
				}
				if len(result) != len(tt.expected) {
					t.Errorf("expected length %d, got %d", len(tt.expected), len(result))
				}
				for i, v := range result {
					expectedVal := tt.expected[i]
					if resultSlice, ok := v.([]BencodeValue); ok {
						if expectedSlice, ok := expectedVal.([]BencodeValue); ok {
							if len(resultSlice) != len(expectedSlice) {
								t.Errorf("at index %d: expected slice length %d, got %d", i, len(expectedSlice), len(resultSlice))
							} else {
								for j, sv := range resultSlice {
									if sv != expectedSlice[j] {
										t.Errorf("at index %d[%d]: expected %v, got %v", i, j, expectedSlice[j], sv)
									}
								}
							}
						} else {
							t.Errorf("at index %d: expected slice, got %T", i, v)
						}
					} else if v != expectedVal {
						t.Errorf("at index %d: expected %v, got %v", i, expectedVal, v)
					}
				}
			}
		})
	}
}

func TestParseDict(t *testing.T) {
	tests := []struct {
		name     string
		input    string
		expected map[string]BencodeValue
		hasError bool
	}{
		{"empty dict", "de", map[string]BencodeValue{}, false},
		{"simple dict", "d3:fooi42ee", map[string]BencodeValue{"foo": int64(42)}, false},
		{"dict with multiple keys", "d3:fooi42e3:bar5:helloe", map[string]BencodeValue{"foo": int64(42), "bar": "hello"}, false},
		{"nested dict", "d3:food3:bari42eee", map[string]BencodeValue{"foo": map[string]BencodeValue{"bar": int64(42)}}, false},
		{"missing end", "d3:fooi42e", nil, true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			parser := NewBencodeParser([]byte(tt.input))
			result, err := parser.parseDict()
			if tt.hasError {
				if err == nil {
					t.Errorf("expected error but got none")
				}
			} else {
				if err != nil {
					t.Errorf("unexpected error: %v", err)
				}
				if len(result) != len(tt.expected) {
					t.Errorf("expected length %d, got %d", len(tt.expected), len(result))
				}
				for k, v := range tt.expected {
					resultVal := result[k]
					if resultMap, ok := resultVal.(map[string]BencodeValue); ok {
						if expectedMap, ok := v.(map[string]BencodeValue); ok {
							if len(resultMap) != len(expectedMap) {
								t.Errorf("for key %q: expected map length %d, got %d", k, len(expectedMap), len(resultMap))
							} else {
								for mk, mv := range expectedMap {
									if resultMap[mk] != mv {
										t.Errorf("for key %q[%q]: expected %v, got %v", k, mk, mv, resultMap[mk])
									}
								}
							}
						} else {
							t.Errorf("for key %q: expected map, got %T", k, resultVal)
						}
					} else if resultVal != v {
						t.Errorf("for key %q: expected %v, got %v", k, v, resultVal)
					}
				}
			}
		})
	}
}

func TestParse(t *testing.T) {
	tests := []struct {
		name     string
		input    string
		hasError bool
	}{
		{"integer", "i42e", false},
		{"string", "5:hello", false},
		{"list", "li42ee", false},
		{"dict", "d3:fooi42ee", false},
		{"complex", "d4:infod6:lengthi1000e4:name8:test.txtee", false},
		{"invalid", "x", true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			parser := NewBencodeParser([]byte(tt.input))
			_, err := parser.Parse()
			if tt.hasError && err == nil {
				t.Errorf("expected error but got none")
			}
			if !tt.hasError && err != nil {
				t.Errorf("unexpected error: %v", err)
			}
		})
	}
}

func TestConvertPiecesToHex(t *testing.T) {
	tests := []struct {
		name        string
		pieces      string
		expectedLen int
		hasError    bool
	}{
		{"single piece", "12345678901234567890", 1, false},
		{"multiple pieces", "1234567890123456789012345678901234567890", 2, false},
		{"empty pieces", "", 0, false},
		{"invalid length", "12345", 0, true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result, err := ConvertPiecesToHex(tt.pieces)
			if tt.hasError {
				if err == nil {
					t.Errorf("expected error but got none")
				}
			} else {
				if err != nil {
					t.Errorf("unexpected error: %v", err)
				}
				if len(result) != tt.expectedLen {
					t.Errorf("expected %d pieces, got %d", tt.expectedLen, len(result))
				}
				for _, hexPiece := range result {
					if len(hexPiece) != 40 {
						t.Errorf("expected hex piece length 40, got %d", len(hexPiece))
					}
				}
			}
		})
	}
}

func TestParseTorrentDict(t *testing.T) {
	tests := []struct {
		name     string
		input    string
		hasError bool
		check    func(*TorrentFile) error
	}{
		{
			name:     "single file torrent",
			input:    "d8:announce29:http://tracker.example.com:80804:infod6:lengthi1000e4:name8:test.txt12:piece lengthi524288e6:pieces20:12345678901234567890ee",
			hasError: false,
			check: func(tf *TorrentFile) error {
				if tf.Announce != "http://tracker.example.com:8080" {
					return fmt.Errorf("unexpected announce: %s", tf.Announce)
				}
				if tf.Info.Name != "test.txt" {
					return fmt.Errorf("unexpected name: %s", tf.Info.Name)
				}
				if tf.Info.Length != 1000 {
					return fmt.Errorf("unexpected length: %d", tf.Info.Length)
				}
				if tf.Info.PieceLength != 524288 {
					return fmt.Errorf("unexpected piece length: %d", tf.Info.PieceLength)
				}
				if tf.Info.PieceCount != 1 {
					return fmt.Errorf("unexpected piece count: %d", tf.Info.PieceCount)
				}
				if len(tf.Info.Files) != 0 {
					return fmt.Errorf("unexpected files: %v", tf.Info.Files)
				}
				return nil
			},
		},
		{
			name:     "multi file torrent",
			input:    "d8:announce29:http://tracker.example.com:80804:infod5:filesld6:lengthi500e4:pathl7:file1.txteed6:lengthi500e4:pathl7:file2.txteee4:name8:test_dir12:piece lengthi524288e6:pieces40:1234567890123456789012345678901234567890ee",
			hasError: false,
			check: func(tf *TorrentFile) error {
				if tf.Info.Name != "test_dir" {
					return fmt.Errorf("unexpected name: %s", tf.Info.Name)
				}
				if tf.Info.Length != 0 {
					return fmt.Errorf("unexpected length: %d", tf.Info.Length)
				}
				if len(tf.Info.Files) != 2 {
					return fmt.Errorf("expected 2 files, got %d", len(tf.Info.Files))
				}
				return nil
			},
		},
		{
			name:     "missing info dict",
			input:    "d8:announce29:http://tracker.example.com:8080e",
			hasError: true,
			check:    nil,
		},
		{
			name:     "missing name",
			input:    "d4:infod6:lengthi1000e12:piece lengthi524288e6:pieces40:1234567890123456789012345678901234567890ee",
			hasError: true,
			check:    nil,
		},
		{
			name:     "missing pieces",
			input:    "d4:infod6:lengthi1000e4:name8:test.txt12:piece lengthi524288ee",
			hasError: true,
			check:    nil,
		},
		{
			name:     "invalid pieces length",
			input:    "d4:infod6:lengthi1000e4:name8:test.txt12:piece lengthi524288e6:pieces10:1234567890ee",
			hasError: true,
			check:    nil,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			parser := NewBencodeParser([]byte(tt.input))
			root, err := parser.Parse()
			if err != nil {
				if !tt.hasError {
					t.Errorf("unexpected parse error: %v", err)
				}
				return
			}

			dict, ok := root.(map[string]BencodeValue)
			if !ok {
				t.Errorf("root is not a dict")
				return
			}

			torrent, err := parseTorrentDict(dict)
			if tt.hasError {
				if err == nil {
					t.Errorf("expected error but got none")
				}
			} else {
				if err != nil {
					t.Errorf("unexpected error: %v", err)
				}
				if tt.check != nil {
					if err := tt.check(torrent); err != nil {
						t.Error(err)
					}
				}
			}
		})
	}
}

func TestParseInfoDict(t *testing.T) {
	tests := []struct {
		name     string
		input    string
		hasError bool
		check    func(*TorrentInfo) error
	}{
		{
			name:     "single file info",
			input:    "d6:lengthi1000e4:name8:test.txt12:piece lengthi524288e6:pieces20:12345678901234567890e",
			hasError: false,
			check: func(info *TorrentInfo) error {
				if info.Name != "test.txt" {
					return fmt.Errorf("unexpected name: %s", info.Name)
				}
				if info.Length != 1000 {
					return fmt.Errorf("unexpected length: %d", info.Length)
				}
				if info.PieceCount != 1 {
					return fmt.Errorf("unexpected piece count: %d", info.PieceCount)
				}
				return nil
			},
		},
		{
			name:     "multi file info",
			input:    "d5:filesld6:lengthi500e4:pathl7:file1.txteed6:lengthi500e4:pathl7:file2.txteee4:name8:test_dir12:piece lengthi524288e6:pieces20:12345678901234567890e",
			hasError: false,
			check: func(info *TorrentInfo) error {
				if info.Name != "test_dir" {
					return fmt.Errorf("unexpected name: %s", info.Name)
				}
				if len(info.Files) != 2 {
					return fmt.Errorf("expected 2 files, got %d", len(info.Files))
				}
				return nil
			},
		},
		{
			name:     "missing both length and files",
			input:    "d4:name8:test.txt12:piece lengthi524288e6:pieces40:1234567890123456789012345678901234567890e",
			hasError: true,
			check:    nil,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			parser := NewBencodeParser([]byte(tt.input))
			root, err := parser.Parse()
			if err != nil {
				t.Errorf("unexpected parse error: %v", err)
				return
			}

			dict, ok := root.(map[string]BencodeValue)
			if !ok {
				t.Errorf("root is not a dict")
				return
			}

			info, err := parseInfoDict(dict)
			if tt.hasError {
				if err == nil {
					t.Errorf("expected error but got none")
				}
			} else {
				if err != nil {
					t.Errorf("unexpected error: %v", err)
				}
				if tt.check != nil {
					if err := tt.check(info); err != nil {
						t.Error(err)
					}
				}
			}
		})
	}
}

func TestParseFileInfo(t *testing.T) {
	tests := []struct {
		name     string
		input    string
		hasError bool
		check    func(*FileInfo) error
	}{
		{
			name:     "valid file info",
			input:    "d6:lengthi1000e4:pathl5:hello5:worldee",
			hasError: false,
			check: func(fi *FileInfo) error {
				if fi.Length != 1000 {
					return fmt.Errorf("unexpected length: %d", fi.Length)
				}
				if len(fi.Path) != 2 {
					return fmt.Errorf("expected path length 2, got %d", len(fi.Path))
				}
				if fi.Path[0] != "hello" || fi.Path[1] != "world" {
					return fmt.Errorf("unexpected path: %v", fi.Path)
				}
				return nil
			},
		},
		{
			name:     "missing length",
			input:    "d4:pathl5:helloee",
			hasError: true,
			check:    nil,
		},
		{
			name:     "missing path",
			input:    "d6:lengthi1000ee",
			hasError: true,
			check:    nil,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			parser := NewBencodeParser([]byte(tt.input))
			root, err := parser.Parse()
			if err != nil {
				t.Errorf("unexpected parse error: %v", err)
				return
			}

			dict, ok := root.(map[string]BencodeValue)
			if !ok {
				t.Errorf("root is not a dict")
				return
			}

			fileInfo, err := parseFileInfo(dict)
			if tt.hasError {
				if err == nil {
					t.Errorf("expected error but got none")
				}
			} else {
				if err != nil {
					t.Errorf("unexpected error: %v", err)
				}
				if tt.check != nil {
					if err := tt.check(fileInfo); err != nil {
						t.Error(err)
					}
				}
			}
		})
	}
}
