# Machine Coding: In-Memory Cache

## Scenario
The company requires a fast, in-memory Key-Value store to cache restaurant menus. This prevents the backend from overwhelming the primary database during high-traffic events.

## Requirements (Phase 1)
*   **Core Functionality:** Needs to support `Set(key string, value string)` and `Get(key string) (string, bool)`.
*   **Data Types:** String keys to String values.
*   **Concurrency:** Must be safe for multiple Goroutines to read and write simultaneously without crashing or data races.

## Discussion Points & Architectural Decisions

### 1. Data Structure
*   **Decision:** We will use a Go `map[string]string`. This provides O(1) time complexity for both data retrieval and insertion.
*   **Trade-offs Discussed:** Because maps store data directly in RAM, if we never delete keys, the server will eventually run out of memory (OOM) and crash. In Phase 2, we must implement an Eviction Policy (like a TTL - Time To Live) to automatically delete old data and free up memory.

### 2. Concurrency & Locking Strategy
*   **The Threat:** Go maps are NOT concurrent-safe. If 10,000 Goroutines are reading the map, and even a single Goroutine writes to the map at the exact same millisecond, the Go runtime will detect a "Concurrent Map Read and Map Write" and instantly panic, crashing the entire server. 
*   **Decision:** We MUST use a lock. However, because this is a Cache (reads happen 100x more often than writes), a standard `sync.Mutex` would be too slow, as it would force readers to wait in line. 
*   **Optimization:** We will use `sync.RWMutex` (Read-Write Mutex). 
    *   For `Get()`, we use `RLock()` (Read Lock), which allows millions of readers to read at the exact same time without blocking each other.
    *   For `Set()`, we use `Lock()` (Write Lock), which blocks everyone for a split-second to safely write the data.
