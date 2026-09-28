# Topic 05: Goroutines & WaitGroups (Concurrency)

## 🧠 Core Concept: Goroutines vs OS Threads
In Go, concurrency is a first-class citizen. Instead of using OS threads (which are heavy, taking ~1MB of RAM per thread) or the Node.js single-threaded Event Loop, Go uses **Goroutines**.

A Goroutine is a lightweight "virtual thread" managed by the Go runtime. 
*   It starts with an initial memory footprint of just **2KB**.
*   You can run 100,000+ Goroutines simultaneously on a standard server without crashing.

### The `go` Keyword
To run any function concurrently in the background, you simply prepend it with the `go` keyword. There is no `async/await` syntax.
```go
go fetchUserData() // Runs instantly in the background!
```

---

## 💻 WaitGroups: The `Promise.all()` Equivalent
If you spawn a background Goroutine, the main program will not wait for it to finish. If the main function exits, all running Goroutines are instantly killed.

To wait for multiple concurrent tasks to complete before moving on, we use a `sync.WaitGroup`. It acts like a counter.

### How it works:
1. `wg.Add(1)`: Add 1 to the counter before starting a task.
2. `wg.Done()`: Subtract 1 from the counter when the task finishes.
3. `wg.Wait()`: Block the current thread until the counter hits 0.

### Interview Trap: Passing WaitGroups
When passing a WaitGroup to a function, you **must pass it by pointer** (`*sync.WaitGroup`). If you pass it by value, the function receives a *copy* of the counter, meaning `wg.Done()` will decrement the copy, not the original, and your `wg.Wait()` will hang forever (a deadlock).

```go
import "sync"

// MUST take a pointer to the WaitGroup
func fetchUser(wg *sync.WaitGroup, id int) {
    defer wg.Done() // Ensure this runs even if the function panics
    fmt.Println("Fetched User", id)
}

func main() {
    var wg sync.WaitGroup

    // Starting 3 concurrent DB calls
    for i := 1; i <= 3; i++ {
        wg.Add(1) 
        go fetchUser(&wg, i) 
    }

    wg.Wait() // Pauses here until 3 wg.Done() calls are made
    fmt.Println("All DB calls finished!")
}
```

---

## 📝 Interview Takeaway
If a Swiggy interviewer asks you to run 5 database queries in parallel and return the aggregated result:
1. Create a `WaitGroup`.
2. Loop 5 times, calling `wg.Add(1)` and spinning up a `go` routine.
3. Pass the WaitGroup pointer into the routine and ensure `defer wg.Done()` is called.
4. Call `wg.Wait()` to block until all 5 queries are done.
