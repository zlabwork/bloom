package main

import (
	"fmt"
	"os"
	"github.com/colorful/bloom-filter-go/pkg/bloom"
)

func main() {
	fmt.Println("=== 布隆过滤器持久化示例 ===\n")

	// 1. 创建过滤器并添加数据
	fmt.Println("1. 创建过滤器并添加100万个元素...")
	bf := bloom.New(1000000, 0.01)

	for i := 0; i < 1000000; i++ {
		bf.AddString(fmt.Sprintf("user:%d", i))
	}

	fmt.Printf("   元素数量: %d\n", bf.Count())
	fmt.Printf("   内存占用: %.2f MB\n", float64(bf.Size())/8/1024/1024)
	fmt.Printf("   误判率: %.4f%%\n\n", bf.FalsePositiveRate()*100)

	// 2. 保存为二进制格式
	binaryFile := "bloom_filter.bin"
	fmt.Printf("2. 保存为二进制文件: %s\n", binaryFile)
	if err := bf.Save(binaryFile); err != nil {
		fmt.Printf("   ❌ 保存失败: %v\n", err)
		return
	}

	stat, _ := os.Stat(binaryFile)
	fmt.Printf("   ✅ 保存成功，文件大小: %.2f MB\n\n", float64(stat.Size())/1024/1024)

	// 3. 保存为 JSON 格式（可选，便于调试）
	jsonFile := "bloom_filter.json"
	fmt.Printf("3. 保存为 JSON 文件: %s\n", jsonFile)
	if err := bf.SaveJSON(jsonFile); err != nil {
		fmt.Printf("   ❌ 保存失败: %v\n", err)
	} else {
		stat, _ := os.Stat(jsonFile)
		fmt.Printf("   ✅ 保存成功，文件大小: %.2f MB\n", float64(stat.Size())/1024/1024)
		fmt.Printf("   ⚠️  注意: JSON 格式文件较大，仅用于调试\n\n")
	}

	// 4. 从二进制文件恢复
	fmt.Printf("4. 从二进制文件恢复过滤器...\n")
	loadedBF, err := bloom.Load(binaryFile)
	if err != nil {
		fmt.Printf("   ❌ 加载失败: %v\n", err)
		return
	}

	fmt.Printf("   ✅ 加载成功\n")
	fmt.Printf("   元素数量: %d\n", loadedBF.Count())
	fmt.Printf("   位数组大小: %d\n", loadedBF.Size())
	fmt.Printf("   哈希函数个数: %d\n\n", loadedBF.HashNum())

	// 5. 验证数据一致性
	fmt.Println("5. 验证数据一致性...")
	testCount := 10000
	matches := 0

	for i := 0; i < testCount; i++ {
		key := fmt.Sprintf("user:%d", i)
		if loadedBF.ContainsString(key) {
			matches++
		}
	}

	fmt.Printf("   测试查询: %d 次\n", testCount)
	fmt.Printf("   命中次数: %d\n", matches)
	fmt.Printf("   命中率: %.2f%%\n", float64(matches)/float64(testCount)*100)

	if matches == testCount {
		fmt.Println("   ✅ 数据完全一致！")
	} else {
		fmt.Println("   ⚠️  存在误差")
	}

	// 6. 测试不存在的元素
	fmt.Println("\n6. 测试不存在的元素...")
	falsePositives := 0
	for i := 0; i < testCount; i++ {
		key := fmt.Sprintf("nonexistent:%d", i)
		if loadedBF.ContainsString(key) {
			falsePositives++
		}
	}

	actualFPR := float64(falsePositives) / float64(testCount)
	fmt.Printf("   误判次数: %d / %d\n", falsePositives, testCount)
	fmt.Printf("   实际误判率: %.4f%%\n", actualFPR*100)
	fmt.Printf("   理论误判率: %.4f%%\n", loadedBF.FalsePositiveRate()*100)

	// 清理临时文件
	fmt.Println("\n7. 清理临时文件...")
	os.Remove(binaryFile)
	os.Remove(jsonFile)
	fmt.Println("   ✅ 清理完成")
}
