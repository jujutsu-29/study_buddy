# In-Memory Rate Limiter (Token Bucket)

## The Problem
Design a system to limit the number of API requests a user can make within a given time frame to prevent abuse and server overload.

## The Mental Model (Token Bucket)
Instead of running an expensive background loop to constantly refill user buckets, we use **Lazy Evaluation (Lazy Refill)**.
1. Every user has a bucket with a `capacity` and a `refillRate`.
2. When a user makes a request, we check the time elapsed since their `lastRefill`.
3. We calculate `TimeElapsed * refillRate` to figure out how many tokens they *should* have earned while they were away, and add them to the bucket (capped at capacity).
4. If they have at least 1 token, we subtract 1 and allow the request. Otherwise, we block it.

## Architectural Decisions

### 1. `ratelimiter/bucket.go` (The Core Logic)
*   **Struct Design:** We use `float64` for tokens to accurately track partial seconds (e.g., earning 0.5 tokens in 0.5 seconds) without losing precision due to integer truncation.
*   **Concurrency:** We use a `sync.Mutex` on the bucket. When `Allow()` is called, we immediately lock the bucket so two concurrent requests from the exact same user don't corrupt the math.

### 2. `ratelimiter/manager.go` (The Orchestrator)
*   **Data Structure:** We use a `map[string]*TokenBucket` to store a bucket pointer for every UserID.
*   **Map Safety:** Go maps crash if written to concurrently. We use a `sync.Mutex` on the Manager to protect the map.
*   **Performance Trick:** We lock the map *only* to read/create the bucket. As soon as we have the bucket pointer, we **Unlock** the map before calling the bucket's math logic. This prevents the entire server from bottlenecking on a single lock.
