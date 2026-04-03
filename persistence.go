package bloom

import (
	"encoding/binary"
	"encoding/json"
	"fmt"
	"io"
	"os"
)

// Metadata 过滤器元数据
type Metadata struct {
	Size    uint `json:"size"`
	HashNum uint `json:"hash_num"`
	Count   uint `json:"count"`
	Version uint `json:"version"` // 格式版本号
}

const currentVersion = 1

// Save 保存过滤器到文件（二进制格式）
func (bf *BloomFilter) Save(filepath string) error {
	bf.mu.RLock()
	defer bf.mu.RUnlock()

	file, err := os.Create(filepath)
	if err != nil {
		return fmt.Errorf("创建文件失败: %w", err)
	}
	defer file.Close()

	// 写入元数据 (JSON 格式，方便调试)
	meta := Metadata{
		Size:    bf.size,
		HashNum: bf.hashNum,
		Count:   bf.count,
		Version: currentVersion,
	}

	metaJSON, err := json.Marshal(meta)
	if err != nil {
		return fmt.Errorf("序列化元数据失败: %w", err)
	}

	// 写入元数据长度（4字节）
	metaLen := uint32(len(metaJSON))
	if err := binary.Write(file, binary.LittleEndian, metaLen); err != nil {
		return fmt.Errorf("写入元数据长度失败: %w", err)
	}

	// 写入元数据
	if _, err := file.Write(metaJSON); err != nil {
		return fmt.Errorf("写入元数据失败: %w", err)
	}

	// 写入位数组（按字节打包）
	bytes := packBitset(bf.bitset, bf.size)
	if _, err := file.Write(bytes); err != nil {
		return fmt.Errorf("写入位数组失败: %w", err)
	}

	return nil
}

// Load 从文件加载过滤器
func Load(filepath string) (*BloomFilter, error) {
	file, err := os.Open(filepath)
	if err != nil {
		return nil, fmt.Errorf("打开文件失败: %w", err)
	}
	defer file.Close()

	// 读取元数据长度
	var metaLen uint32
	if err := binary.Read(file, binary.LittleEndian, &metaLen); err != nil {
		return nil, fmt.Errorf("读取元数据长度失败: %w", err)
	}

	// 读取元数据
	metaJSON := make([]byte, metaLen)
	if _, err := io.ReadFull(file, metaJSON); err != nil {
		return nil, fmt.Errorf("读取元数据失败: %w", err)
	}

	var meta Metadata
	if err := json.Unmarshal(metaJSON, &meta); err != nil {
		return nil, fmt.Errorf("解析元数据失败: %w", err)
	}

	// 版本检查
	if meta.Version != currentVersion {
		return nil, fmt.Errorf("不支持的版本: %d (当前版本: %d)", meta.Version, currentVersion)
	}

	// 读取位数组
	byteSize := (meta.Size + 7) / 8
	bytes := make([]byte, byteSize)
	if _, err := io.ReadFull(file, bytes); err != nil {
		return nil, fmt.Errorf("读取位数组失败: %w", err)
	}

	bitset := unpackBitset(bytes, meta.Size)

	bf := &BloomFilter{
		bitset:  bitset,
		size:    meta.Size,
		hashNum: meta.HashNum,
		count:   meta.Count,
	}

	return bf, nil
}

// SaveJSON 保存为 JSON 格式（便于调试，但文件较大）
func (bf *BloomFilter) SaveJSON(filepath string) error {
	bf.mu.RLock()
	defer bf.mu.RUnlock()

	// For JSON saving, convert []uint64 to []bool to maintain backwards compatibility
	// or modify JSON schema? Usually SaveJSON is for debugging, we can maintain the []bool struct
	boolBitset := make([]bool, bf.size)
	for i := uint(0); i < bf.size; i++ {
		if (bf.bitset[i/64] & (1 << (i % 64))) != 0 {
			boolBitset[i] = true
		}
	}

	data := struct {
		Metadata
		Bitset []bool `json:"bitset"`
	}{
		Metadata: Metadata{
			Size:    bf.size,
			HashNum: bf.hashNum,
			Count:   bf.count,
			Version: currentVersion,
		},
		Bitset: boolBitset,
	}

	file, err := os.Create(filepath)
	if err != nil {
		return fmt.Errorf("创建文件失败: %w", err)
	}
	defer file.Close()

	encoder := json.NewEncoder(file)
	encoder.SetIndent("", "  ")
	if err := encoder.Encode(data); err != nil {
		return fmt.Errorf("JSON 编码失败: %w", err)
	}

	return nil
}

// LoadJSON 从 JSON 文件加载
func LoadJSON(filepath string) (*BloomFilter, error) {
	file, err := os.Open(filepath)
	if err != nil {
		return nil, fmt.Errorf("打开文件失败: %w", err)
	}
	defer file.Close()

	var data struct {
		Metadata
		Bitset []bool `json:"bitset"`
	}

	decoder := json.NewDecoder(file)
	if err := decoder.Decode(&data); err != nil {
		return nil, fmt.Errorf("JSON 解码失败: %w", err)
	}

	if data.Version != currentVersion {
		return nil, fmt.Errorf("不支持的版本: %d", data.Version)
	}

	numWords := (data.Size + 63) / 64
	bitset := make([]uint64, numWords)
	for i, b := range data.Bitset {
		if b {
			bitset[i/64] |= (1 << (i % 64))
		}
	}

	bf := &BloomFilter{
		bitset:  bitset,
		size:    data.Size,
		hashNum: data.HashNum,
		count:   data.Count,
	}

	return bf, nil
}

// packBitset 将 uint64 数组打包为字节数组
func packBitset(bitset []uint64, size uint) []byte {
	byteSize := (size + 7) / 8
	bytes := make([]byte, len(bitset)*8)
	
	for i, word := range bitset {
		binary.LittleEndian.PutUint64(bytes[i*8:], word)
	}
	
	// 只返回实际需要的字节，兼容之前的长度格式
	return bytes[:byteSize]
}

// unpackBitset 将字节数组解包为 uint64 数组
func unpackBitset(data []byte, size uint) []uint64 {
	numWords := (size + 63) / 64
	bitset := make([]uint64, numWords)
	
	// pad data 到 8 的倍数，防止 LittleEndian 越界读取
	padded := make([]byte, numWords*8)
	copy(padded, data)
	
	for i := uint(0); i < numWords; i++ {
		bitset[i] = binary.LittleEndian.Uint64(padded[i*8:])
	}
	
	return bitset
}
