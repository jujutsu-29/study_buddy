package main

import (
	"fmt"
	"net/http"
	"pubsub/pubsub"
	"time"
)

var broker *pubsub.MessageBroker

func handleOrders(w http.ResponseWriter, r *http.Request) {
	key := r.URL.Query().Get("key")

	broker.Publish("orders", key)
}
func main() {
	fmt.Println("Starting pubsub service")

	broker = pubsub.NewMessageBroker()

	go func() {
		restrauntPipe := broker.Subscribe("orders")

		for msg := range restrauntPipe {
			fmt.Printf("Restraunt got message, %s\n", msg)
		}
	}()

	go func() {
		deliveryPipe := broker.Subscribe("orders")

		for msg := range deliveryPipe {
			fmt.Printf("Deliver agent got a message, processing order: %s\n", msg)
		}
	}()

	time.Sleep(1 * time.Second)

	fmt.Println("Restraunt is open")

	// broker.Publish("orders", "Order 1")
	// broker.Publish("orders", "Order 2")
	// broker.Publish("orders", "Order 3")

	http.HandleFunc("/orders", handleOrders)
	// time.Sleep(1 * time.Second)
	fmt.Println("Server is running at port 8080")
	http.ListenAndServe(":8080", nil)
}
