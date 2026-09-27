# Swiggy Interview Preparation (Go + AI)

Since the OA is done, our goal is **Interview Readiness** and **Real-World Engineering**. Swiggy heavily relies on high-throughput microservices (Go) and ML models for ETA, search, and recommendations. 

## Interview Rounds to Prepare For
1. **Machine Coding / LLD (Go):** Writing clean, concurrent, and bug-free Go code. (e.g., Design a Rate Limiter, In-Memory Cache, or Task Scheduler).
2. **System Design (HLD):** Designing scalable systems (e.g., Food Delivery Tracking, Surge Pricing) and integrating AI safely without breaking low-latency SLAs.
3. **AI / GenAI Deep Dive:** Embeddings, RAG, managing LLM context, handling AI timeouts.

---

## Step-by-Step Learning Roadmap

### Phase 1: Go Language Foundations (We are here)
- Variables, Types, and Structs
- Arrays vs Slices (Memory Model)
- Maps and Iteration
- Pointers (Demystified)

### Phase 2: Object-Oriented Patterns in Go
- Interfaces (Implicit implementation)
- Struct Embedding (Go's version of inheritance)
- Methods and Receivers (Value vs Pointer)

### Phase 3: Swiggy's Bread & Butter — Concurrency
- Goroutines (vs Node.js Event Loop)
- Channels (Buffered vs Unbuffered)
- Mutexes and WaitGroups
- Context (Crucial for API timeouts)

### Phase 4: Machine Coding Prep
- Writing modular Go code
- Error Handling and Custom Errors
- Unit Testing in Go

### Phase 5: AI & System Design Integration
- Wrapping LLM calls in Go APIs
- Vector DB integrations
- Fallbacks, caching, and rate-limiting AI requests
