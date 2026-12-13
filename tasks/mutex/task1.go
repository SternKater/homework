
package main

import (
	"fmt"
	"sync"
	"time"
)

type ConfigService struct {
	mu     sync.RWMutex
	config string
}

func (s *ConfigService) Get() string {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.config
}

func (s *ConfigService) Refresh() {
	s.mu.Lock()
	defer s.mu.Unlock() 

	time.Sleep(500 * time.Millisecond)
	s.config = fmt.Sprintf("cfg_%d\n", time.Now().UnixMilli())
}

func main() {
	srv := &ConfigService{config: "initial"}
	var wg sync.WaitGroup

	wg.Add(1)
	go func() {
		defer wg.Done()
		srv.Refresh()
	}()

	time.Sleep(10 * time.Millisecond) 

	start := time.Now()
	cfg := srv.Get()
	fmt.Printf("Получен конфиг '%s' за %v\n", cfg, time.Since(start))

	wg.Wait()
}