# Topic 04: Struct Embedding (Composition over Inheritance)

## 🧠 Core Concept
Go does not have classical inheritance (`extends`). It uses **Composition**. If you want a struct to reuse code from another struct, you place it inside. 

To make composition feel as ergonomic as inheritance, Go uses **Embedding**. By placing a struct type inside another struct *without a variable name*, all the fields and methods of the inner struct are "promoted" to the outer struct.

### 💻 Code Example
```go
type Logger struct {
    LogLevel string
}

func (l *Logger) Log(message string) {
    fmt.Printf("[%s] %s\n", l.LogLevel, message)
}

// OrderService embeds Logger. 
// It now automatically has a Log() method and a LogLevel field!
type OrderService struct {
    Logger // Unnamed field (Embedded)
    Region string
}

func main() {
    svc := OrderService{
        Logger: Logger{LogLevel: "INFO"},
        Region: "Bangalore",
    }
    
    // We can call Log() directly on the OrderService!
    svc.Log("Order created successfully") 
}
```

## 📝 Interview Takeaway
If asked "How does inheritance work in Go?", answer: 
*"Go prefers Composition over Inheritance to avoid fragile base classes. We use Struct Embedding to promote fields and methods, giving us the ergonomic benefits of inheritance without the tight coupling."*
