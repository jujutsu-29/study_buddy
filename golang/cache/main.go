package main

import (
	"company_cache/cache"
	"fmt"
	"time"
)

func main() {
	fmt.Println("🚀 Starting In-Memory Cache Simulation...")

	// Initialize our Cache
	myCache := cache.NewCache()
	myCache.StartGarbageCollector()

	// 1. Set a value with a 3-second TTL
	fmt.Println("\n📝 Setting 'restaurant_1' -> 'Pizza Menu' (Valid for 3 seconds)")
	myCache.SetValue("restaurant_1", "Pizza Menu", 3*time.Second)

	// 2. Read it immediately
	val, exists := myCache.GetValue("restaurant_1")
	if exists {
		fmt.Printf("✅ READ SUCCESS: Got '%s'\n", val)
	} else {
		fmt.Println("❌ READ FAILED: Key not found or expired")
	}

	// 3. Wait for 4 seconds (so the TTL expires)
	fmt.Println("\n⏳ Waiting 4 seconds for TTL to expire...")
	time.Sleep(4 * time.Second)

	// 4. Try reading it again!
	fmt.Println("\n🔄 Attempting to read 'restaurant_1' again...")
	val, exists = myCache.GetValue("restaurant_1")
	if exists {
		fmt.Printf("✅ READ SUCCESS: Got '%s'\n", val)
	} else {
		fmt.Println("❌ READ FAILED: Key not found or expired (Lazy Eviction worked!)")
	}
}
