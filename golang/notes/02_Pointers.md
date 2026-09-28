# Topic 02: Pointers vs Value Types

## 🧠 In-Depth Discussion: Avoiding the Copy Trap

Because Go is strictly **Pass-by-Value**, everything passed into a function is copied. If you pass a large struct, Go will allocate new memory and copy every single field. 

To avoid this performance hit, or to allow a function to modify the original data, we use **Pointers**.

### The C++ vs Go Distinction
If you are coming from C++, you must drop the concept of "References" (e.g., `int &a`). Go does not have references or aliases; it only has pointers (memory addresses) that are passed by value.

### Understanding `*` and `&`
*   `&` **(Address-of Operator):** Used on a variable to get its memory address.
*   `*` **(Pointer Type / Dereference):** 
    *   In a type definition (`var u *User`), it means "This variable holds a memory address pointing to a User".
    *   In front of a variable (`*u`), it means "Go to this memory address and get the value".

*Bonus Go feature:* You rarely need to manually dereference structs in Go. If you have a pointer to a struct `u`, writing `u.Age = 30` automatically dereferences it under the hood. You don't need to write `(*u).Age` or `u->Age`.

---

## 💻 Code Examples

### 1. The Value vs Pointer Mutation
```go
type User struct {
    Name string
    Age  int
}

// Pass-by-Value: Makes a full copy. Original is untouched.
func updateAgeWrong(u User) {
    u.Age = 30 
}

// Pass-by-Pointer: Copies the address. Original is modified.
func updateAgeRight(u *User) {
    u.Age = 30 
}

func main() {
    myUser := User{Name: "Rajtilak", Age: 25}
    
    // We must pass the address using &
    updateAgeRight(&myUser) 
}
```

### 2. Strict Typing (The Compiler Error)
Go compiler is extremely strict about types.
```go
// If a function expects a value:
func doSomething(u User) {}

// And you try to pass an address:
myUser := User{Name: "Rajtilak"}
doSomething(&myUser) // ❌ COMPILER ERROR: cannot use &myUser (type *User) as type User
```

---

## 📝 MNC Interview Traps

### 1. The Large Payload Trap
**Question:** You have a `WebhookPayload` struct with 50 fields containing heavy text data. You need to pass this to 3 different validation functions. How should you define the function signatures?
**Answer:** The functions should accept a pointer: `func Validate(payload *WebhookPayload)`. If you accept it by value (`func Validate(payload WebhookPayload)`), Go will create 3 complete copies of the massive struct in memory, causing unnecessary GC overhead and latency.

### 2. The Map Pointer Trap
**Question:** If `Slice` headers are cheap to pass by value, what about `Maps`?
**Answer:** `Maps` are also cheap to pass by value! Under the hood, a map variable is actually just a pointer to a `hmap` struct. So passing a map by value is effectively passing a pointer.

---

## 🔗 Resources for Revision
- [A Tour of Go: Pointers](https://go.dev/tour/moretypes/1)
- [Dave Cheney: Understand Go Pointers](https://dave.cheney.net/2014/03/17/pointers-in-go)
