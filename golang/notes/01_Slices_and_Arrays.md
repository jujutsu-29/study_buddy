# Topic 01: Go Slices & Arrays Internals

## 🧠 In-Depth Discussion: The Memory Model

When transitioning from Python/JS to Go, the biggest paradigm shift is explicit memory management. In Python, lists grow magically. In Go, you must understand the distinction between **Arrays** and **Slices**.

### Arrays: The Rigid Foundation
An array in Go is a fixed-size contiguous block of memory. 
```go
var arr [5]int // An array of exactly 5 integers. It can never grow or shrink.
```
Because of this rigidity, raw arrays are rarely used directly in application code.

### Slices: The Dynamic Window
A slice is what you use 99% of the time. It behaves like a dynamic array, but **it is not an array itself**. A slice is a "window" that looks into an underlying array.

Under the hood, a slice is a small struct (the "Slice Header") containing three fields:
1. **Pointer**: Points to the memory address of the first visible element in the underlying array.
2. **Length**: The number of elements currently visible in the slice window.
3. **Capacity**: The total available space in the underlying array, starting from the pointer.

### The Pass-by-Value Trap
**Everything in Go is pass-by-value.** When you pass a slice to a function, Go copies the *Slice Header*, not the underlying array data.

*   **Modifying Data:** Because the copied header's pointer points to the same underlying array, changing an element (`s[0] = 99`) affects the original data.
*   **Appending Data:** The `append` function adds data to the array and returns a *new* slice header with an updated length. If you do this inside a function without returning the new header, the caller's slice header remains unchanged (its length doesn't increase), creating a "blinders" effect where the data is there, but the caller can't see it.

---

## 💻 Code Examples

### 1. The `:=` Short Declaration
```go
// Go infers 'top10' is a slice of strings based on the right side.
top10 := restaurants[:10] 
```

### 2. Proper Deep Copying (Avoiding Leaks)
```go
// BAD: Leaks memory because top10 still points to the huge array
top10 := hugeArray[:10] 

// GOOD: Allocates new, independent memory and copies the data
top10 := make([]string, 10)
copy(top10, hugeArray[:10]) 
```

---

## 📝 MNC Interview Questions & Traps

### 1. The Swiggy Memory Leak Trap
**Question:** You fetch 1 million database records into a slice. You only need the first 10. You do `top10 := records[:10]` and return `top10`. Is this a good practice?
**Answer:** No, this causes a massive memory leak. `top10` is just a new slice header whose pointer still references the original 1-million-element array. The Garbage Collector cannot free the remaining 999,990 records because `top10` is holding the memory address open. You must allocate a new slice using `make()` and use `copy()` to create an independent memory block.

### 2. The `append` Shadowing Trick
**Question:** What is the output of the following code?
```go
func modify(s []int) {
    s[0] = 99
    s = append(s, 4)
}

func main() {
    nums := []int{1, 2, 3}
    modify(nums)
    fmt.Println(nums)
}
```
**Answer:** `[99, 2, 3]`. `s[0] = 99` modifies the underlying array, which the caller sees. However, `append` creates a *new* slice header locally inside `modify` with a length of 4. Because Go is pass-by-value, the `nums` slice header in `main` still has a length of 3, so it cannot "see" the appended 4.

---

## 🔗 Resources for Revision
- [Official Go Blog: Slices usage and internals](https://go.dev/blog/slices-intro)
- [Go by Example: Slices](https://gobyexample.com/slices)
- [100 Go Mistakes: Slice Memory Leaks](https://100go.co/#slices)
