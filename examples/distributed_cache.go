package main

import (
	"fmt"
	"os"
	"time"
	"github.com/colorful/bloom-filter-go/pkg/bloom"
)

// 模拟分布式缓存场景：定期持久化，程序重启后恢复
func main() {
	const snapshotFile = "cache_bloom.bin"

	fmt.Println("=== 分布式缓存 + 布隆过滤器持久化 ===\n")

	// 尝试从快照恢复
	var bf *bloom.BloomFilter
	var err error

	if _, err := os.Stat(snapshotFile); err == nil {
		fmt.Println("1. 发现快照文件，正在恢复...")
		bf, err = bloom.Load(snapshotFile)
		if err != nil {
			fmt.Printf("   ❌ 恢复失败: %v，创建新过滤器\n\n", err)
			bf = bloom.New(10000000, 0.001)
		} else {
			fmt.Printf("   ✅ 恢复成功，已加载 %d 个元素\n\n", bf.Count())
		}
	} else {
		fmt.Println("1. 未发现快照，创建新过滤器...\n")
		bf = bloom.New(10000000, 0.001)
	}

	// 模拟缓存写入
	fmt.Println("2. 模拟缓存写入...")
	startCount := bf.Count()
	batchSize := 100000

	start := time.Now()
	for i := 0; i < batchSize; i++ {
		cacheKey := fmt.Sprintf("cache:%d:%d", time.Now().Unix(), i)
		bf.AddString(cacheKey)
	}
	duration := time.Since(start)

	fmt.Printf("   添加元素: %d\n", batchSize)
	fmt.Printf("   总元素数: %d\n", bf.Count())
	fmt.Printf("   耗时: %v (%.0f ops/s)\n\n", duration, float64(batchSize)/duration.Seconds())

	// 保存快照
	fmt.Println("3. 保存快照...")
	start = time.Now()
	if err := bf.Save(snapshotFile); err != nil {
		fmt.Printf("   ❌ 保存失败: %v\n", err)
	} else {
		saveDuration := time.Since(start)
		stat, _ := os.Stat(snapshotFile)
		fmt.Printf("   ✅ 保存成功\n")
		fmt.Printf("   文件大小: %.2f MB\n", float64(stat.Size())/1024/1024)
		fmt.Printf("   保存耗时: %v\n", saveDuration)
	}

	// 统计信息
	fmt.Println("\n4. 统计信息...")
	fmt.Printf("   位数组大小: %d bits (%.2f MB)\n", bf.Size(), float64(bf.Size())/8/1024/1024)
	fmt.Printf("   哈希函数个数: %d\n", bf.HashNum())
	fmt.Printf("   当前误判率: %.6f%%\n", bf.FalsePositiveRate()*100)
	fmt.Printf("   本次新增: %d\n", bf.Count()-startCount)

	fmt.Println("\n💡 提示: 再次运行此程序将从快照恢复数据")
	fmt.Printf("   快照文件: %s\n", snapshotFile)
}
