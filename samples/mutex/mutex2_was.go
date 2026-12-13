package main

import (
	"fmt"
	"sync"
)

func main() {
	stats := make(map[string]int)
	var wg sync.WaitGroup

	for i := 0; i < 100; i++ {
		wg.Add(1)
		go func(id int) {
			defer wg.Done()
			key := fmt.Sprintf("endpoint_%d", id%5)
			stats[key]++ 
		}(i)
	}

	wg.Wait()
	fmt.Println("Статистика:", stats)
}