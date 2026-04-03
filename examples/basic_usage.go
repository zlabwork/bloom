package main

import (
	"fmt"
	"github.com/zlabwork/bloom"
)

func main() {
	// 创建布隆过滤器: 预期100万元素，1%误判率
	bf := bloom.New(1000000, 0.01)

	fmt.Printf("位数组大小: %d\n", bf.Size())
	fmt.Printf("哈希函数个数: %d\n", bf.HashNum())

	// 添加元素
	testData := []string{
		"user:1001",
		"user:1002",
		"user:1003",
		"order:20240101",
		"order:20240102",
	}

	fmt.Println("\n=== 添加元素 ===")
	for _, data := range testData {
		bf.AddString(data)
		fmt.Printf("添加: %s\n", data)
	}

	// 查询存在的元素
	fmt.Println("\n=== 查询已存在元素 ===")
	for _, data := range testData {
		exists := bf.ContainsString(data)
		fmt.Printf("%s: %v\n", data, exists)
	}

	// 查询不存在的元素
	fmt.Println("\n=== 查询不存在元素 ===")
	nonExistent := []string{
		"user:9999",
		"order:20241231",
		"product:abc123",
	}

	for _, data := range nonExistent {
		exists := bf.ContainsString(data)
		fmt.Printf("%s: %v\n", data, exists)
	}

	// 批量查询已存在元素
	fmt.Println("\n=== 批量查询已存在元素 ===")
	batchResults := bf.ContainsStringBatch(testData)
	for i, exist := range batchResults {
		fmt.Printf("%d: %v\n", i, exist)
	}

	// 批量查询不存在的元素
	fmt.Println("\n=== 批量查询不存在的元素 ===")
	batchResults = bf.ContainsStringBatch(nonExistent)
	for i, exist := range batchResults {
		fmt.Printf("%d: %v\n", i, exist)
	}

	// 统计信息
	fmt.Println("\n=== 统计信息 ===")
	fmt.Printf("已添加元素数: %d\n", bf.Count())
	fmt.Printf("当前误判率: %.6f%%\n", bf.FalsePositiveRate()*100)
}
