package main

import (
	"bufio"
	"fmt"
	"github.com/colorful/bloom-filter-go/pkg/bloom"
	"os"
	"strings"
)

// URL去重示例：爬虫场景
func main() {
	bf := bloom.New(10000000, 0.001) // 1000万URL，0.1%误判率
	
	fmt.Println("=== URL 去重工具 ===")
	fmt.Println("输入 URL (每行一个，输入 'quit' 退出):")
	
	scanner := bufio.NewScanner(os.Stdin)
	processedCount := 0
	duplicateCount := 0
	
	for scanner.Scan() {
		url := strings.TrimSpace(scanner.Text())
		
		if url == "quit" {
			break
		}
		
		if url == "" {
			continue
		}
		
		// 检查是否已访问
		if bf.ContainsString(url) {
			fmt.Printf("❌ 重复: %s\n", url)
			duplicateCount++
		} else {
			fmt.Printf("✅ 新URL: %s\n", url)
			bf.AddString(url)
			processedCount++
		}
	}
	
	fmt.Println("\n=== 统计 ===")
	fmt.Printf("处理URL数: %d\n", processedCount)
	fmt.Printf("重复URL数: %d\n", duplicateCount)
	fmt.Printf("当前误判率: %.6f%%\n", bf.FalsePositiveRate()*100)
	fmt.Printf("内存占用: %.2f MB\n", float64(bf.Size())/8/1024/1024)
}
