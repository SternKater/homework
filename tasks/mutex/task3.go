package main

import (
	"fmt"
	"sync"
)

type EventBus struct {
	mu       sync.RWMutex
	handlers []func(msg string)
}

func (b *EventBus) Subscribe(fn func(msg string)) {
	b.mu.Lock()
	defer b.mu.Unlock()
	b.handlers = append(b.handlers, fn)
}

func (b *EventBus) Publish(msg string) {
	b.mu.RLock()
	defer b.mu.RUnlock()

	for _, fn := range b.handlers {

		fn(msg)
	}
}

func main() {
	bus := &EventBus{}

	bus.Subscribe(func(msg string) {
		fmt.Println("Получено:", msg)
		// Обработчик пытается подписать новый коллбэк прямо во время обработки события
		bus.Subscribe(func(m string) {
			fmt.Println("Вложенный обработчик:", m)
		})
	})

	bus.Publish("Hello!")
}