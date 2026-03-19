package main

import (
	"encoding/hex"
	"io/ioutil"
)

// Torrent 表示解析后的torrent文件结构
type Torrent struct {
	Announce     string     `json:"announce"`
	AnnounceList [][]string `json:"announce-list,omitempty"`
	CreationDate int64      `json:"creation date,omitempty"`
	Comment      string     `json:"comment,omitempty"`
	CreatedBy    string     `json:"created by,omitempty"`
	Info         Info       `json:"info"`
}

// Info 表示torrent文件的info部分
type Info struct {
	Name        string     `json:"name"`
	PieceLength int64      `json:"piece length"`
	Pieces      []string   `json:"pieces"` // 存储16进制格式的SHA1值
	PieceCount  int        `json:"piece count"`
	Length      int64      `json:"length,omitempty"` // 单文件模式
	Files       []FileInfo `json:"files,omitempty"`  // 多文件模式
}

// FileInfo 表示多文件模式中的单个文件信息
type FileInfo struct {
	Length int64    `json:"length"`
	Path   []string `json:"path"`
}

// bytesToString 将interface{}转换为string
func bytesToString(data interface{}) string {
	if s, ok := data.(string); ok {
		return s
	}
	if b, ok := data.([]byte); ok {
		return string(b)
	}
	return ""
}

// ParseTorrentFile 解析torrent文件并返回Torrent结构
func ParseTorrentFile(filePath string) (*Torrent, error) {
	// 读取文件内容
	data, err := ioutil.ReadFile(filePath)
	if err != nil {
		return nil, err
	}

	// 解码bencode数据
	decoded, err := DecodeBencode(data)
	if err != nil {
		return nil, err
	}

	// 转换为map
	torrentMap, ok := decoded.(map[string]interface{})
	if !ok {
		return nil, ErrInvalidTorrentFormat
	}

	// 构建Torrent结构
	torrent := &Torrent{}

	// 解析announce
	torrent.Announce = bytesToString(torrentMap["announce"])

	// 解析announce-list
	if announceList, ok := torrentMap["announce-list"].([]interface{}); ok {
		torrent.AnnounceList = make([][]string, 0, len(announceList))
		for _, tier := range announceList {
			if tierList, ok := tier.([]interface{}); ok {
				tierStrList := make([]string, 0, len(tierList))
				for _, url := range tierList {
					tierStrList = append(tierStrList, bytesToString(url))
				}
				torrent.AnnounceList = append(torrent.AnnounceList, tierStrList)
			}
		}
	}

	// 解析creation date
	if creationDate, ok := torrentMap["creation date"].(int64); ok {
		torrent.CreationDate = creationDate
	}

	// 解析comment
	torrent.Comment = bytesToString(torrentMap["comment"])

	// 解析created by
	torrent.CreatedBy = bytesToString(torrentMap["created by"])

	// 解析info部分
	if infoMap, ok := torrentMap["info"].(map[string]interface{}); ok {
		torrent.Info = parseInfo(infoMap)
	}

	return torrent, nil
}

// parseInfo 解析info部分
func parseInfo(infoMap map[string]interface{}) Info {
	info := Info{}

	// 解析name
	info.Name = bytesToString(infoMap["name"])

	// 解析piece length
	if pieceLength, ok := infoMap["piece length"].(int64); ok {
		info.PieceLength = pieceLength
	}

	// 解析pieces
	if pieces, ok := infoMap["pieces"].([]byte); ok {
		// 将pieces转换为16进制格式的SHA1值
		info.Pieces = make([]string, 0, len(pieces)/20)
		for i := 0; i < len(pieces); i += 20 {
			end := i + 20
			if end > len(pieces) {
				end = len(pieces)
			}
			piece := pieces[i:end]
			info.Pieces = append(info.Pieces, hex.EncodeToString(piece))
		}
		info.PieceCount = len(info.Pieces)
	} else if pieces, ok := infoMap["pieces"].(string); ok {
		// 兼容string格式
		// 将pieces转换为16进制格式的SHA1值
		info.Pieces = make([]string, 0, len(pieces)/20)
		for i := 0; i < len(pieces); i += 20 {
			end := i + 20
			if end > len(pieces) {
				end = len(pieces)
			}
			piece := pieces[i:end]
			info.Pieces = append(info.Pieces, hex.EncodeToString([]byte(piece)))
		}
		info.PieceCount = len(info.Pieces)
	}

	// 解析length (单文件模式)
	if length, ok := infoMap["length"].(int64); ok {
		info.Length = length
	}

	// 解析files (多文件模式)
	if files, ok := infoMap["files"].([]interface{}); ok {
		info.Files = make([]FileInfo, 0, len(files))
		for _, file := range files {
			if fileMap, ok := file.(map[string]interface{}); ok {
				fileInfo := FileInfo{}
				// 解析length
				if length, ok := fileMap["length"].(int64); ok {
					fileInfo.Length = length
				}
				// 解析path
				if path, ok := fileMap["path"].([]interface{}); ok {
					fileInfo.Path = make([]string, 0, len(path))
					for _, pathComponent := range path {
						fileInfo.Path = append(fileInfo.Path, bytesToString(pathComponent))
					}
				}
				info.Files = append(info.Files, fileInfo)
			}
		}
	}

	return info
}
