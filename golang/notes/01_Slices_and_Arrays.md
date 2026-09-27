# Go Slices & Arrays Internals

## 🧠 Core Concept
In Go, an **array** has a fixed size (e.g., `[3]int`). 
A **slice** (e.g., `[]int`) is a dynamic window into an underlying array. 

Under the hood, a slice is a small struct (often called a "slice header") containing 3 things:
1. **Pointer** to the underlying array.
2. **Length** (how many elements are currently in the slice).
3. **Capacity** (how much space is allocated in the underlying array).

### Pass-by-Value vs Reference
Everything in Go is **pass-by-value**. When you pass a slice to a function, a *copy of the slice header* is made. 
- Because the copied header still points to the *same underlying array*, modifying elements (e.g., `s[0] = 99`) will modify the original.
- However, functions like `append` return a *new* slice header (with an updated length, and possibly a new pointer if capacity was exceeded). If you don't return and reassign this new header, the original caller's slice header remains unchanged (its length doesn't increase).

## 💻 Example
```go
func modifySlice(s []int) {
	s[0] = 99         // Modifies the underlying array (caller sees this!)
	s = append(s, 4)  // Creates a NEW slice header locally. Caller DOES NOT see this length increase.
}
// Caller slice remains [99, 2, 3]
```

## 📝 Common OA / Interview Questions
1. **Output Prediction:** What happens if you append to a slice inside a function without returning it? (Answer: The caller doesn't see the appended elements).
2. **The "Blinders" Effect (Sufficient Capacity):** If the underlying array has enough room, `append` inside a function *does* write the data to the underlying array. However, the caller's slice still has the old length, acting like "blinders." The caller cannot access the appended data without expanding its own length.
3. **The "Moving House" Effect (Insufficient Capacity):** If the underlying array is full, `append` allocates a brand new, larger array. The function's slice now points to this new array, while the caller's slice still points to the old array. They are completely disconnected!
4. **Memory Leaks:** If you slice a massive array (e.g., `bigArray[:2]`), does the garbage collector free the rest of the array? (Answer: No, the slice still references the underlying array. You must copy the data to a new slice to free the original).

## 🔗 Resources for Revision
- [Go Blog: Arrays, slices (and strings): The mechanics of 'append'](https://go.dev/blog/slices-intro)
- [100 Go Mistakes: Slice Internals](https://100go.co/#slices)
