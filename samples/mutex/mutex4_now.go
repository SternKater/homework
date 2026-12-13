
package main

import (
	"fmt"
	"sync"
	"time"
)

type BankAccount struct {
	id      int
	mu      sync.Mutex
	balance int
}

func Transfer(from, to *BankAccount, amount int) {
	if from.id == to.id {
		return
	}

	first, second := from, to
	if from.id > to.id {
		first, second = to, from
	}

	first.mu.Lock()
	defer first.mu.Unlock()

	time.Sleep(10 * time.Millisecond)

	second.mu.Lock()
	defer second.mu.Unlock()

	from.balance -= amount
	to.balance += amount
}

func main() {
	acc1 := &BankAccount{id: 1, balance: 1000}
	acc2 := &BankAccount{id: 2, balance: 1000}

	var wg sync.WaitGroup
	wg.Add(2)

	go func() {
		defer wg.Done()
		Transfer(acc1, acc2, 100)
	}()

	go func() {
		defer wg.Done()
		Transfer(acc2, acc1, 200)
	}()

	wg.Wait()
	fmt.Printf("Acc1: %d, Acc2: %d", acc1.balance, acc2.balance)
}