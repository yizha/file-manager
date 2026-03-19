package main

import (
	"bytes"
	"encoding/hex"
	"errors"
	"fmt"
	"strconv"
)

type BencodeValue interface{}

type BencodeParser struct {
	data []byte
	pos  int
}

func NewBencodeParser(data []byte) *BencodeParser {
	return &BencodeParser{data: data, pos: 0}
}

func (p *BencodeParser) Parse() (BencodeValue, error) {
	if p.pos >= len(p.data) {
		return nil, errors.New("unexpected end of input")
	}

	switch p.data[p.pos] {
	case 'i':
		return p.parseInt()
	case 'l':
		return p.parseList()
	case 'd':
		return p.parseDict()
	case '0', '1', '2', '3', '4', '5', '6', '7', '8', '9':
		return p.parseString()
	default:
		return nil, fmt.Errorf("unexpected character '%c' at position %d", p.data[p.pos], p.pos)
	}
}

func (p *BencodeParser) parseInt() (int64, error) {
	if p.data[p.pos] != 'i' {
		return 0, fmt.Errorf("expected 'i' at position %d", p.pos)
	}
	p.pos++

	end := bytes.IndexByte(p.data[p.pos:], 'e')
	if end == -1 {
		return 0, errors.New("missing 'e' for integer")
	}

	numStr := string(p.data[p.pos : p.pos+end])
	p.pos += end + 1

	num, err := strconv.ParseInt(numStr, 10, 64)
	if err != nil {
		return 0, fmt.Errorf("invalid integer '%s': %v", numStr, err)
	}

	return num, nil
}

func (p *BencodeParser) parseString() (string, error) {
	colon := bytes.IndexByte(p.data[p.pos:], ':')
	if colon == -1 {
		return "", errors.New("missing ':' for string length")
	}

	lengthStr := string(p.data[p.pos : p.pos+colon])
	length, err := strconv.Atoi(lengthStr)
	if err != nil {
		return "", fmt.Errorf("invalid string length '%s': %v", lengthStr, err)
	}

	p.pos += colon + 1
	if p.pos+length > len(p.data) {
		return "", fmt.Errorf("string length %d exceeds remaining data", length)
	}

	str := string(p.data[p.pos : p.pos+length])
	p.pos += length

	return str, nil
}

func (p *BencodeParser) parseList() ([]BencodeValue, error) {
	if p.data[p.pos] != 'l' {
		return nil, fmt.Errorf("expected 'l' at position %d", p.pos)
	}
	p.pos++

	var list []BencodeValue
	for p.pos < len(p.data) && p.data[p.pos] != 'e' {
		val, err := p.Parse()
		if err != nil {
			return nil, err
		}
		list = append(list, val)
	}

	if p.pos >= len(p.data) {
		return nil, errors.New("missing 'e' for list")
	}
	p.pos++

	return list, nil
}

func (p *BencodeParser) parseDict() (map[string]BencodeValue, error) {
	if p.data[p.pos] != 'd' {
		return nil, fmt.Errorf("expected 'd' at position %d", p.pos)
	}
	p.pos++

	dict := make(map[string]BencodeValue)
	for p.pos < len(p.data) && p.data[p.pos] != 'e' {
		key, err := p.parseString()
		if err != nil {
			return nil, fmt.Errorf("error parsing dict key: %v", err)
		}

		val, err := p.Parse()
		if err != nil {
			return nil, fmt.Errorf("error parsing dict value for key '%s': %v", key, err)
		}

		dict[key] = val
	}

	if p.pos >= len(p.data) {
		return nil, errors.New("missing 'e' for dict")
	}
	p.pos++

	return dict, nil
}

func ConvertPiecesToHex(pieces string) ([]string, error) {
	if len(pieces)%20 != 0 {
		return nil, fmt.Errorf("pieces length %d is not a multiple of 20", len(pieces))
	}

	pieceCount := len(pieces) / 20
	hexPieces := make([]string, pieceCount)

	for i := 0; i < pieceCount; i++ {
		start := i * 20
		end := start + 20
		hexPieces[i] = hex.EncodeToString([]byte(pieces[start:end]))
	}

	return hexPieces, nil
}
