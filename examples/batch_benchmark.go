package main

import (
	"fmt"
	"github.com/zlabwork/bloom"
	"time"
)

func main() {
	size := uint(1000000)
	bf := bloom.New(size, 0.01)

	// Prepare data
	var items [][]byte
	for i := uint(0); i < size; i++ {
		items = append(items, []byte(fmt.Sprintf("item:%d", i)))
	}

	// 1. Batch Add
	start := time.Now()
	bf.AddBatch(items)
	fmt.Printf("AddBatch (%d items): %v\n", size, time.Since(start))

	// 2. Contains Loop
	start = time.Now()
	for _, item := range items {
		_ = bf.Contains(item)
	}
	fmt.Printf("Contains Loop (%d items): %v\n", size, time.Since(start))

	// 3. Contains Batch
	start = time.Now()
	_ = bf.ContainsBatch(items)
	fmt.Printf("ContainsBatch (%d items): %v\n", size, time.Since(start))
}
