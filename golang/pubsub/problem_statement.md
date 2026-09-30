# Goal: Company In-Memory Message Queue (Pub/Sub)

**Background Context:**
Welcome to the Machine Coding Round! I am your Engineering Manager today. 

At our company, when a user places an order, dozens of different microservices need to know about it instantly:
- The Delivery Allocation Service needs to find a driver.
- The Restaurant Service needs to notify the kitchen.
- The Notification Service needs to send an SMS to the user.

We cannot have the Order Service call all of these APIs directly (it would be too slow and tightly coupled). Instead, we use a **Message Queue (Pub/Sub system)**.

*(Note on Design Patterns: The Pub/Sub system is actually a highly concurrent implementation of the **Observer Design Pattern**. Go favors Concurrency Patterns over traditional Java OOP patterns).*

**Your Task:**
Build a thread-safe, in-memory Pub/Sub Message Queue in Go.

## Resolved Architecture (From our discussion)

### 1. Data Structures (The Map)
You correctly identified that we need a Map. The key is the Topic (`string`), and the value is a Slice of Subscribers. But in Go, a "Subscriber" is just a Channel!
**Type:** `map[string][]chan string`

### 2. Message Delivery (Buffered Channels)
You asked how to decide between unbuffered vs buffered. 
- **Unbuffered:** If the subscriber is slow to read, the publisher freezes (blocks). 
- **Buffered:** The publisher drops the message into the channel and instantly moves on. 
**Decision:** We will use Buffered Channels (`make(chan string, 100)`) so the publisher never gets blocked by slow microservices.

### 3. Locking Strategy (The Mutex Trap)
You guessed that `Publish` gets the Write Lock, and `Subscribe` gets the Read Lock. It is actually the exact opposite!
- **Subscribe():** When a new service subscribes, we must `append()` their new channel to the slice. Appending changes the map in memory, which is a **WRITE** operation! So `Subscribe()` needs a full `mu.Lock()`.
- **Publish():** When publishing, we just loop over the existing slice of channels and drop messages into them. We are only *reading* the map to find the channels. So `Publish()` only needs a `mu.RLock()`!

## Final Proposed Data Models

```go
package pubsub

import "sync"

// The MessageBroker is the core engine
type MessageBroker struct {
	// Map of topic names to a slice of subscriber channels
	topics map[string][]chan string 
	mu     sync.RWMutex
}

// Constructor
func NewMessageBroker() *MessageBroker {
	return &MessageBroker{
		topics: make(map[string][]chan string),
	}
}
```

## Visual Architecture (UML)

```mermaid
graph TD
    %% Core System
    MB[Message Broker / Map]
    
    %% Topics
    T1{Topic: 'orders'}
    T2{Topic: 'users'}
    
    %% Subscribers (Channels)
    C1((Chan 1: Delivery))
    C2((Chan 2: Restaurant))
    C3((Chan 3: SMS))
    
    C4((Chan 4: Analytics))
    
    %% Publishers
    P1[Order Service]
    P2[User Service]
    
    %% Relationships
    P1 -- "Publish('orders', msg) <br> (RLock)" --> MB
    P2 -- "Publish('users', msg) <br> (RLock)" --> MB
    
    MB --> T1
    MB --> T2
    
    T1 -- "Loop & Send" --> C1
    T1 -- "Loop & Send" --> C2
    T1 -- "Loop & Send" --> C3
    
    T2 -- "Loop & Send" --> C4
    
    %% New Subscribers
    Sub1[Delivery Service]
    Sub1 -- "Subscribe('orders') <br> (Lock & Append Channel)" -.-> MB
```

## Methods to Implement (Your Task during execution)

1. `func (b *MessageBroker) Subscribe(topic string) <-chan string`
   - Should lock the map, create a new buffered channel, append it to the topic's slice, and return the channel so the client can listen to it.

2. `func (b *MessageBroker) Publish(topic string, msg string)`
   - Should read-lock the map, find the slice of channels for the topic, and loop through them, sending the `msg` into each channel.
