# Topic 03: Object-Oriented Patterns in Go (Methods & Interfaces)

## 🧠 Core Concept: No Classes, No Extends
Go is not a classical Object-Oriented language. It strips away `class` and `extends` entirely. Instead, it relies on two pillars:
1. **Structs** for defining data (state).
2. **Interfaces** for defining behavior (contracts).

---

## 💻 Methods and Receivers
In C++ or Python, methods live inside a class and have an implicit `this` or `self` pointer. In Go, methods are just standalone functions that have a **Receiver** attached to them. 

### Value vs Pointer Receivers (Interview Trap)
*   **Value Receiver** `(u User)`: The method receives a *copy* of the struct. It cannot mutate the original data.
*   **Pointer Receiver** `(u *User)`: The method receives the memory address. It behaves like C++'s `this` pointer and *can* mutate the original data.

**Performance Note for Swiggy:** Even if a method only *reads* data, you should use a Pointer Receiver if the struct is massive to avoid expensive memory copies during high-throughput operations.

```go
type User struct { Age int }

// Cannot mutate (Pass by Value)
func (u User) BirthdayWrong() { u.Age++ } 

// Can mutate (Pass by Pointer)
func (u *User) BirthdayRight() { u.Age++ } 
```

---

## 🔌 Interfaces & Implicit Implementation ("Duck Typing")
In Java/C++, interfaces are explicit (`class A implements B`). In Go, interfaces are **implicit**. 

If a struct possesses all the methods defined in an interface, the Go compiler automatically considers that struct to satisfy the interface. You never explicitly declare the relationship.

### The Swiggy Decoupling Benefit
Because interfaces are implicit, you can define an interface in *your* code, and a struct from a 3rd-party library will automatically satisfy it if the methods match. This creates incredibly decoupled architectures.

```go
type Notifier interface {
    Send()
}

type EmailService struct {}

// By attaching this method, EmailService implicitly becomes a Notifier.
func (e EmailService) Send() { } 
```

### The Compile-Time Check Trick (Blank Identifier)
To force the compiler to check if your struct satisfies an interface without waiting for a function call, developers use the blank identifier `_`:

```go
var _ Notifier = EmailService{}
```
*   `_` creates an anonymous, unnamed variable.
*   It takes up **zero memory** at runtime and cannot be used later.
*   It exists *strictly* to force the compiler to evaluate the assignment during the build process, throwing a compile-time error if `EmailService` is missing methods.

---

## 🔗 Resources for Revision
- [Effective Go: Interfaces and other types](https://go.dev/doc/effective_go#interfaces)
- [Go by Example: Interfaces](https://gobyexample.com/interfaces)
