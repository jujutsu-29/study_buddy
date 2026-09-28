# Topic 06: Channels (Buffered vs Unbuffered)

## 🧠 Core Concept: Communicating Sequential Processes
When multiple Goroutines are running, they need a way to share data. The traditional OOP approach is to create a shared variable in memory, which causes Data Races and requires Mutexes (Locks). 

Go's philosophy is: **"Do not communicate by sharing memory; instead, share memory by communicating."**

A **Channel** is a typed pipe that allows Goroutines to send and receive data safely without explicit locks.

### 1. Unbuffered Channels (Synchronous Hand-off)
```go
ch := make(chan int) // Capacity is 0
```
*   **Behavior:** The sender and receiver must be ready at the exact same time.
*   **Blocking:** If a Goroutine sends data (`ch <- 1`), it completely freezes until another Goroutine reads the data (`<-ch`). 
*   **Use Case:** When you need a strict guarantee that a task has been picked up by a worker before the sender moves on.

### 2. Buffered Channels (Asynchronous Queue)
```go
ch := make(chan int, 5) // Capacity is 5
```
*   **Behavior:** The channel has an internal queue. 
*   **Blocking:** A sending Goroutine will only freeze if the queue is completely full. A receiving Goroutine will only freeze if the queue is completely empty.
*   **Use Case:** Event processing, rate limiting, and decoupling the speed of the producer from the consumer.

---

## 📝 MNC Interview Scenario (The Rate Limiter)

**Scenario:** You have a web server receiving 10,000 orders/sec, but your downstream database can only handle 100 writes/sec. How do you protect the database?

**Answer:** You use a **Buffered Channel**. 
1. The web server Goroutines drop the incoming orders into a `make(chan Order, 1000)` buffered channel. 
2. Because it's buffered, the web server can instantly respond "Order Accepted" to the user without waiting for the DB.
3. A separate pool of background Goroutines reads from this channel at a controlled rate and writes to the DB safely. If the buffer fills up, the web server knows to start returning "HTTP 429 Too Many Requests" to users to prevent crashing the system.
