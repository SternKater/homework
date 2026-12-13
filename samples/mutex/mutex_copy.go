
package main

import (
	"fmt"
	"sync"
	"runtime"
)

type Counter struct {
	mu    sync.Mutex 
	value *int
}

func (c Counter) Increment() {
	c.mu.Lock()
// !
	defer c.mu.Unlock() 
// !
//	c.value++	
//	*c.value++
//	tmp := *c.value
//	runtime.Gosched() 
//	*c.value = tmp + 1
}

func main() {
// !	
	i := 0
	c := Counter{value: &i}
	var wg sync.WaitGroup

	for i := 0; i < 1000; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			c.Increment()
		}()
	}
	wg.Wait()
	
//!	
	fmt.Printf("Ожидалось: 1000, Получилось: %d\n", c.value) 
}