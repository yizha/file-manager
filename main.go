package main

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
)

type TorrentInfo struct {
	Name         string            `json:"name"`
	PieceLength  int64             `json:"piece_length"`
	Pieces       []string          `json:"pieces"`
	PieceCount   int               `json:"piece_count"`
	Length       int64             `json:"length,omitempty"`
	Files        []FileInfo        `json:"files,omitempty"`
}

type FileInfo struct {
	Path   []string `json:"path"`
	Length int64    `json:"length"`
}

type TorrentFile struct {
	Info         TorrentInfo `json:"info"`
	Announce     string      `json:"announce,omitempty"`
	AnnounceList [][]string  `json:"announce-list,omitempty"`
	CreationDate int64       `json:"creation_date,omitempty"`
	Comment      string      `json:"comment,omitempty"`
	CreatedBy    string      `json:"created_by,omitempty"`
	Encoding     string      `json:"encoding,omitempty"`
}

func main() {
	if len(os.Args) != 2 {
		fmt.Fprintf(os.Stderr, "Usage: %s <torrent-file-path>\n", os.Args[0])
		os.Exit(1)
	}

	inputPath := os.Args[1]
	absPath, err := filepath.Abs(inputPath)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error resolving absolute path: %v\n", err)
		os.Exit(1)
	}

	data, err := os.ReadFile(absPath)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error reading file '%s': %v\n", absPath, err)
		os.Exit(1)
	}

	parser := NewBencodeParser(data)
	root, err := parser.Parse()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error parsing bencode data: %v\n", err)
		os.Exit(1)
	}

	dict, ok := root.(map[string]BencodeValue)
	if !ok {
		fmt.Fprintf(os.Stderr, "Error: root element is not a dictionary\n")
		os.Exit(1)
	}

	torrent, err := parseTorrentDict(dict)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error parsing torrent data: %v\n", err)
		os.Exit(1)
	}

	outputPath := absPath + ".json"
	jsonData, err := json.MarshalIndent(torrent, "", "  ")
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error marshaling JSON: %v\n", err)
		os.Exit(1)
	}

	if err := os.WriteFile(outputPath, jsonData, 0644); err != nil {
		fmt.Fprintf(os.Stderr, "Error writing output file '%s': %v\n", outputPath, err)
		os.Exit(1)
	}

	fmt.Printf("Successfully parsed torrent file to: %s\n", outputPath)
}

func parseTorrentDict(dict map[string]BencodeValue) (*TorrentFile, error) {
	torrent := &TorrentFile{}

	if val, ok := dict["announce"].(string); ok {
		torrent.Announce = val
	}

	if val, ok := dict["announce-list"].([]BencodeValue); ok {
		for _, list := range val {
			if announceList, ok := list.([]BencodeValue); ok {
				var announces []string
				for _, a := range announceList {
					if announce, ok := a.(string); ok {
						announces = append(announces, announce)
					}
				}
				if len(announces) > 0 {
					torrent.AnnounceList = append(torrent.AnnounceList, announces)
				}
			}
		}
	}

	if val, ok := dict["creation date"].(int64); ok {
		torrent.CreationDate = val
	}

	if val, ok := dict["comment"].(string); ok {
		torrent.Comment = val
	}

	if val, ok := dict["created by"].(string); ok {
		torrent.CreatedBy = val
	}

	if val, ok := dict["encoding"].(string); ok {
		torrent.Encoding = val
	}

	infoDict, ok := dict["info"].(map[string]BencodeValue)
	if !ok {
		return nil, fmt.Errorf("missing or invalid info dictionary")
	}

	info, err := parseInfoDict(infoDict)
	if err != nil {
		return nil, fmt.Errorf("error parsing info dictionary: %v", err)
	}

	torrent.Info = *info

	return torrent, nil
}

func parseInfoDict(dict map[string]BencodeValue) (*TorrentInfo, error) {
	info := &TorrentInfo{}

	if val, ok := dict["name"].(string); ok {
		info.Name = val
	} else {
		return nil, fmt.Errorf("missing name field in info dictionary")
	}

	if val, ok := dict["piece length"].(int64); ok {
		info.PieceLength = val
	} else {
		return nil, fmt.Errorf("missing piece length field in info dictionary")
	}

	if val, ok := dict["pieces"].(string); ok {
		hexPieces, err := ConvertPiecesToHex(val)
		if err != nil {
			return nil, fmt.Errorf("error converting pieces to hex: %v", err)
		}
		info.Pieces = hexPieces
		info.PieceCount = len(hexPieces)
	} else {
		return nil, fmt.Errorf("missing pieces field in info dictionary")
	}

	if _, ok := dict["length"].(int64); ok {
		if val, ok := dict["length"].(int64); ok {
			info.Length = val
		}
	}

	if _, ok := dict["files"].([]BencodeValue); ok {
		if val, ok := dict["files"].([]BencodeValue); ok {
			for _, fileVal := range val {
				if fileDict, ok := fileVal.(map[string]BencodeValue); ok {
					fileInfo, err := parseFileInfo(fileDict)
					if err != nil {
						return nil, fmt.Errorf("error parsing file info: %v", err)
					}
					info.Files = append(info.Files, *fileInfo)
				}
			}
		}
	}

	if info.Length == 0 && len(info.Files) == 0 {
		return nil, fmt.Errorf("info dictionary must contain either 'length' or 'files' field")
	}

	return info, nil
}

func parseFileInfo(dict map[string]BencodeValue) (*FileInfo, error) {
	fileInfo := &FileInfo{}

	if val, ok := dict["length"].(int64); ok {
		fileInfo.Length = val
	} else {
		return nil, fmt.Errorf("missing length field in file info")
	}

	if val, ok := dict["path"].([]BencodeValue); ok {
		for _, pathVal := range val {
			if pathStr, ok := pathVal.(string); ok {
				fileInfo.Path = append(fileInfo.Path, pathStr)
			}
		}
	} else {
		return nil, fmt.Errorf("missing path field in file info")
	}

	return fileInfo, nil
}
