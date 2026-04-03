package bloom

import (
	"math"
	"runtime"
	"sync"

	"github.com/spaolacci/murmur3"
)

// BloomFilter 布隆过滤器实现
type BloomFilter struct {
	bitset  []uint64 // 位数组（使用uint64替代bool，节省8倍内存并提升缓存命中率）
	size    uint     // 位数组大小（位数量）
	hashNum uint     // 哈希函数个数
	count   uint     // 已添加元素数量
	mu      sync.RWMutex
}

// New 创建新的布隆过滤器
// n: 预期元素数量
// p: 期望误判率 (0 < p < 1)
func New(n uint, p float64) *BloomFilter {
	size := optimalSize(n, p)
	hashNum := optimalHashNum(size, n)
	numWords := (size + 63) / 64

	return &BloomFilter{
		bitset:  make([]uint64, numWords),
		size:    size,
		hashNum: hashNum,
		count:   0,
	}
}

// NewWithParams 使用指定参数创建布隆过滤器
func NewWithParams(size, hashNum uint) *BloomFilter {
	numWords := (size + 63) / 64
	return &BloomFilter{
		bitset:  make([]uint64, numWords),
		size:    size,
		hashNum: hashNum,
		count:   0,
	}
}

// fastFNV64 零内存分配的 FNV-1a 哈希实现
func fastFNV64(data []byte) uint64 {
	var hash uint64 = 14695981039346656037
	for _, b := range data {
		hash ^= uint64(b)
		hash *= 1099511628211
	}
	return hash
}

// containsInternal 核心检查逻辑（无锁，由调用方保证并发安全）
func (bf *BloomFilter) containsInternal(data []byte) bool {
	h1 := fastFNV64(data)
	h2 := murmur3.Sum64(data)

	for i := uint(0); i < bf.hashNum; i++ {
		h := uint(h1+uint64(i)*h2) % bf.size
		if (bf.bitset[h/64] & (1 << (h % 64))) == 0 {
			return false // 短路逻辑：只要有一位为0，一定不存在
		}
	}
	return true
}

// Add 添加元素
func (bf *BloomFilter) Add(data []byte) {
	bf.mu.Lock()
	defer bf.mu.Unlock()

	h1 := fastFNV64(data)
	h2 := murmur3.Sum64(data)

	for i := uint(0); i < bf.hashNum; i++ {
		h := uint(h1+uint64(i)*h2) % bf.size
		bf.bitset[h/64] |= (1 << (h % 64))
	}
	bf.count++
}

// AddBatch 批量添加元素，大幅减少锁竞争
func (bf *BloomFilter) AddBatch(items [][]byte) {
	bf.mu.Lock()
	defer bf.mu.Unlock()

	for _, data := range items {
		h1 := fastFNV64(data)
		h2 := murmur3.Sum64(data)

		for i := uint(0); i < bf.hashNum; i++ {
			h := uint(h1+uint64(i)*h2) % bf.size
			bf.bitset[h/64] |= (1 << (h % 64))
		}
		bf.count++
	}
}

// Contains 检查元素是否可能存在
// 返回 true: 可能存在（有误判可能）
// 返回 false: 一定不存在
func (bf *BloomFilter) Contains(data []byte) bool {
	bf.mu.RLock()
	defer bf.mu.RUnlock()
	return bf.containsInternal(data)
}

// ContainsBatch 批量检查元素是否存在（并发分片计算）
func (bf *BloomFilter) ContainsBatch(items [][]byte) []bool {
	bf.mu.RLock()
	defer bf.mu.RUnlock()

	total := len(items)
	results := make([]bool, total)
	if total == 0 {
		return results
	}

	numCPU := runtime.NumCPU()
	// 数据量较小或只有单核时，直接串行计算避免协程调度开销
	if total < 1000 || numCPU <= 1 {
		for i, data := range items {
			results[i] = bf.containsInternal(data)
		}
		return results
	}

	var wg sync.WaitGroup
	chunkSize := (total + numCPU - 1) / numCPU

	for i := 0; i < numCPU; i++ {
		start := i * chunkSize
		if start >= total {
			break
		}
		end := start + chunkSize
		if end > total {
			end = total
		}

		wg.Add(1)
		go func(start, end int) {
			defer wg.Done()
			for j := start; j < end; j++ {
				results[j] = bf.containsInternal(items[j])
			}
		}(start, end)
	}
	wg.Wait()

	return results
}

// AddString 添加字符串
func (bf *BloomFilter) AddString(s string) {
	bf.Add([]byte(s))
}

// ContainsString 检查字符串是否可能存在
func (bf *BloomFilter) ContainsString(s string) bool {
	return bf.Contains([]byte(s))
}

// ContainsStringBatch 批量检查字符串是否存在（并发分片计算）
func (bf *BloomFilter) ContainsStringBatch(items []string) []bool {
	bf.mu.RLock()
	defer bf.mu.RUnlock()

	total := len(items)
	results := make([]bool, total)
	if total == 0 {
		return results
	}

	numCPU := runtime.NumCPU()
	if total < 1000 || numCPU <= 1 {
		for i, s := range items {
			results[i] = bf.containsInternal([]byte(s))
		}
		return results
	}

	var wg sync.WaitGroup
	chunkSize := (total + numCPU - 1) / numCPU

	for i := 0; i < numCPU; i++ {
		start := i * chunkSize
		if start >= total {
			break
		}
		end := start + chunkSize
		if end > total {
			end = total
		}

		wg.Add(1)
		go func(start, end int) {
			defer wg.Done()
			for j := start; j < end; j++ {
				results[j] = bf.containsInternal([]byte(items[j]))
			}
		}(start, end)
	}
	wg.Wait()

	return results
}

// Count 返回已添加元素数量
func (bf *BloomFilter) Count() uint {
	bf.mu.RLock()
	defer bf.mu.RUnlock()
	return bf.count
}

// Size 返回位数组（位数量）大小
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

	numWords := (bf.size + 63) / 64
	bf.bitset = make([]uint64, numWords)
	bf.count = 0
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
