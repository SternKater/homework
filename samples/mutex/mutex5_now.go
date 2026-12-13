package main

import (
	"fmt"
	"sync"
)

type LazyCache struct {
	mu   sync.RWMutex
	data map[string]string
}

func (c *LazyCache) GetOrCompute(key string) string {
	c.mu.RLock()
	val, ok := c.data[key]
	c.mu.RUnlock() 
	if ok {
		return val
	}

	c.mu.Lock()
	defer c.mu.Unlock()

	if val, ok = c.data[key]; ok {
		return val
	}

	val = "computed_" + key
	c.data[key] = val
	return val
}

func main() {
	cache := &LazyCache{data: make(map[string]string)}
	var wg sync.WaitGroup

	for i := 0; i < 5; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			fmt.Println(cache.GetOrCompute("user_42"))
		}()
	}
	wg.Wait()
}