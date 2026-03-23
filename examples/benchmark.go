package main

import (
	"fmt"
	"github.com/colorful/bloom-filter-go/pkg/bloom"
	"time"
)

func main() {
	// 测试不同规模的性能
	testSizes := []uint{10000, 100000, 1000000, 10000000}
	
	for _, size := range testSizes {
		fmt.Printf("\n=== 测试规模: %d 元素 ===\n", size)
		bf := bloom.New(size, 0.01)
		
		// 添加性能测试
		start := time.Now()
		for i := uint(0); i < size; i++ {
			bf.AddString(fmt.Sprintf("item:%d", i))
		}
		addDuration := time.Since(start)
		
		// 查询性能测试
		start = time.Now()
		hits := 0
		for i := uint(0); i < size; i++ {
			if bf.ContainsString(fmt.Sprintf("item:%d", i)) {
				hits++
			}
		}
		queryDuration := time.Since(start)
		
		// 误判率测试
		falsePositives := 0
		testCount := 10000
		for i := 0; i < testCount; i++ {
			if bf.ContainsString(fmt.Sprintf("nonexistent:%d", i)) {
				falsePositives++
			}
		}
		actualFPR := float64(falsePositives) / float64(testCount)
		
		fmt.Printf("位数组大小: %d bits (%.2f MB)\n", bf.Size(), float64(bf.Size())/8/1024/1024)
		fmt.Printf("哈希函数个数: %d\n", bf.HashNum())
		fmt.Printf("添加耗时: %v (%.0f ops/s)\n", addDuration, float64(size)/addDuration.Seconds())
		fmt.Printf("查询耗时: %v (%.0f ops/s)\n", queryDuration, float64(size)/queryDuration.Seconds())
		fmt.Printf("理论误判率: %.4f%%\n", bf.FalsePositiveRate()*100)
		fmt.Printf("实际误判率: %.4f%%\n", actualFPR*100)
		fmt.Printf("查询命中率: %.2f%%\n", float64(hits)/float64(size)*100)
	}
}
