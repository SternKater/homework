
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
	if ok {
		c.mu.RUnlock()
		return val
	}

// !	
	c.mu.Lock()
	defer c.mu.Unlock()
	defer c.mu.RLock() 

	val = "computed_" + key
	c.data[key] = val
	return val
}

func main() {
	cache := &LazyCache{data: make(map[string]string)}
	fmt.Println(cache.GetOrCompute("user_42"))
}