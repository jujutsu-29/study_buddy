# Goal: Company E-Commerce Shopping Cart (LLD)

**Background Context:**
You are tasked with designing the core backend engine for a high-traffic e-commerce shopping cart. Users can add items, remove items, update quantities, and calculate their total bill. Since users might be shopping from multiple devices (e.g., mobile app and web browser) simultaneously, the cart must be completely thread-safe to prevent data corruption or double-charging.

**Your Task:**
Build a thread-safe, in-memory Shopping Cart system in Go.

## Core Requirements (What you must build)

1. **Add Item:** Add a product to the cart with a specific quantity. If the product is already in the cart, increment the quantity.
2. **Remove Item:** Remove a product completely from the cart.
3. **Update Quantity:** Update the exact quantity of a specific product.
4. **Get Total Bill:** Calculate and return the total monetary value of all items in the cart.
5. **Concurrency:** The cart must be thread-safe. Multiple Goroutines (simulating multiple API requests) will try to add/update items in the same cart concurrently.

## Resolved Architecture

### 1. Data Models (Structs and Storage)
- **Product:** Represents the global catalog item (ID, Name, Price).
- **CartItem:** Represents what is actually in the cart. It contains a `Product` AND a `Quantity`.
- **Cart:** Represents a single user's shopping session. We will use a **Map** (`map[string]*CartItem`) where the key is the `ProductID`. 
  - *Why a Map instead of a Slice?* If a user clicks "Add Pizza" twice, we need to instantly find "Pizza" and increment the quantity (`qty++`). A map is O(1) lookup. A slice would require an O(N) loop every time they add an item.

### 2. Locking Strategy (`RWMutex`)
Retrieving the items to show the user, or calculating the total bill, is a Read operation! We will use a `sync.RWMutex`:
- `AddItem()`, `RemoveItem()`, `UpdateQuantity()` -> **Write Lock (`mu.Lock`)**
- `GetTotalBill()`, `GetItems()` -> **Read Lock (`mu.RLock`)**

### 3. Financial Math (The Integer Rule)
Never use `float64` or `double` for money! `0.1 + 0.2` literally equals `0.30000000000000004` in Go/JS/Python.
**The Fix:** Store all money as an `int64` representing the **smallest currency unit** (e.g., Cents, Paise). 
- $9.99 is stored as `999`. 
Math is perfect with integers.

## Final Proposed Data Models

```go
package cart

import "sync"

// Product represents an item in the catalog
type Product struct {
	ID    string
	Name  string
	Price int64 // Price in CENTS! ($9.99 = 999)
}

// CartItem represents a product inside the cart with a quantity
type CartItem struct {
	Product  Product
	Quantity int
}

// Cart is the thread-safe engine for a single user
type Cart struct {
	items map[string]*CartItem // Key is ProductID
	mu    sync.RWMutex
}

// Constructor
func NewCart() *Cart {
	return &Cart{
		items: make(map[string]*CartItem),
	}
}
```

## Methods to Implement

1. `func (c *Cart) AddItem(product Product, quantity int)`
   - *Logic:* Lock it. Check if the product is already in the map. If yes, add the quantity. If no, create a new `*CartItem` and save it to the map.
2. `func (c *Cart) RemoveItem(productID string)`
   - *Logic:* Lock it. Use Go's `delete(map, key)` to completely remove it.
3. `func (c *Cart) UpdateQuantity(productID string, newQuantity int)`
   - *Logic:* Lock it. Find the item. If `newQuantity` <= 0, remove it from the cart. Otherwise, update the quantity.
4. `func (c *Cart) GetTotalBill() int64`
   - *Logic:* Read Lock it. Loop through the map. `Total = sum(Price * Quantity)`. Return the total in cents.
