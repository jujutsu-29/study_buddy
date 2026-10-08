# Goal: API Rate Limiter (Token Bucket Algorithm)

**Background Context:**
You are designing the API Gateway for a highly scalable backend. You need to implement a Rate Limiter to prevent abuse (e.g., DDoS attacks, aggressive scraping). 

The industry standard algorithm for this is the **Token Bucket Algorithm**.

## How the Token Bucket Algorithm Works

Imagine every user gets a bucket.
1. **Capacity:** The bucket can hold a maximum number of tokens (e.g., 5 tokens).
2. **Refill Rate:** Tokens are continuously added to the bucket at a constant rate (e.g., 1 token per second). If the bucket is full, extra tokens are discarded.
3. **Usage:** Every time a user makes an API request, they must spend 1 token from their bucket.
4. **Rejection:** If the bucket is empty, the API request is rejected (HTTP 429 Too Many Requests).

## Core Requirements

Build a thread-safe Rate Limiter in Go using the Token Bucket approach.

1. **AllowRequest(userID string) bool**: This function should check if the given user is allowed to make an API call. 
    - It must return `true` if they have a token available.
    - It must return `false` if they have exceeded their limit.
2. **Concurrency:** Multiple background threads will call `AllowRequest` at the exact same time. It must be thread-safe using Mutexes to avoid race conditions.
3. **Lazy Refill (Optimization):** Do NOT run a background `for` loop to refill tokens every second! That would consume too much CPU for millions of users. Instead, refill the tokens *lazily* using timestamps. When a user requests access, calculate how much time has passed since their last request and add the appropriate number of tokens *at that exact moment*.

## Architecture

```go
package ratelimiter

import (
	"sync"
	"time"
)

type TokenBucket struct {
	tokens         int
	lastRefillTime time.Time
	// ... add Mutex
}

type RateLimiter struct {
	buckets map[string]*TokenBucket
	mu      sync.RWMutex
	// capacity and refillRate variables
}
```
