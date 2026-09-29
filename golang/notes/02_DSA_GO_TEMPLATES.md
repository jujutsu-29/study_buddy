# Go DSA Cheat Sheet & Templates

Since you already know DSA, here is exactly how to bypass Go's lack of syntactical sugar in interviews.

## 1. The Queue (BFS / Trees / Graphs)
Python: `q = collections.deque([root]); q.popleft()`
Go:
```go
queue := []int{startNode}
for len(queue) > 0 {
    // Pop left
    curr := queue[0]
    queue = queue[1:]
    
    // Push right
    queue = append(queue, nextNode)
}
```
*Interview Note:* Tell the interviewer "I'm using a slice for the queue here. In a production system, this could cause memory bloat because the underlying array doesn't shrink, but for this algorithm's bounds, it's efficient." They will love this.

## 2. The Set (Visited Nodes / Lookups)
Python: `visited = set()`
Go:
```go
// Use empty struct to save memory (0 bytes instead of 1 byte for bool)
visited := make(map[int]struct{})

// Add
visited[node] = struct{}{}

// Check
if _, exists := visited[node]; exists {
    // It's in the set
}
```

## 3. The Min-Heap / Priority Queue (Dijkstra / K-Closest)
Python: `heapq.heappush(arr, val)`
Go: You must implement `container/heap`. **Memorize this boilerplate:**

```go
import "container/heap"

// 1. Define the type (usually a slice of structs or ints)
type IntHeap []int

// 2. Implement sort.Interface (Len, Less, Swap)
func (h IntHeap) Len() int           { return len(h) }
func (h IntHeap) Less(i, j int) bool { return h[i] < h[j] } // < for MinHeap, > for MaxHeap
func (h IntHeap) Swap(i, j int)      { h[i], h[j] = h[j], h[i] }

// 3. Implement Push and Pop (Pointer receivers!)
func (h *IntHeap) Push(x any) {
    // Append and dereference
    *h = append(*h, x.(int))
}

func (h *IntHeap) Pop() any {
    old := *h
    n := len(old)
    x := old[n-1]
    *h = old[0 : n-1]
    return x
}

// 4. Usage in your algorithm
func main() {
    h := &IntHeap{2, 1, 5}
    heap.Init(h)
    heap.Push(h, 3)
    val := heap.Pop(h).(int) // Output: 1
}
```

## 4. Sorting Custom Structs (Intervals / Objects)
Python: `arr.sort(key=lambda x: x[0])`
Go (Using Go 1.21+ `slices` package, highly recommended for interviews):
```go
import "slices"

type Interval struct { Start, End int }
intervals := []Interval{{1, 3}, {2, 6}, {8, 10}}

slices.SortFunc(intervals, func(a, b Interval) int {
    return cmp.Compare(a.Start, b.Start)
})
```
