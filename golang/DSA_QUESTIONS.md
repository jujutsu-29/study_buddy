# Swiggy ASDE I - DSA Interview Sheet (Go Edition)

Based on Swiggy's interview trends over the past year, they focus heavily on problems that map to real-world logistics, routing, and real-time data processing. 

Since you are coding in **Go**, you need to be prepared for Go's lack of built-in syntactical sugar (like Python's `heapq` or `set`).

---

## 🛑 Essential Go DSA Patterns to Memorize

Before solving these, ensure you know how to implement these rapidly in Go:

1. **Queue (for BFS):** 
   ```go
   q := []int{startNode}
   // Pop
   curr := q[0]
   q = q[1:] 
   // Push
   q = append(q, newNode)
   ```
2. **Set (Go doesn't have one):** 
   Use `map[int]bool` or `map[int]struct{}` (more memory efficient).
3. **Min/Max Heap:** 
   You MUST memorize how to implement `heap.Interface` (`Len`, `Less`, `Swap`, `Push`, `Pop`). Swiggy asks K-closest problems frequently.

---

## 🔥 Top Swiggy Problem Categories

### 1. Graphs & Routing (Highest Priority)
Swiggy is a delivery company. Graph traversals, shortest path, and grid matrices are their most asked topics.
- [ ] **Rotting Oranges** (Grid BFS) - *Think: spreading a surge price or delivery delay.*
- [x] **Number of Islands** (Grid DFS/BFS) - *Think: mapping delivery zones.*
- [ ] **Word Ladder** (BFS Shortest Path)
- [ ] **Course Schedule I & II** (Topological Sort) - *Think: task/order dependency resolution.*
- [ ] **Network Delay Time** (Dijkstra's Algorithm) - *Think: calculating ETA for an order.*

### 2. Heaps & Priority Queues
Used for location-based searching and ranking.
- [x] **K Closest Points to Origin** - *Think: finding nearest delivery executives to a restaurant.*
- [ ] **Top K Frequent Elements** - *Think: trending restaurants.*
- [ ] **Merge K Sorted Lists**
- [ ] **Find Median from Data Stream** - *Think: calculating rolling average delivery times.*

### 3. Design Data Structures (LLD / DSA Hybrid)
Swiggy frequently blends DSA with Machine Coding (LLD) in their first interview round.
- [ ] **Design LRU Cache** *(Crucial for LLD!)*
- [ ] **Design LFU Cache** - *Harder variant.*
- [x] **Design a Rate Limiter** *(Completed in LLD practice!)*
- [ ] **Implement Trie (Prefix Tree)** - *Think: restaurant search auto-complete.*

### 4. Sliding Window & Two Pointers
Used for stream processing and arrays.
- [ ] **Longest Substring Without Repeating Characters**
- [ ] **Minimum Window Substring**
- [ ] **Merge Intervals** - *Think: calculating overlapping driver shifts or delivery slots.*
- [ ] **Trapping Rain Water**

### 5. Dynamic Programming (Medium/Hard)
- [ ] **Coin Change** - *Think: order discounting combinations.*
- [ ] **Longest Increasing Subsequence**
- [ ] **Word Break**

---

## 🎯 Action Plan
1. Do not relearn the theory (You are already a LeetCode Knight).
2. For the next 3 days, solve **1 problem from each category above ONLY in Go**.
3. Focus heavily on implementing `container/heap` and custom `struct` sorting in Go, as these slow down Python/C++ devs in Go interviews.
