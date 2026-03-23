package bloom

import (
	"hash"
	"hash/fnv"
	"math"
	"sync"

	"github.com/spaolacci/murmur3"
)

// BloomFilter 布隆过滤器实现
type BloomFilter struct {
	bitset   []bool      // 位数组
	size     uint        // 位数组大小
	hashNum  uint        // 哈希函数个数
	count    uint        // 已添加元素数量
	mu       sync.RWMutex
}

// New 创建新的布隆过滤器
// n: 预期元素数量
// p: 期望误判率 (0 < p < 1)
func New(n uint, p float64) *BloomFilter {
	size := optimalSize(n, p)
	hashNum := optimalHashNum(size, n)
	
	return &BloomFilter{
		bitset:  make([]bool, size),
		size:    size,
		hashNum: hashNum,
		count:   0,
	}
}

// NewWithParams 使用指定参数创建布隆过滤器
func NewWithParams(size, hashNum uint) *BloomFilter {
	return &BloomFilter{
		bitset:  make([]bool, size),
		size:    size,
		hashNum: hashNum,
		count:   0,
	}
}

// Add 添加元素
func (bf *BloomFilter) Add(data []byte) {
	bf.mu.Lock()
	defer bf.mu.Unlock()
	
	hashes := bf.getHashes(data)
	for _, h := range hashes {
		bf.bitset[h%bf.size] = true
	}
	bf.count++
}

// Contains 检查元素是否可能存在
// 返回 true: 可能存在（有误判可能）
// 返回 false: 一定不存在
func (bf *BloomFilter) Contains(data []byte) bool {
	bf.mu.RLock()
	defer bf.mu.RUnlock()
	
	hashes := bf.getHashes(data)
	for _, h := range hashes {
		if !bf.bitset[h%bf.size] {
			return false
		}
	}
	return true
}

// AddString 添加字符串
func (bf *BloomFilter) AddString(s string) {
	bf.Add([]byte(s))
}

// ContainsString 检查字符串是否可能存在
func (bf *BloomFilter) ContainsString(s string) bool {
	return bf.Contains([]byte(s))
}

// Count 返回已添加元素数量
func (bf *BloomFilter) Count() uint {
	bf.mu.RLock()
	defer bf.mu.RUnlock()
	return bf.count
}

// Size 返回位数组大小
func (bf *BloomFilter) Size() uint {
	return bf.size
}

// HashNum 返回哈希函数个数
func (bf *BloomFilter) HashNum() uint {
	return bf.hashNum
}

// FalsePositiveRate 计算当前误判率
func (bf *BloomFilter) FalsePositiveRate() float64 {
	bf.mu.RLock()
	defer bf.mu.RUnlock()
	
	if bf.count == 0 {
		return 0
	}
	
	// p = (1 - e^(-k*n/m))^k
	k := float64(bf.hashNum)
	n := float64(bf.count)
	m := float64(bf.size)
	
	return math.Pow(1-math.Exp(-k*n/m), k)
}

// Clear 清空过滤器
func (bf *BloomFilter) Clear() {
	bf.mu.Lock()
	defer bf.mu.Unlock()
	
	bf.bitset = make([]bool, bf.size)
	bf.count = 0
}

// getHashes 生成多个哈希值（使用双哈希技术）
func (bf *BloomFilter) getHashes(data []byte) []uint {
	h1 := hash64(data, fnv.New64())
	h2 := hash64(data, murmur3.New64())
	
	hashes := make([]uint, bf.hashNum)
	for i := uint(0); i < bf.hashNum; i++ {
		// gi(x) = h1(x) + i * h2(x)
		hashes[i] = uint(h1 + uint64(i)*h2)
	}
	return hashes
}

// hash64 计算64位哈希
func hash64(data []byte, hasher hash.Hash64) uint64 {
	hasher.Reset()
	hasher.Write(data)
	return hasher.Sum64()
}

// optimalSize 计算最优位数组大小
// m = -(n * ln(p)) / (ln(2)^2)
func optimalSize(n uint, p float64) uint {
	m := -float64(n) * math.Log(p) / (math.Ln2 * math.Ln2)
	return uint(math.Ceil(m))
}

// optimalHashNum 计算最优哈希函数个数
// k = (m / n) * ln(2)
func optimalHashNum(m, n uint) uint {
	k := float64(m) / float64(n) * math.Ln2
	kInt := uint(math.Ceil(k))
	if kInt < 1 {
		return 1
	}
	return kInt
}
