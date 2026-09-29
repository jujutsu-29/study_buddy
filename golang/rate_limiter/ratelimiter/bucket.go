package ratelimiter

import (
	"sync"
	"time"
)

// TokenBucket represents our rate limiter for a single user.
// Notice that the struct name is capitalized. In Go, Capitalized names are PUBLIC (exported).
// Lowercase names are PRIVATE (internal to the package).
type TokenBucket struct {
	capacity   float64     // Max tokens the bucket can hold
	tokens     float64     // Current available tokens
	refillRate float64     // Tokens to add per second
	lastRefill time.Time   // The exact time we last added tokens

	mu         sync.Mutex  // 🔒 Our Lock! Prevents Data Races.
}

// NewTokenBucket is a "Constructor" function.
// Go doesn't have traditional constructors, so we conventionally name them "New[StructName]".
func NewTokenBucket(capacity float64, refillRate float64) *TokenBucket {
	return &TokenBucket{
		capacity:   capacity,
		tokens:     capacity, // Start with a full bucket
		refillRate: refillRate,
		lastRefill: time.Now(),
	}
}

// Allow is the core method. It returns true if the request is allowed.
// Notice we use a Pointer Receiver (b *TokenBucket) because we MUST mutate the token count.
func (b *TokenBucket) Allow() bool {
	// 1. Lock the bucket so no other Goroutine can touch it while we do math
	b.mu.Lock()
	// 2. Defer Unlock guarantees the lock is released when this function exits
	defer b.mu.Unlock()

	// 3. Lazy Refill Logic
	now := time.Now()
	// time.Since returns a time.Duration. We convert it to seconds (a float64)
	elapsedSeconds := now.Sub(b.lastRefill).Seconds()
	
	// Calculate new tokens earned: Time * Rate
	tokensToAdd := elapsedSeconds * b.refillRate

	// Add them, but cap it at the max capacity
	b.tokens += tokensToAdd
	if b.tokens > b.capacity {
		b.tokens = b.capacity
	}

	// Update the timestamp for the next lazy calculation
	b.lastRefill = now

	// 4. Check if we have enough tokens to allow the request
	if b.tokens >= 1.0 {
		b.tokens -= 1.0 // Spend 1 token
		return true     // Request Allowed!
	}

	// Bucket is empty (less than 1 token)
	return false // Request Rejected!
}
