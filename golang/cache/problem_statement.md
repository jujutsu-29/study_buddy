# Goal: Thread-Safe In-Memory Cache with TTL

**Background Context:**
You are tasked with building a high-performance in-memory caching system (similar to Redis, but inside the Go process). 

The cache needs to store Key-Value pairs, but it must also support Time-To-Live (TTL) expiration, meaning the data should automatically delete itself after a certain amount of time.

## Core Requirements

1. **Set Value:** `SetValue(key string, value string, ttl time.Duration)`
    - Store the value.
    - Calculate and store the exact time this value should expire (`time.Now().Add(ttl)`).
2. **Get Value:** `GetValue(key string) (string, error)`
    - If the key does not exist, return an error.
    - If the key exists, but the current time is *after* the expiration time, return an error (Lazy Eviction).
    - Otherwise, return the value.
3. **Concurrency:** The cache must handle thousands of concurrent reads and writes. Use `sync.RWMutex`.
4. **Garbage Collection (Active Eviction):** Lazy eviction (checking expiration only when `GetValue` is called) is not enough. If a key is never requested again, it will sit in memory forever, causing a memory leak.
    - Create a background Goroutine that runs an infinite loop.
    - Every 10 seconds, it should lock the map, scan all keys, and delete the ones that have expired.

## Architecture

```go
package cache

import (
	"sync"
	"time"
)

type CacheItem struct {
	value     string
	expiresAt time.Time
}

type Cache struct {
	cache map[string]CacheItem
	mu    sync.RWMutex
}

func NewCache() *Cache {
	return &Cache{
		cache: make(map[string]CacheItem),
	}
}
```
