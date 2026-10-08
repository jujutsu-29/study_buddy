package main

import (
	"cart/cart"
	"fmt"
)

func main() {
	fmt.Println("Hello, Welcome to your cart")

	userId := "id-123"
	c := cart.NewCart(userId)
	product := &cart.Product{
		ProductName: "Product 1",
		ID:          "prod-1",
		Price:       100,
	}

	for i := 0; i < 5; i++ {
		c.AddItem(product, userId)
	}

	fmt.Println("Cart Items after adding 5 items:")
	for _, item := range c.Products {
		fmt.Printf("Product: %s, Quantity: %d\n", item.Product.ProductName, item.Quantity)
	}

	c.RemoveItem(product)

	fmt.Println("Cart Items after removing 1 item:")
	for _, item := range c.Products {
		fmt.Printf("Product: %s, Quantity: %d\n", item.Product.ProductName, item.Quantity)
	}

	fmt.Println("After updating quantity of cart item")
	c.UpdateQuantity(product, 10)
	for _, item := range c.Products {
		fmt.Printf("Product: %s, Quantity: %d\n", item.Product.ProductName, item.Quantity)
	}

	fmt.Printf("Total Bill of user with user id %s is this : %d\n", userId, c.TotalBill())
}
