package cache

import (
	"errors"
	"sync"
	"time"
)

// Cache is a simple in-memory cache
type Cache struct {
	cache map[string]CacheItem
	mu    sync.RWMutex //does it cover normal mutex too? like
}

type CacheItem struct {
	value     string
	expiresAt time.Time
}

func NewCache() *Cache {
	return &Cache{
		cache: make(map[string]CacheItem),
	}
}

func (c *Cache) SetValue(key string, value string, ttl time.Duration) {
	c.mu.Lock()

	newTime := time.Now().Add(ttl)
	c.cache[key] = CacheItem{value: value, expiresAt: newTime} //what we did here, did we initialize the value of cacheItem struct, and then assign it to the map with key as key and value as cacheItem struct, is that correct?

	defer c.mu.Unlock() //why not defer if i am wrong, or why defer if i am write tell me
}

func (c *Cache) GetValue(key string) (string, error) {
	c.mu.RLock() //so do you mean, if there is RLock, other worker cannot write here, and if they cannot write here, system won't crash and that is reason, we are locking here

	defer c.mu.RUnlock() //is there an issue if i write it after return statement? will it ever reach to compiler as function has returned

	val, exists := c.cache[key]

	if !exists {
		return "", errors.New("key not found")
	}

	expired := time.Now().After(val.expiresAt)

	if expired {
		return "", errors.New("key expired")
	}

	return val.value, nil
}

func (c *Cache) StartGarbageCollector() {
	go c.RemoveOldData()
}

func (c *Cache) RemoveOldData() {
	for {
		c.mu.Lock()

		for key, value := range c.cache {
			if time.Now().After(value.expiresAt) {
				delete(c.cache, key)
			}
		}

		c.mu.Unlock()
		time.Sleep(10 * time.Second) // Sleep for 10 seconds before checking again
	}
}
