
package main

import (
	"fmt"
	"sync"
	"time"
)

func worker(id int, wg *sync.WaitGroup) {
	defer wg.Done()
	fmt.Printf("[%s] Воркер %d НАЧАЛ работу", time.Now().Format("15:04:05"), id)
	time.Sleep(1 * time.Second) 
	fmt.Printf("[%s] Воркер %d ЗАКОНЧИЛ работу", time.Now().Format("15:04:05"), id)
}

func main() {
	var wg sync.WaitGroup
	for i := 1; i <= 10; i++ {
		wg.Add(1)
		go worker(i, &wg)
	}
	wg.Wait()
}