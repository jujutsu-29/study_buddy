package cart

import (
	"sync"
)

type Product struct {
	ProductName string
	ID          string
	Price       int64
}

type CartItem struct {
	Product  Product
	Quantity int
}

type Cart struct {
	Products map[string]*CartItem
	userId   string
	mu       sync.RWMutex
}

func NewCart(userId string) *Cart {
	return &Cart{
		Products: make(map[string]*CartItem),
		userId:   userId,
	}
}
func (c *Cart) AddItem(product *Product, userId string) {
	c.mu.Lock()

	defer c.mu.Unlock()

	if c.Products[product.ID] != nil {
		c.Products[product.ID].Quantity++
		return
	}

	if c.Products == nil {
		c.Products = make(map[string]*CartItem)
	}

	c.Products[product.ID] = &CartItem{
		Product:  *product,
		Quantity: 1,
	}
	c.userId = userId
}

func (c *Cart) RemoveItem(product *Product) {
	c.mu.Lock()
	defer c.mu.Unlock()

	if c.Products[product.ID] != nil {
		c.Products[product.ID].Quantity--
		if c.Products[product.ID].Quantity <= 0 {
			delete(c.Products, product.ID)
		}
	}
}

func (c *Cart) TotalBill() int64 {
	c.mu.RLock()

	defer c.mu.RUnlock()

	sum := int64(0)
	for _, item := range c.Products {
		price := item.Product.Price
		sum += price * int64(item.Quantity)
	}

	return sum
}

func (c *Cart) UpdateQuantity(product *Product, num int) {
	c.mu.Lock()

	defer c.mu.Unlock()

	c.Products[product.ID] = &CartItem{
		Product:  *product,
		Quantity: num,
	}
}
