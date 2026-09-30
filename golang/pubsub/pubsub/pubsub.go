package pubsub

import "sync"

type MessageBroker struct {
	message map[string][]chan string
	mu      sync.RWMutex
}

type Service struct {
	service string
}

func NewMessageBroker() *MessageBroker {
	return &MessageBroker{
		message: make(map[string][]chan string),
	}
}
func (b *MessageBroker) Subscribe(topic string) chan string {
	b.mu.Lock()
	defer b.mu.Unlock()

	newChan := make(chan string, 100)
	// quit := make(chan bool)

	b.message[topic] = append(b.message[topic], newChan)

	return newChan //why to return newChan here
}

func (b *MessageBroker) Publish(topic string, message string) {
	b.mu.RLock()
	defer b.mu.RUnlock()

	for _, ch := range b.message[topic] {
		ch <- message
	}
}
