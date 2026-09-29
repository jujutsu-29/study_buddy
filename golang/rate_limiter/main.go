package main

import (
	"fmt"
	"time"
	// We import our custom package folder!
	"rate_limiter/ratelimiter" 
)

func main() {
	fmt.Println("🚀 Starting Rate Limiter Simulation...")

	// 1. Initialize the Manager
	// We want a capacity of 5 requests max, refilling at 1 request per second.
	myManager := ratelimiter.NewManager(5.0, 1.0)

	// Simulate a single user ("user_rajtilak") hitting our API 7 times very fast
	userID := "user_rajtilak"

	for i := 1; i <= 7; i++ {
		// 2. THIS IS WHERE WE CALL THE MANAGER!
		// Because the function signature has a receiver: `func (m *Manager) Allow(userID string)`
		// We call it using DOT NOTATION on our manager variable!
		// Under the hood, Go silently passes `myManager` into the `m *Manager` slot.
		isAllowed := myManager.Allow(userID)

		if isAllowed {
			fmt.Printf("Request %d: ✅ ALLOWED (Processed Order)\n", i)
		} else {
			fmt.Printf("Request %d: ❌ BLOCKED (HTTP 429: Too Many Requests)\n", i)
		}

		// Wait a tiny bit (100 milliseconds) between rapid clicks
		time.Sleep(100 * time.Millisecond)
	}

	fmt.Println("\n⏳ User got blocked. Waiting 3 seconds for the bucket to refill...")
	time.Sleep(3 * time.Second)

	// After 3 seconds, they should have earned 3 new tokens! Let's test it:
	fmt.Println("\nUser tries again after 3 seconds:")
	for i := 8; i <= 10; i++ {
		isAllowed := myManager.Allow(userID)
		if isAllowed {
			fmt.Printf("Request %d: ✅ ALLOWED (Processed Order)\n", i)
		} else {
			fmt.Printf("Request %d: ❌ BLOCKED (HTTP 429: Too Many Requests)\n", i)
		}
	}
}
