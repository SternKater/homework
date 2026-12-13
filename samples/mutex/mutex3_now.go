
package main

import (
	"errors"
	"fmt"
	"sync"
)

type Account struct {
	mu      sync.Mutex
	balance int
}

func (a *Account) Withdraw(amount int) error {
	a.mu.Lock()
	defer a.mu.Unlock() 
	if a.balance < amount {
		return errors.New("недостаточно средств")
	}

	a.balance -= amount
	return nil
}

func main() {
	acc := &Account{balance: 100}
	var wg sync.WaitGroup

	for i := 0; i < 3; i++ {
		wg.Add(1)
		go func(id int) {
			defer wg.Done()
			err := acc.Withdraw(80)
			fmt.Printf("Горутина %d: err=%v\n", id, err)
		}(i)
	}

	wg.Wait()
	fmt.Println("Финальный баланс:", acc.balance)
}