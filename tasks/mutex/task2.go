package main

import (
	"fmt"
	"sync"
)

type UserStore struct {
	mu    sync.RWMutex
	users []string
}

func (s *UserStore) Add(user string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.users = append(s.users, user)
}

func (s *UserStore) Update(idx int, user string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.users[idx] = user 
}

func (s *UserStore) GetAll() []string {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.users
}

func main() {
	store := &UserStore{users: make([]string, 0, 100)}
	store.Add("Alice")
	store.Add("Bob")

	var wg sync.WaitGroup
	wg.Add(2)

	go func() {
		defer wg.Done()
		list := store.GetAll()
		for i := 1; i < 1000; i++ {
			if f := list[0]; f != "Alice" {
				fmt.Println("WTF?")
			} 
			 
		}
	}()

	go func() {
		defer wg.Done()
		for i := 0; i < 1000; i++ {
			store.Update(0, fmt.Sprintf("Alice_%d", i))
		}
	}()

	wg.Wait()
	fmt.Println("итог:", store.GetAll()[0])
}