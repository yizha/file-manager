package main

import (
	"errors"
	"strconv"
)

// 错误定义
var (
	ErrInvalidBencode       = errors.New("invalid bencode data")
	ErrInvalidTorrentFormat = errors.New("invalid torrent file format")
)

// DecodeBencode 解码bencode数据
func DecodeBencode(data []byte) (interface{}, error) {
	result, _, err := decodeBencodeRecursive(data, 0)
	return result, err
}

// decodeBencodeRecursive 递归解码bencode数据
func decodeBencodeRecursive(data []byte, index int) (interface{}, int, error) {
	if index >= len(data) {
		return nil, index, ErrInvalidBencode
	}

	switch data[index] {
	case 'i': // 整数
		return decodeInteger(data, index)
	case 'l': // 列表
		return decodeList(data, index)
	case 'd': // 字典
		return decodeDict(data, index)
	case '0', '1', '2', '3', '4', '5', '6', '7', '8', '9': // 字符串
		str, idx, err := decodeString(data, index)
		if err != nil {
			return nil, index, err
		}
		// 返回[]byte，让调用者决定如何处理
		return interface{}(str), idx, nil
	default:
		return nil, index, ErrInvalidBencode
	}
}

// decodeInteger 解码整数
func decodeInteger(data []byte, index int) (int64, int, error) {
	if data[index] != 'i' {
		return 0, index, ErrInvalidBencode
	}

	index++
	end := index
	for end < len(data) && data[end] != 'e' {
		end++
	}

	if end >= len(data) {
		return 0, index, ErrInvalidBencode
	}

	value, err := strconv.ParseInt(string(data[index:end]), 10, 64)
	if err != nil {
		return 0, index, ErrInvalidBencode
	}

	return value, end + 1, nil
}

// decodeString 解码字符串
func decodeString(data []byte, index int) ([]byte, int, error) {
	// 找到冒号的位置
	colonIndex := index
	for colonIndex < len(data) && data[colonIndex] != ':' {
		colonIndex++
	}

	if colonIndex >= len(data) {
		return nil, index, ErrInvalidBencode
	}

	// 解析长度
	length, err := strconv.Atoi(string(data[index:colonIndex]))
	if err != nil {
		return nil, index, ErrInvalidBencode
	}

	// 计算字符串结束位置
	end := colonIndex + 1 + length
	if end > len(data) {
		return nil, index, ErrInvalidBencode
	}

	// 返回[]byte
	return data[colonIndex+1 : end], end, nil
}

// decodeList 解码列表
func decodeList(data []byte, index int) ([]interface{}, int, error) {
	if data[index] != 'l' {
		return nil, index, ErrInvalidBencode
	}

	index++
	list := make([]interface{}, 0)

	for index < len(data) && data[index] != 'e' {
		value, newIndex, err := decodeBencodeRecursive(data, index)
		if err != nil {
			return nil, index, err
		}
		list = append(list, value)
		index = newIndex
	}

	if index >= len(data) {
		return nil, index, ErrInvalidBencode
	}

	return list, index + 1, nil
}

// decodeDict 解码字典
func decodeDict(data []byte, index int) (map[string]interface{}, int, error) {
	if data[index] != 'd' {
		return nil, index, ErrInvalidBencode
	}

	index++
	dict := make(map[string]interface{})

	for index < len(data) && data[index] != 'e' {
		// 解码键
		key, newIndex, err := decodeString(data, index)
		if err != nil {
			return nil, index, err
		}
		index = newIndex

		// 解码值
		value, newIndex, err := decodeBencodeRecursive(data, index)
		if err != nil {
			return nil, index, err
		}
		dict[string(key)] = value
		index = newIndex
	}

	if index >= len(data) {
		return nil, index, ErrInvalidBencode
	}

	return dict, index + 1, nil
}
