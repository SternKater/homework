
package main

import (
	"fmt"
	"sync"
	"time"
)

func worker(id int, sem chan struct{}, wg *sync.WaitGroup) {
	defer wg.Done()

	sem <- struct{}{}        
	defer func() { <-sem }() 

	fmt.Printf("[%s] Воркер %d НАЧАЛ работу", time.Now().Format("15:04:05"), id)
	time.Sleep(1 * time.Second)
	fmt.Printf("[%s] Воркер %d ЗАКОНЧИЛ работу\n", time.Now().Format("15:04:05"), id)
}

func main() {
	const maxConcurrent = 3
	sem := make(chan struct{}, maxConcurrent) 
	var wg sync.WaitGroup

	for i := 1; i <= 10; i++ {
		wg.Add(1)
		go worker(i, sem, &wg)
	}
	wg.Wait()
}