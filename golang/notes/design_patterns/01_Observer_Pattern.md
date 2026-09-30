# Design Pattern: Observer (Pub/Sub)

## 1. What is the Observer Pattern?
The Observer pattern is a behavioral design pattern that lets you define a subscription mechanism to notify multiple objects (Observers) about any events that happen to the object they're observing (Subject/Publisher).

In modern backend architecture, this is commonly referred to as a **Pub/Sub** (Publisher/Subscriber) system. 

## 2. When to Use It?
- **Event-Driven Systems:** When an action in one microservice (e.g., "Order Placed") needs to trigger actions in multiple other microservices (e.g., "Assign Driver", "Send SMS", "Notify Kitchen") without the first service knowing about the others.
- **Decoupling:** When you want to decouple the components of your system so they don't have to call each other directly.

## 3. Real-World Equivalents
- **Kafka / RabbitMQ / AWS SNS:** These are massive, distributed versions of the Observer pattern.
- **YouTube Subscriptions:** You (Subscriber) click "Subscribe" on a channel (Topic). When the YouTuber (Publisher) uploads a video (Message), YouTube sends a notification to all subscribers instantly.

## 4. How it looks in Go (Concurrency over OOP)
In Java, the Observer pattern requires creating interfaces (`ISubject`, `IObserver`), registering lists of objects, and calling `observer.notify(event)`.

In Go, we don't do that. We use **Channels**.
*   **The Subject (Topic):** A string name in a map.
*   **The Observers (Subscribers):** Go Channels.
*   **The Notification:** Pushing data into the channel `ch <- data`.

## 5. Interview Questions & Decision Matrix
**Q: Why use Pub/Sub instead of direct HTTP calls?**
*Answer:* If the Order Service calls the Restaurant Service directly, and the Restaurant Service goes down, the Order Service crashes. If we use Pub/Sub, the Order Service just drops a message in the queue and moves on. The Restaurant Service can read it whenever it comes back online.

**Q: What is the risk of using an In-Memory Pub/Sub system?**
*Answer:* If the server crashes, all messages stored in RAM (in the map/channels) are lost forever. Production systems use distributed queues (Kafka) because they save messages to a hard drive (persistence).

**Q: Buffered vs Unbuffered Channels for Subscribers?**
*Answer:* Always buffered. If unbuffered, the Publisher will freeze if the Subscriber takes too long to process the message.
