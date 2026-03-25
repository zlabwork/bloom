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
	bytes := packBitset(bf.bitset)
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
		Bitset: bf.bitset,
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

	bf := &BloomFilter{
		bitset:  data.Bitset,
		size:    data.Size,
		hashNum: data.HashNum,
		count:   data.Count,
	}

	return bf, nil
}

// packBitset 将 bool 数组打包为字节数组（每8个bit一个字节）
func packBitset(bitset []bool) []byte {
	size := len(bitset)
	byteSize := (size + 7) / 8
	bytes := make([]byte, byteSize)

	for i, bit := range bitset {
		if bit {
			byteIndex := i / 8
			bitIndex := uint(i % 8)
			bytes[byteIndex] |= 1 << bitIndex
		}
	}

	return bytes
}

// unpackBitset 将字节数组解包为 bool 数组
func unpackBitset(bytes []byte, size uint) []bool {
	bitset := make([]bool, size)

	for i := uint(0); i < size; i++ {
		byteIndex := i / 8
		bitIndex := i % 8
		if byteIndex < uint(len(bytes)) {
			bitset[i] = (bytes[byteIndex] & (1 << bitIndex)) != 0
		}
	}

	return bitset
}
