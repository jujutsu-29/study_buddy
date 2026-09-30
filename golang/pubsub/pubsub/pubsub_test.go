package pubsub

import (
	"testing"
	"time"
)

func TestPubSub(t *testing.T) {
	broker := NewMessageBroker()

	// Subscribe to the "orders" topic
	orderChannel := broker.Subscribe("orders")

	// Publish a message to the "orders" topic
	broker.Publish("orders", "Order 1")

	// Wait for the message to be received
	select {
	case msg := <-orderChannel:
		if msg != "Order 1" {
			t.Errorf("Expected 'Order 1', but got '%s'", msg)
		}
	case <-time.After(1 * time.Second):
		t.Error("Timeout waiting for message")
	}
}
