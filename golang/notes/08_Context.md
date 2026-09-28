# Topic 08: Context (API Timeouts & Cancellations)

## 🧠 Core Concept: Preventing Cascading Failures
In a microservice architecture like Swiggy's, your Go server will constantly make HTTP calls to other services (Payment Gateways, Google Maps, User DBs). 

If a downstream service goes down and hangs, the Goroutine making the call will freeze. If 10,000 users make the same request, 10,000 Goroutines will freeze. This exhausts memory and crashes your server. This is known as a **Cascading Failure**.

Go solves this universally using the `context.Context` package.

### How Context Works
A `Context` is a variable that carries deadlines, cancellation signals, and request-scoped values across API boundaries and between Goroutines. 

It is a Go standard practice that **every function that performs I/O (Database, HTTP, File Read)** should accept a `context.Context` as its very first parameter.

```go
import (
    "context"
    "time"
)

func main() {
    // 1. Create a Context with a strict 2-second timeout
    ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
    
    // 2. ALWAYS defer the cancel function to free up resources immediately 
    // after the operation finishes (even if it succeeds before the timeout).
    defer cancel() 
    
    // 3. Pass the context down the chain
    err := fetchETAFromGoogle(ctx, "Bangalore")
    if err != nil {
        // If it takes >2 seconds, this will print "Context Deadline Exceeded"
        fmt.Println("API Failed:", err) 
    }
}

func fetchETAFromGoogle(ctx context.Context, city string) error {
    // The HTTP client natively understands the Context.
    // If 2 seconds pass, the HTTP client forcefully aborts the network request.
    req, _ := http.NewRequestWithContext(ctx, "GET", "https://api.google.com/...", nil)
    
    client := &http.Client{}
    _, err := client.Do(req)
    
    return err
}
```

## 📝 MNC Interview Scenario
**Question:** If a user cancels their food order from the mobile app while your backend is still calculating the surge pricing, how do you stop the backend calculation to save CPU?

**Answer:** When the HTTP request starts, the Go web framework (like Gin or Fiber) automatically attaches a `Context` to the request. If the user closes the app or cancels the HTTP request, the framework fires the `cancel()` signal on that Context. Because we pass that `Context` down into our surge pricing Goroutines, they instantly detect the cancellation signal and abort the calculation, saving CPU cycles.
