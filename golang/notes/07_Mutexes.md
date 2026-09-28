# Topic 07: Mutexes & Data Races

## 🧠 Core Concept: Shared State
While Channels are great for passing data *between* Goroutines, sometimes multiple Goroutines need to access a single, shared piece of data (like a global counter or a cache). 

If two Goroutines try to write to the exact same memory address at the exact same millisecond, you get a **Data Race**. The data gets corrupted.

### The Mutex (Mutual Exclusion)
A Mutex is a lock. It guarantees that only **one** Goroutine can execute a critical section of code at a time. If Goroutine A holds the lock, Goroutines B and C will freeze and wait until A unlocks it.

```go
import "sync"

type SafeCounter struct {
    count int
    mu    sync.Mutex 
}

func (c *SafeCounter) Increment() {
    c.mu.Lock()         // 🔒 LOCK! 
    
    // This is the "critical section"
    c.count++           
    
    c.mu.Unlock()       // 🔓 UNLOCK!
}
```

## 💻 The `defer` Keyword (Best Practice)
If the code inside your critical section crashes (panics) or returns early, the `Unlock()` might never be called. This results in a Deadlock—every other Goroutine waiting for the lock will be frozen forever.

**Solution:** Use `defer`.
```go
func (c *SafeCounter) Increment() {
    c.mu.Lock()
    defer c.mu.Unlock() // Go guarantees this runs right before the function exits!
    
    c.count++
}
```

## 📝 Interview Takeaway: Channels vs Mutexes
If a Swiggy interviewer asks when to use which:
*   Use **Channels** to *transfer ownership* of data (e.g., passing an Order from a web server to a background DB writer).
*   Use **Mutexes** to manage *shared state* (e.g., a shared in-memory cache that many Goroutines need to read/write).
