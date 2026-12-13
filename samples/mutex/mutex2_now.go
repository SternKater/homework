
package main

import (
	"fmt"
	"sync"
)

type SafeStats struct {
	mu   sync.Mutex
	data map[string]int
}

func (s *SafeStats) Inc(key string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.data[key]++
}

func main() {
	stats := &SafeStats{data: make(map[string]int)}
	var wg sync.WaitGroup

	for i := 0; i < 100; i++ {
		wg.Add(1)
		go func(id int) {
			defer wg.Done()
			key := fmt.Sprintf("endpoint_%d", id%5)
			stats.Inc(key)
		}(i)
	}

	wg.Wait()
	fmt.Println("Статистика:", stats.data)
}