# Topic 09: Go Quirks (Packages, Visibility, and Defer)

## 1. What is a "Package"?
In Go, a **Package** is essentially a folder. 
Every single `.go` file must declare what package it belongs to on line 1 (e.g., `package ratelimiter`). 
*   **Rule 1:** All `.go` files inside the same folder must declare the exact same package name.
*   **Rule 2:** All files in the same package act as if they are one giant file. They can access each other's variables and functions without needing to import them.
*   **Rule 3:** To use code from a *different* folder, you must `import` that package.

## 2. Public vs Private (Capitalization)
Go does not have `public`, `private`, or `protected` keywords. Visibility is entirely determined by the first letter of the name. This applies to **everything**: Structs, Interfaces, Functions, Variables, and even fields inside a struct!

*   **Public (Exported):** Starts with a Capital letter (e.g., `TokenBucket`, `Allow()`, `MaxLimit`). Any other package that imports your folder can use these.
*   **Private (Unexported):** Starts with a lowercase letter (e.g., `tokens`, `calculateTime()`). These can ONLY be accessed by files inside the exact same package/folder.

**Example:**
```go
type User struct {
    Name     string // PUBLIC: Other packages can read/write this.
    password string // PRIVATE: Hidden from other packages.
}
```

## 3. Constructors and Overloading
In C++ or Java, you can have multiple constructors for the same class by changing the arguments (Function Overloading). 
**Go does not support Function Overloading.** You cannot have two functions with the exact same name.

To create multiple "constructors", Go developers just create normal functions with descriptive names:
```go
func NewUser(name string) *User { ... }
func NewAdminUser(name string, role string) *User { ... }
func NewDefaultUser() *User { ... }
```

## 4. The `defer` Keyword
When you type `defer` in front of a function call, Go does not run it immediately. Instead, it adds it to a "cleanup list" for the current function.
When the parent function hits a `return` statement (or crashes), Go pauses, looks at the cleanup list, and runs the deferred functions right before exiting.

```go
func Example() {
    mu.Lock()
    defer mu.Unlock() // Pushed to the cleanup list!
    
    // ... do 100 lines of complex work ...
    
    return // Right before returning, Go executes mu.Unlock() automatically!
}
```
This is written at the top so you don't forget it if your function has 5 different `return` statements or crashes midway.
