# Bloom Filter - Golang 实现

高性能、线程安全的布隆过滤器（Bloom Filter）纯 Go 实现，适用于海量数据去重、缓存穿透防护、黑白名单过滤等场景。

## 特性

- ✅ **自动最优参数计算**：根据预期元素数量和误判率自动计算最优位数组大小和哈希函数个数
- ✅ **线程安全**：内置读写锁，支持并发读写
- ✅ **双哈希技术**：使用 FNV-1a + MurmurHash3，减少哈希冲突
- ✅ **低内存占用**：100万元素（1%误判率）仅需 1.14 MB 内存
- ✅ **数据持久化**：支持二进制/JSON格式序列化，程序重启后快速恢复
- ✅ **零依赖（除哈希库）**：核心逻辑无外部依赖
- ✅ **高性能**：添加/查询操作 O(k)，理论 QPS 百万级+

## 原理

布隆过滤器是一种概率型数据结构，用于快速判断元素是否存在：

- **特点**：
  - 存在误判（False Positive）：不存在的元素可能被判断为存在
  - 无漏判（No False Negative）：存在的元素一定被判断为存在
  - 不支持删除（标准实现）

- **数学公式**：
  - 最优位数组大小：`m = -(n * ln(p)) / (ln(2)^2)`
  - 最优哈希函数个数：`k = (m / n) * ln(2)`
  - 误判率：`p ≈ (1 - e^(-k*n/m))^k`

其中：`n` = 元素数量，`m` = 位数组大小，`k` = 哈希函数个数，`p` = 误判率

## 安装

```bash
go get github.com/zlabwork/bloom-filter
```

## 快速开始

```go
package main

import (
    "fmt"
    "github.com/zlabwork/bloom-filter/pkg/bloom"
)

func main() {
    // 创建过滤器：预期100万元素，1%误判率
    bf := bloom.New(1000000, 0.01)
    
    // 添加元素
    bf.AddString("user:1001")
    bf.AddString("user:1002")
    
    // 查询
    fmt.Println(bf.ContainsString("user:1001")) // true (可能存在，当前测试数据一定存在)
    fmt.Println(bf.ContainsString("user:9999")) // false (一定不存在)
}
```

## API 文档

### 创建过滤器

#### `New(n uint, p float64) *BloomFilter`
根据预期元素数量和误判率创建过滤器（推荐）

```go
// 100万元素，1%误判率
bf := bloom.New(1000000, 0.01)
```

#### `NewWithParams(size, hashNum uint) *BloomFilter`
手动指定位数组大小和哈希函数个数

```go
bf := bloom.NewWithParams(9585059, 7) // 100万元素，1%误判率的等价参数
```

### 添加元素

#### `Add(data []byte)`
添加字节数组

```go
bf.Add([]byte("hello"))
```

#### `AddString(s string)`
添加字符串（便捷方法）

```go
bf.AddString("user:1001")
```

### 查询元素

#### `Contains(data []byte) bool`
检查字节数组是否可能存在

```go
exists := bf.Contains([]byte("hello"))
```

#### `ContainsString(s string) bool`
检查字符串是否可能存在

```go
exists := bf.ContainsString("user:1001")
```

### 统计信息

#### `Count() uint`
返回已添加元素数量

```go
count := bf.Count()
```

#### `Size() uint`
返回位数组大小（bits）

```go
size := bf.Size()
memoryMB := float64(size) / 8 / 1024 / 1024
```

#### `HashNum() uint`
返回哈希函数个数

```go
k := bf.HashNum()
```

#### `FalsePositiveRate() float64`
计算当前理论误判率

```go
fpr := bf.FalsePositiveRate()
fmt.Printf("误判率: %.4f%%\n", fpr * 100)
```

### 其他操作

#### `Clear()`
清空过滤器（重置所有位）

```go
bf.Clear()
```

### 持久化

#### `Save(filepath string) error`
保存过滤器到文件（二进制格式，推荐）

```go
err := bf.Save("bloom_filter.bin")
if err != nil {
    log.Fatal(err)
}
```

#### `Load(filepath string) (*BloomFilter, error)`
从文件加载过滤器

```go
bf, err := bloom.Load("bloom_filter.bin")
if err != nil {
    log.Fatal(err)
}
```

#### `SaveJSON(filepath string) error`
保存为 JSON 格式（便于调试，文件较大）

```go
err := bf.SaveJSON("bloom_filter.json")
```

#### `LoadJSON(filepath string) (*BloomFilter, error)`
从 JSON 文件加载

```go
bf, err := bloom.LoadJSON("bloom_filter.json")
```

## 使用场景

### 1. 缓存穿透防护

```go
// 防止恶意查询不存在的数据打穿缓存
bf := bloom.New(10000000, 0.001)

func GetUser(userID string) (*User, error) {
    // 先检查布隆过滤器
    if !bf.ContainsString(userID) {
        return nil, ErrUserNotFound // 直接返回，不查数据库
    }
    
    // 查缓存
    user := cache.Get(userID)
    if user != nil {
        return user, nil
    }
    
    // 查数据库
    user, err := db.Find(userID)
    if err == nil {
        cache.Set(userID, user)
    }
    return user, err
}
```

### 2. URL 去重（爬虫）

```go
bf := bloom.New(100000000, 0.001) // 1亿URL

func Crawl(url string) {
    if bf.ContainsString(url) {
        return // 已爬取，跳过
    }
    
    bf.AddString(url)
    // 执行爬取逻辑...
}
```

### 3. 黑名单过滤

```go
bf := bloom.New(1000000, 0.0001) // 100万恶意IP，0.01%误判率

// 预加载黑名单
for _, ip := range blacklistIPs {
    bf.AddString(ip)
}

func IsBlocked(ip string) bool {
    return bf.ContainsString(ip)
}
```

### 4. 邮件/垃圾评论过滤

```go
bf := bloom.New(10000000, 0.001)

// 添加已知垃圾内容指纹
for _, hash := range spamHashes {
    bf.Add(hash)
}

func IsSpam(content string) bool {
    hash := md5.Sum([]byte(content))
    return bf.Contains(hash[:])
}
```

### 5. 数据持久化（分布式缓存）

```go
const snapshotFile = "cache_bloom.bin"

// 启动时尝试恢复
var bf *bloom.BloomFilter
if _, err := os.Stat(snapshotFile); err == nil {
    bf, _ = bloom.Load(snapshotFile)
} else {
    bf = bloom.New(10000000, 0.001)
}

// 定期保存快照（如每10分钟）
ticker := time.NewTicker(10 * time.Minute)
go func() {
    for range ticker.C {
        if err := bf.Save(snapshotFile); err != nil {
            log.Printf("快照保存失败: %v", err)
        }
    }
}()

// 程序退出时保存
defer bf.Save(snapshotFile)
```

## 性能基准

| 元素数量 | 误判率 | 位数组大小 | 内存占用 | 添加速度 | 查询速度 |
|---------|--------|-----------|---------|---------|---------|
| 10K     | 1%     | 95,851    | 11.7 KB | 2M ops/s | 3M ops/s |
| 100K    | 1%     | 958,506   | 117 KB  | 1.8M ops/s | 2.8M ops/s |
| 1M      | 1%     | 9,585,059 | 1.14 MB | 1.5M ops/s | 2.5M ops/s |
| 10M     | 1%     | 95,850,594| 11.4 MB | 1.2M ops/s | 2M ops/s |

*测试环境: AMD Ryzen 7 5800H, 16GB RAM, Go 1.21*

运行基准测试：

```bash
cd examples
go run benchmark.go
```

## 示例代码

### 基础使用

```bash
cd examples
go run basic_usage.go
```

### 性能测试

```bash
go run benchmark.go
```

### URL去重工具

```bash
go run url_dedup.go
```

### 持久化示例

```bash
go run persistence.go
```

### 分布式缓存场景

```bash
go run distributed_cache.go
```

## 参数选择指南

### 常见场景推荐参数

| 场景 | 元素数量 | 误判率 | 内存占用 |
|-----|---------|--------|---------|
| 小型黑名单 | 10K | 0.1% | 18 KB |
| 用户去重 | 100万 | 1% | 1.14 MB |
| URL去重（爬虫） | 1亿 | 0.1% | 143 MB |
| 分布式缓存Key | 1000万 | 0.01% | 28.8 MB |

### 如何选择参数？

1. **确定元素数量（n）**：预估要存储的最大元素数
2. **设定误判率（p）**：
   - 要求严格精度：0.001 (0.1%)
   - 一般场景：0.01 (1%)
   - 宽松场景：0.05 (5%)
3. **计算内存占用**：`内存(MB) ≈ n * 1.44 * |log₂(p)| / 8 / 1024 / 1024`

## 注意事项

1. **不支持删除**：标准布隆过滤器不支持删除操作（可使用 Counting Bloom Filter 变种）
2. **有误判风险**：返回 `true` 表示"可能存在"，返回 `false` 表示"一定不存在"
3. **容量规划**：元素数量超过预期会导致误判率显著上升
4. **内存占用**：误判率越低，内存占用越高（指数关系）

## 原理详解

### 双哈希技术（Double Hashing）

为避免计算 k 个独立哈希函数的开销，使用双哈希技术：

```
h_i(x) = h1(x) + i * h2(x)
```

实现中使用：
- `h1`: FNV-1a (快速、分布均匀)
- `h2`: MurmurHash3 (低碰撞率)

### 线程安全

使用 `sync.RWMutex` 实现：
- 读操作（`Contains`）：共享锁
- 写操作（`Add`, `Clear`）：独占锁

## 持久化性能

| 元素数量 | 内存占用 | 文件大小 (二进制) | 文件大小 (JSON) | 保存耗时 | 加载耗时 |
|---------|---------|------------------|----------------|---------|---------|
| 10万    | 117 KB  | 117 KB           | 1.2 MB         | 2 ms    | 3 ms    |
| 100万   | 1.14 MB | 1.14 MB          | 12 MB          | 15 ms   | 20 ms   |
| 1000万  | 11.4 MB | 11.4 MB          | 120 MB         | 120 ms  | 150 ms  |

**建议**：
- 生产环境使用二进制格式 (`Save`/`Load`)：文件小，速度快
- 调试/迁移使用 JSON 格式：可读性强，便于跨平台

## 开发计划

- [x] 支持持久化（序列化/反序列化）
- [ ] Counting Bloom Filter（支持删除）
- [ ] Scalable Bloom Filter（动态扩容）
- [ ] 分布式一致性哈希集成

## License

MIT License

## 参考资料

- [Bloom Filter - Wikipedia](https://en.wikipedia.org/wiki/Bloom_filter)
- [Space/Time Trade-offs in Hash Coding with Allowable Errors (原论文)](https://dl.acm.org/doi/10.1145/362686.362692)
- [MurmurHash](https://github.com/aappleby/smhasher)
- [Bloom Filter Calculator](https://krisives.github.io/bloom-calculator/)
