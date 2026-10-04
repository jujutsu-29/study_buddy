# Swiggy ASDE I - The "Bulletproof" DSA Sheet (Go Edition)

This sheet combines the exact data scraped from Swiggy's recent interviews (via your GitHub dataset) WITH the classic logistics/delivery problems Swiggy is infamous for asking.

---

## 🚨 Section 1: Swiggy's Last 6 Months (The Goldmine CSV)
These are the questions active in Swiggy's current interview rotation.

- [ ] **Count Days Without Meetings** (Medium) - *Intervals / Sorting (Driver Shifts pattern)*
- [ ] **Maximize Area of Square Hole in Grid** (Medium) - *Sorting / Arrays*
- [ ] **Design Twitter** (Medium) - *LLD / OOP / Min-Heap (This tests everything!)*
- [ ] **Count Good Meals** (Medium) - *Advanced Hash Map (Powers of 2 Two Sum)*
- [ ] **Edit Distance** (Medium) - *2D Dynamic Programming*
- [ ] **Unique Binary Search Trees** (Medium) - *DP / Math (Catalan Numbers)*
- [x] **Best Time to Buy and Sell Stock** (Easy) - *Arrays / State Tracking*

---

## 🏆 Section 2: Swiggy's All-Time Highest Frequency (The CSV)
These appear consistently across all Swiggy technical rounds.

- [ ] **Maximum Profit in Job Scheduling** (Hard) - *DP + Binary Search*
- [x] **Subarray Sum Equals K** (Medium) - *Prefix Sum + Hash Map*
- [x] **Next Greater Element I & Daily Temperatures** - *Monotonic Stacks*
- [ ] **First Missing Positive** (Hard) - *Cyclic Sort / O(1) Space trick*
- [x] **Sort Colors** (Medium) - *Dutch National Flag Algorithm*
- [x] **Minimum Value to Get Positive Step by Step Sum** (Easy)
- [ ] **Median of Two Sorted Arrays** (Hard) - *Binary Search*

---

## 🚚 Section 3: Delivery Domain Classics (System & Logistics)
These are the staple questions for companies like Swiggy, Uber, and Doordash because they map perfectly to food delivery systems.

### 1. Graphs & Routing (Delivery Zones & ETA)
- [ ] **Rotting Oranges** (Grid BFS) - *Think: spreading a surge price or delivery delay.*
- [x] **Number of Islands** (Grid DFS/BFS) - *Completed!*
- [x] **Course Schedule I** (Topological Sort - Cycle Detection)
- [ ] **Course Schedule II** (Topological Sort - Returning the Path)
- [x] **Network Delay Time** (Dijkstra's Algorithm) - *Think: calculating ETA for an order.*

### 2. Heaps & Priority Queues (Location / Ranking)
- [x] **K Closest Points to Origin** - *Completed!*
- [ ] **Top K Frequent Elements** - *Think: trending restaurants.*
- [ ] **Find Median from Data Stream** - *Think: calculating rolling average delivery times.*

### 3. Machine Coding / LLD (The Hybrid Round)
Swiggy frequently blends DSA with Machine Coding (LLD) in their first interview round.
- [ ] **Design LRU Cache** - *Crucial for caching restaurant menus.*
- [x] **Design a Rate Limiter** *(Completed in LLD practice!)*
- [ ] **Implement Trie (Prefix Tree)** - *Think: restaurant search auto-complete.*

### 4. Sliding Window & Intervals (Stream Processing)
- [ ] **Longest Substring Without Repeating Characters**
- [ ] **Merge Intervals** - *Think: calculating overlapping driver shifts or delivery slots.*
- [ ] **Trapping Rain Water**

---

## 🛑 Essential Go DSA Patterns to Memorize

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
   Use `map[int]struct{}` (more memory efficient).
3. **Min/Max Heap (`container/heap`):** 
   Crucial for **Design Twitter**, **Job Scheduling**, and **K Closest**.
