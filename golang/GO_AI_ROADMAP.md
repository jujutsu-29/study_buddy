# Go + AI Interview & OA Preparation Roadmap

This roadmap is designed specifically for your Swiggy OA and future technical interviews, prioritizing practical implementation, concurrency, and AI integration over academic compiler details.

## 1. GO FUNDAMENTALS — P0
- Go syntax, variables, constants, primitive types, type inference, type conversions
- Arrays, slices, maps, strings, structs, pointers
- Functions, multiple return values, variadic functions, closures
- `defer`, `panic`, `recover`
- Packages, imports, visibility (exported vs unexported identifiers), `init`
- Zero values, `nil`
- *Focus*: Syntax differences between Go and Python/Node.js, common gotchas.

## 2. GO INTERFACES & TYPES — P0
- Interfaces, implicit interface implementation, empty interface (`any`)
- Type assertions, type switches
- Embedding, struct composition
- Methods, pointer receivers, value receivers, method sets
- *Focus*: Tricky OA-style questions involving type assertions and receiver types.

## 3. GO CONCURRENCY — P0 (Extremely Important)
- Goroutines, channels (buffered/unbuffered)
- Send / receive, channel direction, closing channels, `range` over channels, `select`
- `sync.WaitGroup`, `sync.Mutex`, `sync.RWMutex`, atomic operations
- Race conditions, deadlocks, goroutine leaks
- Worker pools, fan-in, fan-out, producer-consumer patterns
- *Focus*: Code-output prediction, debugging deadlocks, identifying race conditions.

## 4. GO ERROR HANDLING — P0
- `error`, `errors.New`, `fmt.Errorf`, `%w`
- `errors.Is`, `errors.As`, wrapping errors, sentinel errors, custom errors
- Panic vs error
- *Focus*: Practical error-handling in Go APIs.

## 5. GO DATA STRUCTURES & ALGORITHMS — P0
- Assess Go implementation ability (leveraging your 700+ LC background).
- Arrays, strings, hash maps, stacks, queues, linked lists, trees, heaps, graphs
- BFS, DFS, binary search, recursion, backtracking, greedy, dynamic programming
- *Focus*: Go implementation speed, standard library usage.

## 6. GO STANDARD LIBRARY — P0/P1
- `fmt`, `strings`, `strconv`, `sort`, `slices`, `maps`, `container/heap`, `container/list`
- `math`, `time`, `os`, `io`, `bufio`, `encoding/json`, `regexp`, `sync`, `context`
- *Focus*: Essential packages for fast OA coding.

## 7. GO HTTP / BACKEND — P1
- HTTP fundamentals, `net/http`, HTTP handlers, requests/responses
- REST APIs, middleware, context, timeouts, cancellation, HTTP clients
- *Focus*: Differences from Node.js/Express, Go `context` mastery.

## 8. GO MEMORY & INTERNALS — P1
- Stack vs heap, escape analysis, garbage collection
- Value vs reference semantics, slice internals (length vs capacity, append behavior)
- Map internals, shallow vs deep copy
- *Focus*: OA-relevant internals (like slice append behavior).

## 9. DATABASES WITH GO — P1
- SQL from Go, connection pools, transactions, prepared statements
- PostgreSQL, context cancellation, ORM concepts vs standard library.

## 10. AI FUNDAMENTALS — P0/P1
- ML fundamentals, embeddings, vector databases, semantic search
- Transformers, LLMs, prompting, RAG, chunking, retrieval, reranking
- Hallucination, context windows, temperature, token usage
- *Focus*: Validating your LangChain/RAG background and solidifying concepts.

## 11. AI + BACKEND / GO — P1
- Practical architecture (Go API -> Auth -> Embedding -> Vector DB -> Retrieval -> LLM)
- Sync vs async AI requests, retries, rate limiting, streaming, observability
- *Focus*: Systems design applied to AI services.

## 12. TESTING & PROJECT STRUCTURE — P1/P2
- Go testing, table-driven tests, benchmarks, mocks, race detector
- Modules, `go.mod`, dependency management, build/run commands.

## 13. SYSTEM DESIGN — P1
- Scalable APIs, job queues, worker pools, rate limiters, caching
- AI inference systems, RAG systems, event-driven systems
- *Focus*: Scale, reliability, cost, tradeoffs.
